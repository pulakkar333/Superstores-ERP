package actions

import (
	"context"

	"app/audit"
	"app/models"
)

// recordChanges adds an audit entry unless nothing changed.
func recordChanges(ctx context.Context, action string, company *models.Company, subject audit.Subject, changes audit.Changes) error {
	if len(changes) == 0 {
		return nil
	}

	return audit.Record(ctx, audit.Entry{Action: action, Company: company, Subject: subject, Changes: changes})
}
