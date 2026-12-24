package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmailDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "email_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("company_id").Nullable()
		table.BigInteger("user_id").Nullable()
		table.String("recipient")
		table.String("subject")
		table.String("type").Length(100)
		table.String("status").Length(20)
		table.String("error").Length(500).Nullable()
		table.Timestamp("created_at").Precision(6)

		table.Index("company_id", "created_at")
		table.Index("status", "created_at")
	})
}
