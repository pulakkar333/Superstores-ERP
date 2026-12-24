package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/access"
	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func companyPath(company models.Company) string { return "/companies/" + id(company.ID) }

func newCompanyForm() url.Values {
	return url.Values{
		"name": {"Corner Shop"}, "timezone": {"Asia/Dhaka"}, "trial_days": {"30"},
		"branch_name": {"Mirpur"}, "branch_code": {"mir"},
		"admin_name": {"Owner"}, "admin_username": {"corner.owner"}, "admin_email": {"owner@example.com"},
	}
}

func companyNamed(t *testing.T, client *laraveltest.Client, name string) models.Company {
	t.Helper()

	company, err := model.Query[models.Company]().WhereEq("name", name).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return company
}

func TestOnlyTheSuperAdminOpensTheSystemPages(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)

	for _, path := range []string{
		"/companies", "/companies/create", companyPath(company) + "/edit",
		"/company-pages", "/company-pages/" + id(company.ID) + "/edit",
		"/application-pages", "/application-pages/" + id(tests.PageID(t, client, branchesPage)) + "/edit",
		"/navigation", "/navigation/" + id(company.ID) + "/edit",
		"/subscriptions", "/subscriptions/" + id(company.ID) + "/edit",
		"/themes", "/themes/" + id(company.ID) + "/edit",
		"/announcements", "/email-outbox", "/settings",
	} {
		client.ActingAs(&admin).Get(path).AssertForbidden()
		client.ActingAs(&superAdmin).Get(path).AssertOK()
	}

	client.ActingAs(&admin).Post("/companies", newCompanyForm()).AssertForbidden()
	client.ActingAs(&admin).Put(companyPath(company), url.Values{"name": {"Mine"}}).AssertForbidden()
	client.ActingAs(&admin).Put(companyPath(company)+"/status", url.Values{"status": {"inactive"}}).AssertForbidden()
	client.ActingAs(&admin).DeleteJSON(companyPath(company), map[string]any{"confirmation": company.Name}).AssertForbidden()
	client.ActingAs(&admin).PutJSON("/company-pages/"+id(company.ID), map[string]any{"page_ids": []int64{}}).AssertForbidden()
	client.ActingAs(&admin).PutJSON("/navigation/"+id(company.ID), map[string]any{"entries": []any{}}).AssertForbidden()
	client.ActingAs(&admin).Put("/subscriptions/"+id(company.ID), url.Values{"enabled": {"false"}}).AssertForbidden()
	client.ActingAs(&admin).Post("/subscriptions/"+id(company.ID)+"/payments", url.Values{"plan": {"Free"}}).AssertForbidden()
	client.ActingAs(&admin).Post("/announcements", url.Values{"title": {"Hello"}}).AssertForbidden()
	client.ActingAs(&admin).Put("/themes/"+id(company.ID), url.Values{"accent": {"#1d5fa8"}}).AssertForbidden()
	client.ActingAs(&admin).Put("/settings", url.Values{"password_length": {"8"}}).AssertForbidden()
	client.AssertModelExists(&company)
}

func TestASuperAdminOpensACompany(t *testing.T) {
	client := tests.New(t)
	mails := mailtest.New(client)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&superAdmin).Post("/companies", newCompanyForm()).AssertValid()

	company := companyNamed(t, client, "Corner Shop")
	if want := company.Today(client.Context()).AddDays(30); company.TrialEndsOn == nil || *company.TrialEndsOn != want {
		t.Errorf("the trial ends on %v, want %v", company.TrialEndsOn, want)
	}
	client.AssertDatabaseHas("branches", db.Values{"id": *company.MainBranchID, "code": "MIR"})
	client.AssertDatabaseHas("users", db.Values{"company_id": company.ID, "username": "corner.owner"})
	mails.AssertQueued[auth.ResetPasswordEmail]()

	admin, err := model.Query[models.User]().WhereEq("username", "corner.owner").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/users").AssertOK()
}

func TestNewCompaniesAreValidated(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	taken := client.Create(factories.Company)
	user := tests.UserIn(client, taken)

	for field, value := range map[string]string{
		"name": taken.Name, "timezone": "Mars/Olympus", "trial_days": "-1", "branch_name": "", "branch_code": "a b",
		"admin_name": "", "admin_username": user.Username, "admin_email": user.Email,
	} {
		form := newCompanyForm()
		form.Set(field, value)
		client.ActingAs(&superAdmin).Post("/companies", form).AssertInvalid(field)
	}
	client.AssertDatabaseMissing("companies", db.Values{"name": "Corner Shop"})
}

