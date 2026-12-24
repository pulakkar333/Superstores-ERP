package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/models"
)

type RoleInput struct {
	Name        string
	Description *string
	LandingPage *string
	// Pages holds levels by page ID.
	Pages map[int64]access.Level
	// Elements holds the role's own levels by element ID, or "" for the default.
	Elements map[int64]access.Level
}

func CreateRole(ctx context.Context, company *models.Company, input RoleInput) (models.Role, error) {
	role := models.Role{
		CompanyID:   company.ID,
		Name:        input.Name,
		Kind:        models.CustomRole,
		Description: input.Description,
	}

	err := guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}

		return saveRole(ctx, company, actor, &role, input, "role.created")
	})

	return role, err
}

func UpdateRole(ctx context.Context, company *models.Company, role *models.Role, input RoleInput) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayChangeRole(ctx, actor, role); err != nil {
			return err
		}

		return saveRole(ctx, company, actor, role, input, "role.updated")
	})
}

func saveRole(ctx context.Context, company *models.Company, actor *access.Access, role *models.Role, input RoleInput, action string) error {
	edit, err := editAccess(ctx, company, actor)
	if err != nil {
		return err
	}

	details := db.Values{"name": input.Name, "description": input.Description, "landing_page": input.LandingPage}
	if action == "role.created" {
		edit.changes = audit.Created(details)
	} else {
		edit.changes = audit.Diff(
			db.Values{"name": role.Name, "description": role.Description, "landing_page": role.LandingPage}, details)
	}

	for _, page := range edit.pages {
		if level, ok := input.Pages[page.ID]; ok {
			if err := edit.setRoleLevel(ctx, page.Page.Title, role, page, level); err != nil {
				return err
			}
		}
		for i := range page.Elements {
			element := &page.Elements[i]
			level, ok := input.Elements[element.ID]
			if !ok {
				continue
			}
			if err := edit.setRoleRule(ctx, page.Page.Title+", "+element.Element.Label, role, page, element, level); err != nil {
				return err
			}
		}
	}
	if err := dropEmptyRules(ctx, company); err != nil {
		return err
	}

	if err := requireLandingPage(ctx, role, input.LandingPage); err != nil {
		return err
	}
	if err := model.Update(ctx, role, details); err != nil {
		return err
	}

	return recordChanges(ctx, action, company, roleSubject(role), edit.changes)
}

// requireLandingPage refuses a first page the role can't open.
func requireLandingPage(ctx context.Context, role *models.Role, landing *string) error {
	if landing == nil {
		return nil
	}

	given, err := access.ForRole(ctx, role)
	if err != nil {
		return err
	}
	page, ok := access.Find(*landing)
	if !ok || !page.InMenu() || !given.Page(*landing).Allows(access.Read) {
		return invalid("landing_page", "Choose a page this role can open.")
	}

	return nil
}

// DuplicateRole copies a role with its access, but not its members.
func DuplicateRole(ctx context.Context, company *models.Company, role *models.Role) (models.Role, error) {
	var duplicate models.Role

	err := guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayChangeRole(ctx, actor, role); err != nil {
			return err
		}
		name, err := freeRoleName(ctx, company.ID, role.Name)
		if err != nil {
			return err
		}
		pages, err := access.RolePages(ctx, company.ID)
		if err != nil {
			return err
		}
		elements, err := access.RoleElements(ctx, company.ID)
		if err != nil {
			return err
		}

		duplicate, err = CreateRole(ctx, company, RoleInput{
			Name:        name,
			Description: role.Description,
			LandingPage: role.LandingPage,
			Pages:       pages[role.ID],
			Elements:    elements[role.ID],
		})

		return err
	})

	return duplicate, err
}

func freeRoleName(ctx context.Context, companyID int64, name string) (string, error) {
	taken, err := model.Query[models.Role]().WhereEq("company_id", companyID).Pluck[string](ctx, "name")
	if err != nil {
		return "", err
	}
	used := map[string]bool{}
	for _, other := range taken {
		used[other] = true
	}

	const longest = 100
	for copies := 1; ; copies++ {
		suffix := " (copy)"
		if copies > 1 {
			suffix = fmt.Sprintf(" (copy %d)", copies)
		}
		base := []rune(name)
		candidate := string(base[:min(len(base), longest-len(suffix))]) + suffix
		if !used[candidate] {
			return candidate, nil
		}
	}
}

