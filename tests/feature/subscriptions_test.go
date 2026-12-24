package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/database/factories"
	"app/models"
	"app/subscription"
	"app/tests"
)

func billed(client *laraveltest.Client, trialEnds *date.Date) models.Company {
	return client.Create(factories.Company, func(company *models.Company) {
		company.BillingEnabled = new(true)
		company.TrialEndsOn = trialEnds
	})
}

func subscriptionPath(company models.Company) string { return "/subscriptions/" + id(company.ID) }

func paymentForm(starts, ends date.Date) url.Values {
	return url.Values{
		"plan": {"Standard"}, "amount": {"1500.50"}, "starts_on": {starts.String()}, "ends_on": {ends.String()},
	}
}

func stateOf(t *testing.T, client *laraveltest.Client, company models.Company) subscription.State {
	t.Helper()

	state, err := subscription.Of(client.Context(), company)
	if err != nil {
		t.Fatal(err)
	}

	return state
}

// issueToken records a payment that waits for a token, the way the page does it.
func issueToken(t *testing.T, client *laraveltest.Client, superAdmin models.User, company models.Company) (string, models.SubscriptionPayment) {
	t.Helper()

	today := company.Today(client.Context())
	form := paymentForm(today, today.AddDays(29))
	form.Set("with_token", "true")
	token := client.ActingAs(&superAdmin).Post(subscriptionPath(company)+"/payments", form).AssertValid().Flash[string]("token")
	payment, err := model.Query[models.SubscriptionPayment]().WhereEq("company_id", company.ID).Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return token, payment
}

func TestALapsedCompanyIsReadOnlyButNotLockedOut(t *testing.T) {
	client := tests.New(t)
	company := billed(client, new(date.Today(client.Context()).AddDays(-3)))
	admin := tests.CompanyAdmin(t, client, company)
	cashier := tests.UserIn(client, company)
	superAdmin := tests.SuperAdmin(t, client)

	for _, path := range []string{"/users", "/roles", "/branches", "/audit-history", "/subscription"} {
		client.ActingAs(&admin).Get(path).AssertOK()
	}
	client.ActingAs(&admin).Get("/branches").
		AssertProp("access.level", "read").
		AssertProp("subscriptionNotice.kind", "lapsed").
		AssertProp("subscriptionNotice.canRenew", true)
	client.ActingAs(&cashier).Get("/dashboard").
		AssertProp("subscriptionNotice.kind", "lapsed").
		AssertProp("subscriptionNotice.canRenew", false)

	client.ActingAs(&admin).Post("/branches", branchForm("New", "NEW")).AssertForbidden()
	client.ActingAs(&admin).Put("/branches/"+id(*company.MainBranchID), branchForm("Renamed", "MAIN")).AssertForbidden()
	client.ActingAs(&admin).Delete(usersPath(cashier)).AssertForbidden()
	client.ActingAs(&admin).Delete("/company-sessions").AssertForbidden()

	client.ActingAs(&cashier).Put("/profile/theme", url.Values{"mode": {"dark"}}).AssertValid()
	client.ActingAs(&admin).Post("/subscription/token", url.Values{"token": {"WRONG"}}).AssertInvalid("token")
	client.ActingAs(&cashier).Post("/logout", nil).AssertRedirect("/login")

	client.ActingAs(&superAdmin).Post("/branches?company="+id(company.ID), branchForm("New", "NEW")).AssertValid()
	client.AssertDatabaseHas("branches", db.Values{"company_id": company.ID, "code": "NEW"})
}

func TestAPaymentCountsImmediately(t *testing.T) {
	client := tests.New(t)
	company := billed(client, nil)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)
	today := company.Today(client.Context())
	client.ActingAs(&admin).Post("/branches", branchForm("New", "NEW")).AssertForbidden()

	client.ActingAs(&superAdmin).Post(subscriptionPath(company)+"/payments", paymentForm(today, today.AddDays(29))).
		AssertValid()

	client.ActingAs(&admin).Post("/branches", branchForm("New", "NEW")).AssertValid()
	client.ActingAs(&admin).Get("/subscription").
		AssertProp("state.kind", "paid").
		AssertProp("state.plan", "Standard").
		AssertPropCount("payments.data", 1)
	client.AssertDatabaseHas("subscription_payments", db.Values{"company_id": company.ID, "amount": "1500.50", "status": "active"})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "payment.recorded", "company_id": company.ID, "actor_id": superAdmin.ID})

	payment, err := model.Query[models.SubscriptionPayment]().WhereEq("company_id", company.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&superAdmin).Delete(subscriptionPath(company) + "/payments/" + id(payment.ID)).AssertValid()
	client.ActingAs(&admin).Post("/branches", branchForm("Another", "ANO")).AssertForbidden()
	client.ActingAs(&admin).Get("/subscription").AssertProp("payments.data.0.status", "void")
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "payment.voided", "company_id": company.ID})
}

