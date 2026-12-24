package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBranchesTable(ctx context.Context) error {
	return schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.String("code").Length(20)
		table.String("phone").Length(40).Nullable()
		table.String("address").Length(500).Nullable()
		table.String("status").Length(20).Default("active")
		table.Timestamps()

		table.Unique("company_id", "id")
		table.Unique("company_id", "code")
		table.Unique("company_id", "name")
	})
}
