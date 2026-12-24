package thememodes

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ThemeMode struct {
	Mode string `json:"mode"`
}

func (f *ThemeMode) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In("system", "light", "dark")))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ThemeMode]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateProfile(r, models.CurrentUser(r), db.Values{"theme_mode": form.Mode}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
