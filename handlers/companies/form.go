package companies

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/settings"
)

const defaultTimezone = "Asia/Dhaka"

type CompanyForm struct {
	Name     string  `json:"name"`
	Timezone string  `json:"timezone"`
	Email    *string `json:"email" transform:"lowercase"`
	Phone    *string `json:"phone"`
	Address  *string `json:"address"`

	id int64
}

func (f *CompanyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.Company]().Ignore(f.id)),
		rule.Field(&f.Timezone, rule.Required, rule.Max(64), rule.Timezone),
		rule.Field(&f.Email, rule.Email, rule.Max(255)).Label("email address"),
		rule.Field(&f.Phone, rule.Max(40)),
		rule.Field(&f.Address, rule.Max(500)),
	)
}

func (f *CompanyForm) input() actions.CompanyInput {
	return actions.CompanyInput{Name: f.Name, Timezone: f.Timezone, Email: f.Email, Phone: f.Phone, Address: f.Address}
}

type NewCompanyForm struct {
	CompanyForm
	TrialDays     int64  `json:"trial_days"`
	BranchName    string `json:"branch_name"`
	BranchCode    string `json:"branch_code" transform:"uppercase"`
	AdminName     string `json:"admin_name"`
	AdminUsername string `json:"admin_username" transform:"lowercase"`
	AdminEmail    string `json:"admin_email" transform:"lowercase"`
}

func (f *NewCompanyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrialDays, rule.Between(0, 365)).Label("trial"),
		rule.Field(&f.BranchName, rule.Required, rule.Max(255)).Label("branch name"),
		rule.Field(&f.BranchCode, rule.Required, rule.Max(20), rule.AlphaDash).Label("branch code"),
		rule.Field(&f.AdminName, rule.Required, rule.Max(255)).Label("admin's name"),
		rule.Field(&f.AdminUsername, rule.Required, rules.Username{}, model.Unique[models.User]("username")).Label("username"),
		rule.Field(&f.AdminEmail, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]("email")).Label("email address"),
	)
}

func (f *NewCompanyForm) input() actions.NewCompany {
	return actions.NewCompany{
		CompanyInput: f.CompanyForm.input(),
		TrialDays:    &f.TrialDays,
		Branch:       actions.BranchInput{Name: f.BranchName, Code: f.BranchCode},
		Admin:        actions.UserInput{Name: f.AdminName, Username: f.AdminUsername, Email: f.AdminEmail},
	}
}

func renderNew(ctx context.Context) *web.Response {
	current, err := settings.Current(ctx)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("companies/Create", inertia.Props{
		"trialDays": current.TrialDays,
		"timezone":  defaultTimezone,
	})
}

func renderEdit(company models.Company) *web.Response {
	return inertia.Render("companies/Edit", inertia.Props{
		"company": map[string]any{
			"id":         company.ID,
			"name":       company.Name,
			"isSystem":   company.IsSystem,
			"status":     company.Status,
			"created_at": company.CreatedAt,
			"branches":   company.BranchesCount,
			"users":      company.UsersCount,
			"roles":      company.RolesCount,
		},
		"values": map[string]any{
			"name":     company.Name,
			"timezone": company.Timezone,
			"email":    company.Email,
			"phone":    company.Phone,
			"address":  company.Address,
		},
		"impact": inertia.Optional(func(ctx context.Context) ([]actions.Impact, error) {
			return actions.CompanyImpact(ctx, &company)
		}),
	})
}