func TestPaymentsAreValidated(t *testing.T) {
	client := tests.New(t)
	company, other := billed(client, nil), billed(client, nil)
	superAdmin := tests.SuperAdmin(t, client)
	today := company.Today(client.Context())
	_, payment := issueToken(t, client, superAdmin, company)

	client.ActingAs(&superAdmin).Post(subscriptionPath(company)+"/payments", url.Values{}).
		AssertInvalid("plan", "amount", "starts_on", "ends_on")
	backwards := paymentForm(today, today.AddDays(-1))
	backwards.Set("amount", "-5")
	client.ActingAs(&superAdmin).Post(subscriptionPath(company)+"/payments", backwards).AssertInvalid("amount", "ends_on")

	elsewhere := subscriptionPath(other) + "/payments/" + id(payment.ID)
	client.ActingAs(&superAdmin).Delete(elsewhere).AssertNotFound()
	client.ActingAs(&superAdmin).Post(elsewhere+"/token", nil).AssertNotFound()
	client.AssertDatabaseHas("subscription_payments", db.Values{"id": payment.ID, "status": "pending", "token_hash": *payment.TokenHash})
}

func TestTheStateFollowsTheDaysThatAreCovered(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 3, 10, 6, 0, 0, 0, time.UTC))
	today := date.Of(client.Now())

	type paid struct {
		from, until int
		status      models.PaymentStatus
	}
	cases := map[string]struct {
		trial    *int
		payments []paid
		kind     subscription.Kind
		ends     *int
	}{
		"nothing at all":               {kind: subscription.Lapsed},
		"trial until today":            {trial: new(0), kind: subscription.Trial, ends: new(0)},
		"trial until yesterday":        {trial: new(-1), kind: subscription.Lapsed, ends: new(-1)},
		"paid":                         {payments: []paid{{-5, 20, models.ActivePayment}}, kind: subscription.Paid, ends: new(20)},
		"two periods in a row":         {payments: []paid{{-5, 20, models.ActivePayment}, {21, 50, models.ActivePayment}}, kind: subscription.Paid, ends: new(50)},
		"a gap between periods":        {payments: []paid{{-5, 20, models.ActivePayment}, {22, 50, models.ActivePayment}}, kind: subscription.Paid, ends: new(20)},
		"trial, then a payment":        {trial: new(3), payments: []paid{{4, 33, models.ActivePayment}}, kind: subscription.Trial, ends: new(33)},
		"a payment that starts later":  {payments: []paid{{1, 30, models.ActivePayment}}, kind: subscription.Lapsed},
		"a payment that is over":       {trial: new(-60), payments: []paid{{-30, -1, models.ActivePayment}}, kind: subscription.Lapsed, ends: new(-1)},
		"a payment waiting for a code": {payments: []paid{{-5, 20, models.PendingPayment}}, kind: subscription.Lapsed},
		"a void payment":               {payments: []paid{{-5, 20, models.VoidPayment}}, kind: subscription.Lapsed},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			var trial *date.Date
			if test.trial != nil {
				trial = new(today.AddDays(*test.trial))
			}
			company := billed(client, trial)
			for _, payment := range test.payments {
				tests.Insert(t, client, "subscription_payments", db.Values{
					"company_id": company.ID, "plan": "Standard", "amount": 10, "status": payment.status,
					"starts_on": today.AddDays(payment.from), "ends_on": today.AddDays(payment.until),
					"created_at": client.Now(), "updated_at": client.Now(),
				})
			}

			state := stateOf(t, client, company)
			if state.Kind != test.kind {
				t.Errorf("the state is %s, not %s", state.Kind, test.kind)
			}
			if test.ends == nil {
				if state.EndsOn != nil {
					t.Errorf("it ends on %s, but was never covered", state.EndsOn)
				}
			} else if state.EndsOn == nil || *state.EndsOn != today.AddDays(*test.ends) {
				t.Errorf("it ends on %v, not %s", state.EndsOn, today.AddDays(*test.ends))
			}
		})
	}
}

