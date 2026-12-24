package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/models"
)

// SetPageMode changes who a page is for in the whole system.
func SetPageMode(ctx context.Context, page *models.Page, mode access.Mode) error {
	if registered, ok := access.Find(page.Route); !ok || registered.Locked {
		return refuse("The access to " + page.Title + " is fixed in the code.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		changes := audit.Diff(db.Values{"mode": page.Mode}, db.Values{"mode": string(mode)})
		if err := model.Update(ctx, page, db.Values{"mode": mode}); err != nil {
			return err
		}

		return recordChanges(ctx, "page.mode_changed", nil, audit.Subject{Type: "page", ID: page.ID, Name: page.Title}, changes)
	})
}
