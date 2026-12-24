package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPageElementsTable(ctx context.Context) error {
	return schema.Create(ctx, "page_elements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("page_id").Constrained().CascadeOnDelete()
		table.String("name").Length(60)
		table.String("label").Length(100)
		table.String("kind").Length(20)
		table.String("section").Length(60).Nullable()
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Unique("page_id", "name")
	})
}
