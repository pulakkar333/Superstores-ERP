package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.String("name").Length(60).Primary()
		table.Integer("value")
		table.Timestamps()
	})
}
