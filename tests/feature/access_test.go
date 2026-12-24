package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const branchesPage = "branches.index"

func TestEveryWebRouteIsRegisteredAndEveryRegisteredRouteExists(t *testing.T) {
	var app *laravel.App
	options := bootstrap.Options()
	build := options.Services
	options.Services = func(env *config.Env, built *laravel.App) any {
		app = built

		return build(env, built)
	}
	tests.Boot(t, options)

	names := []string{}
	for _, route := range app.Routes() {
		if route.URI == "/up" || strings.HasPrefix(route.URI, "/api/") || strings.HasPrefix(route.URI, "/storage/") {
			continue
		}
		names = append(names, route.Name)
		if _, ok := access.PageOf(route.Name); !ok && route.URI != "/broadcasting/auth" {
			t.Errorf("%s (%q) is not in access.Pages", route.URI, route.Name)
		}
		if !slices.ContainsFunc(route.Middleware, func(name string) bool { return strings.Contains(name, "access.Enforce") }) {
			t.Errorf("%s runs without access.Enforce", route.URI)
		}
	}

	for _, page := range access.Pages {
		registered := []string{page.Route}
		for _, action := range page.Children {
			registered = append(registered, action.Route)
			if _, ok := page.Element(action.Button); action.Button != "" && !ok {
				t.Errorf("%s names the unknown button %s", action.Route, action.Button)
			}
		}
		for _, name := range registered {
			if !slices.Contains(names, name) {
				t.Errorf("access.Pages has %s, but no route has that name", name)
			}
		}
		for _, element := range page.Elements {
			if _, ok := page.Element(element.In); element.In != "" && !ok {
				t.Errorf("%s of %s sits in the unknown section %s", element.Name, page.Route, element.In)
			}
		}
	}
}

func TestPageModes(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user := tests.UserIn(client, company)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)

	client.Get("/").AssertOK()
	client.Get("/branches").AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
	client.ActingAs(&user).Get("/dashboard").AssertOK()

	modes := []struct {
		mode                    access.Mode
		user, admin, superAdmin int
	}{
		{access.Controlled, http.StatusForbidden, http.StatusOK, http.StatusOK},
		{access.Always, http.StatusOK, http.StatusOK, http.StatusOK},
		{access.Super, http.StatusForbidden, http.StatusForbidden, http.StatusOK},
	}
	for _, test := range modes {
		tests.SetMode(t, client, branchesPage, test.mode)
		client.ActingAs(&user).Get("/branches").AssertStatus(test.user)
		client.ActingAs(&admin).Get("/branches").AssertStatus(test.admin)
		client.ActingAs(&superAdmin).Get("/branches").AssertStatus(test.superAdmin)
	}
}

func TestUnregisteredRoutesAreForTheSuperAdminOnly(t *testing.T) {
	options := bootstrap.Options()
	registered := options.Routes.Web
	options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		route.Get("/unlisted", func(*web.Request) *web.Response { return web.Text("secret") }).Name("unlisted")
		registered(route, cfg)
	}
	client := tests.Boot(t, options)
	admin := tests.CompanyAdmin(t, client, client.Create(factories.Company))
	superAdmin := tests.SuperAdmin(t, client)

	client.Get("/unlisted").AssertRedirect("/login")
	client.ActingAs(&admin).Get("/unlisted").AssertForbidden()
	client.ActingAs(&superAdmin).Get("/unlisted").AssertOK()

	if _, err := db.Table("pages").WhereEq("route", "dashboard").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/dashboard").AssertForbidden()
	client.ActingAs(&superAdmin).Get("/dashboard").AssertOK()
}

func TestEachLevelAllowsOnlyItsOwnActions(t *testing.T) {
	levels := map[access.Level]struct{ list, add, change, remove bool }{
		access.None: {},
		access.Read: {list: true},
		access.Edit: {list: true, add: true, change: true},
		access.Full: {list: true, add: true, change: true, remove: true},
	}

	for level, allowed := range levels {
		t.Run(string(level), func(t *testing.T) {
			client := tests.New(t)
			company := client.Create(factories.Company)
			user, _ := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: level})
			branch := client.Create(factories.Branch.For(company))
			form := url.Values{"name": {"Uttara"}, "code": {"utt"}, "status": {"active"}}

			check := func(action string, status int, allowed bool) {
				t.Helper()
				if allowed == (status == http.StatusForbidden) {
					t.Errorf("%s answered %d", action, status)
				}
			}

			acting := client.ActingAs(&user)
			check("GET", acting.Get("/branches").Status, allowed.list)
			check("POST", acting.Post("/branches", form).Status, allowed.add)
			form.Set("code", "utt2")
			form.Set("name", "Uttara Sector 7")
			check("PUT", acting.Put("/branches/"+id(branch.ID), form).Status, allowed.change)
			check("DELETE", acting.Delete("/branches/"+id(branch.ID)).Status, allowed.remove)

			if allowed.add {
				client.AssertDatabaseHas("branches", db.Values{"company_id": company.ID, "code": "UTT"})
			} else {
				client.AssertDatabaseMissing("branches", db.Values{"code": "UTT"})
			}
			if allowed.remove {
				client.AssertModelMissing(&branch)
			} else {
				client.AssertModelExists(&branch)
			}
		})
	}
}

