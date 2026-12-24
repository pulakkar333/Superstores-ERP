package models

import (
	"time"

	"go.laravel.com/model"
)

type Branch struct {
	model.Model

	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Phone     *string   `json:"phone"`
	Address   *string   `json:"address"`
	Status    Status    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Company *Company `json:"company,omitzero" model:"belongs_to"`
	Users   []User   `json:"users,omitzero" model:"belongs_to_many"`

	UsersCount *int `json:"users_count,omitzero" model:"count"`
}
