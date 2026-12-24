package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.String("name").Length(100)
		table.String("kind").Length(20).Default("custom")
		table.String("builtin_kind").Length(20).Nullable().VirtualAs("(case when kind <> 'custom' then kind end)")
		table.String("description").Length(500).Nullable()
		table.String("landing_page").Length(100).Nullable()
		table.Timestamps()

		table.Unique("company_id", "id")
		table.Unique("company_id", "name")
		table.Unique("company_id", "builtin_kind")
	})
}
