package roleduplicates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/roles"
	"app/tenant"
)

func Store(r *web.Request) *web.Response {
	role, err := roles.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	duplicate, err := actions.DuplicateRole(r, role.Company, &role)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "This is the copy. Give it a name of its own.")

	return web.RedirectRoute("roles.edit", "role", duplicate.ID, "company", tenant.From(r).Query())
}
