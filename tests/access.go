package tests

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/access"
	"app/database/factories"
	"app/models"
)

// UserWith makes a user whose only role gives these page levels.
func UserWith(t testing.TB, client *laraveltest.Client, company models.Company, pages map[string]access.Level) (models.User, models.Role) {
	t.Helper()

	user := client.Create(factories.User.For(company))
	role := client.Create(factories.Role.For(company))
	GiveRole(t, client, &user, role)
	for page, level := range pages {
		GivePage(t, client, role, page, level)
	}

	return user, role
}

func GivePage(t testing.TB, client *laraveltest.Client, role models.Role, page string, level access.Level) {
	t.Helper()

	put(t, client, "role_pages", []string{"company_id", "role_id", "page_id"}, db.Values{
		"company_id": role.CompanyID, "role_id": role.ID, "page_id": PageID(t, client, page), "level": level,
	})
}

// EnablePage opens a page to a company with a company-wide level.
func EnablePage(t testing.TB, client *laraveltest.Client, company models.Company, page string, level access.Level) {
	t.Helper()

	put(t, client, "company_pages", []string{"company_id", "page_id"}, db.Values{
		"company_id": company.ID, "page_id": PageID(t, client, page), "level": level,
	})
}

func DisablePage(t testing.TB, client *laraveltest.Client, company models.Company, page string) {
	t.Helper()

	if _, err := db.Table("company_pages").
		WhereEq("company_id", company.ID).
		WhereEq("page_id", PageID(t, client, page)).
		Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func SetMode(t testing.TB, client *laraveltest.Client, page string, mode access.Mode) {
	t.Helper()

	if _, err := db.Table("pages").WhereEq("route", page).Update(client.Context(), db.Values{"mode": mode}); err != nil {
		t.Fatal(err)
	}
}

// Restrict gives an element a rule with a default level.
func Restrict(t testing.TB, client *laraveltest.Client, company models.Company, page, element string, level access.Level) {
	t.Helper()

	put(t, client, "element_rules", []string{"company_id", "page_element_id"}, db.Values{
		"company_id": company.ID, "page_element_id": ElementID(t, client, page, element), "level": level,
	})
}

// Override gives a role its own level on a restricted element.
func Override(t testing.TB, client *laraveltest.Client, role models.Role, page, element string, level access.Level) {
	t.Helper()

	put(t, client, "role_element_rules", []string{"company_id", "role_id", "page_element_id"}, db.Values{
		"company_id": role.CompanyID, "role_id": role.ID, "page_element_id": ElementID(t, client, page, element), "level": level,
	})
}

func PageID(t testing.TB, client *laraveltest.Client, page string) int64 {
	t.Helper()

	id, err := db.Table("pages").WhereEq("route", page).Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatalf("page %s: %v", page, err)
	}

	return id
}

func ElementID(t testing.TB, client *laraveltest.Client, page, element string) int64 {
	t.Helper()

	id, err := db.Table("page_elements").
		WhereEq("page_id", PageID(t, client, page)).
		WhereEq("name", element).
		Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatalf("element %s of %s: %v", element, page, err)
	}

	return id
}

func put(t testing.TB, client *laraveltest.Client, table string, key []string, row db.Values) {
	t.Helper()

	if _, err := db.Table(table).Upsert(client.Context(), []db.Values{row}, key, []string{"level"}); err != nil {
		t.Fatal(err)
	}
}
