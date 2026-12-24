package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTenancyToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("company_id").Nullable().After("id")
		table.String("username").Length(60).Nullable().After("name")
		table.String("phone").Length(40).Nullable()
		table.String("status").Length(20).Default("active")
		table.String("account_type").Length(20).Default("standard")
		table.Date("access_from").Nullable()
		table.Date("access_until").Nullable()
		table.Integer("demo_days").Nullable()
		table.Date("data_from").Nullable()
		table.Date("data_until").Nullable()
		table.Integer("failed_sign_ins").Default(0)
		table.Timestamp("locked_until").Nullable()
		table.Integer("session_version").Default(1)
		table.Timestamp("first_signed_in_at").Nullable()
		table.Timestamp("last_signed_in_at").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.ForeignID("current_branch_id").Nullable()
		table.String("theme_mode").Length(10).Default("system")
	})
}
