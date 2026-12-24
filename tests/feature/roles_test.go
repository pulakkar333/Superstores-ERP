package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func rolePath(role models.Role) string { return "/roles/" + id(role.ID) }

func roleNamed(t *testing.T, ctx context.Context, companyID int64, name string) int64 {
	t.Helper()

	role, err := db.Table("roles").WhereEq("company_id", companyID).WhereEq("name", name).Value[int64](ctx, "id")
	if err != nil {
		t.Fatalf("role %s: %v", name, err)
	}

	return role
}

type levels = map[string]access.Level

func roleBody(pageID func(string) int64, name string, pages levels) map[string]any {
	rows := []map[string]any{}
	for page, level := range pages {
		rows = append(rows, map[string]any{"id": pageID(page), "level": level})
	}

	return map[string]any{"name": name, "pages": rows}
}

func TestARoleGivesPageAndElementAccess(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	other := client.Create(factories.Role.For(company))
	page := func(name string) int64 { return tests.PageID(t, client, name) }
	phone := tests.ElementID(t, client, branchesPage, "phone")

	body := roleBody(page, "Clerk", levels{branchesPage: access.Edit})
	body["elements"] = []map[string]any{{"id": phone, "level": "hidden"}}
	body["landing_page"] = branchesPage
	client.ActingAs(&admin).PostJSON("/roles", body).AssertRedirect("/roles")

	role := client.Find[models.Role](roleNamed(t, client.Context(), company.ID, "Clerk"))
	client.AssertDatabaseHas("role_pages", db.Values{"role_id": role.ID, "company_id": company.ID, "level": "edit"})
	client.AssertDatabaseHas("element_rules", db.Values{"company_id": company.ID, "page_element_id": phone, "level": "edit"})
	client.AssertDatabaseHas("role_element_rules", db.Values{"role_id": role.ID, "page_element_id": phone, "level": "hidden"})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "role.created", "subject_id": role.ID, "actor_id": admin.ID})

	user := tests.UserIn(client, company)
	tests.GiveRole(t, client, &user, role)
	client.ActingAs(&user).Get("/branches").AssertOK().AssertPropMissing("branches.data.0.phone")
	client.NewBrowser().Post("/login", url.Values{"login": {user.Username}, "password": {"password"}}).AssertRedirect("/branches")

	untouched := tests.UserIn(client, company)
	tests.GiveRole(t, client, &untouched, other)
	tests.GivePage(t, client, other, branchesPage, access.Read)
	client.ActingAs(&untouched).Get("/branches").AssertProp("branches.data.0.phone", nil)

	body["elements"] = []map[string]any{{"id": phone, "level": ""}}
	client.ActingAs(&admin).PutJSON(rolePath(role), body).AssertValid()
	client.AssertDatabaseEmpty("element_rules")
}

func TestALandingPageMustBeOneTheRoleCanOpen(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	page := func(name string) int64 { return tests.PageID(t, client, name) }

	for _, landing := range []string{branchesPage, "nowhere", "branches.update"} {
		body := roleBody(page, "Clerk", levels{access.UsersPage: access.Read})
		body["landing_page"] = landing
		client.ActingAs(&admin).PostJSON("/roles", body).AssertInvalid("landing_page")
	}
	client.AssertDatabaseMissing("roles", db.Values{"name": "Clerk"})
}

func TestRolesOfAnotherCompanyAreNotFound(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	own := client.Create(factories.Role.For(company))
	foreign := client.Create(factories.Role)
	stranger := client.Create(factories.User)
	path := rolePath(foreign)

	client.ActingAs(&admin).Get("/roles?company="+id(foreign.CompanyID)).AssertPropCount("roles.data", 2)
	client.ActingAs(&admin).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&admin).Put(path, url.Values{"name": {"Mine"}}).AssertNotFound()
	client.ActingAs(&admin).Post(path+"/duplicate", nil).AssertNotFound()
	client.ActingAs(&admin).Post(path+"/members", url.Values{"user_id": {id(admin.ID)}}).AssertNotFound()
	client.ActingAs(&admin).Post(rolePath(own)+"/members", url.Values{"user_id": {id(stranger.ID)}}).AssertNotFound()
	client.ActingAs(&admin).Delete(path).AssertNotFound()
	client.ActingAs(&admin).DeleteJSON(rolePath(own), map[string]any{"members": "move", "move_to": foreign.ID}).AssertInvalid("move_to")
	client.AssertModelExists(&foreign)
}

func TestBuiltInRolesCannotBeChanged(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)

	for _, role := range []models.Role{
		tests.BuiltInRole(t, client, superAdmin.CompanyID, models.SuperAdminRole),
		tests.BuiltInRole(t, client, company.ID, models.CompanyAdminRole),
	} {
		client.ActingAs(&superAdmin).Put(rolePath(role), url.Values{"name": {"Renamed"}}).AssertInvalid("action")
		client.ActingAs(&superAdmin).Post(rolePath(role)+"/duplicate", nil).AssertInvalid("action")
		client.ActingAs(&superAdmin).DeleteJSON(rolePath(role), map[string]any{"members": "remove"}).AssertInvalid("action")
		client.AssertDatabaseHas("roles", db.Values{"id": role.ID, "name": role.Name})
	}
}

