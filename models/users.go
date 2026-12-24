package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Users finds accounts for authentication and leaves out the ones that may not
// be used now, which also signs them out on their next request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	found, err := model.Query[User]().With("company").Find(ctx, id)
	user, err := auth.Found(&found, err)
	if user == nil || err != nil {
		return nil, err
	}

	if !user.HasAccess(ctx) {
		return nil, nil
	}

	return user, nil
}

func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	user, err := UserByLogin(ctx, login)
	if user == nil || err != nil {
		return nil, err
	}

	if !user.HasAccess(ctx) || user.IsLocked(date.Now(ctx)) {
		return nil, nil
	}

	return user, nil
}

// FindByEmail serves password resets. Someone whose access starts later may
// already choose a password.
func (Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	found, err := model.Query[User]().With("company").WhereEq("email", email).First(ctx)
	user, err := auth.Found(&found, err)
	if user == nil || err != nil {
		return nil, err
	}

	if !user.HasAccess(ctx) && !user.StartsLater(ctx) {
		return nil, nil
	}

	return user, nil
}

// UserByLogin finds an account by username or email whether or not it may sign
// in. Usernames can't contain "@", so a login never matches two accounts.
func UserByLogin(ctx context.Context, login string) (*User, error) {
	found, err := model.Query[User]().
		With("company").
		WhereGroup(func(q *model.Builder[User]) *model.Builder[User] {
			return q.WhereEq("username", login).OrWhereEq("email", login)
		}).
		First(ctx)

	return auth.Found(&found, err)
}
