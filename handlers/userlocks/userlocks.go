package userlocks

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

	if err := actions.UnlockUser(r, user.Company, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" is unlocked.")

	return web.Back()
}
