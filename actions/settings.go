package actions

import (
	"context"

	"go.laravel.com/db"

	"app/audit"
	"app/settings"
)

func UpdateSettings(ctx context.Context, next settings.Settings) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := settings.Load(ctx)
		if err != nil {
			return err
		}
		if err := settings.Save(ctx, next); err != nil {
			return err
		}

		return recordChanges(ctx, "settings.updated", nil, audit.Subject{Type: "settings", Name: "Settings"},
			audit.Diff(current.Values(), next.Values()))
	})
}
