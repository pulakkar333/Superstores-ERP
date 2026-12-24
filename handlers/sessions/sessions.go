package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/tenant"
)

type SignIn struct {
	Login    string `json:"login" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignIn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required, rule.Max(255)).Label("username or email"),
		rule.Field(&f.Password, rule.Required, rule.Max(255)),
	)
}

// Create also clears the history left by a session that was ended elsewhere.
func Create(r *web.Request) *web.Response {
	inertia.ClearHistory(r)

	return inertia.Render("auth/SignIn")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignIn]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Login, form.Password, false, rate.PerMinute(10)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := actions.RecordSignIn(r, user); err != nil {
		return web.Fail(err)
	}
	tenant.StartSession(r, user)

	landing, err := access.LandingPage(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute(landing)
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RecordSignOut(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