func TestDeletingARoleAsksWhatHappensToItsUsers(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	target := client.Create(factories.Role.For(company))
	first, role := tests.UserWith(t, client, company, levels{branchesPage: access.Read})
	second, other := tests.UserWith(t, client, company, nil)

	client.ActingAs(&admin).Delete(rolePath(role)).AssertInvalid("members")
	client.ActingAs(&admin).DeleteJSON(rolePath(role), map[string]any{"members": "move"}).AssertInvalid("move_to")
	client.ActingAs(&admin).DeleteJSON(rolePath(role), map[string]any{"members": "move", "move_to": role.ID}).AssertInvalid("move_to")
	client.AssertModelExists(&role)

	client.ActingAs(&admin).DeleteJSON(rolePath(role), map[string]any{"members": "move", "move_to": target.ID}).AssertRedirect("/roles")
	client.AssertModelMissing(&role)
	client.AssertDatabaseHas("role_user", db.Values{"user_id": first.ID, "role_id": target.ID})

	client.ActingAs(&admin).DeleteJSON(rolePath(other), map[string]any{"members": "remove"}).AssertRedirect("/roles")
	client.AssertDatabaseMissing("role_user", db.Values{"user_id": second.ID})
	client.AssertModelExists(&second)
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "role.deleted", "subject_id": role.ID, "subject_name": role.Name})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "user.updated", "subject_id": first.ID})
}

func TestDuplicatingARoleCopiesItsAccessButNotItsMembers(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	_, role := tests.UserWith(t, client, company, levels{branchesPage: access.Edit})
	tests.Restrict(t, client, company, branchesPage, "phone", access.Read)
	tests.Override(t, client, role, branchesPage, "phone", access.Hidden)

	client.ActingAs(&admin).Post(rolePath(role)+"/duplicate", nil).AssertValid()

	duplicate := client.Find[models.Role](roleNamed(t, client.Context(), company.ID, role.Name+" (copy)"))
	client.AssertDatabaseHas("role_pages", db.Values{"role_id": duplicate.ID, "level": "edit"})
	client.AssertDatabaseHas("role_element_rules", db.Values{"role_id": duplicate.ID, "level": "hidden"})
	client.AssertDatabaseMissing("role_user", db.Values{"role_id": duplicate.ID})
}

func TestAManagerCannotRaiseARoleAboveTheirOwnAccess(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, own := manager(t, client, company)
	page := func(name string) int64 { return tests.PageID(t, client, name) }
	stronger := client.Create(factories.Role.For(company))
	tests.GivePage(t, client, stronger, branchesPage, access.Full)
	weaker := client.Create(factories.Role.For(company))
	member := tests.UserIn(client, company)

	client.ActingAs(&boss).PostJSON("/roles", roleBody(page, "Clerk", levels{branchesPage: access.Edit})).AssertInvalid("action")
	client.ActingAs(&boss).PutJSON(rolePath(weaker), roleBody(page, weaker.Name, levels{branchesPage: access.Full})).AssertInvalid("action")
	raised := roleBody(page, own.Name, levels{branchesPage: access.Full})
	client.ActingAs(&boss).PutJSON(rolePath(own), raised).AssertInvalid("action")

	client.ActingAs(&boss).PutJSON(rolePath(stronger), roleBody(page, "Weakened", levels{branchesPage: access.None})).AssertForbidden()
	client.ActingAs(&boss).Post(rolePath(stronger)+"/duplicate", nil).AssertForbidden()
	client.ActingAs(&boss).Post(rolePath(stronger)+"/members", url.Values{"user_id": {id(member.ID)}}).AssertForbidden()
	client.ActingAs(&boss).Delete(rolePath(stronger)).AssertForbidden()
	client.ActingAs(&boss).DeleteJSON(rolePath(weaker), map[string]any{"members": "move", "move_to": stronger.ID}).AssertForbidden()

	client.AssertDatabaseCount("role_user", 1)
	client.AssertDatabaseMissing("roles", db.Values{"name": "Clerk"})
	client.AssertDatabaseHas("role_pages", db.Values{"role_id": stronger.ID, "level": "full"})

	client.ActingAs(&boss).PostJSON("/roles", roleBody(page, "Clerk", levels{branchesPage: access.Read})).AssertValid()
	client.AssertDatabaseHas("roles", db.Values{"name": "Clerk", "company_id": company.ID})
}

