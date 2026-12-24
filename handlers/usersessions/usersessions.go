package usersessions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/users"
)

func Destroy(r *web.Request) *web.Response {
	user, err := users.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EndUserSessions(r, user.Company, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" will be signed out everywhere.")

	return web.Back()
}
