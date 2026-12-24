package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// manager makes a user who runs users, roles and page access, but holds only
// READ on branches.
func manager(t *testing.T, client *laraveltest.Client, company models.Company) (models.User, models.Role) {
	t.Helper()

	return tests.UserWith(t, client, company, map[string]access.Level{
		access.UsersPage:      access.Full,
		access.RolesPage:      access.Full,
		access.PageAccessPage: access.Full,
		branchesPage:          access.Read,
	})
}

func userForm(user models.User, branches []int64, roles ...int64) url.Values {
	form := url.Values{
		"name":         {user.Name},
		"username":     {user.Username},
		"email":        {user.Email},
		"account_type": {string(user.AccountType)},
	}
	for _, branch := range branches {
		form.Add("branch_ids[]", id(branch))
	}
	for _, role := range roles {
		form.Add("role_ids[]", id(role))
	}

	return form
}

func newUserForm(branch int64, roles ...int64) url.Values {
	return userForm(models.User{
		Name: "Sadia Islam", Username: "sadia", Email: "sadia@example.com", AccountType: models.StandardAccount,
	}, []int64{branch}, roles...)
}

func usersPath(user models.User) string { return "/users/" + id(user.ID) }

func TestACompanyAdminAddsAUserWhoChoosesTheirPassword(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	role := client.Create(factories.Role.For(company))
	emails := mailtest.New(client)

	client.ActingAs(&admin).Get("/users/create").AssertOK().AssertInertia("users/Form")
	client.ActingAs(&admin).Post("/users", newUserForm(*company.MainBranchID, role.ID)).AssertRedirect("/users")

	client.AssertDatabaseHas("users", db.Values{"username": "sadia", "company_id": company.ID, "current_branch_id": *company.MainBranchID})
	client.AssertDatabaseHas("role_user", db.Values{"role_id": role.ID, "company_id": company.ID})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "user.created", "actor_id": admin.ID, "company_id": company.ID})
	emails.AssertQueued[auth.ResetPasswordEmail]()
}

func TestUserFormsAreValidated(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	other := client.Create(factories.User)
	foreignRole := client.Create(factories.Role)

	tests := map[string]struct {
		field  string
		change func(form url.Values)
	}{
		"a username taken in another company": {"username", func(f url.Values) { f.Set("username", other.Username) }},
		"an email taken in another company":   {"email", func(f url.Values) { f.Set("email", other.Email) }},
		"a username that looks like an email": {"username", func(f url.Values) { f.Set("username", "a@b.com") }},
		"no branch":                           {"branch_ids", func(f url.Values) { f.Del("branch_ids[]") }},
		"a branch of another company":         {"branch_ids.0", func(f url.Values) { f.Set("branch_ids[]", id(other.CompanyID)) }},
		"a role of another company":           {"role_ids.0", func(f url.Values) { f.Set("role_ids[]", id(foreignRole.ID)) }},
		"a temporary account without an end":  {"access_until", func(f url.Values) { f.Set("account_type", "temporary") }},
		"an end before the start": {"access_until", func(f url.Values) {
			f.Set("account_type", "temporary")
			f.Set("access_from", "2030-02-02")
			f.Set("access_until", "2030-02-01")
		}},
		"a demo without a length":       {"demo_days", func(f url.Values) { f.Set("account_type", "demo") }},
		"a data period that ends early": {"data_until", func(f url.Values) { f.Set("data_from", "2030-02-02"); f.Set("data_until", "2030-02-01") }},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			form := newUserForm(*company.MainBranchID)
			test.change(form)
			client.ActingAs(&admin).Post("/users", form).AssertInvalid(test.field)
			client.AssertDatabaseMissing("users", db.Values{"name": "Sadia Islam"})
		})
	}
}

