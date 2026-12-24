package pageaccess

import (
	"net/http"
	"slices"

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

type filters struct {
	lists.Query
}

type roleLevel struct {
	Name  string       `json:"name"`
	Level access.Level `json:"level"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return inertia.Render("page-access/Index", inertia.Props{"pages": nil, "query": query})
	}

	enabled, err := access.EnabledPages(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	levels, err := access.RolePages(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := customRoles(r, company)
	if err != nil {
		return web.Fail(err)
	}

	pages, err := model.Query[models.Page]().
		WhereIn("id", ids(enabled)).
		Scope(lists.Search[models.Page](query.Search, "title", "section")).
		Scope(lists.Sort[models.Page](query.Sort, "position", "title", "section")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("page-access/Index", inertia.Props{
		"pages": pages.Map(func(page models.Page) map[string]any {
			found := enabled[slices.IndexFunc(enabled, func(other access.CompanyPage) bool { return other.ID == page.ID })]
			given := []roleLevel{}
			for _, role := range roles {
				if level := levels[role.ID][page.ID]; level != "" && level != access.None {
					given = append(given, roleLevel{role.Name, level})
				}
			}

			return map[string]any{
				"id":         page.ID,
				"title":      page.Title,
				"section":    page.Section,
				"level":      found.Level,
				"roles":      given,
				"restricted": restricted(found),
			}
		}),
		"query": query,
	})
}

func restricted(page access.CompanyPage) int {
	count := 0
	for _, element := range page.Elements {
		if element.Rule != "" {
			count++
		}
	}

	return count
}

func ids(pages []access.CompanyPage) []int64 {
	ids := []int64{}
	for _, page := range pages {
		ids = append(ids, page.ID)
	}

	return ids
}

func customRoles(r *web.Request, company models.Company) ([]models.Role, error) {
	return model.Query[models.Role]().
		WhereEq("company_id", company.ID).
		WhereEq("kind", models.CustomRole).
		OrderBy("name").
		Get(r)
}

func Edit(r *web.Request) *web.Response {
	company, page, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	current, err := access.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := customRoles(r, company)
	if err != nil {
		return web.Fail(err)
	}
	pageLevels, err := access.RolePages(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	elementLevels, err := access.RoleElements(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}

	roleProps := []map[string]any{}
	for _, role := range roles {
		canManage, err := current.CoversRole(r, &role)
		if err != nil {
			return web.Fail(err)
		}
		level := pageLevels[role.ID][page.ID]
		if level == "" {
			level = access.None
		}
		roleProps = append(roleProps, map[string]any{
			"id": role.ID, "name": role.Name, "level": level, "canManage": canManage,
		})
	}

	elements := []map[string]any{}
	for _, element := range page.Elements {
		given := map[int64]access.Level{}
		for _, role := range roles {
			if level := elementLevels[role.ID][element.ID]; level != "" {
				given[role.ID] = level
			}
		}
		elements = append(elements, map[string]any{
			"id":    element.ID,
			"label": element.Element.Label,
			"kind":  element.Element.Kind,
			"in":    element.Element.In,
			"rule":  element.Rule,
			"roles": given,
			"held":  current.Element(page.Page.Route, element.Element.Name),
		})
	}

	return inertia.Render("page-access/Form", inertia.Props{
		"company": map[string]any{"id": company.ID, "name": company.Name},
		"page": map[string]any{
			"id": page.ID, "title": page.Page.Title, "level": page.Level, "held": current.Page(page.Page.Route),
		},
		"roles":    roleProps,
		"elements": elements,
	})
}

type PageAccessForm struct {
	Level    access.Level  `json:"level"`
	Roles    []roleInput   `json:"roles"`
	Elements []elementRule `json:"elements"`
}

func (f *PageAccessForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Level, rule.Required, rule.In(access.PageLevels...)),
		rule.Field(&f.Roles, rule.Max(500)),
		rule.Field(&f.Elements, rule.Max(200)),
	)
}

type roleInput struct {
	ID    int64        `json:"id"`
	Level access.Level `json:"level"`
}

func (f *roleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required),
		rule.Field(&f.Level, rule.Required, rule.In(access.PageLevels...)),
	)
}

type elementRule struct {
	ID int64 `json:"id"`
	// Rule is the default level, or empty for no rule.
	Rule  access.Level       `json:"rule"`
	Roles []elementRoleInput `json:"roles"`
}

func (f *elementRule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required),
		rule.Field(&f.Rule, rule.In(access.ElementLevels...)),
		rule.Field(&f.Roles, rule.Max(500)),
	)
}

type elementRoleInput struct {
	ID int64 `json:"id"`
	// Level is empty when the role follows the default.
	Level access.Level `json:"level"`
}

func (f *elementRoleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required),
		rule.Field(&f.Level, rule.In(access.ElementLevels...)),
	)
}

func (f *PageAccessForm) input() actions.PageAccessInput {
	input := actions.PageAccessInput{Level: f.Level, Roles: map[int64]access.Level{}}
	for _, role := range f.Roles {
		input.Roles[role.ID] = role.Level
	}
	for _, element := range f.Elements {
		roles := map[int64]access.Level{}
		for _, role := range element.Roles {
			roles[role.ID] = role.Level
		}
		input.Elements = append(input.Elements, actions.ElementAccessInput{ID: element.ID, Level: element.Rule, Roles: roles})
	}

	return input
}

func Update(r *web.Request) *web.Response {
	company, page, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PageAccessForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdatePageAccess(r, &company, page.ID, form.input()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Access to "+page.Page.Title+" saved.")

	return web.Back()
}

// fromRoute finds the page in the URL among those enabled for the company.
func fromRoute(r *web.Request) (models.Company, access.CompanyPage, error) {
	id, err := r.PathInt("page")
	if err != nil {
		return models.Company{}, access.CompanyPage{}, err
	}
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return models.Company{}, access.CompanyPage{}, err
	}
	enabled, err := access.EnabledPages(r, company.ID)
	if err != nil {
		return models.Company{}, access.CompanyPage{}, err
	}
	index := slices.IndexFunc(enabled, func(page access.CompanyPage) bool { return page.ID == id })
	if index < 0 {
		return models.Company{}, access.CompanyPage{}, web.Errorf(http.StatusNotFound, "This page isn't enabled for the company.")
	}

	return company, enabled[index], nil
}
