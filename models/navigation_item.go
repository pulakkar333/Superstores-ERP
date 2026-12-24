package models

import (
	"time"

	"go.laravel.com/model"
)

// NavigationItem is an entry of a company's menu. Without a page it's a heading
// for the entries under it.
type NavigationItem struct {
	model.Model

	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	ParentID  *int64    `json:"parent_id"`
	PageID    *int64    `json:"page_id"`
	Label     string    `json:"label"`
	Icon      *string   `json:"icon"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Page *Page `json:"page,omitzero" model:"belongs_to"`
}
