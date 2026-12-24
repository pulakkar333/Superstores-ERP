package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func requireCompanyOnUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("company_id").Change()
		table.String("username").Length(60).Change()

		table.Unique("username")
		table.Unique("company_id", "id")
		table.Index("company_id", "status", "name")
		table.Index("company_id", "last_seen_at")
		table.Foreign("company_id").References("companies").RestrictOnDelete()
		table.Foreign("company_id", "current_branch_id").References("branches", "company_id", "id").RestrictOnDelete()
	})
}
