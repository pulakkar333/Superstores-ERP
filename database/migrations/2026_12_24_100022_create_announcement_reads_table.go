package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnnouncementReadsTable(ctx context.Context) error {
	return schema.Create(ctx, "announcement_reads", func(table *schema.Blueprint) {
		table.ForeignID("company_id")
		table.ForeignID("user_id")
		table.ForeignID("announcement_id").Constrained().CascadeOnDelete()
		table.Timestamp("read_at")

		table.Primary("company_id", "user_id", "announcement_id")
		table.Foreign("company_id", "user_id").References("users", "company_id", "id").CascadeOnDelete()
	})
}
