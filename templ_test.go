package laraveltempl_test

import (
	"context"
	"io"
	"net/url"
	"testing"

	"github.com/a-h/templ"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	laraveltempl "github.com/nick-friedrich/laravel-templ"
)

type form struct {
	Title string `json:"title"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Min(3)))
}

// page writes what the helpers return, so the tests can look for it.
func page() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<form action=\""+string(laraveltempl.Route(ctx, "posts.store"))+"\">")
		if err != nil {
			return err
		}
		if err := laraveltempl.CSRFField(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err = io.WriteString(w, "old=["+laraveltempl.Old(ctx, "title", "fallback")+"] error=["+laraveltempl.Error(ctx, "title")+"]</form>")
		return err
	})
}

func newClient(t *testing.T) *laraveltest.Client {
	return laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/posts/create", func(r *web.Request) *web.Response { return laraveltempl.Render(r, page()) })
			route.Post("/posts", func(r *web.Request) *web.Response {
				if _, err := r.Validate[form](); err != nil {
					return web.Fail(err)
				}
				return web.Redirect("/posts/create")
			}).Name("posts.store")
		}},
	}, laraveltest.Env(map[string]string{"APP_ENV": "testing", "SESSION_DRIVER": "memory"}))
}

func TestRenderGivesTheHelpersTheRequest(t *testing.T) {
	client := newClient(t)

	client.Get("/posts/create").AssertOK().
		AssertSee(`action="http://example.com/posts"`).
		AssertSee(`<input type="hidden" name="_token" value="`).
		AssertSee("old=[fallback] error=[]")
}

func TestOldInputAndErrorsComeBackAfterAFailedValidation(t *testing.T) {
	client := newClient(t)

	client.From("/posts/create").Post("/posts", url.Values{"title": {"ab"}}).
		AssertSee("old=[ab] error=[The title field must be at least 3 characters.]")
}

func TestRequestPanicsOutsideRender(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic")
		}
	}()
	laraveltempl.Request(context.Background())
}
