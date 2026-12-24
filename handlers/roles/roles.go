package roles

import (
	"go.laravel.com/db"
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
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().
		Scope(tenant.Visible[models.Role](r)).
		Scope(lists.Search[models.Role](query.Search, "name", "description")).
		Scope(lists.Sort[models.Role](query.Sort, "name", "name", "updated_at")).
		With("company").
		WithCount("users").
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("roles/Index", inertia.Props{
		"roles": roles.Map(func(role models.Role) map[string]any {
			return map[string]any{
				"id":          role.ID,
				"name":        role.Name,
				"description": role.Description,
				"isBuiltIn":   role.IsBuiltIn(),
				"users":       role.UsersCount,
				"updated_at":  role.UpdatedAt,
				"company":     role.Company.Name,
			}
		}),
		"query": query,
	})
}

func Create(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.RedirectRoute("roles.index")
	}

	return renderForm(r, company, nil)
}

func Store(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.Fail(err)
	}
	form := RoleForm{company: company}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role, err := actions.CreateRole(r, &company, form.input())
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", role.Name+" added.")

	return web.Redirect("/roles" + companyQuery(r))
}

func Edit(r *web.Request) *web.Response {
	role, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, *role.Company, &role)
}

func Update(r *web.Request) *web.Response {
	role, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form := RoleForm{company: *role.Company, role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateRole(r, role.Company, &role, form.input()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", role.Name+" saved.")

	return web.Back()
}

type DeleteRole struct {
	// Members says what happens to the role's users: "move" or "remove".
	Members string `json:"members"`
	MoveTo  *int64 `json:"move_to"`

	role   *models.Role
	inUse  bool
	target *models.Role
}

func (f *DeleteRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Members, rule.When(f.inUse, rule.Required), rule.In("move", "remove")).Label("choice for its users"),
		rule.Field(&f.MoveTo, rule.When(f.Members == "move",
			rule.Required,
			model.Exists[models.Role]().Where("company_id", f.role.CompanyID),
			rule.NotIn(f.role.ID),
		)).Label("new role"),
	)
}

func Destroy(r *web.Request) *web.Response {
	role, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	inUse, err := db.Table("role_user").WhereEq("role_id", role.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	form := DeleteRole{role: &role, inUse: inUse}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if form.Members == "move" {
		target, err := model.Query[models.Role]().WhereEq("company_id", role.CompanyID).Find(r, *form.MoveTo)
		if err != nil {
			return web.Fail(err)
		}
		form.target = &target
	}

	if err := actions.DeleteRole(r, role.Company, &role, form.target); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", role.Name+" deleted.")

	return web.Redirect("/roles" + companyQuery(r))
}

// FromRoute finds the role in the URL among those the signed-in user may see.
func FromRoute(r *web.Request) (models.Role, error) {
	return model.Query[models.Role]().Scope(tenant.Visible[models.Role](r)).With("company").FromRoute(r)
}

func companyQuery(r *web.Request) string {
	if chosen := tenant.From(r).Query(); chosen != "" {
		return "?company=" + chosen
	}

	return ""
}
