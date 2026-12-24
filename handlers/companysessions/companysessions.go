package companysessions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/tenant"
)

// Destroy signs out everyone else in the company.
func Destroy(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EndCompanySessions(r, &company); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Everyone else in "+company.Name+" is signed out by their next click.")

	return web.Back()
}