func TestATrialEndsAtMidnightWhereTheCompanyIs(t *testing.T) {
	client := tests.New(t)
	last, err := date.Parse("2026-03-10")
	if err != nil {
		t.Fatal(err)
	}
	company := billed(client, &last)

	// Dhaka is six hours ahead, so its next day starts at 18:00 UTC.
	client.TravelTo(time.Date(2026, 3, 10, 17, 59, 0, 0, time.UTC))
	if state := stateOf(t, client, company); state.Kind != subscription.Trial {
		t.Errorf("before midnight the state is %s", state.Kind)
	}
	client.TravelTo(time.Date(2026, 3, 10, 18, 1, 0, 0, time.UTC))
	if state := stateOf(t, client, company); state.Kind != subscription.Lapsed {
		t.Errorf("after midnight the state is %s", state.Kind)
	}
}

func TestATokenIsShownOnceAndStoredAsAHash(t *testing.T) {
	client := tests.New(t)
	company := billed(client, nil)
	superAdmin := tests.SuperAdmin(t, client)
	today := company.Today(client.Context())
	form := paymentForm(today, today.AddDays(29))
	form.Set("with_token", "true")

	browser := signIn(client, superAdmin.Username, "password")
	var kept string
	browser.WithoutRedirects().Post(subscriptionPath(company)+"/payments", form).
		AssertRedirect(subscriptionPath(company)+"/edit").
		AssertSessionWhere("payment_token", func(value string) bool {
			kept = value

			return value != ""
		})
	page := browser.Get(subscriptionPath(company) + "/edit")
	token := page.Flash[string]("token")
	plain := strings.ReplaceAll(token, "-", "")

	if len(plain) != 26 {
		t.Errorf("the token has %d letters, not the 26 that 128 bits need", len(plain))
	}
	if strings.Contains(kept, token) || strings.Contains(kept, plain) {
		t.Error("the session holds the readable token")
	}
	page.AssertSessionMissing("payment_token").AssertPropMissing("token")
	browser.Get(subscriptionPath(company) + "/edit").AssertDontSee(token).AssertFlashMissing("token")

	for table, columns := range map[string]string{
		"subscription_payments": "concat_ws(' ', plan, note, token_hash)",
		"audit_entries":         "concat_ws(' ', subject_name, changes)",
	} {
		rows, err := db.Table(table).Pluck[string](client.Context(), "id")
		if err != nil || len(rows) == 0 {
			t.Fatalf("%s has %d rows: %v", table, len(rows), err)
		}
		found, err := db.Table(table).
			WhereRaw(columns+" like ? or "+columns+" like ?", "%"+token+"%", "%"+plain+"%").
			Exists(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if found {
			t.Errorf("%s holds the readable token", table)
		}
	}
}

func TestATokenWorksOnceAndOnlyForItsCompany(t *testing.T) {
	client := tests.New(t)
	company, other := billed(client, nil), billed(client, nil)
	admin, stranger := tests.CompanyAdmin(t, client, company), tests.CompanyAdmin(t, client, other)
	superAdmin := tests.SuperAdmin(t, client)
	token, payment := issueToken(t, client, superAdmin, company)
	enter := func(token string) url.Values { return url.Values{"token": {token}} }

	client.ActingAs(&admin).Post("/branches", branchForm("New", "NEW")).AssertForbidden()
	client.ActingAs(&stranger).Post("/subscription/token?company="+id(company.ID), enter(token)).AssertInvalid("token")
	client.AssertDatabaseHas("subscription_payments", db.Values{"id": payment.ID, "status": "pending"})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "payment.token_refused", "company_id": other.ID, "actor_id": stranger.ID})

	client.ActingAs(&admin).Post("/subscription/token", enter(strings.ToLower(strings.ReplaceAll(token, "-", " ")))).AssertValid()
	client.AssertDatabaseHas("subscription_payments", db.Values{"id": payment.ID, "status": "active", "token_hash": nil})
	client.ActingAs(&admin).Post("/branches", branchForm("New", "NEW")).AssertValid()

	client.ActingAs(&admin).Post("/subscription/token", enter(token)).AssertInvalid("token")
}

func TestAReplacedOrVoidTokenStopsWorking(t *testing.T) {
	client := tests.New(t)
	company := billed(client, nil)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)
	first, payment := issueToken(t, client, superAdmin, company)
	path := subscriptionPath(company) + "/payments/" + id(payment.ID)

	second := client.ActingAs(&superAdmin).Post(path+"/token", nil).AssertValid().Flash[string]("token")
	if first == second {
		t.Fatal("the new token is the same as the old one")
	}
	client.ActingAs(&admin).Post("/subscription/token", url.Values{"token": {first}}).AssertInvalid("token")

	client.ActingAs(&superAdmin).Delete(path).AssertValid()
	client.ActingAs(&admin).Post("/subscription/token", url.Values{"token": {second}}).AssertInvalid("token")
	client.ActingAs(&superAdmin).Post(path+"/token", nil).AssertInvalid("action")
}

