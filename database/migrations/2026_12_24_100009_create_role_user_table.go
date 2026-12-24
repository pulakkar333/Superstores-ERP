package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleUserTable(ctx context.Context) error {
	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ForeignID("company_id")
		table.ForeignID("user_id")
		table.ForeignID("role_id")

		table.Primary("company_id", "user_id", "role_id")
		table.Index("company_id", "role_id")
		table.Foreign("company_id", "user_id").References("users", "company_id", "id").CascadeOnDelete()
		table.Foreign("company_id", "role_id").References("roles", "company_id", "id").RestrictOnDelete()
	})
}
