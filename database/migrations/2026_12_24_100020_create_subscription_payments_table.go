package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscription_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.String("plan").Length(60)
		table.Decimal("amount", 12, 2)
		table.Date("starts_on")
		table.Date("ends_on")
		table.String("note").Length(500).Nullable()
		table.String("status").Length(20)
		table.String("token_hash").Length(64).Nullable().Unique()
		table.Timestamp("activated_at").Nullable()
		table.Timestamps()

		table.Unique("company_id", "id")
		table.Index("company_id", "status", "ends_on")
	})
}
