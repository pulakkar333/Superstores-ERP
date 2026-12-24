package companies

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lists"
	"app/models"
	"app/tenant"
)

type filters struct {
	lists.Query
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	companies, err := model.Query[models.Company]().
		Scope(tenant.Chosen(r)).
		Scope(lists.Search[models.Company](query.Search, "name", "email", "phone", "address")).
		Scope(lists.Sort[models.Company](query.Sort, "name", "name", "status", "created_at")).
		WhereEqIf(query.Status != "", "status", query.Status).
		WithCount("branches", "users").
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("companies/Index", inertia.Props{
		"companies": companies.Map(func(company models.Company) map[string]any {
			return map[string]any{
				"id":         company.ID,
				"name":       company.Name,
				"isSystem":   company.IsSystem,
				"status":     company.Status,
				"branches":   company.BranchesCount,
				"users":      company.UsersCount,
				"created_at": company.CreatedAt,
			}
		}),
		"query": query,
	})
}

func Create(r *web.Request) *web.Response {
	return renderNew(r)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewCompanyForm]()
	if err != nil {
		return web.Fail(err)
	}

	company, admin, err := actions.CreateCompany(r, form.input())
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SendResetLink(r, &company, &admin); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+" added. We've sent "+admin.Name+" a link to choose a password.")

	return web.RedirectRoute("companies.edit", "company", company.ID)
}

func Edit(r *web.Request) *web.Response {
	company, err := model.Query[models.Company]().WithCount("branches", "users", "roles").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderEdit(company)
}

func Update(r *web.Request) *web.Response {
	company, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := CompanyForm{id: company.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateCompany(r, &company, form.input()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+" saved.")

	return web.Back()
}

type DeleteCompany struct {
	Confirmation string `json:"confirmation"`

	company models.Company
}

func (f *DeleteCompany) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Confirmation, rule.Required, rule.In(f.company.Name).Message("Type the company's name exactly as it's written.")),
	)
}

func Destroy(r *web.Request) *web.Response {
	company, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := DeleteCompany{company: company}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteCompany(r, &company); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+" deleted. Its audit history stays.")

	return web.RedirectRoute("companies.index")
}

// FromRoute finds the company in the URL. Only a Super Admin gets this far.
func FromRoute(r *web.Request) (models.Company, error) {
	return model.Query[models.Company]().FromRoute(r)
}
