package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(RecordFailedSignIn),
}

func RecordFailedSignIn(ctx context.Context, e auth.LoginFailed[models.User]) error {
	return actions.RecordFailedSignIn(ctx, e.Login)
}
