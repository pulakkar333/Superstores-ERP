package models

import (
	"time"

	"go.laravel.com/model"
)

type RoleKind string

const (
	CustomRole       RoleKind = "custom"
	CompanyAdminRole RoleKind = "company_admin"
	SuperAdminRole   RoleKind = "super_admin"
)

type Role struct {
	model.Model

	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	Name        string    `json:"name"`
	Kind        RoleKind  `json:"kind" db:",default"`
	Description *string   `json:"description"`
	LandingPage *string   `json:"landing_page"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Company *Company `json:"company,omitzero" model:"belongs_to"`
	Users   []User   `json:"users,omitzero" model:"belongs_to_many"`

	UsersCount *int `json:"users_count,omitzero" model:"count"`
}

func (r Role) IsBuiltIn() bool {
	return r.Kind != CustomRole
}
