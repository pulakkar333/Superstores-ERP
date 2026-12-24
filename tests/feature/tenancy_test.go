package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/audit"
	"app/database/factories"
	"app/models"
	"app/tenant"
	"app/tests"
)

func id(value int64) string { return strconv.FormatInt(value, 10) }

func TestTheDatabaseRefusesLinksBetweenCompanies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.Company)
	branch := client.Create(factories.Branch.For(other))
	role := client.Create(factories.Role.For(other))
	system, err := models.SystemCompany(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	superAdmin := tests.BuiltInRole(t, client, system.ID, models.SuperAdminRole)

	links := map[string]func(ctx context.Context) error{
		"a branch of another company": func(ctx context.Context) error {
			return db.Table("branch_user").Insert(ctx, db.Values{"company_id": user.CompanyID, "user_id": user.ID, "branch_id": branch.ID})
		},
		"a role of another company": func(ctx context.Context) error {
			return db.Table("role_user").Insert(ctx, db.Values{"company_id": user.CompanyID, "user_id": user.ID, "role_id": role.ID})
		},
		"the Super Admin role": func(ctx context.Context) error {
			return db.Table("role_user").Insert(ctx, db.Values{"company_id": system.ID, "user_id": user.ID, "role_id": superAdmin.ID})
		},
		"a current branch of another company": func(ctx context.Context) error {
			_, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"current_branch_id": branch.ID})

			return err
		},
		"a main branch of another company": func(ctx context.Context) error {
			_, err := db.Table("companies").WhereEq("id", user.CompanyID).Update(ctx, db.Values{"main_branch_id": branch.ID})

			return err
		},
		"a second system company": func(ctx context.Context) error {
			_, err := db.Table("companies").WhereEq("id", other.ID).Update(ctx, db.Values{"is_system": true})

			return err
		},
		"deleting a main branch": func(ctx context.Context) error {
			_, err := db.Table("branches").WhereEq("id", *other.MainBranchID).Delete(ctx)

			return err
		},
	}

	for name, link := range links {
		if err := db.Transaction(client.Context(), link); err == nil {
			t.Errorf("the database allowed %s", name)
		}
	}
}

func TestOnlyASuperAdminMayChooseACompany(t *testing.T) {
	client := tests.New(t)
	own := client.Create(factories.Company)
	other := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, own)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&admin).
		Get("/dashboard?company="+id(other.ID)+"&branch="+id(*other.MainBranchID)).
		AssertOK().
		AssertProp("auth.company.id", own.ID).
		AssertProp("auth.branch.id", *own.MainBranchID)

	client.ActingAs(&superAdmin).
		Get("/dashboard?company="+id(other.ID)).
		AssertOK().
		AssertProp("auth.company.id", other.ID).
		AssertProp("auth.branch.id", *other.MainBranchID)

	client.ActingAs(&superAdmin).Get("/dashboard?company=999999999").AssertNotFound()
}

func TestUsersSwitchOnlyBetweenTheirOwnBranches(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Find[models.Company](user.CompanyID)
	assigned := client.Create(factories.Branch.For(company))
	tests.Insert(t, client, "branch_user", db.Values{"company_id": company.ID, "user_id": user.ID, "branch_id": assigned.ID})
	unassigned := client.Create(factories.Branch.For(company))
	foreign := client.Create(factories.Branch)

	client.ActingAs(&user).Put("/profile/branch", url.Values{"branch_id": {id(assigned.ID)}}).AssertRedirect("/")
	client.Refresh(&user)
	client.ActingAs(&user).Get("/dashboard").AssertProp("auth.branch.id", assigned.ID)

	for _, branch := range []models.Branch{unassigned, foreign} {
		client.ActingAs(&user).Put("/profile/branch", url.Values{"branch_id": {id(branch.ID)}}).AssertNotFound()
	}
}

func TestScopesKeepOtherCompaniesOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	superAdmin := tests.SuperAdmin(t, client)
	client.Create(factories.User)

	own, err := tenant.ForUser(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	all, err := tenant.ForUser(client.Context(), &superAdmin)
	if err != nil {
		t.Fatal(err)
	}

	visible := func(ctx context.Context) int {
		count, err := model.Query[models.User]().Scope(tenant.Visible[models.User](ctx)).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return count
	}

	if got := visible(client.Context()); got != 0 {
		t.Errorf("without a tenant, %d users are visible", got)
	}
	if got := visible(tenant.With(client.Context(), own)); got != 1 {
		t.Errorf("a company user sees %d users, want 1", got)
	}
	if got := visible(tenant.With(client.Context(), all)); got < 3 {
		t.Errorf("the Super Admin sees %d users, want all of them", got)
	}
}

func TestACompanyOpensWithItsMainBranchAdminAndTrial(t *testing.T) {
	client := tests.New(t)

	company, admin, err := actions.CreateCompany(client.Context(), actions.NewCompany{
		CompanyInput: actions.CompanyInput{Name: "Corner Shop", Timezone: "Asia/Dhaka"},
		Branch:       actions.BranchInput{Name: "Mirpur", Code: "MIR"},
		Admin:        actions.UserInput{Name: "Owner", Username: "corner.owner", Email: "owner@example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("branches", db.Values{"id": *company.MainBranchID, "company_id": company.ID, "name": "Mirpur"})
	client.AssertDatabaseHas("role_user", db.Values{
		"company_id": company.ID,
		"user_id":    admin.ID,
		"role_id":    tests.BuiltInRole(t, client, company.ID, models.CompanyAdminRole).ID,
	})
	if want := company.Today(client.Context()).AddDays(14); company.TrialEndsOn == nil || *company.TrialEndsOn != want {
		t.Errorf("the trial ends on %v, want %v", company.TrialEndsOn, want)
	}
	for _, action := range []string{"company.created", "branch.created", "user.created"} {
		client.AssertDatabaseHas("audit_entries", db.Values{"action": action, "company_id": company.ID})
	}
}

func TestAuditEntriesHideSecrets(t *testing.T) {
	client := tests.New(t)

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		return audit.Record(ctx, audit.Entry{
			Action:  "test.secret",
			Subject: audit.Subject{Type: "test"},
			Changes: audit.Created(db.Values{"password": "hunter2", "access_token": "abc", "password_length": 12}),
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	entry, err := model.Query[models.AuditEntry]().WhereEq("action", "test.secret").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"password", "access_token"} {
		if entry.Changes.V[name].New != "[hidden]" {
			t.Errorf("%s was stored as %v", name, entry.Changes.V[name].New)
		}
	}
	if entry.Changes.V["password_length"].New == "[hidden]" {
		t.Error("password_length was hidden")
	}
}
