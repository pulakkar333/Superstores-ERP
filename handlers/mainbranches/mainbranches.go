package mainbranches

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/branches"
)

func Update(r *web.Request) *web.Response {
	branch, err := branches.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MakeMainBranch(r, branch.Company, &branch); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", branch.Name+" is now the main branch.")

	return web.Back()
}