func TestUsersOfAnotherCompanyAreNotFound(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	stranger := client.Create(factories.User)
	path := usersPath(stranger)

	client.ActingAs(&admin).Get("/users?company="+id(stranger.CompanyID)).AssertPropCount("users.data", 1).AssertProp("users.data.0.id", admin.ID)
	client.ActingAs(&admin).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&admin).Put(path, userForm(stranger, []int64{*company.MainBranchID})).AssertNotFound()
	client.ActingAs(&admin).Put(path+"/status", url.Values{"status": {"inactive"}}).AssertNotFound()
	client.ActingAs(&admin).Delete(path + "/lock").AssertNotFound()
	client.ActingAs(&admin).Post(path+"/reset-link", nil).AssertNotFound()
	client.ActingAs(&admin).Delete(path + "/sessions").AssertNotFound()
	client.ActingAs(&admin).Delete(path).AssertNotFound()
	client.AssertModelExists(&stranger)
}

func TestTheUserListSearchesFiltersAndSorts(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	role := client.Create(factories.Role.For(company))
	locked := tests.UserIn(client, company, factories.Locked)
	closed := tests.UserIn(client, company, factories.Deactivated)
	tests.GiveRole(t, client, &locked, role)

	for query, want := range map[string]int64{
		"search=" + url.QueryEscape(closed.Email): closed.ID,
		"status=locked":       locked.ID,
		"status=inactive":     closed.ID,
		"role=" + id(role.ID): locked.ID,
	} {
		client.ActingAs(&admin).Get("/users?"+query).AssertPropCount("users.data", 1).AssertProp("users.data.0.id", want)
	}

	names := client.ActingAs(&admin).Get("/users?sort=-name")
	if names.Prop[string]("users.data.0.name") < names.Prop[string]("users.data.2.name") {
		t.Error("the list isn't sorted by name, descending")
	}
	client.ActingAs(&admin).Get("/users?sort=password").AssertOK()
}

func TestNobodyChangesTheirOwnLimits(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	builtIn := tests.BuiltInRole(t, client, company.ID, models.CompanyAdminRole)
	extra := client.Create(factories.Role.For(company))
	branch := client.Create(factories.Branch.For(company))
	main := *company.MainBranchID
	same := func() url.Values { return userForm(admin, []int64{main}, builtIn.ID) }

	limited := same()
	limited.Set("account_type", "temporary")
	limited.Set("access_until", "2099-01-01")
	period := same()
	period.Set("data_from", "2020-01-01")

	for name, form := range map[string]url.Values{
		"roles":         userForm(admin, []int64{main}, builtIn.ID, extra.ID),
		"no roles":      userForm(admin, []int64{main}),
		"branches":      userForm(admin, []int64{main, branch.ID}, builtIn.ID),
		"access period": limited,
		"data period":   period,
	} {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(&admin).Put(usersPath(admin), form).AssertInvalid("action")
		})
	}
	client.ActingAs(&admin).Put(usersPath(admin)+"/status", url.Values{"status": {"suspended"}}).AssertInvalid("action")
	client.ActingAs(&admin).Delete(usersPath(admin)).AssertInvalid("action")
	client.ActingAs(&admin).Post("/roles/"+id(extra.ID)+"/members", url.Values{"user_id": {id(admin.ID)}}).AssertInvalid("action")

	renamed := same()
	renamed.Set("name", "New Name")
	client.ActingAs(&admin).Put(usersPath(admin), renamed).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "name": "New Name", "account_type": "standard", "data_from": nil})
	client.AssertDatabaseCount("role_user", 1)
}

func TestAManagerGivesOnlyAccessTheyHold(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, own := manager(t, client, company)
	builtIn := tests.BuiltInRole(t, client, company.ID, models.CompanyAdminRole)
	stronger := client.Create(factories.Role.For(company))
	tests.GivePage(t, client, stronger, branchesPage, access.Edit)
	weaker := client.Create(factories.Role.For(company))
	tests.GivePage(t, client, weaker, branchesPage, access.Read)
	branch := client.Create(factories.Branch.For(company))
	main := *company.MainBranchID

	client.ActingAs(&boss).Post("/users", newUserForm(main, stronger.ID)).AssertInvalid("action")
	client.ActingAs(&boss).Post("/users", newUserForm(main, builtIn.ID)).AssertInvalid("action")
	client.ActingAs(&boss).Post("/users", newUserForm(branch.ID, weaker.ID)).AssertInvalid("action")
	client.AssertDatabaseMissing("users", db.Values{"username": "sadia"})

	client.ActingAs(&boss).Post("/users", newUserForm(main, weaker.ID, own.ID)).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"username": "sadia"})

	options := client.ActingAs(&boss).Get("/users/create")
	options.AssertPropCount("roles", 2).AssertPropCount("branches", 1)
}

