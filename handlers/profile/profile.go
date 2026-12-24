package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type EditProfile struct {
	Name  string  `json:"name"`
	Phone *string `json:"phone"`
}

func (f *EditProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(40)),
	)
}

func Edit(r *web.Request) *web.Response {
	current, err := settings.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	return inertia.Render("Profile", inertia.Props{
		"profile": map[string]any{
			"name":     user.Name,
			"username": user.Username,
			"email":    user.Email,
			"phone":    user.Phone,
		},
		"passwordLength": current.PasswordLength,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[EditProfile]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "phone": form.Phone}
	if err := actions.UpdateProfile(r, models.CurrentUser(r), values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile saved.")

	return web.Back()
}