func TestACompanyIsEditedAndItsHistoryKeepsTheOldValues(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)

	client.ActingAs(&superAdmin).Put(companyPath(company), url.Values{"name": {"Renamed"}, "timezone": {"Asia/Kolkata"}}).AssertValid()

	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "name": "Renamed", "timezone": "Asia/Kolkata"})
	entry, err := model.Query[models.AuditEntry]().WhereEq("action", "company.updated").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if change := entry.Changes.V["name"]; change.Old != company.Name || change.New != "Renamed" {
		t.Errorf("the history holds %v", change)
	}
}

func TestDeactivatingACompanySignsItsUsersOut(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"login": {admin.Username}, "password": {"password"}}).AssertRedirect("/dashboard")

	status := companyPath(company) + "/status"
	client.ActingAs(&superAdmin).Put(status, url.Values{"status": {"inactive"}}).AssertValid()
	client.ActingAs(&superAdmin).Put(status, url.Values{"status": {"active"}}).AssertValid()

	browser.Get("/dashboard").AssertRedirect("/login")
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.status_changed", "company_id": company.ID})
}

func TestTheSystemCompanyIsProtected(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	system, err := models.SystemCompany(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&superAdmin).Put(companyPath(system)+"/status", url.Values{"status": {"inactive"}}).AssertInvalid("action")
	client.ActingAs(&superAdmin).DeleteJSON(companyPath(system), map[string]any{"confirmation": system.Name}).AssertInvalid("action")
	client.AssertDatabaseHas("companies", db.Values{"id": system.ID, "status": "active"})

	if err := db.Table("companies").Insert(client.Context(), db.Values{"name": "Second system", "is_system": true}); !db.IsUniqueViolation(err) {
		t.Error("the database accepted a second system company")
	}
}

func TestDeletingACompanyNeedsItsNameAndKeepsItsHistory(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, levels{branchesPage: access.Edit})
	keeper := tests.CompanyAdmin(t, client, other)
	tests.Restrict(t, client, company, branchesPage, "phone", access.Read)
	tests.Override(t, client, role, branchesPage, "phone", access.Edit)
	client.ActingAs(&user).Post("/branches", branchForm("Uttara", "UTT")).AssertValid()

	client.ActingAs(&superAdmin).Delete(companyPath(company)).AssertInvalid("confirmation")
	client.ActingAs(&superAdmin).DeleteJSON(companyPath(company), map[string]any{"confirmation": "something"}).AssertInvalid("confirmation")
	client.AssertModelExists(&company)

	client.ActingAs(&superAdmin).DeleteJSON(companyPath(company), map[string]any{"confirmation": company.Name}).AssertRedirect("/companies")
	client.AssertModelMissing(&company)
	client.AssertModelMissing(&user)
	client.AssertModelExists(&other)
	client.AssertModelExists(&keeper)
	for _, table := range actions.CompanyTables {
		client.AssertDatabaseMissing(table.Name, db.Values{"company_id": company.ID})
	}
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "branch.created", "company_id": company.ID, "actor_name": user.Name})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.deleted", "company_name": company.Name})
}

