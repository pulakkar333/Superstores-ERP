package users

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/rules"
	"app/tenant"
)

type UserForm struct {
	Name        string             `json:"name"`
	Username    string             `json:"username" transform:"lowercase"`
	Email       string             `json:"email" transform:"lowercase"`
	Phone       *string            `json:"phone"`
	AccountType models.AccountType `json:"account_type"`
	AccessFrom  *date.Date         `json:"access_from"`
	AccessUntil *date.Date         `json:"access_until"`
	DemoDays    *int64             `json:"demo_days"`
	DataFrom    *date.Date         `json:"data_from"`
	DataUntil   *date.Date         `json:"data_until"`
	BranchIDs   []int64            `json:"branch_ids"`
	RoleIDs     []int64            `json:"role_ids"`

	company models.Company
	user    *models.User
	stored  *UserForm
}

func (f *UserForm) Rules(r *web.Request) (validation.Rules, error) {
	fields, err := access.FieldsOf(r, access.UsersPage)
	if err != nil {
		return validation.Rules{}, err
	}
	fields.Keep(f, f.stored)

	var id int64
	if f.user != nil {
		id = f.user.ID
	}
	isTemporary := f.AccountType == models.TemporaryAccount
	isDemo := f.AccountType == models.DemoAccount

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Username, rule.Required, rules.Username{}, model.Unique[models.User]().Ignore(id)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(id)).Label("email address"),
		rule.Field(&f.Phone, fields.Check("phone", rule.Max(40))),
		rule.Field(&f.AccountType, fields.Check("account_type",
			rule.Required, rule.In(models.StandardAccount, models.TemporaryAccount, models.DemoAccount))),
		rule.Field(&f.AccessUntil, fields.Check("access_until",
			rule.When(isTemporary, rule.Required),
			rule.When(isTemporary && f.AccessFrom != nil, rule.AfterOrEqual(&f.AccessFrom)))).Label("last day"),
		rule.Field(&f.DemoDays, fields.Check("demo_days",
			rule.When(isDemo, rule.Required, rule.Between(1, 365)))).Label("length of the demo"),
		rule.Field(&f.DataUntil, fields.Check("data_until",
			rule.When(f.DataFrom != nil, rule.AfterOrEqual(&f.DataFrom)))).Label("last date"),
		rule.Field(&f.BranchIDs, fields.Check("branch_ids",
			rule.Required, rule.Max(200), rule.Each(rule.Distinct, model.Exists[models.Branch]().Where("company_id", f.company.ID)))).Label("branches"),
		rule.Field(&f.RoleIDs, fields.Check("role_ids",
			rule.Max(50), rule.Each(rule.Distinct, model.Exists[models.Role]().Where("company_id", f.company.ID)))).Label("roles"),
	), nil
}

func (f *UserForm) input() actions.UserInput {
	return actions.UserInput{
		Name:        f.Name,
		Username:    f.Username,
		Email:       f.Email,
		Phone:       f.Phone,
		AccountType: f.AccountType,
		AccessFrom:  f.AccessFrom,
		AccessUntil: f.AccessUntil,
		DemoDays:    f.DemoDays,
		DataFrom:    f.DataFrom,
		DataUntil:   f.DataUntil,
		BranchIDs:   f.BranchIDs,
		RoleIDs:     f.RoleIDs,
	}
}

func (f *UserForm) props() map[string]any {
	return map[string]any{
		"name":         f.Name,
		"username":     f.Username,
		"email":        f.Email,
		"phone":        f.Phone,
		"account_type": f.AccountType,
		"access_from":  f.AccessFrom,
		"access_until": f.AccessUntil,
		"demo_days":    f.DemoDays,
		"data_from":    f.DataFrom,
		"data_until":   f.DataUntil,
		"branch_ids":   f.BranchIDs,
		"role_ids":     f.RoleIDs,
	}
}