func TestTheMostGenerousPageLevelWins(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, _ := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.None})

	client.ActingAs(&user).Get("/branches").AssertForbidden()

	tests.EnablePage(t, client, company, branchesPage, access.Read)
	client.ActingAs(&user).Get("/branches").AssertProp("access.level", "read")

	second := client.Create(factories.Role.For(company))
	tests.GiveRole(t, client, &user, second)
	tests.GivePage(t, client, second, branchesPage, access.Edit)
	client.ActingAs(&user).Get("/branches").AssertProp("access.level", "edit")

	tests.EnablePage(t, client, company, branchesPage, access.Full)
	client.ActingAs(&user).Get("/branches").AssertProp("access.level", "full")
}

func TestAPageMustBeEnabledForTheCompany(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, _ := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Full})
	admin := tests.CompanyAdmin(t, client, company)
	client.ActingAs(&user).Get("/branches").AssertOK().AssertProp("menu.1.children.0.href", "/branches")

	tests.DisablePage(t, client, company, branchesPage)

	client.ActingAs(&user).Get("/branches").AssertForbidden()
	client.ActingAs(&admin).Get("/branches").AssertForbidden()
	client.ActingAs(&user).Get("/dashboard").AssertPropCount("menu", 1)
}

func TestHiddenFieldsAreNeverSentAndNeverSaved(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Edit})
	branch := client.Create(factories.Branch.For(company), func(branch *models.Branch) {
		branch.Name = "Banani"
		branch.Phone = new("01700-000001")
		branch.Address = new("Road 11")
	})
	path := "/branches/" + id(branch.ID)
	list := "/branches?search=Banani"
	form := url.Values{"name": {"Banani"}, "code": {"BAN"}, "status": {"active"}, "phone": {"forged"}, "address": {"Road 12"}}

	client.ActingAs(&user).Get(list).AssertProp("branches.data.0.phone", "01700-000001")

	tests.Restrict(t, client, company, branchesPage, "phone", access.Hidden)
	client.ActingAs(&user).Get(list).
		AssertPropMissing("branches.data.0.phone").
		AssertProp("branches.data.0.address", "Road 11").
		AssertProp("access.elements.phone", "hidden").
		AssertDontSee("01700-000001")
	client.ActingAs(&user).Get("/branches?search=000001").AssertPropCount("branches.data", 0)

	client.ActingAs(&user).Put(path, form).AssertValid()
	client.Refresh(&branch)
	if *branch.Phone != "01700-000001" || *branch.Address != "Road 12" {
		t.Errorf("saved phone %q and address %q", *branch.Phone, *branch.Address)
	}

	form.Set("name", "Gulshan")
	form.Set("code", "GUL")
	client.ActingAs(&user).Post("/branches", form).AssertValid()
	client.AssertDatabaseHas("branches", db.Values{"code": "GUL", "phone": nil, "address": "Road 12"})

	tests.Override(t, client, role, branchesPage, "phone", access.Read)
	form.Set("name", "Banani")
	form.Set("code", "BAN")
	client.ActingAs(&user).Get(list).AssertProp("branches.data.0.phone", "01700-000001")
	client.ActingAs(&user).Put(path, form).AssertValid()
	client.Refresh(&branch)
	if *branch.Phone != "01700-000001" {
		t.Error("a read-only field was changed")
	}

	tests.Override(t, client, role, branchesPage, "phone", access.Edit)
	client.ActingAs(&user).Put(path, form).AssertValid()
	client.Refresh(&branch)
	if *branch.Phone != "forged" {
		t.Error("a field that the role may edit wasn't saved")
	}
}

