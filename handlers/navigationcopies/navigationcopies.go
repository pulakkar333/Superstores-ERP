package navigationcopies

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/companies"
	"app/models"
)

type CopyMenu struct {
	CompanyID int64 `json:"company_id"`

	target models.Company
}

func (f *CopyMenu) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyID, rule.Required, rule.NotIn(f.target.ID), model.Exists[models.Company]("id")).Label("company"),
	)
}

// Store replaces the menu of the company in the URL with another company's.
func Store(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := CopyMenu{target: company}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	from, err := model.Find[models.Company](r, form.CompanyID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CopyNavigation(r, &company, &from); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+" now has the menu of "+from.Name+".")

	return web.Back()
}
