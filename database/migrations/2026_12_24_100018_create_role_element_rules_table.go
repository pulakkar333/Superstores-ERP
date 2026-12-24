package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleElementRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "role_element_rules", func(table *schema.Blueprint) {
		table.ForeignID("company_id")
		table.ForeignID("role_id")
		table.ForeignID("page_element_id")
		table.String("level").Length(10)
		table.Timestamps()

		table.Primary("company_id", "role_id", "page_element_id")
		table.Index("company_id", "page_element_id")
		table.Foreign("company_id", "role_id").References("roles", "company_id", "id").CascadeOnDelete()
		table.Foreign("company_id", "page_element_id").References("element_rules", "company_id", "page_element_id").CascadeOnDelete()
	})
}
