package access

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/tenant"
)

// Enforce checks every web request against the registry. It belongs after the
// Inertia middleware, so a refusal shows the application's error page.
type Enforce struct{}

func (Enforce) Handle(r *web.Request, next web.Next) *web.Response {
	current, err := Of(r)
	if err != nil {
		return web.Fail(err)
	}

	name := r.Route().Name
	if !current.Allows(name, r.Method) {
		if tenant.From(r) == nil {
			return auth.Authenticate{}.Handle(r, forbid)
		}

		return web.Abort(http.StatusForbidden)
	}

	if found, ok := routes[name]; ok && r.Method == http.MethodGet {
		head.Merge(r, head.Head{Title: found.title()})
	}

	return next(r)
}

func forbid(*web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}
