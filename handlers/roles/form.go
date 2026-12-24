package roles

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
)

type RoleForm struct {
	Name        string         `json:"name"`
	Description *string        `json:"description"`
	LandingPage *string        `json:"landing_page"`
	Pages       []PageLevel    `json:"pages"`
	Elements    []ElementLevel `json:"elements"`

	company models.Company
	role    *models.Role
}

type PageLevel struct {
	ID    int64        `json:"id"`
	Level access.Level `json:"level"`
}

func (l *PageLevel) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ID, rule.Required),
		rule.Field(&l.Level, rule.Required, rule.In(access.PageLevels...)),
	)
}

type ElementLevel struct {
	ID int64 `json:"id"`
	// Level is empty when the role follows the rule's default.
	Level access.Level `json:"level"`
}

func (l *ElementLevel) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ID, rule.Required),
		rule.Field(&l.Level, rule.In(access.ElementLevels...)),
	)
}

func (f *RoleForm) Rules(r *web.Request) (validation.Rules, error) {
	fields, err := access.FieldsOf(r, access.RolesPage)
	if err != nil {
		return validation.Rules{}, err
	}

	var id int64
	stored := RoleForm{}
	if f.role != nil {
		id = f.role.ID
		stored.LandingPage = f.role.LandingPage
	}
	fields.Keep(f, stored)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), model.Unique[models.Role]().Where("company_id", f.company.ID).Ignore(id)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.LandingPage, fields.Check("landing_page", rule.Max(100))),
		rule.Field(&f.Pages, rule.Max(500)),
		rule.Field(&f.Elements, rule.Max(2000)),
	), nil
}

func (f *RoleForm) input() actions.RoleInput {
	input := actions.RoleInput{
		Name:        f.Name,
		Description: f.Description,
		LandingPage: f.LandingPage,
		Pages:       map[int64]access.Level{},
		Elements:    map[int64]access.Level{},
	}
	for _, page := range f.Pages {
		input.Pages[page.ID] = page.Level
	}
	for _, element := range f.Elements {
		input.Elements[element.ID] = element.Level
	}

	return input
}

type pageProps struct {
	ID           int64          `json:"id"`
	Route        string         `json:"route"`
	Title        string         `json:"title"`
	Section      string         `json:"section"`
	CompanyLevel access.Level   `json:"companyLevel"`
	Level        access.Level   `json:"level"`
	CanLand      bool           `json:"canLand"`
	Held         access.Level   `json:"held"`
	Elements     []elementProps `json:"elements"`
}

type elementProps struct {
	ID    int64        `json:"id"`
	Label string       `json:"label"`
	Kind  access.Kind  `json:"kind"`
	In    string       `json:"in"`
	Rule  access.Level `json:"rule"`
	Level access.Level `json:"level"`
	Held  access.Level `json:"held"`
}

func renderForm(r *web.Request, company models.Company, role *models.Role) *web.Response {
	current, err := access.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	fields, err := access.FieldsOf(r, access.RolesPage)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := pagesOf(r, current, company, role)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"company": map[string]any{"id": company.ID, "name": company.Name},
		"pages":   pages,
		"role":    nil,
		"values":  fields.Hide(map[string]any{"name": "", "description": nil, "landing_page": nil}),
	}
	if role == nil {
		return inertia.Render("roles/Form", props)
	}

	canManage, err := current.CoversRole(r, role)
	if err != nil {
		return web.Fail(err)
	}
	props["values"] = fields.Hide(map[string]any{
		"name": role.Name, "description": role.Description, "landing_page": role.LandingPage,
	})
	props["role"] = map[string]any{
		"id":        role.ID,
		"name":      role.Name,
		"kind":      role.Kind,
		"isBuiltIn": role.IsBuiltIn(),
		"canManage": canManage,
	}

	members, others, err := membersOf(r, role)
	if err != nil {
		return web.Fail(err)
	}
	canSeeMembers := current.Page(access.UsersPage).Allows(access.Read) && current.Element(access.UsersPage, "roles").Allows(access.Read)
	canChangeMembers := canManage && current.Element(access.UsersPage, "roles").Allows(access.Edit)
	props["memberCount"] = len(members)
	props["canChangeMembers"] = canChangeMembers
	if canSeeMembers {
		props["members"] = members
	}
	if canChangeMembers {
		props["candidates"] = others
	}

	alternatives, err := current.Assignable(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	options := []member{}
	for _, other := range alternatives {
		if other.ID != role.ID {
			options = append(options, member{ID: other.ID, Name: other.Name})
		}
	}
	props["alternatives"] = options

	return inertia.Render("roles/Form", props)
}

func pagesOf(ctx context.Context, current *access.Access, company models.Company, role *models.Role) ([]pageProps, error) {
	enabled, err := access.EnabledPages(ctx, company.ID)
	if err != nil {
		return nil, err
	}

	var levels, rules map[int64]access.Level
	if role != nil {
		pages, err := access.RolePages(ctx, company.ID)
		if err != nil {
			return nil, err
		}
		elements, err := access.RoleElements(ctx, company.ID)
		if err != nil {
			return nil, err
		}
		levels, rules = pages[role.ID], elements[role.ID]
	}

	props := []pageProps{}
	for _, page := range enabled {
		level := levels[page.ID]
		if level == "" {
			level = access.None
		}
		if role != nil && role.Kind == models.CompanyAdminRole {
			level = access.Full
		}

		item := pageProps{
			ID: page.ID, Route: page.Page.Route, Title: page.Page.Title, Section: page.Page.Section,
			CompanyLevel: page.Level, Level: level, CanLand: page.Page.InMenu(),
			Held: current.Page(page.Page.Route), Elements: []elementProps{},
		}
		for _, element := range page.Elements {
			item.Elements = append(item.Elements, elementProps{
				ID: element.ID, Label: element.Element.Label, Kind: element.Element.Kind, In: element.Element.In,
				Rule: element.Rule, Level: rules[element.ID], Held: current.Element(page.Page.Route, element.Element.Name),
			})
		}
		props = append(props, item)
	}

	return props, nil
}

type member struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	Username string        `json:"username,omitempty"`
	Status   models.Status `json:"status,omitempty"`
}

// membersOf splits the company's users into those with the role and the others.
func membersOf(ctx context.Context, role *models.Role) (members, others []member, err error) {
	users, err := model.Query[models.User]().
		WhereEq("company_id", role.CompanyID).
		With("roles").
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	members, others = []member{}, []member{}
	for _, user := range users {
		item := member{ID: user.ID, Name: user.Name, Username: user.Username, Status: user.Status}
		if hasRole(user, role.ID) {
			members = append(members, item)
		} else {
			others = append(others, item)
		}
	}

	return members, others, nil
}

func hasRole(user models.User, id int64) bool {
	for _, role := range user.Roles {
		if role.ID == id {
			return true
		}
	}

	return false
}
