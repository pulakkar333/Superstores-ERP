package feature_test

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func recordEntry(t *testing.T, client *laraveltest.Client, company models.Company, day date.Date, subject audit.Subject, changes db.Values) {
	t.Helper()

	if err := model.Create(client.Context(), &models.AuditEntry{
		CompanyID:   &company.ID,
		CompanyName: &company.Name,
		ActorName:   new("Someone"),
		Action:      subject.Type + ".updated",
		SubjectType: subject.Type,
		SubjectName: &subject.Name,
		IPAddress:   new("203.0.113.9"),
		Changes:     db.NewJSON(map[string]models.AuditChange(audit.Created(changes))),
		CreatedAt:   day.In(company.Location()).Add(time.Hour).UTC(),
	}); err != nil {
		t.Fatal(err)
	}
}

func exportRows(t *testing.T, client *laraveltest.Client, user models.User, query string) [][]string {
	t.Helper()

	response := client.ActingAs(&user).Get("/audit-history/export" + query).AssertOK()
	rows, err := csv.NewReader(strings.NewReader(response.Body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	return rows
}

func TestTheHistoryShowsOnlyTheCompanysOwnEntries(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	admin, superAdmin := tests.CompanyAdmin(t, client, company), tests.SuperAdmin(t, client)
	day := date.Date{Year: 2026, Month: time.March, Day: 10}
	recordEntry(t, client, company, day, audit.Subject{Type: "branch", Name: "Ours"}, db.Values{"name": "Ours"})
	recordEntry(t, client, other, day, audit.Subject{Type: "branch", Name: "Theirs"}, db.Values{"name": "Theirs"})

	client.ActingAs(&admin).Get("/audit-history?company="+id(other.ID)).
		AssertPropCount("entries.data", 1).
		AssertProp("entries.data.0.subject_name", "Ours")
	if rows := exportRows(t, client, admin, "?company="+id(other.ID)); len(rows) != 2 || rows[1][5] != "Ours" {
		t.Errorf("the export holds %v", rows)
	}

	client.ActingAs(&superAdmin).Get("/audit-history").AssertPropCount("entries.data", 2)
	client.ActingAs(&superAdmin).Get("/audit-history?company="+id(other.ID)).
		AssertPropCount("entries.data", 1).
		AssertProp("entries.data.0.subject_name", "Theirs")
}

func TestTheHistoryIsSearchedAndFiltered(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	march := func(day int) date.Date { return date.Date{Year: 2026, Month: time.March, Day: day} }
	recordEntry(t, client, company, march(10), audit.Subject{Type: "branch", Name: "Dhanmondi"}, db.Values{"name": "Dhanmondi"})
	recordEntry(t, client, company, march(11), audit.Subject{Type: "user", Name: "Nadia"}, db.Values{"name": "Nadia"})

	for query, want := range map[string]int{
		"":                                    2,
		"?search=nadia":                       1,
		"?type=branch":                        1,
		"?action=user.updated":                1,
		"?from=2026-03-11":                    1,
		"?until=2026-03-10":                   1,
		"?from=2026-03-10&until=2026-03-11":   2,
		"?from=2026-03-12":                    0,
		"?search=nadia&action=branch.updated": 0,
	} {
		client.ActingAs(&admin).Get("/audit-history"+query).AssertPropCount("entries.data", want)
		if rows := exportRows(t, client, admin, query); len(rows) != want+1 {
			t.Errorf("%q exports %d entries, want %d", query, len(rows)-1, want)
		}
	}
}

func TestTheHistoryKeepsHiddenValuesHidden(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, role := tests.UserWith(t, client, company, levels{access.AuditPage: access.Read, branchesPage: access.Read})
	day := date.Date{Year: 2026, Month: time.March, Day: 10}
	recordEntry(t, client, company, day, audit.Subject{Type: "branch", Name: "Dhanmondi"}, db.Values{"name": "Dhanmondi", "phone": "0171"})
	recordEntry(t, client, company, day.AddDays(1), audit.Subject{Type: "user", Name: "Nadia"}, db.Values{"email": "nadia@example.com"})

	client.ActingAs(&user).Get("/audit-history").
		AssertProp("entries.data.1.changes.phone.new", "0171").
		AssertProp("entries.data.0.isComplete", false).
		AssertDontSee("nadia@example.com")

	tests.Restrict(t, client, company, branchesPage, "phone", access.Hidden)
	tests.Restrict(t, client, company, access.AuditPage, "ip_address", access.Hidden)
	client.ActingAs(&user).Get("/audit-history").
		AssertPropMissing("entries.data.1.changes.phone").
		AssertPropMissing("entries.data.1.ip_address").
		AssertDontSee("0171")
	client.ActingAs(&user).Get("/audit-history?search=203.0.113.9").AssertPropCount("entries.data", 0)
	for _, row := range exportRows(t, client, user, "") {
		if line := strings.Join(row, ","); strings.Contains(line, "0171") || strings.Contains(line, "nadia@") || strings.Contains(line, "203.0.113.9") {
			t.Errorf("the export shows a hidden value: %s", line)
		}
	}

	tests.Restrict(t, client, company, access.AuditPage, "export", access.Hidden)
	client.ActingAs(&user).Get("/audit-history/export").AssertForbidden()
	tests.Override(t, client, role, access.AuditPage, "export", access.Edit)
	client.ActingAs(&user).Get("/audit-history/export").AssertOK()
}

func TestTheHistoryFollowsTheDataPeriod(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	user, _ := tests.UserWith(t, client, company, levels{access.AuditPage: access.Read})
	day := date.Date{Year: 2026, Month: time.March, Day: 10}
	recordEntry(t, client, company, day, audit.Subject{Type: "branch", Name: "Old"}, nil)
	recordEntry(t, client, company, day.AddDays(1), audit.Subject{Type: "branch", Name: "New"}, nil)
	if err := model.Update(client.Context(), &user, db.Values{"data_from": day.AddDays(1)}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/audit-history").AssertPropCount("entries.data", 1).AssertProp("entries.data.0.subject_name", "New")
	if rows := exportRows(t, client, user, ""); len(rows) != 2 {
		t.Errorf("the export holds %v", rows)
	}
}

func TestExportedValuesAreNotFormulas(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	admin := tests.CompanyAdmin(t, client, company)
	recordEntry(t, client, company, date.Date{Year: 2026, Month: time.March, Day: 10}, audit.Subject{Type: "branch", Name: `=HYPERLINK("http://x")`}, nil)

	if rows := exportRows(t, client, admin, ""); rows[1][5] != `'=HYPERLINK("http://x")` {
		t.Errorf("the export holds %q", rows[1][5])
	}
}
