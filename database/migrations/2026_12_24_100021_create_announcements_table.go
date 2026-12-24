package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnnouncementsTable(ctx context.Context) error {
	return schema.Create(ctx, "announcements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Nullable().Constrained().RestrictOnDelete()
		table.String("level").Length(20)
		table.String("title").Length(150)
		table.Text("body").Nullable()
		table.Date("starts_on")
		table.Date("ends_on").Nullable()
		table.Timestamps()

		table.Index("company_id", "starts_on")
	})
}
