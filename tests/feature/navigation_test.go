package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func menuPath(company models.Company) string { return "/navigation/" + id(company.ID) }

type entry map[string]any

func menu(entries ...entry) map[string]any { return map[string]any{"entries": entries} }

func heading(label string, children ...entry) entry {
	return entry{"label": label, "page": "", "children": children}
}

func link(label, page string) entry { return entry{"label": label, "page": page, "icon": "store"} }

func TestACompanyHasItsOwnMenu(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, levels{branchesPage: access.Read})
	stranger, _ := tests.UserWith(t, client, other, levels{branchesPage: access.Read})

	client.ActingAs(&superAdmin).PutJSON(menuPath(company), menu(
		link("Start", "dashboard"),
		heading("Setup", heading("Places", link("Stores", branchesPage)), heading("People", link("Staff", access.UsersPage))),
		heading("Nothing here"),
	)).AssertValid()

	client.ActingAs(&user).Get("/dashboard").
		AssertPropCount("menu", 2).
		AssertProp("menu.0.label", "Start").
		AssertPropCount("menu.1.children", 1).
		AssertProp("menu.1.children.0.children.0.label", "Stores").
		AssertProp("menu.1.children.0.children.0.href", "/branches").
		AssertDontSee("Staff")
	client.ActingAs(&stranger).Get("/dashboard").AssertProp("menu.0.label", "Workspace")

	tests.GivePage(t, client, role, access.UsersPage, access.Read)
	client.ActingAs(&user).Get("/dashboard").AssertPropCount("menu.1.children", 2)

	client.ActingAs(&superAdmin).Delete(menuPath(company)).AssertValid()
	client.ActingAs(&user).Get("/dashboard").AssertProp("menu.0.label", "Workspace")
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "navigation.updated", "company_id": company.ID})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "navigation.reset", "company_id": company.ID})
}

func TestAMenuIsCopiedFromAnotherCompany(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	from, to := client.Create(factories.Company), client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, to)

	client.ActingAs(&superAdmin).PutJSON(menuPath(from), menu(heading("Shops", link("Stores", branchesPage)))).AssertValid()
	client.ActingAs(&superAdmin).PutJSON(menuPath(to), menu(link("Start", "dashboard"))).AssertValid()
	client.ActingAs(&superAdmin).PostJSON(menuPath(to)+"/copies", map[string]any{"company_id": to.ID}).AssertInvalid("company_id")
	client.ActingAs(&superAdmin).PostJSON(menuPath(to)+"/copies", map[string]any{"company_id": from.ID}).AssertValid()

	client.ActingAs(&admin).Get("/dashboard").AssertPropCount("menu", 1).AssertProp("menu.0.children.0.label", "Stores")
}

func TestMenusAreValidated(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Create(factories.Company)

	for name, body := range map[string]map[string]any{
		"empty":           menu(),
		"without a name":  menu(link(" ", "dashboard")),
		"unknown page":    menu(link("Nowhere", "nowhere")),
		"an action":       menu(link("Add", "branches.store")),
		"not in the menu": menu(link("Profile", "profile.edit")),
		"too deep":        menu(heading("1", heading("2", heading("3", link("4", "dashboard"))))),
		"page with children": menu(entry{
			"label": "Both", "page": "dashboard", "children": []entry{link("Child", branchesPage)},
		}),
	} {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(&superAdmin).PutJSON(menuPath(company), body).AssertInvalid("entries")
		})
	}
	client.AssertDatabaseEmpty("navigation_items")
}
