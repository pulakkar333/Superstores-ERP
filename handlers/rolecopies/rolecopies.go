package rolecopies

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/roles"
	"app/models"
)

type CopyRole struct {
	CompanyID int64 `json:"company_id"`

	role models.Role
}

func (f *CopyRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyID, rule.Required, rule.NotIn(f.role.CompanyID), model.Exists[models.Company]("id")).Label("company"),
	)
}

func Store(r *web.Request) *web.Response {
	role, err := roles.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := CopyRole{role: role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	target, err := model.Find[models.Company](r, form.CompanyID)
	if err != nil {
		return web.Fail(err)
	}

	copied, missing, err := actions.CopyRole(r, &role, &target)
	if err != nil {
		return web.Fail(err)
	}
	message := copied.Name + " added to " + target.Name + "."
	if len(missing) > 0 {
		message += " Left out, because the company can't use them: " + strings.Join(missing, ", ") + "."
	}
	inertia.Flash(r, "toast", message)

	return web.Back()
}
