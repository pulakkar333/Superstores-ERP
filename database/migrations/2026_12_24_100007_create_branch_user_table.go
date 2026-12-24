package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBranchUserTable(ctx context.Context) error {
	return schema.Create(ctx, "branch_user", func(table *schema.Blueprint) {
		table.ForeignID("company_id")
		table.ForeignID("user_id")
		table.ForeignID("branch_id")

		table.Primary("company_id", "user_id", "branch_id")
		table.Index("company_id", "branch_id")
		table.Foreign("company_id", "user_id").References("users", "company_id", "id").CascadeOnDelete()
		table.Foreign("company_id", "branch_id").References("branches", "company_id", "id").RestrictOnDelete()
	})
}
