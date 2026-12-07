// Package laraveltempl renders Templ components as Laravel for Go responses and gives
// components the helpers that Laravel's html/template views have: the CSRF field,
// old input, validation errors, route URLs and Vite tags.
//
//	func Index(r *web.Request) *web.Response {
//		return laraveltempl.Render(r, pages.Chirps(user, chirps))
//	}
//
// Inside a component, every helper takes templ's ctx:
//
//	<form method="post" action={ laraveltempl.Route(ctx, "chirps.store") }>
//		@laraveltempl.CSRFField(ctx)
//		<textarea name="text">{ laraveltempl.Old(ctx, "text") }</textarea>
//		<p class="error">{ laraveltempl.Error(ctx, "text") }</p>
//	</form>
package laraveltempl

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"html/template"
	"io"
	"reflect"

	"github.com/a-h/templ"
	"go.laravel.com/session"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

type requestKey struct{}

// Render renders the component for the request into an HTML response. The page is
// rendered into memory first, so an error becomes a proper error response instead
// of half a page.
func Render(r *web.Request, c templ.Component) *web.Response {
	var html bytes.Buffer
	if err := c.Render(WithRequest(r), &html); err != nil {
		return web.Fail(fmt.Errorf("laraveltempl: render: %w", err))
	}

	return web.HTML(html.String())
}

// WithRequest returns a context that carries the request for the helpers. Render
// calls it for you; use it when you render a component yourself, such as a fragment.
func WithRequest(r *web.Request) context.Context {
	return context.WithValue(r, requestKey{}, r)
}

// Request returns the request a component renders for.
func Request(ctx context.Context) *web.Request {
	r, ok := ctx.Value(requestKey{}).(*web.Request)
	if !ok {
		panic("laraveltempl: the component isn't rendering for a request: render it with laraveltempl.Render")
	}

	return r
}

// CSRFToken returns the session's CSRF token, or "" on a route without a session.
func CSRFToken(ctx context.Context) string {
	r := Request(ctx)
	if !r.HasSession() {
		return ""
	}

	return r.Session().Token()
}

// CSRFField renders the hidden _token field that a form posting to the application needs.
func CSRFField(ctx context.Context) templ.Component {
	token := CSRFToken(ctx)
	if token == "" {
		return templ.NopComponent
	}

	return templ.Raw(`<input type="hidden" name="_token" value="` + template.HTMLEscapeString(token) + `" autocomplete="off">`)
}

// MethodField renders the hidden _method field that lets a POST form act as PUT, PATCH or DELETE.
func MethodField(method string) templ.Component {
	return templ.Raw(`<input type="hidden" name="_method" value="` + template.HTMLEscapeString(method) + `">`)
}

// Old returns what the user typed into a field before a failed validation, or else
// the fallback. Passwords are never flashed, so they never come back.
func Old(ctx context.Context, field string, fallback ...any) string {
	r := Request(ctx)
	if r.HasSession() {
		if value, ok := r.Session().OldInput(field); ok {
			return display(value)
		}
	}
	if len(fallback) > 0 {
		return display(fallback[0])
	}

	return ""
}

// Error returns a field's first validation message, or "".
func Error(ctx context.Context, field string, bag ...string) string {
	if messages := Errors(ctx, bag...).Messages(field); len(messages) > 0 {
		return messages[0]
	}

	return ""
}

// Errors returns the validation errors of the last submission, from the default bag
// or the one named.
func Errors(ctx context.Context, bag ...string) validation.Errors {
	r := Request(ctx)
	if !r.HasSession() {
		return nil
	}

	name := session.DefaultBag
	if len(bag) > 0 {
		name = cmp.Or(bag[0], session.DefaultBag)
	}

	return r.Session().Errors(name)
}

// Route returns the URL of a named route. A missing route is a programming error, so it panics.
func Route(ctx context.Context, name string, params ...any) templ.SafeURL {
	url, err := urls.Route(Request(ctx), name, params...)
	if err != nil {
		panic(fmt.Sprintf("laraveltempl: route %q: %v", name, err))
	}

	return templ.SafeURL(url)
}

// Vite renders the script and style tags for Vite entry points: the dev server's while
// it runs, the production build's otherwise.
func Vite(ctx context.Context, entries ...string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		r := Request(ctx)
		tags, err := vite.From(r).Tags(r, entries...)
		if err != nil {
			return fmt.Errorf("laraveltempl: vite: %w", err)
		}
		_, err = io.WriteString(w, string(tags))
		return err
	})
}

// ViteAsset returns the versioned URL of a file that Vite built, such as an image.
func ViteAsset(ctx context.Context, path string) string {
	url, err := vite.From(Request(ctx)).Asset(path)
	if err != nil {
		panic(fmt.Sprintf("laraveltempl: vite asset %q: %v", path, err))
	}

	return url
}

func display(value any) string {
	if value == nil {
		return ""
	}
	if v := reflect.ValueOf(value); v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		return display(v.Elem().Interface())
	}

	return fmt.Sprint(value)
}
