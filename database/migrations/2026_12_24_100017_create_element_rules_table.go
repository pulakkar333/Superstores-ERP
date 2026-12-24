package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createElementRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "element_rules", func(table *schema.Blueprint) {
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.ForeignID("page_element_id").Constrained().CascadeOnDelete()
		table.String("level").Length(10)
		table.Timestamps()

		table.Primary("company_id", "page_element_id")
	})
}
