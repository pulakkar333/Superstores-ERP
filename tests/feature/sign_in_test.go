package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func signIn(client *laraveltest.Client, login, password string) *laraveltest.Client {
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"login": {login}, "password": {password}})

	return browser
}

func TestUsersSignInWithUsernameOrEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, login := range []string{user.Username, user.Email} {
		client.NewBrowser().
			Post("/login", url.Values{"login": {login}, "password": {"password"}}).
			AssertRedirect("/dashboard").
			AssertAuthenticatedAs(&user)
	}

	client.AssertDatabaseHas("audit_entries", db.Values{
		"action":     "session.signed_in",
		"company_id": user.CompanyID,
		"actor_id":   user.ID,
		"ip_address": "192.0.2.1",
	})
}

func TestWrongPasswordsAreRecordedAndLockTheAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.NewBrowser().
			Post("/login", url.Values{"login": {user.Username}, "password": {"wrong"}}).
			AssertInvalid("login")
	}

	client.AssertDatabaseHas("audit_entries", db.Values{"action": "session.failed", "subject_id": user.ID})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "user.locked", "subject_id": user.ID})
	signIn(client, user.Username, "password").Get("/dashboard").AssertRedirect("/login")

	client.Travel(16 * time.Minute)
	signIn(client, user.Username, "password").Get("/dashboard").AssertOK()

	client.Refresh(&user)
	if user.FailedSignIns != 0 || user.LockedUntil != nil {
		t.Errorf("signing in left %d failures and a lock until %v", user.FailedSignIns, user.LockedUntil)
	}
}

func TestAFailedSignInForAnUnknownAccountHidesWhatWasTyped(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"login": {"my-secret-password"}, "password": {"x"}}).AssertInvalid("login")

	client.AssertDatabaseHas("audit_entries", db.Values{
		"action":       "session.failed",
		"subject_name": "Unknown account (my…)",
		"company_id":   nil,
	})
}

func TestAccountsThatMayNotBeUsedCannotSignIn(t *testing.T) {
	client := tests.New(t)
	today := date.Today(client.Context())
	company := client.Create(factories.Company)
	closed := client.Create(factories.Company, func(c *models.Company) { c.Status = models.Inactive })

	blocked := map[string]models.User{
		"deactivated":         tests.UserIn(client, company, factories.Deactivated),
		"not started yet":     tests.UserIn(client, company, factories.Temporary(new(today.AddDays(3)), nil)),
		"ended":               tests.UserIn(client, company, factories.Temporary(nil, new(today.AddDays(-3)))),
		"company deactivated": tests.UserIn(client, closed),
	}

	for name, user := range blocked {
		client.NewBrowser().
			Post("/login", url.Values{"login": {user.Username}, "password": {"password"}}).
			AssertInvalid("login").
			AssertGuest()
		if t.Failed() {
			t.Fatalf("%s user signed in", name)
		}
	}

	current := tests.UserIn(client, company, factories.Temporary(new(today.AddDays(-1)), new(today.AddDays(1))))
	signIn(client, current.Username, "password").Get("/dashboard").AssertOK()
}

func TestADemoRunsFromTheFirstSignIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Demo(7)))

	client.Travel(30 * 24 * time.Hour)
	browser := signIn(client, user.Username, "password")
	browser.Get("/dashboard").AssertOK()

	client.Travel(8 * 24 * time.Hour)
	signIn(client, user.Username, "password").Get("/dashboard").AssertRedirect("/login")
}

func TestLosingAccessEndsOpenSessionsOnTheNextRequest(t *testing.T) {
	client := tests.New(t)
	changes := map[string]db.Values{
		"deactivated":  {"status": models.Inactive},
		"suspended":    {"status": models.Suspended},
		"signed out":   {"session_version": 2},
		"access ended": {"account_type": models.TemporaryAccount, "access_until": "2020-01-01"},
	}

	for name, change := range changes {
		user := client.Create(factories.User)
		browser := signIn(client, user.Username, "password")
		browser.Get("/dashboard").AssertOK()

		if _, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), change); err != nil {
			t.Fatal(err)
		}

		browser.Get("/dashboard").AssertRedirect("/login")
		if t.Failed() {
			t.Fatalf("a %s user kept their session", name)
		}
	}
}

func TestDeactivatingACompanyEndsItsSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := signIn(client, user.Username, "password")
	browser.Get("/dashboard").AssertOK()

	if _, err := db.Table("companies").WhereEq("id", user.CompanyID).
		Update(client.Context(), db.Values{"status": models.Inactive}); err != nil {
		t.Fatal(err)
	}

	browser.Get("/dashboard").AssertRedirect("/login")
}

func TestSigningOutIsAudited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := signIn(client, user.Username, "password")

	browser.Post("/logout", nil).AssertRedirect("/login").AssertGuest()

	client.AssertDatabaseHas("audit_entries", db.Values{"action": "session.signed_out", "actor_id": user.ID})
}

func TestGuestsAreSentToSignIn(t *testing.T) {
	client := tests.New(t)

	for _, page := range []string{"/dashboard", "/profile"} {
		client.Get(page).AssertRedirect("/login")
	}
}

func TestTheSuperAdminCommandAsksForAPassword(t *testing.T) {
	client := tests.New(t)

	client.Command("superadmin:create",
		laraveltest.Answer("Full name", "Ayesha Khan"),
		laraveltest.Answer("Username", "ayesha"),
		laraveltest.Answer("Email address", "ayesha@example.com"),
		laraveltest.Answer("Password", "a-long-password"),
		laraveltest.Answer("Repeat the password", "a-long-password"),
	).AssertSuccessful()

	signIn(client, "ayesha", "a-long-password").
		Get("/dashboard").
		AssertOK().
		AssertProp("auth.isSuperAdmin", true)
}

func TestTheSuperAdminCommandRefusesWeakOrMismatchedPasswords(t *testing.T) {
	client := tests.New(t)

	for _, passwords := range [][2]string{{"short", "short"}, {"a-long-password", "another-password"}} {
		client.Command("superadmin:create",
			laraveltest.Answer("Full name", "Ayesha Khan"),
			laraveltest.Answer("Username", "ayesha"),
			laraveltest.Answer("Email address", "ayesha@example.com"),
			laraveltest.Answer("Password", passwords[0]),
			laraveltest.Answer("Repeat the password", passwords[1]),
		).AssertFailed()
	}

	client.AssertDatabaseMissing("users", db.Values{"username": "ayesha"})
}

func TestTheDemoSeederRunsOnlyLocally(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Command("db:seed --force").AssertFailed()

	client.AssertDatabaseMissing("users", db.Values{"username": "superadmin"})
}

func TestTheDemoSeederCreatesTwoCompanies(t *testing.T) {
	client := tests.New(t)
	client.Seed("demo")

	for _, login := range []string{"superadmin", "greenbasket.admin", "dailyneeds.admin", "gb.cashier", "dn.auditor"} {
		signIn(client, login, "password").Get("/dashboard").AssertOK()
	}
}

func TestResettingAPasswordLiftsALockAndIsAudited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Locked))

	if err := actions.RecordFailedSignIn(client.Context(), user.Username); err != nil {
		t.Fatal(err)
	}
	signIn(client, user.Username, "password").Get("/dashboard").AssertRedirect("/login")

	token := resetToken(t, client, user)
	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"my-new-password"},
		"password_confirmation": {"my-new-password"},
	}).AssertRedirect("/login")

	client.AssertDatabaseHas("audit_entries", db.Values{"action": "user.password_reset", "subject_id": user.ID})
	signIn(client, user.Username, "my-new-password").Get("/dashboard").AssertOK()
}
