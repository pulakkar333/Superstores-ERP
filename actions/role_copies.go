package actions

import (
	"context"

	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// CopyRole copies a role with its access to another company, but not its
// members. It returns the titles of the pages it left out because the other
// company can't use them.
func CopyRole(ctx context.Context, role *models.Role, target *models.Company) (models.Role, []string, error) {
	var (
		copied  models.Role
		missing []string
	)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if role.IsBuiltIn() {
			return refuse("Every company has its own " + role.Name + " role.")
		}

		input, left, err := roleFor(ctx, role, target)
		if err != nil {
			return err
		}
		missing = left
		copied, err = CreateRole(ctx, target, input)

		return err
	})

	return copied, missing, err
}

// roleFor translates a role to another company. The rules of the two companies
// differ, so the role takes along the element levels it has now.
func roleFor(ctx context.Context, role *models.Role, target *models.Company) (RoleInput, []string, error) {
	input := RoleInput{
		Description: role.Description,
		Pages:       map[int64]access.Level{},
		Elements:    map[int64]access.Level{},
	}

	name, err := nameInCompany(ctx, target.ID, role.Name)
	if err != nil {
		return input, nil, err
	}
	input.Name = name

	pages, err := access.EnabledPages(ctx, role.CompanyID)
	if err != nil {
		return input, nil, err
	}
	enabled, err := access.EnabledPages(ctx, target.ID)
	if err != nil {
		return input, nil, err
	}
	usable := map[int64]bool{}
	for _, page := range enabled {
		usable[page.ID] = true
	}
	levels, err := access.RolePages(ctx, role.CompanyID)
	if err != nil {
		return input, nil, err
	}
	own, err := access.RoleElements(ctx, role.CompanyID)
	if err != nil {
		return input, nil, err
	}

	missing := []string{}
	for _, page := range pages {
		level := levels[role.ID][page.ID]
		if level == "" || level == access.None {
			continue
		}
		if !usable[page.ID] {
			missing = append(missing, page.Page.Title)

			continue
		}

		input.Pages[page.ID] = level
		for _, element := range page.Elements {
			input.Elements[element.ID] = effective(element.Rule)
			if given := own[role.ID][element.ID]; given != "" {
				input.Elements[element.ID] = given
			}
		}
	}
	if role.LandingPage != nil {
		keep, err := landsIn(ctx, role, input.Pages)
		if err != nil {
			return input, nil, err
		}
		if keep {
			input.LandingPage = role.LandingPage
		}
	}

	return input, missing, nil
}

// landsIn reports whether the role can open its landing page with only these
// controlled pages.
func landsIn(ctx context.Context, role *models.Role, pages map[int64]access.Level) (bool, error) {
	controlled, err := access.ControlledPages(ctx)
	if err != nil {
		return false, err
	}
	for _, page := range controlled {
		if page.Page.Route == *role.LandingPage {
			return pages[page.ID] != "", nil
		}
	}

	given, err := access.ForRole(ctx, role)
	if err != nil {
		return false, err
	}

	return given.Page(*role.LandingPage).Allows(access.Read), nil
}

func nameInCompany(ctx context.Context, companyID int64, name string) (string, error) {
	taken, err := db.Table("roles").WhereEq("company_id", companyID).WhereEq("name", name).Exists(ctx)
	if err != nil || !taken {
		return name, err
	}

	return freeRoleName(ctx, companyID, name)
}
