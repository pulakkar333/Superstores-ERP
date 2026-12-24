package models

import (
	"time"

	"go.laravel.com/model"
)

// Page is the database's copy of a page registered in the access package.
type Page struct {
	model.Model

	ID        int64     `json:"id"`
	Route     string    `json:"route"`
	Title     string    `json:"title"`
	Section   string    `json:"section"`
	Mode      string    `json:"mode"`
	ParentID  *int64    `json:"parent_id"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Elements []PageElement `json:"elements,omitzero" model:"has_many"`
}

type PageElement struct {
	model.Model

	ID        int64     `json:"id"`
	PageID    int64     `json:"page_id"`
	Name      string    `json:"name"`
	Label     string    `json:"label"`
	Kind      string    `json:"kind"`
	Section   *string   `json:"section"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
