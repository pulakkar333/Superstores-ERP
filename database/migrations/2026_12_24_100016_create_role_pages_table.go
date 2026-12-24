package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePagesTable(ctx context.Context) error {
	return schema.Create(ctx, "role_pages", func(table *schema.Blueprint) {
		table.ForeignID("company_id")
		table.ForeignID("role_id")
		table.ForeignID("page_id").Constrained().CascadeOnDelete()
		table.String("level").Length(10)
		table.Timestamps()

		table.Primary("company_id", "role_id", "page_id")
		table.Foreign("company_id", "role_id").References("roles", "company_id", "id").CascadeOnDelete()
	})
}
