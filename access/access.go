package access

import (
	"context"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/subscription"
	"app/tenant"
)

// Access is everything one user may do, worked out from the database.
type Access struct {
	IsSuperAdmin   bool
	IsCompanyAdmin bool

	pages    map[string]Level
	elements map[elementKey]Level
	branches []int64
	from     *date.Date
	until    *date.Date
}

type elementKey struct {
	page, element string
}

// Of returns the access of the user who makes the request. It's worked out once
// per request, so a change applies from the next one.
var Of = laravel.Once(func(ctx context.Context) (*Access, error) {
	current := tenant.From(ctx)
	if current == nil {
		return forGuest(ctx)
	}

	return ForUser(ctx, current.User)
})

func forGuest(ctx context.Context) (*Access, error) {
	access := &Access{pages: map[string]Level{}}
	modes, err := modes(ctx)
	if err != nil {
		return nil, err
	}
	for _, page := range Pages {
		if modes[page.Route] == Public {
			access.pages[page.Route] = Full
		}
	}

	return access, nil
}

// ForUser works out a user's access from what the database holds now.
func ForUser(ctx context.Context, user *models.User) (*Access, error) {
	isSuperAdmin, err := tenant.IsSuperAdmin(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	var roles []struct {
		ID   int64           `db:"id"`
		Kind models.RoleKind `db:"kind"`
	}
	if err := db.Table("roles").
		Join("role_user", "role_user.role_id", "=", "roles.id").
		WhereEq("role_user.user_id", user.ID).
		Select("roles.id", "roles.kind").
		GetInto(ctx, &roles); err != nil {
		return nil, err
	}

	branches, err := db.Table("branch_user").WhereEq("user_id", user.ID).Pluck[int64](ctx, "branch_id")
	if err != nil {
		return nil, err
	}

	access := &Access{IsSuperAdmin: isSuperAdmin, branches: branches, from: user.DataFrom, until: user.DataUntil}
	ids := make([]int64, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, role.ID)
		access.IsCompanyAdmin = access.IsCompanyAdmin || role.Kind == models.CompanyAdminRole
	}

	if err := access.load(ctx, user.CompanyID, ids); err != nil {
		return nil, err
	}

	return access, access.limitWhenLapsed(ctx, user)
}

// limitWhenLapsed leaves only reading when the company's subscription is over.
func (a *Access) limitWhenLapsed(ctx context.Context, user *models.User) error {
	company := user.Company
	if company == nil {
		found, err := model.Find[models.Company](ctx, user.CompanyID)
		if err != nil {
			return err
		}
		company = &found
	}

	state, err := subscription.Of(ctx, *company)
	if err != nil || state.Kind != subscription.Lapsed {
		return err
	}

	for _, page := range Pages {
		if !page.KeepsWhenLapsed && page.Mode != Public {
			a.pages[page.Route] = lowest(a.pages[page.Route], Read)
		}
	}

	return nil
}

// ForRole works out what a role alone gives its members.
func ForRole(ctx context.Context, role *models.Role) (*Access, error) {
	access := &Access{
		IsSuperAdmin:   role.Kind == models.SuperAdminRole,
		IsCompanyAdmin: role.Kind == models.CompanyAdminRole,
	}

	return access, access.load(ctx, role.CompanyID, []int64{role.ID})
}

func (a *Access) load(ctx context.Context, companyID int64, roles []int64) error {
	modes, err := modes(ctx)
	if err != nil {
		return err
	}

	granted, err := grantedPages(ctx, companyID, roles)
	if err != nil {
		return err
	}

	a.pages = map[string]Level{}
	for _, page := range Pages {
		a.pages[page.Route] = a.pageLevel(modes[page.Route], granted, page.Route)
	}

	if !a.unrestricted() {
		a.elements, err = grantedElements(ctx, companyID, roles)
	}

	return err
}

func (a *Access) pageLevel(mode Mode, granted map[string]Level, name string) Level {
	switch mode {
	case Public, Always:
		return Full
	case Controlled:
		level, enabled := granted[name]
		if a.IsSuperAdmin || enabled && a.IsCompanyAdmin {
			return Full
		}
		if enabled {
			return level
		}
	}

	if a.IsSuperAdmin {
		return Full
	}

	return None
}

func (a *Access) unrestricted() bool {
	return a.IsSuperAdmin || a.IsCompanyAdmin
}

// modes reads the modes the Super Admin chose. A locked page keeps the mode from
// the code, so signing in works before the first sync. Any other page that isn't
// in the database yet is for the Super Admin only.
func modes(ctx context.Context) (map[string]Mode, error) {
	var rows []struct {
		Route string `db:"route"`
		Mode  Mode   `db:"mode"`
	}
	if err := db.Table("pages").WhereNull("parent_id").Select("route", "mode").GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	modes := map[string]Mode{}
	for _, row := range rows {
		modes[row.Route] = row.Mode
	}
	for _, page := range Pages {
		if page.Locked {
			modes[page.Route] = page.Mode
		} else if modes[page.Route] == "" {
			modes[page.Route] = Super
		}
	}

	return modes, nil
}

type grant struct {
	Route   string `db:"route"`
	Element string `db:"element"`
	RoleID  int64  `db:"role_id"`
	Level   Level  `db:"level"`
}

