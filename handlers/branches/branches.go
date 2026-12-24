package branches

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/lists"
	"app/models"
	"app/tenant"
)

const page = access.BranchesPage

type filters struct {
	lists.Query
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	fields, err := access.FieldsOf(r, page)
	if err != nil {
		return web.Fail(err)
	}

	searched := []string{"name", "code"}
	for _, column := range []string{"phone", "address"} {
		if fields.Visible(column) {
			searched = append(searched, column)
		}
	}

	branches, err := model.Query[models.Branch]().
		Scope(tenant.Visible[models.Branch](r)).
		Scope(lists.Search[models.Branch](query.Search, searched...)).
		Scope(lists.Sort[models.Branch](query.Sort, "name", "name", "code", "status")).
		With("company").
		WithCount("users").
		WhereEqIf(query.Status != "", "status", query.Status).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("branches/Index", inertia.Props{
		"branches": branches.Map(func(branch models.Branch) map[string]any {
			return fields.Hide(map[string]any{
				"id":      branch.ID,
				"name":    branch.Name,
				"code":    branch.Code,
				"phone":   branch.Phone,
				"address": branch.Address,
				"status":  branch.Status,
				"users":   branch.UsersCount,
				"company": branch.Company.Name,
				"isMain":  branch.Company.MainBranchID != nil && *branch.Company.MainBranchID == branch.ID,
			})
		}),
		"query": query,
	})
}

type BranchForm struct {
	Name    string        `json:"name"`
	Code    string        `json:"code" transform:"uppercase"`
	Phone   *string       `json:"phone"`
	Address *string       `json:"address"`
	Status  models.Status `json:"status"`

	company models.Company
	branch  models.Branch
}

func (f *BranchForm) Rules(r *web.Request) (validation.Rules, error) {
	fields, err := access.FieldsOf(r, page)
	if err != nil {
		return validation.Rules{}, err
	}
	fields.Keep(f, BranchForm{Phone: f.branch.Phone, Address: f.branch.Address})

	unique := model.Unique[models.Branch]().Where("company_id", f.company.ID).Ignore(f.branch.ID)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Phone, fields.Check("phone", rule.Max(40))),
		rule.Field(&f.Address, fields.Check("address", rule.Max(500))),
		rule.Field(&f.Status, rule.Required, rule.In(models.Active, models.Inactive)),
	), nil
}

func (f *BranchForm) input() actions.BranchInput {
	return actions.BranchInput{Name: f.Name, Code: f.Code, Phone: f.Phone, Address: f.Address, Status: f.Status}
}

func Store(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.Fail(err)
	}
	form := BranchForm{company: company}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	branch, err := actions.CreateBranch(r, &company, form.input())
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", branch.Name+" added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	branch, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := BranchForm{company: *branch.Company, branch: branch}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateBranch(r, branch.Company, &branch, form.input()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", branch.Name+" saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	branch, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteBranch(r, branch.Company, &branch); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", branch.Name+" deleted.")

	return web.Back()
}

// FromRoute finds the branch in the URL among those the user may see.
func FromRoute(r *web.Request) (models.Branch, error) {
	return model.Query[models.Branch]().Scope(tenant.Visible[models.Branch](r)).With("company").FromRoute(r)
}
