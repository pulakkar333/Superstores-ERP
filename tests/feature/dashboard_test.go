package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheDashboardShowsWhoIsOnlineInTheCompany(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	admin, cashier := tests.CompanyAdmin(t, client, company), tests.UserIn(client, company)
	away, stranger := tests.UserIn(client, company), tests.UserIn(client, other)
	superAdmin := tests.SuperAdmin(t, client)

	signIn(client, away.Username, "password").Get("/dashboard").AssertOK()
	client.Travel(6 * time.Minute)
	signIn(client, cashier.Username, "password").Get("/dashboard").AssertOK()
	signIn(client, stranger.Username, "password").Get("/dashboard").AssertOK()

	client.ActingAs(&admin).Get("/dashboard").
		AssertPropCount("online.data", 2).
		AssertProp("people.online", 2).
		AssertProp("people.active", 3).
		AssertSee(cashier.Username).
		AssertDontSee(away.Username).
		AssertDontSee(stranger.Username)
	client.ActingAs(&admin).Get("/dashboard?search="+cashier.Username+"&company="+id(other.ID)).
		AssertPropCount("online.data", 1).
		AssertProp("online.data.0.id", cashier.ID)
	client.ActingAs(&superAdmin).Get("/dashboard").AssertSee(stranger.Username).AssertSee(cashier.Username)
	client.ActingAs(&superAdmin).Get("/dashboard?company="+id(other.ID)).AssertPropCount("online.data", 1)
}

func TestTheDashboardFollowsAccessToUsers(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	cashier := tests.UserIn(client, company)
	reader, _ := tests.UserWith(t, client, company, levels{access.UsersPage: access.Read})

	client.ActingAs(&cashier).Get("/dashboard").
		AssertPropMissing("online").
		AssertPropMissing("people").
		AssertPropMissing("subscription").
		AssertPropMissing("companyStates")

	client.ActingAs(&reader).Get("/dashboard").
		AssertProp("can.suspend", false).
		AssertProp("can.signOut", false).
		AssertProp("can.signOutEveryone", false)
	tests.Restrict(t, client, company, access.UsersPage, "branches", access.Hidden)
	client.ActingAs(&reader).Get("/dashboard").AssertPropCount("online.data", 2).AssertPropMissing("online.data.0.branches")
}

func TestTheDashboardListsSubscriptionsThatNeedAttention(t *testing.T) {
	client := tests.New(t)
	today := date.TodayIn(client.Context(), models.Company{Timezone: "Asia/Dhaka"}.Location())
	ending, lapsed := billed(client, new(today.AddDays(3))), billed(client, nil)
	billed(client, new(today.AddDays(90)))
	admin := tests.CompanyAdmin(t, client, ending)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&superAdmin).Get("/dashboard").
		AssertProp("companyStates.companies", 3).
		AssertProp("companyStates.lapsed", 1).
		AssertProp("companyStates.ending", 1).
		AssertPropCount("companyStates.urgent", 2).
		AssertProp("companyStates.urgent.0.id", lapsed.ID).
		AssertProp("companyStates.urgent.1.id", ending.ID)
	client.ActingAs(&admin).Get("/dashboard").
		AssertPropMissing("companyStates").
		AssertProp("subscription.kind", "trial")
}

func TestEveryoneInACompanyIsSignedOut(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	admin, cashier := tests.CompanyAdmin(t, client, company), tests.UserIn(client, company)
	manager, _ := tests.UserWith(t, client, company, levels{access.UsersPage: access.Full})
	stranger := tests.UserIn(client, other)
	superAdmin := tests.SuperAdmin(t, client)

	boss, till, outside := signIn(client, admin.Username, "password"), signIn(client, cashier.Username, "password"), signIn(client, stranger.Username, "password")
	client.ActingAs(&manager).Delete("/company-sessions").AssertForbidden()
	till.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	boss.Delete("/company-sessions?company=" + id(other.ID)).AssertValid()

	till.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
	boss.Get("/dashboard").AssertInertia("Dashboard").AssertProp("people.online", 1)
	outside.Get("/dashboard").AssertInertia("Dashboard")
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.signed_out", "company_id": company.ID, "actor_id": admin.ID})
	client.AssertDatabaseMissing("audit_entries", db.Values{"action": "company.signed_out", "company_id": other.ID})

	client.ActingAs(&superAdmin).Delete("/company-sessions").AssertInvalid("action")
	outside.Get("/dashboard").AssertInertia("Dashboard")
	client.ActingAs(&superAdmin).Delete("/company-sessions?company=" + id(other.ID)).AssertValid()
	outside.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
}