// grantedPages returns the pages enabled for the company, each with the highest
// of its company-wide level and the roles' levels.
func grantedPages(ctx context.Context, companyID int64, roles []int64) (map[string]Level, error) {
	var enabled, granted []grant
	if err := db.Table("company_pages").
		Join("pages", "pages.id", "=", "company_pages.page_id").
		WhereEq("company_pages.company_id", companyID).
		Select("pages.route", "company_pages.level").
		GetInto(ctx, &enabled); err != nil {
		return nil, err
	}
	if err := db.Table("role_pages").
		Join("pages", "pages.id", "=", "role_pages.page_id").
		WhereEq("role_pages.company_id", companyID).
		WhereIn("role_pages.role_id", roles).
		Select("pages.route", "role_pages.level").
		GetInto(ctx, &granted); err != nil {
		return nil, err
	}

	levels := map[string]Level{}
	for _, page := range enabled {
		levels[page.Route] = page.Level
	}
	for _, page := range granted {
		if level, ok := levels[page.Route]; ok {
			levels[page.Route] = highest(level, page.Level)
		}
	}

	return levels, nil
}

// grantedElements returns the level of each element that has a rule. A role
// without a level of its own counts with the rule's default.
func grantedElements(ctx context.Context, companyID int64, roles []int64) (map[elementKey]Level, error) {
	var rules, overrides []grant
	if err := db.Table("element_rules").
		Join("page_elements", "page_elements.id", "=", "element_rules.page_element_id").
		Join("pages", "pages.id", "=", "page_elements.page_id").
		WhereEq("element_rules.company_id", companyID).
		Select("pages.route", "page_elements.name as element", "element_rules.level").
		GetInto(ctx, &rules); err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, nil
	}

	if err := db.Table("role_element_rules").
		Join("page_elements", "page_elements.id", "=", "role_element_rules.page_element_id").
		Join("pages", "pages.id", "=", "page_elements.page_id").
		WhereEq("role_element_rules.company_id", companyID).
		WhereIn("role_element_rules.role_id", roles).
		Select("pages.route", "page_elements.name as element", "role_element_rules.role_id", "role_element_rules.level").
		GetInto(ctx, &overrides); err != nil {
		return nil, err
	}

	byRole := map[elementKey]map[int64]Level{}
	for _, override := range overrides {
		key := elementKey{override.Route, override.Element}
		if byRole[key] == nil {
			byRole[key] = map[int64]Level{}
		}
		byRole[key][override.RoleID] = override.Level
	}

	levels := map[elementKey]Level{}
	for _, rule := range rules {
		key := elementKey{rule.Route, rule.Element}
		levels[key] = rule.Level
		if len(roles) > 0 && len(byRole[key]) == len(roles) {
			levels[key] = Hidden
		}
		for _, level := range byRole[key] {
			levels[key] = highest(levels[key], level)
		}
	}

	return levels, nil
}

// Page returns the user's level on a page.
func (a *Access) Page(name string) Level {
	if level, ok := a.pages[name]; ok {
		return level
	}
	if a.IsSuperAdmin {
		return Full
	}

	return None
}

// Element returns the user's level on a field, section or button, which is never
// above the section's level or the page's. A button is at EDIT when it's usable,
// which on a page with READ is the case for one that changes nothing.
func (a *Access) Element(pageName, name string) Level {
	held := a.Page(pageName)
	if held == None {
		return Hidden
	}

	page, _ := Find(pageName)
	element, _ := page.Element(name)
	if element.Kind == Button && held.Allows(page.needed(name)) {
		held = Edit
	}

	return lowest(lowest(held, Edit), a.rule(page, element))
}

// rule returns the lowest rule on an element and the section it sits in.
func (a *Access) rule(page Page, element Element) Level {
	level := Edit
	if rule, ok := a.elements[elementKey{page.Route, element.Name}]; ok {
		level = rule
	}
	if section, ok := page.Element(element.In); ok {
		level = lowest(level, a.rule(page, section))
	}

	return level
}

// Allows reports whether the user may call a route with an HTTP method.
func (a *Access) Allows(routeName, method string) bool {
	found, ok := routes[routeName]
	if !ok {
		return a.IsSuperAdmin
	}

	if !a.Page(found.page.Route).Allows(found.needs(method)) {
		return false
	}
	if found.action == nil {
		return true
	}
	if found.action.SuperOnly && !a.IsSuperAdmin {
		return false
	}

	return found.action.Button == "" || a.Element(found.page.Route, found.action.Button) == Edit
}

// Covers reports whether someone with this access already holds everything the
// other access gives: its pages, elements, branches and dates.
func (a *Access) Covers(other *Access) bool {
	if a.IsSuperAdmin {
		return true
	}
	if other.IsSuperAdmin || other.IsCompanyAdmin && !a.IsCompanyAdmin {
		return false
	}

	return a.CoversPages(other) &&
		a.CoversBranches(other.branches...) &&
		a.CoversPeriod(other.from, other.until)
}

// CoversPages compares the levels of pages and elements only.
func (a *Access) CoversPages(other *Access) bool {
	if a.IsSuperAdmin {
		return true
	}

	for _, page := range Pages {
		level := other.Page(page.Route)
		if !a.Page(page.Route).Allows(level) {
			return false
		}
		if level == None || a.unrestricted() {
			continue
		}
		for _, element := range page.Elements {
			if !a.Element(page.Route, element.Name).Allows(other.Element(page.Route, element.Name)) {
				return false
			}
		}
	}

	return true
}

// CoversBranches reports whether the user may give others these branches.
func (a *Access) CoversBranches(ids ...int64) bool {
	if a.unrestricted() {
		return true
	}

	return !slices.ContainsFunc(ids, func(id int64) bool { return !slices.Contains(a.branches, id) })
}

// CoversPeriod reports whether the dates lie within the ones the user may see.
func (a *Access) CoversPeriod(from, until *date.Date) bool {
	if a.IsSuperAdmin {
		return true
	}

	startsInside := a.from == nil || from != nil && !from.Before(*a.from)
	endsInside := a.until == nil || until != nil && !until.After(*a.until)

	return startsInside && endsInside
}
