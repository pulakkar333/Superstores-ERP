package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func insertSuperAdminRole(ctx context.Context) error {
	company, err := db.Table("companies").WhereEq("is_system", true).Value[int64](ctx, "id")
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	return db.Table("roles").Insert(ctx, db.Values{
		"company_id":  company,
		"name":        "Super Admin",
		"kind":        "super_admin",
		"description": "Runs the whole system.",
		"created_at":  now,
		"updated_at":  now,
	})
}