func TestAManagerCannotLiftARestrictionTheyAreUnder(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, _ := manager(t, client, company)
	page := func(name string) int64 { return tests.PageID(t, client, name) }
	tests.Restrict(t, client, company, access.UsersPage, "phone", access.Hidden)
	phone := tests.ElementID(t, client, access.UsersPage, "phone")

	body := roleBody(page, "Clerk", levels{access.UsersPage: access.Read})
	body["elements"] = []map[string]any{{"id": phone, "level": "edit"}}
	client.ActingAs(&boss).PostJSON("/roles", body).AssertInvalid("action")

	for _, rule := range []string{"", "read"} {
		client.ActingAs(&boss).PutJSON("/page-access/"+id(page(access.UsersPage)), map[string]any{
			"level": "none", "elements": []map[string]any{{"id": phone, "rule": rule}},
		}).AssertInvalid("action")
	}
	client.AssertDatabaseHas("element_rules", db.Values{"page_element_id": phone, "level": "hidden"})
	client.AssertDatabaseEmpty("role_element_rules")
}

func TestNobodyTakesTheirOwnManagementAccess(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, own := manager(t, client, company)
	page := func(name string) int64 { return tests.PageID(t, client, name) }

	for _, name := range []string{access.UsersPage, access.RolesPage, access.PageAccessPage} {
		for _, level := range []access.Level{access.None, access.Read, access.Edit} {
			client.ActingAs(&boss).PutJSON(rolePath(own), roleBody(page, own.Name, levels{name: level})).AssertInvalid("action")
			client.ActingAs(&boss).PutJSON("/page-access/"+id(page(name)), map[string]any{
				"level": "none", "roles": []map[string]any{{"id": own.ID, "level": level}},
			}).AssertInvalid("action")
		}
		client.AssertDatabaseHas("role_pages", db.Values{"role_id": own.ID, "page_id": page(name), "level": "full"})
	}
	client.ActingAs(&boss).DeleteJSON(rolePath(own), map[string]any{"members": "remove"}).AssertInvalid("action")
	client.AssertDatabaseMissing("audit_entries", db.Values{"actor_id": boss.ID})

	client.ActingAs(&boss).PutJSON(rolePath(own), roleBody(page, own.Name, levels{branchesPage: access.None})).AssertValid()
}

func TestPageAccessAndRolesEditTheSameRules(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	role := client.Create(factories.Role.For(company))
	phone := tests.ElementID(t, client, branchesPage, "phone")
	path := "/page-access/" + id(tests.PageID(t, client, branchesPage))

	client.ActingAs(&admin).PutJSON(path, map[string]any{
		"level": "read",
		"roles": []map[string]any{{"id": role.ID, "level": "edit"}},
		"elements": []map[string]any{
			{"id": phone, "rule": "hidden", "roles": []map[string]any{{"id": role.ID, "level": "read"}}},
		},
	}).AssertValid()

	client.ActingAs(&admin).Get("/page-access?search=branches").
		AssertProp("pages.data.0.level", "read").
		AssertProp("pages.data.0.roles.0.level", "edit").
		AssertProp("pages.data.0.restricted", 1)
	shown := client.ActingAs(&admin).Get(rolePath(role) + "/edit")
	for i := range 4 {
		if shown.Prop[string]("pages."+id(int64(i))+".route") == branchesPage {
			shown.AssertProp("pages."+id(int64(i))+".level", "edit").AssertProp("pages."+id(int64(i))+".companyLevel", "read")
		}
	}
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "page_access.updated", "subject_name": "Branches"})

	everyone := tests.UserIn(client, company)
	client.ActingAs(&everyone).Get("/branches").AssertProp("access.level", "read").AssertPropMissing("branches.data.0.phone")
}

func TestPageAccessStaysInsideTheCompany(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)
	foreign := client.Create(factories.Role)
	page := tests.PageID(t, client, branchesPage)
	path := "/page-access/" + id(page)
	body := map[string]any{"level": "read", "roles": []map[string]any{{"id": foreign.ID, "level": "full"}}}

	client.ActingAs(&admin).PutJSON(path+"?company="+id(foreign.CompanyID), body).AssertValid()
	client.AssertDatabaseHas("company_pages", db.Values{"company_id": company.ID, "page_id": page, "level": "read"})
	client.AssertDatabaseHas("company_pages", db.Values{"company_id": foreign.CompanyID, "page_id": page, "level": "none"})
	client.AssertDatabaseEmpty("role_pages")

	tests.DisablePage(t, client, company, branchesPage)
	client.ActingAs(&admin).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&admin).PutJSON(path, body).AssertNotFound()

	client.ActingAs(&superAdmin).Get("/page-access").AssertProp("pages", nil)
	client.ActingAs(&superAdmin).PutJSON(path+"?company="+id(foreign.CompanyID), body).AssertValid()
	client.AssertDatabaseHas("role_pages", db.Values{"company_id": foreign.CompanyID, "role_id": foreign.ID, "level": "full"})
}
