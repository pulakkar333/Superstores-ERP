package companystatuses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/companies"
	"app/models"
)

type ChangeStatus struct {
	Status models.Status `json:"status"`
}

func (f *ChangeStatus) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(models.Active, models.Inactive)))
}

var done = map[models.Status]string{
	models.Active:   " is active again.",
	models.Inactive: " is deactivated. Its users will be signed out.",
}

func Update(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChangeStatus]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetCompanyStatus(r, &company, form.Status); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+done[form.Status])

	return web.Back()
}
