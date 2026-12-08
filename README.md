# laravel-templ

Render [Templ](https://templ.guide) components from a [Laravel for Go](https://laravel.com) application, with the helpers that Laravel's own `html/template` views have: the CSRF field, old input, validation errors, route URLs and Vite tags.

```go
func Index(r *web.Request) *web.Response {
	chirps, err := models.Feed(r, 50)
	if err != nil {
		return web.Fail(err)
	}

	return laraveltempl.Render(r, pages.Chirps(models.CurrentUser(r), chirps))
}
```

```templ
import lt "github.com/nick-friedrich/laravel-templ"

templ Chirps(user *models.User, chirps []models.Chirp) {
	<form method="post" action={ lt.Route(ctx, "chirps.store") }>
		@lt.CSRFField(ctx)
		<textarea name="text">{ lt.Old(ctx, "text") }</textarea>
		<p class="error">{ lt.Error(ctx, "text") }</p>
		<button>Chirp</button>
	</form>
}
```

Why: Templ components are typed Go functions, so a missing prop or a typo in a field name is a compile error, not a blank spot on the page. Laravel for Go ships with Inertia + React; this lets you render HTML on the server without Node.

## Install

```shell
go get github.com/nick-friedrich/laravel-templ
go get -tool github.com/a-h/templ/cmd/templ
```

## Helpers

Every helper takes templ's `ctx`, which `Render` connects to the request.

| Helper | Like `html/template`'s | Returns |
|---|---|---|
| `Render(r, component)` | `web.View` | an HTML `*web.Response`; the page renders into memory first, so an error becomes an error page, not half a page |
| `CSRFField(ctx)` | `csrfField` | the hidden `_token` input |
| `CSRFToken(ctx)` | `csrfToken` | the token, e.g. for JavaScript |
| `MethodField("DELETE")` | `methodField` | the hidden `_method` input |
| `Old(ctx, field, fallback...)` | `old` | what the user typed before a failed validation |
| `Error(ctx, field, bag...)` | `error` | the field's first validation message |
| `Errors(ctx, bag...)` | `errors` | all validation errors |
| `Route(ctx, name, params...)` | `route` | a named route's URL, as `templ.SafeURL` |
| `Vite(ctx, entries...)` | `vite` | the script and style tags (dev server or build) |
| `ViteAsset(ctx, path)` | `viteAsset` | a versioned asset URL |
| `Request(ctx)` | | the `*web.Request`, for anything else |

## Islands

Server-rendered HTML plus small interactive parts works well with Templ. The example app in [laravel-topcoat/go-templ](https://github.com/nick-friedrich/laravel-topcoat/tree/main/go-templ) mounts Svelte 5 components on `data-island` elements, and loads Svelte only on pages that have one.

Built for Laravel for Go v0.1.x. Not affiliated with Laravel.

## License

MIT, see [LICENSE](LICENSE).