func TestAManagerManagesOnlyUsersWithinTheirAccess(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, _ := manager(t, client, company)
	admin := tests.CompanyAdmin(t, client, company)
	stronger, _ := tests.UserWith(t, client, company, map[string]access.Level{branchesPage: access.Full})
	elsewhere := tests.UserIn(client, company)
	branch := client.Create(factories.Branch.For(company))
	tests.Insert(t, client, "branch_user", db.Values{"company_id": company.ID, "user_id": elsewhere.ID, "branch_id": branch.ID})
	within := tests.UserIn(client, company)
	main := *company.MainBranchID

	for name, target := range map[string]models.User{"a Company Admin": admin, "a stronger role": stronger, "another branch": elsewhere} {
		t.Run(name, func(t *testing.T) {
			path := usersPath(target)
			client.ActingAs(&boss).Get(path+"/edit").AssertOK().AssertProp("account.canManage", false)
			client.ActingAs(&boss).Put(path, userForm(target, []int64{main})).AssertForbidden()
			client.ActingAs(&boss).Put(path+"/status", url.Values{"status": {"inactive"}}).AssertForbidden()
			client.ActingAs(&boss).Post(path+"/reset-link", nil).AssertForbidden()
			client.ActingAs(&boss).Delete(path + "/sessions").AssertForbidden()
			client.ActingAs(&boss).Delete(path).AssertForbidden()
			client.AssertDatabaseHas("users", db.Values{"id": target.ID, "status": "active", "session_version": target.SessionVersion})
		})
	}

	client.ActingAs(&boss).Get(usersPath(within)+"/edit").AssertProp("account.canManage", true)
	client.ActingAs(&boss).Put(usersPath(within)+"/status", url.Values{"status": {"inactive"}}).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": within.ID, "status": "inactive"})
}

func TestADataPeriodCannotBeWidenedForOthers(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	from, _ := date.Parse("2026-01-01")
	admin.DataFrom = &from
	if _, err := db.Table("users").WhereEq("id", admin.ID).Update(client.Context(), db.Values{"data_from": from}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/users", newUserForm(*company.MainBranchID)).AssertInvalid("action")
	form := newUserForm(*company.MainBranchID)
	form.Set("data_from", "2026-02-01")
	client.ActingAs(&admin).Post("/users", form).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"username": "sadia", "data_from": "2026-02-01"})
}

func TestTheLastSuperAdminIsProtected(t *testing.T) {
	client := tests.New(t)
	last := tests.SuperAdmin(t, client)
	system := client.Find[models.Company](last.CompanyID)
	role := tests.BuiltInRole(t, client, system.ID, models.SuperAdminRole)
	until := system.Today(client.Context()).AddDays(5)
	acting := client.Create(factories.User.For(system).State(factories.Temporary(nil, &until)))
	tests.GiveRole(t, client, &acting, role)
	main := *system.MainBranchID
	path := usersPath(last)

	limited := userForm(last, []int64{main}, role.ID)
	limited.Set("account_type", "temporary")
	limited.Set("access_until", "2099-01-01")

	client.ActingAs(&acting).Put(path, limited).AssertInvalid("action")
	client.ActingAs(&acting).Put(path, userForm(last, []int64{main})).AssertInvalid("action")
	client.ActingAs(&acting).Put(path+"/status", url.Values{"status": {"inactive"}}).AssertInvalid("action")
	client.ActingAs(&acting).Delete("/roles/" + id(role.ID) + "/members/" + id(last.ID)).AssertInvalid("action")
	client.ActingAs(&acting).Delete(path).AssertInvalid("action")
	client.AssertDatabaseHas("users", db.Values{"id": last.ID, "status": "active", "account_type": "standard"})
	client.AssertDatabaseHas("role_user", db.Values{"user_id": last.ID, "role_id": role.ID})
	client.AssertDatabaseMissing("audit_entries", db.Values{"subject_id": last.ID})

	second := tests.SuperAdmin(t, client)
	client.ActingAs(&second).Put(path+"/status", url.Values{"status": {"inactive"}}).AssertValid()
}

