package profilepasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/rules"
)

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *ChangePassword) Rules(r *web.Request) (validation.Rules, error) {
	password, err := rules.NewPassword(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, password...),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ChangePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password changed. Your other devices are signed out.")

	return web.Back()
}
