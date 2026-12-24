package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	current, err := settings.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("settings/Edit", inertia.Props{"values": current})
}

type SettingsForm struct {
	settings.Settings
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PasswordLength, rule.Required, rule.Between(8, 64)).Label("password length"),
		rule.Field(&f.LockoutAttempts, rule.Required, rule.Between(3, 20)).Label("failed sign-ins"),
		rule.Field(&f.LockoutMinutes, rule.Required, rule.Between(1, 1440)).Label("lockout"),
		rule.Field(&f.TrialDays, rule.Present, rule.Between(0, 365)).Label("trial"),
		rule.Field(&f.WarningDays, rule.Present, rule.Between(0, 60)).Label("warning"),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateSettings(r, form.Settings); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Settings saved. They apply from now on.")

	return web.Back()
}
