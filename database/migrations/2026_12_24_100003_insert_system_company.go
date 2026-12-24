package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func insertSystemCompany(ctx context.Context) error {
	now := time.Now().UTC()

	company, err := db.Table("companies").InsertGetID(ctx, db.Values{
		"name":            "System",
		"is_system":       true,
		"billing_enabled": false,
		"created_at":      now,
		"updated_at":      now,
	})
	if err != nil {
		return err
	}

	branch, err := db.Table("branches").InsertGetID(ctx, db.Values{
		"company_id": company,
		"name":       "Head Office",
		"code":       "HQ",
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return err
	}

	_, err = db.Table("companies").WhereEq("id", company).Update(ctx, db.Values{"main_branch_id": branch})

	return err
}
