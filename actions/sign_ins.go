package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
	"app/settings"
)

// RecordSignIn clears earlier failures and starts a demo on its first sign-in.
func RecordSignIn(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		values := db.Values{"failed_sign_ins": 0, "locked_until": nil, "last_signed_in_at": now}
		if user.FirstSignedInAt == nil {
			values["first_signed_in_at"] = now
		}
		if err := model.Update(ctx, user, values); err != nil {
			return err
		}

		return recordSession(ctx, user, "session.signed_in")
	})
}

func RecordSignOut(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"last_seen_at": nil}); err != nil {
			return err
		}

		return recordSession(ctx, user, "session.signed_out")
	})
}

// RecordFailedSignIn counts a wrong password and locks the account at the limit.
func RecordFailedSignIn(ctx context.Context, login string) error {
	user, err := models.UserByLogin(ctx, login)
	if err != nil {
		return err
	}
	if user == nil {
		return recordUnknownSignIn(ctx, login)
	}

	current, err := settings.Current(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.User]().With("company").LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		if locked.IsLocked(now) {
			return recordSession(ctx, &locked, "session.failed")
		}

		failures := locked.FailedSignIns + 1
		if locked.LockedUntil != nil {
			failures = 1
		}

		values := db.Values{"failed_sign_ins": failures, "locked_until": nil}
		if failures >= int64(current.LockoutAttempts) {
			values["locked_until"] = now.Add(time.Duration(current.LockoutMinutes) * time.Minute)
		}
		if err := model.Update(ctx, &locked, values); err != nil {
			return err
		}

		if err := recordSession(ctx, &locked, "session.failed"); err != nil {
			return err
		}
		if locked.LockedUntil == nil {
			return nil
		}

		return recordSession(ctx, &locked, "user.locked")
	})
}

// recordUnknownSignIn masks the login, because people sometimes type their
// password there.
func recordUnknownSignIn(ctx context.Context, login string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return audit.Record(ctx, audit.Entry{
			Action:  "session.failed",
			Subject: audit.Subject{Type: "user", Name: "Unknown account (" + mask(login) + ")"},
		})
	})
}

func recordSession(ctx context.Context, user *models.User, action string) error {
	company := user.Company
	if company == nil {
		found, err := model.Find[models.Company](ctx, user.CompanyID)
		if err != nil {
			return err
		}
		company = &found
	}

	return audit.Record(ctx, audit.Entry{Action: action, Company: company, Subject: userSubject(user)})
}

func mask(login string) string {
	letters := []rune(login)
	if len(letters) > 2 {
		letters = letters[:2]
	}

	return string(letters) + "…"
}
