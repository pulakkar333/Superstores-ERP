package rolemembers

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/roles"
	"app/models"
)

type AddMember struct {
	UserID int64 `json:"user_id"`
}

func (f *AddMember) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required).Label("user"))
}

func Store(r *web.Request) *web.Response {
	role, err := roleFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddMember]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("company_id", role.CompanyID).Find(r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddRoleMember(r, role.Company, &role, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" now has the "+role.Name+" role.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	role, err := roleFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().
		WhereEq("company_id", role.CompanyID).
		WhereRelationEq("roles", "id", role.ID).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RemoveRoleMember(r, role.Company, &role, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" no longer has the "+role.Name+" role.")

	return web.Back()
}

// roleFromRoute also asks for the right to change roles on the Users page, since
// both pages change the same thing.
func roleFromRoute(r *web.Request) (models.Role, error) {
	current, err := access.Of(r)
	if err != nil {
		return models.Role{}, err
	}
	if !current.Element(access.UsersPage, "roles").Allows(access.Edit) {
		return models.Role{}, web.Errorf(http.StatusForbidden, "You can't change users' roles.")
	}

	return roles.FromRoute(r)
}
