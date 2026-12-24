package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func announcementForm(title, level string, company *models.Company) url.Values {
	form := url.Values{"title": {title}, "level": {level}, "body": {"Details."}, "starts_on": {"2026-01-01"}}
	if company != nil {
		form.Set("company_id", id(company.ID))
	}

	return form
}

func TestAnnouncementsReachAllCompaniesOrOne(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	user, stranger := tests.UserIn(client, company), tests.UserIn(client, other)
	superAdmin := tests.SuperAdmin(t, client)

	client.ActingAs(&superAdmin).Post("/announcements", announcementForm("For everyone", "info", nil)).AssertValid()
	client.ActingAs(&superAdmin).Post("/announcements", announcementForm("Only one", "warning", &company)).AssertValid()

	client.ActingAs(&user).Get("/dashboard").
		AssertPropCount("currentAnnouncements", 2).
		AssertProp("currentAnnouncements.0.title", "Only one").
		AssertProp("currentAnnouncements.0.level", "warning").
		AssertProp("currentAnnouncements.0.isRead", false)
	client.ActingAs(&stranger).Get("/dashboard").
		AssertPropCount("currentAnnouncements", 1).
		AssertDontSee("Only one")
	client.ActingAs(&superAdmin).Get("/dashboard?company="+id(company.ID)).AssertPropCount("currentAnnouncements", 1)
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "announcement.created", "company_id": company.ID})
}

func TestAnnouncementsShowOnlyOnTheirDays(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	superAdmin := tests.SuperAdmin(t, client)
	company := client.Find[models.Company](user.CompanyID)
	today := company.Today(client.Context())

	for title, days := range map[string][2]date.Date{
		"Later": {today.AddDays(1), today.AddDays(2)},
		"Now":   {today, today},
		"Over":  {today.AddDays(-2), today.AddDays(-1)},
	} {
		form := announcementForm(title, "info", nil)
		form.Set("starts_on", days[0].String())
		form.Set("ends_on", days[1].String())
		client.ActingAs(&superAdmin).Post("/announcements", form).AssertValid()
	}

	client.ActingAs(&user).Get("/dashboard").AssertPropCount("currentAnnouncements", 1).AssertProp("currentAnnouncements.0.title", "Now")
	for state, title := range map[string]string{"scheduled": "Later", "showing": "Now", "ended": "Over"} {
		client.ActingAs(&superAdmin).Get("/announcements?state="+state).
			AssertPropCount("announcements.data", 1).
			AssertProp("announcements.data.0.title", title).
			AssertProp("announcements.data.0.state", state)
	}
}

func TestUsersMarkOnlyTheirOwnAnnouncementsRead(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	user, colleague := tests.UserIn(client, company), tests.UserIn(client, company)
	superAdmin := tests.SuperAdmin(t, client)
	client.ActingAs(&superAdmin).Post("/announcements", announcementForm("Ours", "warning", &company)).AssertValid()
	client.ActingAs(&superAdmin).Post("/announcements", announcementForm("Theirs", "warning", &other)).AssertValid()
	ids, err := db.Table("announcements").OrderBy("id").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/profile/announcements", url.Values{"ids[]": {id(ids[0]), id(ids[1])}}).AssertValid()

	client.AssertDatabaseCount("announcement_reads", 1)
	client.ActingAs(&user).Get("/dashboard").AssertProp("currentAnnouncements.0.isRead", true)
	client.ActingAs(&colleague).Get("/dashboard").AssertProp("currentAnnouncements.0.isRead", false)
	client.ActingAs(&user).Post("/profile/announcements", url.Values{"ids[]": {id(ids[0])}}).AssertValid()
	client.AssertDatabaseCount("announcement_reads", 1)
}

func TestAnnouncementsAreChangedAndDeleted(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user := tests.UserIn(client, company)
	superAdmin := tests.SuperAdmin(t, client)
	client.ActingAs(&superAdmin).Post("/announcements", announcementForm("Draft", "info", nil)).AssertValid()
	announcement, err := model.Query[models.Announcement]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/announcements/" + id(announcement.ID)

	client.ActingAs(&superAdmin).Put(path, url.Values{"title": {""}, "level": {"loud"}, "starts_on": {"2026-02-02"}, "ends_on": {"2026-02-01"}, "company_id": {"999999"}}).
		AssertInvalid("title", "level", "ends_on", "company_id")
	client.ActingAs(&superAdmin).Put(path, announcementForm("Final", "warning", &company)).AssertValid()
	client.AssertDatabaseHas("announcements", db.Values{"id": announcement.ID, "title": "Final", "company_id": company.ID})

	client.ActingAs(&user).Post("/profile/announcements", url.Values{"ids[]": {id(announcement.ID)}}).AssertValid()
	client.ActingAs(&superAdmin).Delete(path).AssertValid()
	client.AssertDatabaseEmpty("announcements").AssertDatabaseEmpty("announcement_reads")
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "announcement.deleted", "company_id": company.ID})
}
