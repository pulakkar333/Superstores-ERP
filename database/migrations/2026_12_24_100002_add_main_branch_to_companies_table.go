package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMainBranchToCompaniesTable(ctx context.Context) error {
	return schema.Alter(ctx, "companies", func(table *schema.Blueprint) {
		table.Foreign("id", "main_branch_id").References("branches", "company_id", "id").RestrictOnDelete()
	})
}
