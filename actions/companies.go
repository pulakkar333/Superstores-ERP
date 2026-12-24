package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/models"
	"app/settings"
)

type CompanyInput struct {
	Name     string
	Timezone string
	Email    *string
	Phone    *string
	Address  *string
}

func (i CompanyInput) values() db.Values {
	return db.Values{
		"name":     i.Name,
		"timezone": i.Timezone,
		"email":    i.Email,
		"phone":    i.Phone,
		"address":  i.Address,
	}
}

type NewCompany struct {
	CompanyInput
	Branch BranchInput
	Admin  UserInput
	// TrialDays replaces the length from Settings. 0 means no trial.
	TrialDays *int64
}

// CreateCompany opens a company with everything it can't work without: its main
// branch, its Company Admin role, a first admin and a trial.
func CreateCompany(ctx context.Context, input NewCompany) (models.Company, models.User, error) {
	company := models.Company{
		Name:     input.Name,
		Timezone: input.Timezone,
		Email:    input.Email,
		Phone:    input.Phone,
		Address:  input.Address,
	}
	var admin models.User

	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := settings.Current(ctx)
		if err != nil {
			return err
		}
		days := int64(current.TrialDays)
		if input.TrialDays != nil {
			days = *input.TrialDays
		}
		if days > 0 {
			company.TrialEndsOn = new(company.Today(ctx).AddDays(int(days)))
		}

		if err := model.Create(ctx, &company); err != nil {
			return err
		}
		if err := audit.Record(ctx, audit.Entry{
			Action:  "company.created",
			Company: &company,
			Subject: companySubject(&company),
			Changes: audit.Created(auditedCompany(&company)),
		}); err != nil {
			return err
		}

		branch, err := CreateBranch(ctx, &company, input.Branch)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &company, db.Values{"main_branch_id": branch.ID}); err != nil {
			return err
		}

		role := models.Role{
			CompanyID:   company.ID,
			Name:        "Company Admin",
			Kind:        models.CompanyAdminRole,
			Description: new("Full access to every page enabled for the company."),
		}
		if err := model.Create(ctx, &role); err != nil {
			return err
		}

		if err := access.EnableStandardPages(ctx, company.ID); err != nil {
			return err
		}

		input.Admin.AccountType = models.StandardAccount
		input.Admin.BranchIDs = []int64{branch.ID}
		input.Admin.RoleIDs = []int64{role.ID}
		admin, err = CreateUser(ctx, &company, input.Admin)

		return err
	})

	return company, admin, err
}

func UpdateCompany(ctx context.Context, company *models.Company, input CompanyInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		changes := audit.Diff(auditedCompany(company), input.values())
		if err := model.Update(ctx, company, input.values()); err != nil {
			return err
		}

		return recordChanges(ctx, "company.updated", company, companySubject(company), changes)
	})
}

// SetCompanyStatus activates or deactivates a company. Deactivating it signs
// everyone in it out by their next request.
func SetCompanyStatus(ctx context.Context, company *models.Company, status models.Status) error {
	if company.IsSystem {
		return refuse("The system company can't be deactivated.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		changes := audit.Diff(db.Values{"status": company.Status}, db.Values{"status": status})
		if err := model.Update(ctx, company, db.Values{"status": status}); err != nil {
			return err
		}
		if status != models.Active {
			if err := endSessions(ctx, company); err != nil {
				return err
			}
		}

		return recordChanges(ctx, "company.status_changed", company, companySubject(company), changes)
	})
}

func endSessions(ctx context.Context, company *models.Company) error {
	return signOut(ctx, db.Table("users").WhereEq("company_id", company.ID))
}

// signOut ends the users' sessions by their next request, and takes them off the
// list of who is online now.
func signOut(ctx context.Context, users *db.Query) error {
	if _, err := users.Increment(ctx, "session_version", 1); err != nil {
		return err
	}
	_, err := users.Update(ctx, db.Values{"last_seen_at": nil})

	return err
}

// EndCompanySessions signs out everyone in a company except the person who asks
// for it.
func EndCompanySessions(ctx context.Context, company *models.Company) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if !actor.IsSuperAdmin && !actor.IsCompanyAdmin {
			return errBeyondAccess
		}

		others := db.Table("users").WhereEq("company_id", company.ID)
		if user := currentUser(ctx); user != nil {
			others = others.WhereNe("id", user.ID)
		}
		if err := signOut(ctx, others); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{Action: "company.signed_out", Company: company, Subject: companySubject(company)})
	})
}

// SetCompanyPages enables exactly these pages for a company. The levels its roles
// have on a page stay stored, so they're back when the page is enabled again.
func SetCompanyPages(ctx context.Context, company *models.Company, ids []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		pages, err := access.ControlledPages(ctx)
		if err != nil {
			return err
		}
		enabled, err := db.Table("company_pages").WhereEq("company_id", company.ID).LockForUpdate().Pluck[int64](ctx, "page_id")
		if err != nil {
			return err
		}

		before, after := []string{}, []string{}
		for _, page := range pages {
			was, is := slices.Contains(enabled, page.ID), slices.Contains(ids, page.ID)
			if was {
				before = append(before, page.Page.Title)
			}
			if is {
				after = append(after, page.Page.Title)
			}

			switch {
			case is && !was:
				if err := putLevel(ctx, "company_pages", []string{"company_id", "page_id"}, access.None, db.Values{
					"company_id": company.ID, "page_id": page.ID,
				}); err != nil {
					return err
				}
			case was && !is:
				if _, err := db.Table("company_pages").
					WhereEq("company_id", company.ID).
					WhereEq("page_id", page.ID).
					Delete(ctx); err != nil {
					return err
				}
			}
		}

		return recordChanges(ctx, "company.pages_changed", company, companySubject(company),
			audit.Diff(db.Values{"pages": before}, db.Values{"pages": after}))
	})
}

func companySubject(company *models.Company) audit.Subject {
	return audit.Subject{Type: "company", ID: company.ID, Name: company.Name}
}

func auditedCompany(company *models.Company) db.Values {
	return db.Values{
		"name":            company.Name,
		"timezone":        company.Timezone,
		"email":           company.Email,
		"phone":           company.Phone,
		"address":         company.Address,
		"status":          company.Status,
		"billing_enabled": company.BillingEnabled,
		"trial_ends_on":   company.TrialEndsOn,
	}
}