func TestElementLevels(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Full})
	second := client.Create(factories.Role.For(company))
	admin := tests.CompanyAdmin(t, client, company)

	expect := func(step, element string, want access.Level) {
		t.Helper()
		current, err := access.ForUser(client.Context(), &user)
		if err != nil {
			t.Fatal(err)
		}
		if got := current.Element(branchesPage, element); got != want {
			t.Errorf("%s: %s is %s, want %s", step, element, got, want)
		}
	}

	expect("no rule", "phone", access.Edit)

	tests.Restrict(t, client, company, branchesPage, "phone", access.Read)
	expect("the rule's default", "phone", access.Read)

	tests.Override(t, client, role, branchesPage, "phone", access.Hidden)
	expect("a role's own level", "phone", access.Hidden)

	tests.GiveRole(t, client, &user, second)
	expect("a second role that uses the default", "phone", access.Read)

	tests.Override(t, client, second, branchesPage, "phone", access.Edit)
	expect("the most generous role", "phone", access.Edit)

	tests.Restrict(t, client, company, branchesPage, "contact", access.Read)
	expect("the cap of its section", "phone", access.Read)

	tests.Restrict(t, client, company, branchesPage, "contact", access.Hidden)
	expect("a hidden section", "phone", access.Hidden)
	expect("a hidden section", "address", access.Hidden)

	tests.Restrict(t, client, company, branchesPage, "contact", access.Edit)
	tests.GivePage(t, client, role, branchesPage, access.Read)
	expect("the cap of the page", "phone", access.Read)

	tests.GivePage(t, client, role, branchesPage, access.None)
	expect("a page without access", "phone", access.Hidden)

	tests.Restrict(t, client, company, branchesPage, "contact", access.Hidden)
	client.ActingAs(&admin).Get("/branches").AssertProp("access.elements", map[string]any{})
}

func TestARestrictedButtonAlsoBlocksItsAction(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, _ := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Full})
	branch := client.Create(factories.Branch.For(company))
	path := "/branches/" + id(branch.ID) + "/main"

	for _, level := range []access.Level{access.Hidden, access.Read} {
		tests.Restrict(t, client, company, branchesPage, "make_main", level)
		client.ActingAs(&user).Put(path, nil).AssertForbidden()
	}

	tests.Restrict(t, client, company, branchesPage, "make_main", access.Edit)
	client.ActingAs(&user).Put(path, nil).AssertValid()
	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "main_branch_id": branch.ID})
}

func TestAccessChangesApplyOnTheNextRequest(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Read})

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"login": {user.Username}, "password": {"password"}}).AssertRedirect("/dashboard")
	browser.Get("/branches").AssertOK()

	tests.GivePage(t, client, role, branchesPage, access.None)
	browser.Get("/branches").AssertForbidden()
}

func TestSyncKeepsTheModesTheSuperAdminChose(t *testing.T) {
	client := tests.New(t)
	tests.SetMode(t, client, branchesPage, access.Super)
	tests.SetMode(t, client, "profile.edit", access.Super)
	tests.Insert(t, client, "pages", db.Values{"route": "gone.index", "title": "Gone", "section": "Old", "mode": "controlled"})

	client.Command("access:sync").AssertSuccessful()
	client.AssertDatabaseHas("pages", db.Values{"route": branchesPage, "mode": "super"})
	client.AssertDatabaseHas("pages", db.Values{"route": "profile.edit", "mode": "always"})
	client.AssertDatabaseHas("pages", db.Values{"route": "branches.store", "mode": "child"})
	client.AssertDatabaseHas("pages", db.Values{"route": "gone.index"})

	client.Command("access:sync --prune").AssertSuccessful()
	client.AssertDatabaseMissing("pages", db.Values{"route": "gone.index"})
}

// A page's own prop replaces a shared one with the same name, which would break
// the header on that page.
func TestNoPageReplacesTheSharedProps(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	superAdmin := tests.SuperAdmin(t, client)

	for _, page := range access.Pages {
		if page.Mode == access.Public {
			continue
		}
		path := client.Route(page.Route)
		client.ActingAs(&superAdmin).Get(path+"?company="+id(company.ID)).
			AssertOK().
			AssertProp("name", "Superstores ERP").
			AssertProp("auth.company.id", company.ID).
			AssertProp("menu.0.label", "Workspace").
			AssertProp("access.page", page.Route).
			AssertPropCount("currentAnnouncements", 0).
			AssertProp("companyTheme", "").
			AssertProp("subscriptionNotice", nil).
			ReloadOnly("allCompanies").
			AssertPropCount("allCompanies", 2)
	}
}
