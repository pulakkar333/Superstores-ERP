package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/models"
)

// accessChanges edits the rules of one company. Every single change is checked
// against the actor's own access, so nobody can give or take a level they don't
// hold themselves.
type accessChanges struct {
	company  *models.Company
	actor    *access.Access
	pages    []access.CompanyPage
	roles    access.RoleLevels
	elements access.RoleLevels
	changes  audit.Changes
}

func editAccess(ctx context.Context, company *models.Company, actor *access.Access) (*accessChanges, error) {
	pages, err := access.EnabledPages(ctx, company.ID)
	if err != nil {
		return nil, err
	}
	roles, err := access.RolePages(ctx, company.ID)
	if err != nil {
		return nil, err
	}
	elements, err := access.RoleElements(ctx, company.ID)
	if err != nil {
		return nil, err
	}

	return &accessChanges{
		company: company, actor: actor, pages: pages, roles: roles, elements: elements, changes: audit.Changes{},
	}, nil
}

func (c *accessChanges) mayMovePage(page access.CompanyPage, old, next access.Level) error {
	held := c.actor.Page(page.Page.Route)
	if !held.Allows(old) || !held.Allows(next) {
		return refuse("You can only give or take access that you hold yourself: " + page.Page.Title + ".")
	}

	return nil
}

func (c *accessChanges) mayMoveElement(page access.CompanyPage, element access.CompanyElement, old, next access.Level) error {
	held := c.actor.Element(page.Page.Route, element.Element.Name)
	if !held.Allows(old) || !held.Allows(next) {
		return refuse("You can only give or take access that you hold yourself: " + page.Page.Title + ", " + element.Element.Label + ".")
	}

	return nil
}

// setCompanyLevel changes the level that everyone in the company has on a page.
func (c *accessChanges) setCompanyLevel(ctx context.Context, page access.CompanyPage, level access.Level) error {
	if level == page.Level {
		return nil
	}
	if err := c.mayMovePage(page, page.Level, level); err != nil {
		return err
	}

	c.changes["Everyone"] = models.AuditChange{Old: page.Level, New: level}
	_, err := db.Table("company_pages").
		WhereEq("company_id", c.company.ID).
		WhereEq("page_id", page.ID).
		Update(ctx, db.Values{"level": level, "updated_at": date.Now(ctx)})

	return err
}

// setRoleLevel changes a role's level on a page. None removes the row.
func (c *accessChanges) setRoleLevel(ctx context.Context, name string, role *models.Role, page access.CompanyPage, level access.Level) error {
	old := c.roles[role.ID][page.ID]
	if old == "" {
		old = access.None
	}
	if level == old {
		return nil
	}
	if err := c.mayMovePage(page, old, level); err != nil {
		return err
	}

	c.changes[name] = models.AuditChange{Old: old, New: level}
	if level == access.None {
		_, err := db.Table("role_pages").
			WhereEq("company_id", c.company.ID).
			WhereEq("role_id", role.ID).
			WhereEq("page_id", page.ID).
			Delete(ctx)

		return err
	}

	return putLevel(ctx, "role_pages", []string{"company_id", "role_id", "page_id"}, level, db.Values{
		"company_id": c.company.ID, "role_id": role.ID, "page_id": page.ID,
	})
}

// setRule changes an element's default level. "" removes the rule with every
// role's level on it.
func (c *accessChanges) setRule(ctx context.Context, name string, page access.CompanyPage, element *access.CompanyElement, level access.Level) error {
	if level == element.Rule {
		return nil
	}
	if err := c.mayMoveElement(page, *element, effective(element.Rule), effective(level)); err != nil {
		return err
	}

	c.changes[name] = models.AuditChange{Old: ruleName(element.Rule), New: ruleName(level)}
	element.Rule = level
	if level == "" {
		_, err := db.Table("element_rules").
			WhereEq("company_id", c.company.ID).
			WhereEq("page_element_id", element.ID).
			Delete(ctx)

		return err
	}

	return putLevel(ctx, "element_rules", []string{"company_id", "page_element_id"}, level, db.Values{
		"company_id": c.company.ID, "page_element_id": element.ID,
	})
}

