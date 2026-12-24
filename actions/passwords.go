package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ResetPassword also lifts a lockout, because the link proves who the user is.
func ResetPassword(r *web.Request, email, token, password string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		user, err := auth.ResetPassword[models.User](r.WithContext(ctx), email, token, password)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, user, db.Values{"failed_sign_ins": 0, "locked_until": nil}); err != nil {
			return err
		}

		return recordSession(ctx, user, "user.password_reset")
	})
}

func ChangePassword(r *web.Request, password string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		if err := auth.UpdatePassword(r.WithContext(ctx), password); err != nil {
			return err
		}

		return recordSession(ctx, models.CurrentUser(ctx), "user.password_changed")
	})
}
