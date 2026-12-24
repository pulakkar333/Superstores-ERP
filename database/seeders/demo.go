package seeders

import (
	"context"
	"errors"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/models"
)

const demoPassword = "password"

var errDemoOutsideLocal = errors.New("the demo seeder creates accounts with a known password, so it runs only when APP_ENV is local or testing")

type demoUser struct {
	name, username, role string
	pages                map[string]access.Level
	landing              string
}

type demoCompany struct {
	name, slug, branch, code string
	users                    []demoUser
	// setUp gives each company something of its own to show.
	setUp func(ctx context.Context, company *models.Company) error
}

var demoCompanies = []demoCompany{
	{
		name: "Green Basket Superstore", slug: "greenbasket", branch: "Dhanmondi", code: "DHN", setUp: payTwoMonths,
		users: []demoUser{
			{name: "Nadia Rahman", username: "gb.manager", role: "Branch Manager", landing: access.UsersPage, pages: map[string]access.Level{
				access.UsersPage:    access.Edit,
				access.RolesPage:    access.Read,
				access.BranchesPage: access.Edit,
			}},
			{name: "Tariq Hasan", username: "gb.cashier", role: "Cashier"},
		},
	},
	{
		name: "Daily Needs Mart", slug: "dailyneeds", branch: "Agrabad", code: "AGR", setUp: endTrialSoon,
		users: []demoUser{
			{name: "Farhana Akter", username: "dn.auditor", role: "Auditor", pages: map[string]access.Level{
				access.UsersPage:      access.Read,
				access.RolesPage:      access.Read,
				access.PageAccessPage: access.Read,
				access.BranchesPage:   access.Read,
				access.AuditPage:      access.Read,
			}},
			{name: "Imran Kabir", username: "dn.supervisor", role: "Supervisor", landing: access.BranchesPage, pages: map[string]access.Level{
				access.BranchesPage: access.Full,
			}},
		},
	},
}

func demo(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return errDemoOutsideLocal
	}

	if _, err := access.Sync(ctx, false); err != nil {
		return err
	}

	password, err := hash.Make(ctx, demoPassword)
	if err != nil {
		return err
	}

	if _, err := actions.CreateSuperAdmin(ctx, actions.UserInput{
		Name:     "Super Admin",
		Username: "superadmin",
		Email:    "superadmin@example.com",
	}, demoPassword); err != nil {
		return err
	}

	for _, details := range demoCompanies {
		if err := details.create(ctx, password); err != nil {
			return err
		}
	}

	_, err = actions.CreateAnnouncement(ctx, actions.AnnouncementInput{
		Level:    models.Information,
		Title:    "Welcome to the new administration",
		Body:     new("Choose light or dark in the header, and switch branches next to it."),
		StartsOn: date.Today(ctx),
	})

	return err
}

func payTwoMonths(ctx context.Context, company *models.Company) error {
	today := company.Today(ctx)
	for _, starts := range []date.Date{today.AddMonths(-1), today} {
		if _, _, err := actions.RecordPayment(ctx, company, actions.PaymentInput{
			Plan:     "Standard",
			Amount:   numeric.FromInt(5000),
			StartsOn: starts,
			EndsOn:   starts.AddMonths(1).AddDays(-1),
		}); err != nil {
			return err
		}
	}

	return nil
}

func endTrialSoon(ctx context.Context, company *models.Company) error {
	if err := actions.UpdateBilling(ctx, company, actions.BillingInput{
		Enabled:     true,
		TrialEndsOn: new(company.Today(ctx).AddDays(5)),
	}); err != nil {
		return err
	}
	if err := actions.SetTheme(ctx, company, new("#1d5fa8"), new("#13233a")); err != nil {
		return err
	}

	_, err := actions.CreateAnnouncement(ctx, actions.AnnouncementInput{
		Company:  company,
		Level:    models.Warning,
		Title:    "Stock count on Friday",
		Body:     new("Finish open transfers before you close on Thursday."),
		StartsOn: company.Today(ctx),
	})

	return err
}

func (d demoCompany) create(ctx context.Context, password string) error {
	company, _, err := actions.CreateCompany(ctx, actions.NewCompany{
		CompanyInput: actions.CompanyInput{Name: d.name, Timezone: "Asia/Dhaka"},
		Branch:       actions.BranchInput{Name: d.branch, Code: d.code},
		Admin: actions.UserInput{
			Name:     d.name + " Admin",
			Username: d.slug + ".admin",
			Email:    "admin@" + d.slug + ".example.com",
		},
	})
	if err != nil {
		return err
	}

	second, err := actions.CreateBranch(ctx, &company, actions.BranchInput{Name: "Second Branch", Code: "SEC"})
	if err != nil {
		return err
	}

	for i, person := range d.users {
		role, err := person.createRole(ctx, &company)
		if err != nil {
			return err
		}

		branches := []int64{*company.MainBranchID}
		if i == 0 {
			branches = append(branches, second.ID)
		}

		if _, err := actions.CreateUser(ctx, &company, actions.UserInput{
			Name:        person.name,
			Username:    person.username,
			Email:       person.username + "@example.com",
			AccountType: models.StandardAccount,
			BranchIDs:   branches,
			RoleIDs:     []int64{role.ID},
		}); err != nil {
			return err
		}
	}

	if _, err := model.Query[models.User]().WhereEq("company_id", company.ID).Update(ctx, db.Values{"password": password}); err != nil {
		return err
	}

	return d.setUp(ctx, &company)
}

func (u demoUser) createRole(ctx context.Context, company *models.Company) (models.Role, error) {
	enabled, err := access.EnabledPages(ctx, company.ID)
	if err != nil {
		return models.Role{}, err
	}

	input := actions.RoleInput{Name: u.role, Pages: map[int64]access.Level{}}
	for _, page := range enabled {
		if level, ok := u.pages[page.Page.Route]; ok {
			input.Pages[page.ID] = level
		}
	}
	if u.landing != "" {
		input.LandingPage = &u.landing
	}

	return actions.CreateRole(ctx, company, input)
}