func TestClosingAnAccountEndsItsSessions(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)

	for name, end := range map[string]func(path string){
		"deactivate": func(path string) {
			client.ActingAs(&admin).Put(path+"/status", url.Values{"status": {"inactive"}}).AssertValid()
			client.ActingAs(&admin).Put(path+"/status", url.Values{"status": {"active"}}).AssertValid()
		},
		"sign out": func(path string) { client.ActingAs(&admin).Delete(path + "/sessions").AssertValid() },
		"delete":   func(path string) { client.ActingAs(&admin).Delete(path).AssertValid() },
	} {
		t.Run(name, func(t *testing.T) {
			user := tests.UserIn(client, company)
			browser := client.NewBrowser()
			browser.Post("/login", url.Values{"login": {user.Username}, "password": {"password"}})
			browser.Get("/dashboard").AssertOK()

			end(usersPath(user))

			browser.Get("/dashboard").AssertRedirect("/login")
		})
	}
}

func TestAnAdminUnlocksAnAccountAndSendsALink(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	locked := tests.UserIn(client, company, factories.Locked)
	closed := tests.UserIn(client, company, factories.Deactivated)
	emails := mailtest.New(client)

	client.ActingAs(&admin).Delete(usersPath(locked) + "/lock").AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": locked.ID, "locked_until": nil, "failed_sign_ins": 0})

	client.ActingAs(&admin).Post(usersPath(closed)+"/reset-link", nil).AssertInvalid("action")
	emails.AssertNothingSent()
	client.ActingAs(&admin).Post(usersPath(locked)+"/reset-link", nil).AssertValid()
	emails.AssertQueued[auth.ResetPasswordEmail]()
	for _, action := range []string{"user.unlocked", "user.reset_link_sent"} {
		client.AssertDatabaseHas("audit_entries", db.Values{"action": action, "subject_id": locked.ID, "actor_id": admin.ID})
	}
}

func TestADemoGivenToAnExistingUserStartsWithTheirNextSignIn(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	user := tests.UserIn(client, company)
	long := client.Now().AddDate(-1, 0, 0)
	if _, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), db.Values{"first_signed_in_at": long}); err != nil {
		t.Fatal(err)
	}

	form := userForm(user, []int64{*company.MainBranchID})
	form.Set("account_type", "demo")
	form.Set("demo_days", "7")
	client.ActingAs(&admin).Put(usersPath(user), form).AssertValid()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "demo_days": 7, "first_signed_in_at": nil})
	client.NewBrowser().Post("/login", url.Values{"login": {user.Username}, "password": {"password"}}).AssertRedirect("/dashboard")
}

func TestHiddenRolesAreNeitherShownNorChanged(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	boss, own := manager(t, client, company)
	user, role := tests.UserWith(t, client, company, nil)
	tests.Restrict(t, client, company, access.UsersPage, "membership", access.Hidden)

	client.ActingAs(&boss).Get("/users").AssertPropMissing("users.data.0.roles").AssertPropMissing("users.data.0.branches").AssertPropCount("roles", 0)
	client.ActingAs(&boss).Get(usersPath(user)+"/edit").
		AssertPropMissing("values.role_ids").
		AssertPropMissing("values.branch_ids").
		AssertPropCount("roles", 0).
		AssertDontSee(role.Name)

	client.ActingAs(&boss).Put(usersPath(user), userForm(user, nil, own.ID)).AssertValid()
	client.AssertDatabaseHas("role_user", db.Values{"user_id": user.ID, "role_id": role.ID})
	client.AssertDatabaseMissing("role_user", db.Values{"user_id": user.ID, "role_id": own.ID})
	client.ActingAs(&boss).Post("/roles/"+id(own.ID)+"/members", url.Values{"user_id": {id(user.ID)}}).AssertStatus(http.StatusForbidden)
}
