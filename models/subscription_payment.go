package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type PaymentStatus string

const (
	// ActivePayment counts towards the subscription.
	ActivePayment PaymentStatus = "active"
	// PendingPayment waits for the company to enter its token.
	PendingPayment PaymentStatus = "pending"
	// VoidPayment stays in the history but doesn't count.
	VoidPayment PaymentStatus = "void"
)

type SubscriptionPayment struct {
	model.Model

	ID          int64           `json:"id"`
	CompanyID   int64           `json:"company_id"`
	Plan        string          `json:"plan"`
	Amount      numeric.Decimal `json:"amount"`
	StartsOn    date.Date       `json:"starts_on"`
	EndsOn      date.Date       `json:"ends_on"`
	Note        *string         `json:"note"`
	Status      PaymentStatus   `json:"status"`
	TokenHash   *string         `json:"-"`
	ActivatedAt *time.Time      `json:"activated_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Company *Company `json:"company,omitzero" model:"belongs_to"`
}
