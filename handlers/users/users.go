package users

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/lists"
	"app/models"
	"app/tenant"
)

type filters struct {
	lists.Query
	Status string `json:"status"`
	Type   string `json:"type"`
	Role   int64  `json:"role"`
	Branch int64  `json:"branch"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	fields, err := access.FieldsOf(r, access.UsersPage)
	if err != nil {
		return web.Fail(err)
	}

	searched := []string{"name", "username", "email"}
	if fields.Visible("phone") {
		searched = append(searched, "phone")
	}

	now := date.Now(r)
	users, err := model.Query[models.User]().
		Scope(tenant.Visible[models.User](r)).
		Scope(lists.Search[models.User](query.Search, searched...)).
		Scope(lists.Sort[models.User](query.Sort, "name", "name", "username", "email", "last_signed_in_at")).
		With("company", "roles", "branches").
		When(query.Status == "locked", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereGt("locked_until", now)
		}).
		WhereEqIf(query.Status != "" && query.Status != "locked", "status", query.Status).
		WhereEqIf(query.Type != "" && fields.Visible("account_type"), "account_type", query.Type).
		When(query.Role != 0 && fields.Visible("roles"), func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereRelationEq("roles", "id", query.Role)
		}).
		When(query.Branch != 0 && fields.Visible("branches"), func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereRelationEq("branches", "id", query.Branch)
		}).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	roles, branches, err := filterOptions(r, fields)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("users/Index", inertia.Props{
		"users": users.Map(func(user models.User) map[string]any {
			return fields.Hide(map[string]any{
				"id":           user.ID,
				"name":         user.Name,
				"username":     user.Username,
				"email":        user.Email,
				"phone":        user.Phone,
				"status":       user.Status,
				"isLocked":     user.IsLocked(now),
				"account_type": user.AccountType,
				"access_until": user.AccessUntil,
				"roles":        names(user.Roles, func(role models.Role) string { return role.Name }),
				"branches":     names(user.Branches, func(branch models.Branch) string { return branch.Name }),
				"lastSignedIn": user.LastSignedInAt,
				"company":      user.Company.Name,
			})
		}),
		"query":    query,
		"roles":    roles,
		"branches": branches,
	})
}

func names[T any](items []T, name func(T) string) []string {
	found := []string{}
	for _, item := range items {
		found = append(found, name(item))
	}

	return found
}

type option struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// filterOptions lists one company's roles and branches. With all companies on
// the page, the names would repeat, so there's nothing to choose.
func filterOptions(r *web.Request, fields access.Fields) (roles, branches []option, err error) {
	roles, branches = []option{}, []option{}
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return roles, branches, nil
	}

	if fields.Visible("roles") {
		found, err := model.Query[models.Role]().WhereEq("company_id", company.ID).OrderBy("name").Get(r)
		if err != nil {
			return nil, nil, err
		}
		for _, role := range found {
			roles = append(roles, option{role.ID, role.Name})
		}
	}
	if fields.Visible("branches") {
		found, err := model.Query[models.Branch]().WhereEq("company_id", company.ID).OrderBy("name").Get(r)
		if err != nil {
			return nil, nil, err
		}
		for _, branch := range found {
			branches = append(branches, option{branch.ID, branch.Name})
		}
	}

	return roles, branches, nil
}

func Create(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.RedirectRoute("users.index")
	}

	return renderForm(r, company, newForm(r, company), nil)
}

func Store(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.Fail(err)
	}
	stored := newForm(r, company)
	form := UserForm{company: company, stored: &stored}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user, err := actions.CreateUser(r, &company, form.input())
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SendResetLink(r, &company, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" added. We've sent them a link to choose a password.")

	return web.Redirect("/users" + companyQuery(r))
}

func Edit(r *web.Request) *web.Response {
	user, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := formOf(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, *user.Company, form, &user)
}

func Update(r *web.Request) *web.Response {
	user, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	stored, err := formOf(r, &user)
	if err != nil {
		return web.Fail(err)
	}
	form := UserForm{company: *user.Company, user: &user, stored: &stored}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateUser(r, user.Company, &user, form.input()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteUser(r, user.Company, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" deleted.")

	return web.Redirect("/users" + companyQuery(r))
}

// FromRoute finds the user in the URL among those the signed-in user may see.
func FromRoute(r *web.Request) (models.User, error) {
	return model.Query[models.User]().Scope(tenant.Visible[models.User](r)).With("company").FromRoute(r)
}

func companyQuery(r *web.Request) string {
	if chosen := tenant.From(r).Query(); chosen != "" {
		return "?company=" + chosen
	}

	return ""
}