func TestEnteringTokensIsRateLimited(t *testing.T) {
	client := tests.New(t)
	company := billed(client, nil)
	admin := tests.CompanyAdmin(t, client, company)

	for range 5 {
		client.ActingAs(&admin).Post("/subscription/token", url.Values{"token": {"GUESS"}}).AssertInvalid("token")
	}
	client.ActingAs(&admin).Post("/subscription/token", url.Values{"token": {"GUESS"}}).AssertTooManyRequests()
}

func TestOnlyThoseWhoCanRenewAreWarnedBeforeTheEnd(t *testing.T) {
	client := tests.New(t)
	today := date.TodayIn(client.Context(), models.Company{Timezone: "Asia/Dhaka"}.Location())
	soon, later := billed(client, new(today.AddDays(7))), billed(client, new(today.AddDays(8)))
	admin := tests.CompanyAdmin(t, client, soon)
	cashier := tests.UserIn(client, soon)
	unworried := tests.CompanyAdmin(t, client, later)

	client.ActingAs(&admin).Get("/dashboard").
		AssertProp("subscriptionNotice.kind", "trial").
		AssertProp("subscriptionNotice.daysLeft", 7)
	client.ActingAs(&cashier).Get("/dashboard").AssertProp("subscriptionNotice", nil)
	client.ActingAs(&unworried).Get("/dashboard").AssertProp("subscriptionNotice", nil)
}

func TestSubscriptionsAreFilteredByState(t *testing.T) {
	client := tests.New(t)
	today := date.TodayIn(client.Context(), models.Company{Timezone: "Asia/Dhaka"}.Location())
	lapsed, trial := billed(client, nil), billed(client, new(today.AddDays(40)))
	ending, free := billed(client, new(today.AddDays(2))), client.Create(factories.Company)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&superAdmin).Get("/subscriptions").AssertPropCount("companies.data", 4)
	for state, want := range map[string][]models.Company{
		"lapsed": {lapsed}, "ending": {ending}, "trial": {trial, ending}, "free": {free}, "paid": {},
	} {
		response := client.ActingAs(&superAdmin).Get("/subscriptions?state="+state).AssertPropCount("companies.data", len(want))
		for _, company := range want {
			response.AssertSee(`"id":` + id(company.ID))
		}
	}
}

func TestBillingIsSwitchedOnAndOff(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	superAdmin := tests.SuperAdmin(t, client)
	browser := signIn(client, admin.Username, "password")

	client.ActingAs(&superAdmin).Put(subscriptionPath(company), url.Values{"enabled": {"true"}}).AssertValid()
	browser.Post("/branches", branchForm("New", "NEW")).AssertForbidden()
	client.ActingAs(&superAdmin).Put(subscriptionPath(company), url.Values{"enabled": {"false"}}).AssertValid()
	browser.Post("/branches", branchForm("New", "NEW")).AssertValid()
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "subscription.updated", "company_id": company.ID})

	system, err := models.SystemCompany(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&superAdmin).Put(subscriptionPath(system), url.Values{"enabled": {"true"}}).AssertInvalid("action")
	if _, _, err := actions.RecordPayment(client.Context(), &system, actions.PaymentInput{Plan: "None", Amount: numeric.FromInt(1)}); err == nil {
		t.Error("the system company was billed")
	}
}

func TestACompanySeesOnlyItsOwnSubscription(t *testing.T) {
	client := tests.New(t)
	company, other := billed(client, nil), billed(client, nil)
	admin := tests.CompanyAdmin(t, client, company)
	reader, _ := tests.UserWith(t, client, company, levels{access.SubscriptionPage: access.Read})
	cashier := tests.UserIn(client, company)
	superAdmin := tests.SuperAdmin(t, client)
	issueToken(t, client, superAdmin, other)

	client.ActingAs(&admin).Get("/subscription?company="+id(other.ID)).
		AssertProp("company.name", company.Name).
		AssertPropCount("payments.data", 0)
	client.ActingAs(&reader).Get("/subscription").AssertOK()
	client.ActingAs(&reader).Post("/subscription/token", url.Values{"token": {"GUESS"}}).AssertForbidden()
	client.ActingAs(&cashier).Get("/subscription").AssertForbidden()
	client.ActingAs(&superAdmin).Get("/subscription?company="+id(other.ID)).AssertPropCount("payments.data", 1)
}
