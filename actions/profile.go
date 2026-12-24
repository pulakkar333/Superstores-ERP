package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

func UpdateProfile(ctx context.Context, user *models.User, values db.Values) error {
	return updateOwn(ctx, user, "profile.updated", values)
}

// SwitchBranch changes the branch a user works in to another of their own.
func SwitchBranch(ctx context.Context, user *models.User, branch *models.Branch) error {
	return updateOwn(ctx, user, "profile.branch_switched", db.Values{"current_branch_id": branch.ID})
}

func updateOwn(ctx context.Context, user *models.User, action string, values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before := db.Values{
			"name":              user.Name,
			"phone":             user.Phone,
			"theme_mode":        user.ThemeMode,
			"current_branch_id": user.CurrentBranchID,
		}
		if err := model.Update(ctx, user, values); err != nil {
			return err
		}

		changes := audit.Diff(before, values)
		if len(changes) == 0 {
			return nil
		}

		company, err := model.Find[models.Company](ctx, user.CompanyID)
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Action:  action,
			Company: &company,
			Subject: userSubject(user),
			Changes: changes,
		})
	})
}
