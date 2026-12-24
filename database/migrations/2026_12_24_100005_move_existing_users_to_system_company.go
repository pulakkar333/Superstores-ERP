package migrations

import (
	"context"

	"go.laravel.com/db"
)

func moveExistingUsersToSystemCompany(ctx context.Context) error {
	company, err := db.Table("companies").WhereEq("is_system", true).Value[int64](ctx, "id")
	if err != nil {
		return err
	}

	_, err = db.Table("users").WhereNull("company_id").Update(ctx, db.Values{
		"company_id": company,
		"username":   db.Raw("concat('user', id)"),
	})

	return err
}
