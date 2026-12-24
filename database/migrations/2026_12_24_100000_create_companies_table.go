package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompaniesTable(ctx context.Context) error {
	return schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Boolean("is_system").Default(false)
		table.TinyInteger("system_guard").Nullable().VirtualAs("(case when is_system then 1 end)")
		table.ForeignID("main_branch_id").Nullable()
		table.String("status").Length(20).Default("active")
		table.String("timezone").Length(64).Default("Asia/Dhaka")
		table.String("email").Nullable()
		table.String("phone").Length(40).Nullable()
		table.String("address").Length(500).Nullable()
		table.Boolean("billing_enabled").Default(true)
		table.Date("trial_ends_on").Nullable()
		table.Timestamps()

		table.Unique("system_guard")
		table.Index("status", "name")
	})
}
