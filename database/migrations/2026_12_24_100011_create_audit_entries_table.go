package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_entries", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("company_id").Nullable()
		table.String("company_name").Nullable()
		table.BigInteger("actor_id").Nullable()
		table.String("actor_name").Nullable()
		table.String("action").Length(80)
		table.String("subject_type").Length(60)
		table.BigInteger("subject_id").Nullable()
		table.String("subject_name").Nullable()
		table.JSON("changes")
		table.String("ip_address").Length(45).Nullable()
		table.Timestamp("created_at").Precision(6)

		table.Index("company_id", "created_at")
		table.Index("company_id", "action")
		table.Index("company_id", "actor_id")
		table.Index("company_id", "subject_type", "subject_id")
		table.Index("created_at")
	})
}
