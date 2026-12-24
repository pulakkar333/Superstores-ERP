package userstatuses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/users"
	"app/models"
)

type ChangeStatus struct {
	Status models.Status `json:"status"`
}

func (f *ChangeStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.Active, models.Inactive, models.Suspended)),
	)
}

var done = map[models.Status]string{
	models.Active:    " can sign in again.",
	models.Inactive:  " is deactivated and will be signed out.",
	models.Suspended: " is suspended and will be signed out.",
}

func Update(r *web.Request) *web.Response {
	user, err := users.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChangeStatus]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetUserStatus(r, user.Company, &user, form.Status); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+done[form.Status])

	return web.Back()
}