// DeleteRole deletes a role after moving its users to another role. Without one,
// they only lose this role.
func DeleteRole(ctx context.Context, company *models.Company, role, moveTo *models.Role) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayChangeRole(ctx, actor, role); err != nil {
			return err
		}
		if moveTo != nil {
			if err := mayGiveRole(ctx, actor, moveTo); err != nil {
				return err
			}
		}

		members, err := model.Query[models.User]().
			WhereEq("company_id", company.ID).
			WhereRelationEq("roles", "id", role.ID).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return err
		}
		for _, member := range members {
			if err := changeRole(ctx, company, actor, &member, role, moveTo); err != nil {
				return err
			}
		}

		pages, err := auditedRolePages(ctx, role)
		if err != nil {
			return err
		}
		pages["name"] = role.Name
		pages["description"] = role.Description
		if err := audit.Record(ctx, audit.Entry{
			Action:  "role.deleted",
			Company: company,
			Subject: roleSubject(role),
			Changes: audit.Deleted(pages),
		}); err != nil {
			return err
		}
		if err := model.Delete(ctx, role); err != nil {
			return err
		}

		return dropEmptyRules(ctx, company)
	})
}

func AddRoleMember(ctx context.Context, company *models.Company, role *models.Role, user *models.User) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayGiveRole(ctx, actor, role); err != nil {
			return err
		}

		return changeRole(ctx, company, actor, user, nil, role)
	})
}

func RemoveRoleMember(ctx context.Context, company *models.Company, role *models.Role, user *models.User) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		return changeRole(ctx, company, actor, user, role, nil)
	})
}

// changeRole takes one role from a user, gives another, or both.
func changeRole(ctx context.Context, company *models.Company, actor *access.Access, user *models.User, from, to *models.Role) error {
	if isSelf(ctx, user) {
		return refuse("You can't change your own roles.")
	}
	if err := mayManage(ctx, actor, user); err != nil {
		return err
	}

	before, err := auditedUser(ctx, user)
	if err != nil {
		return err
	}
	if from != nil {
		if _, err := db.Table("role_user").
			WhereEq("company_id", company.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role_id", from.ID).
			Delete(ctx); err != nil {
			return err
		}
	}
	if to != nil {
		row := db.Values{"company_id": company.ID, "user_id": user.ID, "role_id": to.ID}
		if _, err := db.Table("role_user").Upsert(ctx, []db.Values{row}, []string{"company_id", "user_id", "role_id"}, []string{"role_id"}); err != nil {
			return err
		}
	}
	if err := requireWithin(ctx, actor, user); err != nil {
		return err
	}

	after, err := auditedUser(ctx, user)
	if err != nil {
		return err
	}

	return recordChanges(ctx, "user.updated", company, userSubject(user), audit.Diff(before, after))
}

// mayChangeRole refuses the built-in roles and roles beyond the actor's access.
func mayChangeRole(ctx context.Context, actor *access.Access, role *models.Role) error {
	if role.IsBuiltIn() {
		return refuse("The " + role.Name + " role is built in and can't be changed, duplicated or deleted.")
	}

	return mayGiveRole(ctx, actor, role)
}

func mayGiveRole(ctx context.Context, actor *access.Access, role *models.Role) error {
	held, err := actor.CoversRole(ctx, role)
	if err != nil {
		return err
	}
	if !held {
		return errBeyondAccess
	}

	return nil
}

func roleSubject(role *models.Role) audit.Subject {
	return audit.Subject{Type: "role", ID: role.ID, Name: role.Name}
}

func auditedRolePages(ctx context.Context, role *models.Role) (db.Values, error) {
	var rows []struct {
		Title string `db:"title"`
		Level string `db:"level"`
	}
	if err := db.Table("role_pages").
		Join("pages", "pages.id", "=", "role_pages.page_id").
		WhereEq("role_pages.company_id", role.CompanyID).
		WhereEq("role_pages.role_id", role.ID).
		Select("pages.title", "role_pages.level").
		GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	values := db.Values{}
	for _, row := range rows {
		values[row.Title] = row.Level
	}

	return values, nil
}
