package currentbranches

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SwitchBranch struct {
	BranchID int64 `json:"branch_id"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SwitchBranch]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	branch, err := model.Query[models.Branch]().
		WhereEq("company_id", user.CompanyID).
		WhereEq("status", models.Active).
		WhereRelationEq("users", "id", user.ID).
		Find(r, form.BranchID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SwitchBranch(r, user, &branch); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "You're now working in "+branch.Name+".")

	return web.Back()
}
