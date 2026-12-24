package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNavigationItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "navigation_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.ForeignID("parent_id").Nullable()
		table.ForeignID("page_id").Nullable().Constrained().CascadeOnDelete()
		table.String("label").Length(60)
		table.String("icon").Length(40).Nullable()
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Unique("company_id", "id")
		table.Index("company_id", "position")
		table.Foreign("company_id", "parent_id").References("navigation_items", "company_id", "id").CascadeOnDelete()
	})
}
