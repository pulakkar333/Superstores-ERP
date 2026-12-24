package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type Status string

const (
	Active    Status = "active"
	Inactive  Status = "inactive"
	Suspended Status = "suspended"
)

type Company struct {
	model.Model

	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	IsSystem       bool       `json:"is_system" db:",default"`
	MainBranchID   *int64     `json:"main_branch_id"`
	Status         Status     `json:"status" db:",default"`
	Timezone       string     `json:"timezone" db:",default"`
	Email          *string    `json:"email"`
	Phone          *string    `json:"phone"`
	Address        *string    `json:"address"`
	BillingEnabled *bool      `json:"billing_enabled" db:",default"`
	TrialEndsOn    *date.Date `json:"trial_ends_on"`
	ThemeAccent    *string    `json:"theme_accent"`
	ThemeSidebar   *string    `json:"theme_sidebar"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Branches []Branch `json:"branches,omitzero" model:"has_many"`
	Users    []User   `json:"users,omitzero" model:"has_many"`
	Roles    []Role   `json:"roles,omitzero" model:"has_many"`

	BranchesCount *int `json:"branches_count,omitzero" model:"count"`
	UsersCount    *int `json:"users_count,omitzero" model:"count"`
	RolesCount    *int `json:"roles_count,omitzero" model:"count"`
}

func (c Company) Location() *time.Location {
	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.UTC
	}

	return location
}

func (c Company) Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, c.Location())
}

func SystemCompany(ctx context.Context) (Company, error) {
	return model.Query[Company]().WhereEq("is_system", true).Sole(ctx)
}