// newForm holds the values a new user starts with: the creator's own branch and
// data period, so nobody gives more than they have without noticing.
func newForm(ctx context.Context, company models.Company) UserForm {
	current := tenant.From(ctx)
	form := UserForm{
		AccountType: models.StandardAccount,
		DataFrom:    current.User.DataFrom,
		DataUntil:   current.User.DataUntil,
		RoleIDs:     []int64{},
	}
	if current.Branch != nil {
		form.BranchIDs = []int64{current.Branch.ID}
	} else if company.MainBranchID != nil {
		form.BranchIDs = []int64{*company.MainBranchID}
	}

	return form
}

func formOf(ctx context.Context, user *models.User) (UserForm, error) {
	input, err := actions.UserInputOf(ctx, user)
	if err != nil {
		return UserForm{}, err
	}

	return UserForm{
		Name:        input.Name,
		Username:    input.Username,
		Email:       input.Email,
		Phone:       input.Phone,
		AccountType: input.AccountType,
		AccessFrom:  input.AccessFrom,
		AccessUntil: input.AccessUntil,
		DemoDays:    input.DemoDays,
		DataFrom:    input.DataFrom,
		DataUntil:   input.DataUntil,
		BranchIDs:   input.BranchIDs,
		RoleIDs:     input.RoleIDs,
	}, nil
}

func renderForm(r *web.Request, company models.Company, form UserForm, user *models.User) *web.Response {
	fields, err := access.FieldsOf(r, access.UsersPage)
	if err != nil {
		return web.Fail(err)
	}
	current, err := access.Of(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"company":  option{company.ID, company.Name},
		"values":   fields.Hide(form.props()),
		"account":  nil,
		"branches": []option{},
		"roles":    []option{},
	}

	if fields.Visible("branches") {
		branches, err := branchOptions(r, current, company, form.BranchIDs)
		if err != nil {
			return web.Fail(err)
		}
		props["branches"] = branches
	}
	if fields.Visible("roles") {
		roles, err := roleOptions(r, current, company, form.RoleIDs)
		if err != nil {
			return web.Fail(err)
		}
		props["roles"] = roles
	}

	if user != nil {
		held, err := access.ForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		isSelf := user.ID == tenant.From(r).User.ID
		props["account"] = map[string]any{
			"id":            user.ID,
			"name":          user.Name,
			"status":        user.Status,
			"isLocked":      user.IsLocked(date.Now(r)),
			"lockedUntil":   user.LockedUntil,
			"lastSignedIn":  user.LastSignedInAt,
			"lastSeen":      user.LastSeenAt,
			"firstSignedIn": user.FirstSignedInAt,
			"isSelf":        isSelf,
			"canManage":     isSelf || current.Covers(held),
		}
	}

	return inertia.Render("users/Form", props)
}

// branchOptions lists the branches the signed-in user may give, and the ones
// already given.
func branchOptions(ctx context.Context, current *access.Access, company models.Company, given []int64) ([]option, error) {
	branches, err := model.Query[models.Branch]().
		WhereEq("company_id", company.ID).
		WhereGroup(func(q *model.Builder[models.Branch]) *model.Builder[models.Branch] {
			return q.WhereEq("status", models.Active).OrWhereGroup(
				func(q *model.Builder[models.Branch]) *model.Builder[models.Branch] { return q.WhereIn("id", given) },
			)
		}).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	options := []option{}
	for _, branch := range branches {
		if current.CoversBranches(branch.ID) || slices.Contains(given, branch.ID) {
			options = append(options, option{branch.ID, branch.Name})
		}
	}

	return options, nil
}

func roleOptions(ctx context.Context, current *access.Access, company models.Company, given []int64) ([]option, error) {
	roles, err := current.Assignable(ctx, company.ID)
	if err != nil {
		return nil, err
	}

	options := []option{}
	for _, role := range roles {
		options = append(options, option{role.ID, role.Name})
	}

	missing := []int64{}
	for _, id := range given {
		if !slices.ContainsFunc(options, func(role option) bool { return role.ID == id }) {
			missing = append(missing, id)
		}
	}
	held, err := model.Query[models.Role]().WhereEq("company_id", company.ID).WhereIn("id", missing).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, role := range held {
		options = append(options, option{role.ID, role.Name})
	}

	return options, nil
}
