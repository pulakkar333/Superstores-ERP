package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompanyPagesTable(ctx context.Context) error {
	return schema.Create(ctx, "company_pages", func(table *schema.Blueprint) {
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.ForeignID("page_id").Constrained().CascadeOnDelete()
		table.String("level").Length(10).Default("none")
		table.Timestamps()

		table.Primary("company_id", "page_id")
	})
}
