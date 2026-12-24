package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addThemeToCompaniesTable(ctx context.Context) error {
	return schema.Alter(ctx, "companies", func(table *schema.Blueprint) {
		table.String("theme_accent").Length(7).Nullable()
		table.String("theme_sidebar").Length(7).Nullable()
	})
}
