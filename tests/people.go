package tests

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func SuperAdmin(t testing.TB, client *laraveltest.Client) models.User {
	t.Helper()

	system, err := models.SystemCompany(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User.For(system))
	GiveRole(t, client, &user, BuiltInRole(t, client, system.ID, models.SuperAdminRole))

	return user
}

func CompanyAdmin(t testing.TB, client *laraveltest.Client, company models.Company) models.User {
	t.Helper()

	user := client.Create(factories.User.For(company))
	GiveRole(t, client, &user, BuiltInRole(t, client, company.ID, models.CompanyAdminRole))

	return user
}

func UserIn(client *laraveltest.Client, company models.Company, states ...func(*factory.Faker, *models.User)) models.User {
	return client.Create(factories.User.For(company).State(states...))
}

func BuiltInRole(t testing.TB, client *laraveltest.Client, companyID int64, kind models.RoleKind) models.Role {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("company_id", companyID).WhereEq("kind", kind).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func GiveRole(t testing.TB, client *laraveltest.Client, user *models.User, role models.Role) {
	t.Helper()

	Insert(t, client, "role_user", db.Values{"company_id": user.CompanyID, "user_id": user.ID, "role_id": role.ID})
}

func Insert(t testing.TB, client *laraveltest.Client, table string, rows ...db.Values) {
	t.Helper()

	if err := db.Table(table).Insert(client.Context(), rows...); err != nil {
		t.Fatal(err)
	}
}
