package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/access"
	"app/database/factories"
	"app/tests"
)

func branchForm(name, code string) url.Values {
	return url.Values{"name": {name}, "code": {code}, "status": {"active"}}
}

func TestACompanySeesAndChangesOnlyItsOwnBranches(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	foreign := client.Create(factories.Branch)
	path := "/branches/" + id(foreign.ID)

	client.ActingAs(&admin).Get("/branches?company="+id(foreign.CompanyID)).
		AssertPropCount("branches.data", 1).
		AssertProp("branches.data.0.id", *company.MainBranchID)
	client.ActingAs(&admin).Put(path, branchForm("Mine", "MINE")).AssertNotFound()
	client.ActingAs(&admin).Put(path+"/main", nil).AssertNotFound()
	client.ActingAs(&admin).Delete(path).AssertNotFound()
	client.AssertModelExists(&foreign)

	form := branchForm("Uttara", "UTT")
	form.Set("company_id", id(foreign.CompanyID))
	form.Set("company", id(foreign.CompanyID))
	client.ActingAs(&admin).Post("/branches?company="+id(foreign.CompanyID), form).AssertValid()
	client.AssertDatabaseHas("branches", db.Values{"code": "UTT", "company_id": company.ID})
}

func TestTheSuperAdminWorksInTheCompanyTheyChoose(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)
	client.Create(factories.Company)

	client.ActingAs(&superAdmin).Get("/branches").AssertPropCount("branches.data", 3)
	client.ActingAs(&superAdmin).Get("/branches?company="+id(company.ID)).AssertPropCount("branches.data", 1)

	client.ActingAs(&superAdmin).Post("/branches", branchForm("Uttara", "UTT")).AssertInvalid("action")
	client.AssertDatabaseMissing("branches", db.Values{"code": "UTT"})

	client.ActingAs(&superAdmin).Post("/branches?company="+id(company.ID), branchForm("Uttara", "UTT")).AssertValid()
	client.AssertDatabaseHas("branches", db.Values{"code": "UTT", "company_id": company.ID})
}

func TestBranchCodesAreUniqueWithinACompany(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)

	client.ActingAs(&admin).Post("/branches", branchForm("Uttara", "main")).AssertInvalid("code")
	client.ActingAs(&admin).Post("/branches", branchForm("Main Branch", "UTT")).AssertInvalid("name")
	client.ActingAs(&admin).Put("/branches/"+id(*company.MainBranchID), branchForm("Main Branch", "MAIN")).AssertValid()
}

func TestTheMainBranchCannotBeDeletedOrDeactivated(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	main := "/branches/" + id(*company.MainBranchID)
	inactive := branchForm("Main Branch", "MAIN")
	inactive.Set("status", "inactive")

	client.ActingAs(&admin).Delete(main).AssertInvalid("action")
	client.ActingAs(&admin).Put(main, inactive).AssertInvalid("action")
	client.AssertDatabaseHas("branches", db.Values{"id": *company.MainBranchID, "status": "active"})

	closed := client.Create(factories.Branch.For(company))
	if _, err := db.Table("branches").WhereEq("id", closed.ID).Update(client.Context(), db.Values{"status": "inactive"}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Put("/branches/"+id(closed.ID)+"/main", nil).AssertInvalid("action")
	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "main_branch_id": *company.MainBranchID})
}

func TestABranchWithUsersIsNeitherDeletedNorClosedUnderThem(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	branch := client.Create(factories.Branch.For(company))
	path := "/branches/" + id(branch.ID)
	user := tests.UserIn(client, company)
	inactive := branchForm("Uttara", "UTT")
	inactive.Set("status", "inactive")
	tests.Insert(t, client, "branch_user", db.Values{"company_id": company.ID, "user_id": user.ID, "branch_id": branch.ID})

	client.ActingAs(&admin).Delete(path).AssertInvalid("action")

	if _, err := db.Table("branch_user").WhereEq("user_id", user.ID).WhereNe("branch_id", branch.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Put(path, inactive).AssertInvalid("action")

	tests.Insert(t, client, "branch_user", db.Values{"company_id": company.ID, "user_id": user.ID, "branch_id": *company.MainBranchID})
	client.ActingAs(&admin).Put(path, inactive).AssertValid()
	client.AssertDatabaseHas("branches", db.Values{"id": branch.ID, "status": "inactive"})
}

func TestBranchChangesAreAudited(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	branch := client.Create(factories.Branch.For(company))
	path := "/branches/" + id(branch.ID)

	client.ActingAs(&admin).Put(path, branchForm("Uttara", "UTT")).AssertValid()
	client.ActingAs(&admin).Put(path+"/main", nil).AssertValid()
	client.ActingAs(&admin).Put("/branches/"+id(*company.MainBranchID)+"/main", nil).AssertValid()
	client.ActingAs(&admin).Delete(path).AssertValid()

	for _, action := range []string{"branch.updated", "branch.deleted"} {
		client.AssertDatabaseHas("audit_entries", db.Values{
			"action": action, "company_id": company.ID, "actor_id": admin.ID, "subject_id": branch.ID, "ip_address": "192.0.2.1",
		})
	}
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.main_branch_changed", "company_id": company.ID})
}

func TestTheMenuShowsOnlyWhatTheUserMayOpen(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, nil)

	client.ActingAs(&user).Get("/dashboard").AssertPropCount("menu", 1).AssertProp("menu.0.children.0.label", "Dashboard")

	tests.GivePage(t, client, role, branchesPage, access.Read)
	client.ActingAs(&user).Get("/dashboard").AssertPropCount("menu", 2).AssertProp("menu.1.children.0.label", "Branches")
}