// setRoleRule gives a role its own level on an element. "" goes back to the
// rule's default. An element without a rule first gets one that changes nothing
// for the other roles.
func (c *accessChanges) setRoleRule(ctx context.Context, name string, role *models.Role, page access.CompanyPage, element *access.CompanyElement, level access.Level) error {
	old := c.elements[role.ID][element.ID]
	if level == old || element.Rule == "" && (level == "" || level == access.Edit) {
		return nil
	}

	before, after := old, level
	if before == "" {
		before = effective(element.Rule)
	}
	if after == "" {
		after = effective(element.Rule)
	}
	if err := c.mayMoveElement(page, *element, before, after); err != nil {
		return err
	}

	c.changes[name] = models.AuditChange{Old: ruleName(old), New: ruleName(level)}
	if level == "" {
		_, err := db.Table("role_element_rules").
			WhereEq("company_id", c.company.ID).
			WhereEq("role_id", role.ID).
			WhereEq("page_element_id", element.ID).
			Delete(ctx)

		return err
	}

	if element.Rule == "" {
		element.Rule = access.Edit
		if err := putLevel(ctx, "element_rules", []string{"company_id", "page_element_id"}, access.Edit, db.Values{
			"company_id": c.company.ID, "page_element_id": element.ID,
		}); err != nil {
			return err
		}
	}

	return putLevel(ctx, "role_element_rules", []string{"company_id", "role_id", "page_element_id"}, level, db.Values{
		"company_id": c.company.ID, "role_id": role.ID, "page_element_id": element.ID,
	})
}

// dropEmptyRules removes rules that restrict nobody.
func dropEmptyRules(ctx context.Context, company *models.Company) error {
	_, err := db.Table("element_rules").
		WhereEq("company_id", company.ID).
		WhereEq("level", access.Edit).
		WhereNotExists(db.Table("role_element_rules").
			WhereColumn("role_element_rules.company_id", "=", "element_rules.company_id").
			WhereColumn("role_element_rules.page_element_id", "=", "element_rules.page_element_id")).
		Delete(ctx)

	return err
}

func elementOf(page access.CompanyPage, id int64) *access.CompanyElement {
	index := slices.IndexFunc(page.Elements, func(element access.CompanyElement) bool { return element.ID == id })
	if index < 0 {
		return nil
	}

	return &page.Elements[index]
}

func putLevel(ctx context.Context, table string, key []string, level access.Level, row db.Values) error {
	now := date.Now(ctx)
	row["level"] = level
	row["created_at"] = now
	row["updated_at"] = now
	_, err := db.Table(table).Upsert(ctx, []db.Values{row}, key, []string{"level", "updated_at"})

	return err
}

func effective(rule access.Level) access.Level {
	if rule == "" {
		return access.Edit
	}

	return rule
}

func ruleName(rule access.Level) any {
	if rule == "" {
		return nil
	}

	return rule
}

type PageAccessInput struct {
	Level access.Level
	// Roles holds page levels by role ID.
	Roles    map[int64]access.Level
	Elements []ElementAccessInput
}

type ElementAccessInput struct {
	ID int64
	// Level is the rule's default, or "" for no rule.
	Level access.Level
	// Roles holds the roles' own levels, or "" for the default, by role ID.
	Roles map[int64]access.Level
}

// UpdatePageAccess saves who may do what on one page.
func UpdatePageAccess(ctx context.Context, company *models.Company, pageID int64, input PageAccessInput) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		edit, err := editAccess(ctx, company, actor)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(edit.pages, func(page access.CompanyPage) bool { return page.ID == pageID })
		if index < 0 {
			return refuse("This page is no longer enabled for the company.")
		}
		page := edit.pages[index]

		roles, err := model.Query[models.Role]().
			WhereEq("company_id", company.ID).
			WhereEq("kind", models.CustomRole).
			OrderBy("name").
			Get(ctx)
		if err != nil {
			return err
		}

		if err := edit.setCompanyLevel(ctx, page, input.Level); err != nil {
			return err
		}
		for _, element := range input.Elements {
			stored := elementOf(page, element.ID)
			if stored == nil {
				continue
			}
			if err := edit.setRule(ctx, stored.Element.Label+", default", page, stored, element.Level); err != nil {
				return err
			}
		}

		for _, role := range roles {
			before := len(edit.changes)
			covered, err := actor.CoversRole(ctx, &role)
			if err != nil {
				return err
			}
			if level, ok := input.Roles[role.ID]; ok {
				if err := edit.setRoleLevel(ctx, role.Name, &role, page, level); err != nil {
					return err
				}
			}
			for _, element := range input.Elements {
				stored := elementOf(page, element.ID)
				level, ok := element.Roles[role.ID]
				if stored == nil || !ok || stored.Rule == "" {
					continue
				}
				if err := edit.setRoleRule(ctx, stored.Element.Label+", "+role.Name, &role, page, stored, level); err != nil {
					return err
				}
			}
			if len(edit.changes) > before && !covered {
				return refuse("The role " + role.Name + " has access beyond your own, so you can't change it.")
			}
		}
		if err := dropEmptyRules(ctx, company); err != nil {
			return err
		}

		return recordChanges(ctx, "page_access.updated", company,
			audit.Subject{Type: "page", ID: page.ID, Name: page.Page.Title}, edit.changes)
	})
}
