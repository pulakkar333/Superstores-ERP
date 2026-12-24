package userresetlinks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/users"
)

func Store(r *web.Request) *web.Response {
	user, err := users.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SendResetLink(r, user.Company, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Reset link sent to "+user.Email+". It works for 60 minutes. A second request within a minute is ignored.")

	return web.Back()
}