func TestDeletingACompanyCoversEveryTableWithCompanyRecords(t *testing.T) {
	client := tests.New(t)
	tables, err := schema.Tables(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for _, table := range tables {
		columns, err := schema.Columns(client.Context(), table.Name)
		if err != nil {
			t.Fatal(err)
		}
		owned := slices.ContainsFunc(columns, func(column db.ColumnInfo) bool { return column.Name == "company_id" })
		listed := slices.ContainsFunc(actions.CompanyTables, func(other actions.CompanyTable) bool { return other.Name == table.Name })
		if owned && !listed && table.Name != "audit_entries" {
			t.Errorf("%s has a company_id but is not in actions.CompanyTables", table.Name)
		}
	}
}

func TestCompanyPagesDecideWhatACompanyMayUse(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	admin, otherAdmin := tests.CompanyAdmin(t, client, company), tests.CompanyAdmin(t, client, other)
	user, _ := tests.UserWith(t, client, company, levels{branchesPage: access.Edit})
	users, branches := tests.PageID(t, client, access.UsersPage), tests.PageID(t, client, branchesPage)
	path := "/company-pages/" + id(company.ID)

	client.ActingAs(&superAdmin).PutJSON(path, map[string]any{"page_ids": []int64{users}}).AssertValid()
	client.ActingAs(&admin).Get("/branches").AssertForbidden()
	client.ActingAs(&user).Get("/branches").AssertForbidden()
	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&otherAdmin).Get("/branches").AssertOK()

	client.ActingAs(&superAdmin).PutJSON(path, map[string]any{"page_ids": []int64{users, branches}}).AssertValid()
	client.ActingAs(&user).Post("/branches", branchForm("Uttara", "UTT")).AssertValid()
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.pages_changed", "company_id": company.ID})

	locked := tests.PageID(t, client, "companies.index")
	client.ActingAs(&superAdmin).PutJSON(path, map[string]any{"page_ids": []int64{users, locked}}).AssertValid()
	client.AssertDatabaseMissing("company_pages", db.Values{"page_id": locked})
}

func TestApplicationPagesChangeWhoAPageIsFor(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)
	user := tests.UserIn(client, company)
	path := func(page string) string { return "/application-pages/" + id(tests.PageID(t, client, page)) }

	client.ActingAs(&user).Get("/branches").AssertForbidden()
	client.ActingAs(&superAdmin).Put(path(branchesPage), url.Values{"mode": {"always"}}).AssertValid()
	client.ActingAs(&user).Get("/branches").AssertOK()
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "page.mode_changed", "company_id": nil})

	client.ActingAs(&superAdmin).Put(path(branchesPage), url.Values{"mode": {"public"}}).AssertInvalid("mode")
	for _, page := range []string{"companies.index", access.UsersPage, "login"} {
		client.ActingAs(&superAdmin).Put(path(page), url.Values{"mode": {"always"}}).AssertInvalid("action")
	}
	client.ActingAs(&superAdmin).Put(path("branches.store"), url.Values{"mode": {"always"}}).AssertNotFound()

	client.ActingAs(&superAdmin).Get("/application-pages?search=branch").AssertPropCount("pages.data", 1).AssertPropCount("added", 0)
}

func TestARoleIsCopiedToAnotherCompany(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	from, to := client.Create(factories.Company), client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, from)
	member, role := tests.UserWith(t, client, from, levels{branchesPage: access.Edit, access.UsersPage: access.Read})
	tests.Restrict(t, client, from, branchesPage, "phone", access.Hidden)
	tests.Restrict(t, client, to, branchesPage, "address", access.Hidden)
	tests.DisablePage(t, client, to, access.UsersPage)
	path := rolePath(role) + "/copies"

	client.ActingAs(&admin).PostJSON(path, map[string]any{"company_id": to.ID}).AssertForbidden()
	client.ActingAs(&superAdmin).PostJSON(path, map[string]any{"company_id": from.ID}).AssertInvalid("company_id")
	client.ActingAs(&superAdmin).PostJSON(path, map[string]any{"company_id": to.ID}).AssertValid()

	copied := client.Find[models.Role](roleNamed(t, client.Context(), to.ID, role.Name))
	client.AssertDatabaseMissing("role_user", db.Values{"role_id": copied.ID})
	client.AssertDatabaseMissing("role_pages", db.Values{"role_id": copied.ID, "page_id": tests.PageID(t, client, access.UsersPage)})
	client.AssertDatabaseHas("role_user", db.Values{"role_id": role.ID, "user_id": member.ID})

	user := tests.UserIn(client, to)
	tests.GiveRole(t, client, &user, copied)
	client.ActingAs(&user).Get("/branches").AssertOK().
		AssertPropMissing("branches.data.0.phone").
		AssertProp("branches.data.0.address", nil)
	client.ActingAs(&user).Post("/branches", branchForm("Uttara", "UTT")).AssertValid()

	builtIn := tests.BuiltInRole(t, client, from.ID, models.CompanyAdminRole)
	client.ActingAs(&superAdmin).PostJSON(rolePath(builtIn)+"/copies", map[string]any{"company_id": to.ID}).AssertInvalid("action")
}
