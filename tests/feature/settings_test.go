package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func settingsForm() url.Values {
	return url.Values{
		"password_length": {"12"}, "lockout_attempts": {"3"}, "lockout_minutes": {"30"},
		"trial_days": {"0"}, "warning_days": {"0"},
	}
}

func TestSettingsStayWithinTheirLimits(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&superAdmin).Put("/settings", url.Values{}).
		AssertInvalid("password_length", "lockout_attempts", "lockout_minutes", "trial_days", "warning_days")
	for _, limits := range []url.Values{
		{"password_length": {"7"}, "lockout_attempts": {"2"}, "lockout_minutes": {"0"}, "trial_days": {"-1"}, "warning_days": {"-1"}},
		{"password_length": {"65"}, "lockout_attempts": {"21"}, "lockout_minutes": {"1441"}, "trial_days": {"366"}, "warning_days": {"61"}},
	} {
		client.ActingAs(&superAdmin).Put("/settings", limits).
			AssertInvalid("password_length", "lockout_attempts", "lockout_minutes", "trial_days", "warning_days")
	}
	client.AssertDatabaseMissing("audit_entries", db.Values{"action": "settings.updated"})
}

func TestSettingsApplyFromTheNextRequest(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	superAdmin := tests.SuperAdmin(t, client)
	user := client.Create(factories.User)
	change := func(password string) url.Values {
		return url.Values{"current_password": {"password"}, "password": {password}, "password_confirmation": {password}}
	}

	client.ActingAs(&superAdmin).Put("/settings", settingsForm()).AssertValid()

	client.ActingAs(&superAdmin).Get("/settings").AssertProp("values.password_length", 12).AssertProp("values.trial_days", 0)
	client.ActingAs(&superAdmin).Get("/companies/create").AssertProp("trialDays", 0)
	client.ActingAs(&user).Put("/profile/password", change("elevenchars")).AssertInvalid("password")
	client.ActingAs(&user).Put("/profile/password", change("twelve-chars")).AssertValid()
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "settings.updated", "company_id": nil, "actor_id": superAdmin.ID})

	locked := client.Create(factories.User)
	for range 3 {
		client.NewBrowser().Post("/login", url.Values{"login": {locked.Username}, "password": {"wrong"}})
	}
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "user.locked", "subject_id": locked.ID})
}

func TestTheOutboxListsAttemptsWithoutTheirText(t *testing.T) {
	client := tests.New(t)
	superAdmin := tests.SuperAdmin(t, client)
	user := client.Create(factories.User)

	client.NewBrowser().Post("/forgot-password", url.Values{"email": {user.Email}}).AssertValid()

	client.AssertDatabaseHas("email_deliveries", db.Values{
		"recipient": user.Email, "user_id": user.ID, "company_id": user.CompanyID, "status": "sent",
	})
	client.ActingAs(&superAdmin).Get("/email-outbox").
		AssertPropCount("emails.data", 1).
		AssertProp("emails.data.0.user.name", user.Name).
		AssertDontSee("reset-password/")
	client.ActingAs(&superAdmin).Get("/email-outbox?status=failed").AssertPropCount("emails.data", 0)
	client.ActingAs(&superAdmin).Get("/email-outbox?search=nobody").AssertPropCount("emails.data", 0)
}
