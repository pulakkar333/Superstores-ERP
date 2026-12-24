package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type AuditChange struct {
	Old any `json:"old"`
	New any `json:"new"`
}

type AuditEntry struct {
	model.Model

	ID          int64                           `json:"id"`
	CompanyID   *int64                          `json:"company_id"`
	CompanyName *string                         `json:"company_name"`
	ActorID     *int64                          `json:"actor_id"`
	ActorName   *string                         `json:"actor_name"`
	Action      string                          `json:"action"`
	SubjectType string                          `json:"subject_type"`
	SubjectID   *int64                          `json:"subject_id"`
	SubjectName *string                         `json:"subject_name"`
	Changes     db.JSON[map[string]AuditChange] `json:"changes"`
	IPAddress   *string                         `json:"ip_address"`
	CreatedAt   time.Time                       `json:"created_at"`
}
