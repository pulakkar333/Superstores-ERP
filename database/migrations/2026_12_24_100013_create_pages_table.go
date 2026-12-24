package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPagesTable(ctx context.Context) error {
	return schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("route").Length(100).Unique()
		table.String("title").Length(100)
		table.String("section").Length(100)
		table.String("mode").Length(20)
		table.ForeignID("parent_id").Nullable().References("pages").CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("section", "position")
	})
}
