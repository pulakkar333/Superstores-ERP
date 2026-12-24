package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type AnnouncementLevel string

const (
	// Information shows in the bell.
	Information AnnouncementLevel = "info"
	// Warning shows in the bell and in a banner.
	Warning AnnouncementLevel = "warning"
)

// Announcement is for one company, or for all of them without a CompanyID.
type Announcement struct {
	model.Model

	ID        int64             `json:"id"`
	CompanyID *int64            `json:"company_id"`
	Level     AnnouncementLevel `json:"level"`
	Title     string            `json:"title"`
	Body      *string           `json:"body"`
	StartsOn  date.Date         `json:"starts_on"`
	EndsOn    *date.Date        `json:"ends_on"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	Company *Company `json:"company,omitzero" model:"belongs_to"`
}
