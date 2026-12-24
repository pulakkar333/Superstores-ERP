package access

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CompanyPage is a page enabled for a company, with its company-wide level.
type CompanyPage struct {
	ID       int64
	Page     Page
	Level    Level
	Elements []CompanyElement
}

// CompanyElement is an element of an enabled page. Rule is the default level, or
// "" while nobody has restricted the element.
type CompanyElement struct {
	ID      int64
	Element Element
	Rule    Level
}

// EnabledPages returns the controlled pages of a company in the registry's
// order.
func EnabledPages(ctx context.Context, companyID int64) ([]CompanyPage, error) {
	modes, err := modes(ctx)
	if err != nil {
		return nil, err
	}

	var pages []struct {
		ID    int64  `db:"id"`
		Route string `db:"route"`
		Level Level  `db:"level"`
	}
	if err := db.Table("company_pages").
		Join("pages", "pages.id", "=", "company_pages.page_id").
		WhereEq("company_pages.company_id", companyID).
		Select("pages.id", "pages.route", "company_pages.level").
		GetInto(ctx, &pages); err != nil {
		return nil, err
	}

	var elements []struct {
		ID     int64  `db:"id"`
		PageID int64  `db:"page_id"`
		Name   string `db:"name"`
		Rule   *Level `db:"level"`
	}
	if err := db.Table("page_elements").
		LeftJoinOn("element_rules", func(q *db.Query) *db.Query {
			return q.WhereColumn("element_rules.page_element_id", "=", "page_elements.id").
				WhereEq("element_rules.company_id", companyID)
		}).
		Select("page_elements.id", "page_elements.page_id", "page_elements.name", "element_rules.level").
		GetInto(ctx, &elements); err != nil {
		return nil, err
	}

	enabled := []CompanyPage{}
	for _, page := range Pages {
		for _, row := range pages {
			if row.Route != page.Route || modes[page.Route] != Controlled {
				continue
			}

			found := CompanyPage{ID: row.ID, Page: page, Level: row.Level}
			for _, element := range page.Elements {
				for _, stored := range elements {
					if stored.PageID == row.ID && stored.Name == element.Name {
						rule := Level("")
						if stored.Rule != nil {
							rule = *stored.Rule
						}
						found.Elements = append(found.Elements, CompanyElement{ID: stored.ID, Element: element, Rule: rule})
					}
				}
			}
			enabled = append(enabled, found)
		}
	}

	return enabled, nil
}

// RoleLevels holds the levels that roles were given, by role and then by page or
// element ID.
type RoleLevels map[int64]map[int64]Level

func (l RoleLevels) add(role, target int64, level Level) {
	if l[role] == nil {
		l[role] = map[int64]Level{}
	}
	l[role][target] = level
}

// RolePages returns the page levels of a company's roles.
func RolePages(ctx context.Context, companyID int64) (RoleLevels, error) {
	return roleLevels(ctx, "role_pages", "page_id", companyID)
}

// RoleElements returns the element levels of a company's roles.
func RoleElements(ctx context.Context, companyID int64) (RoleLevels, error) {
	return roleLevels(ctx, "role_element_rules", "page_element_id", companyID)
}

func roleLevels(ctx context.Context, table, column string, companyID int64) (RoleLevels, error) {
	var rows []struct {
		RoleID int64 `db:"role_id"`
		Target int64 `db:"target"`
		Level  Level `db:"level"`
	}
	if err := db.Table(table).
		WhereEq("company_id", companyID).
		Select("role_id", column+" as target", "level").
		GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	levels := RoleLevels{}
	for _, row := range rows {
		levels.add(row.RoleID, row.Target, row.Level)
	}

	return levels, nil
}

// Assignable returns the company's roles that the user may give to others.
func (a *Access) Assignable(ctx context.Context, companyID int64) ([]models.Role, error) {
	roles, err := model.Query[models.Role]().WhereEq("company_id", companyID).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	assignable := []models.Role{}
	for _, role := range roles {
		held, err := a.CoversRole(ctx, &role)
		if err != nil {
			return nil, err
		}
		if held {
			assignable = append(assignable, role)
		}
	}

	return assignable, nil
}

// CoversRole reports whether the user already holds everything the role gives.
func (a *Access) CoversRole(ctx context.Context, role *models.Role) (bool, error) {
	switch {
	case a.IsSuperAdmin:
		return true, nil
	case role.Kind == models.SuperAdminRole:
		return false, nil
	case a.IsCompanyAdmin:
		return true, nil
	case role.Kind == models.CompanyAdminRole:
		return false, nil
	}

	given, err := ForRole(ctx, role)
	if err != nil {
		return false, err
	}

	return a.CoversPages(given), nil
}
