package models

import (
	"time"

	"go.laravel.com/model"
)

type DeliveryStatus string

const (
	Sent   DeliveryStatus = "sent"
	Failed DeliveryStatus = "failed"
)

// EmailDelivery is one attempt to send an email. It holds no body, because
// bodies contain links that sign people in.
type EmailDelivery struct {
	model.Model

	ID        int64          `json:"id"`
	CompanyID *int64         `json:"company_id"`
	UserID    *int64         `json:"user_id"`
	Recipient string         `json:"recipient"`
	Subject   string         `json:"subject"`
	Type      string         `json:"type"`
	Status    DeliveryStatus `json:"status"`
	Error     *string        `json:"error"`
	CreatedAt time.Time      `json:"created_at"`
}
