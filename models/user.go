package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type AccountType string

const (
	StandardAccount  AccountType = "standard"
	TemporaryAccount AccountType = "temporary"
	DemoAccount      AccountType = "demo"
)

type User struct {
	model.Model

	ID              int64       `json:"id"`
	CompanyID       int64       `json:"company_id"`
	Name            string      `json:"name"`
	Username        string      `json:"username"`
	Email           string      `json:"email"`
	EmailVerifiedAt *time.Time  `json:"email_verified_at"`
	Password        string      `json:"-"`
	RememberToken   *string     `json:"-"`
	Phone           *string     `json:"phone"`
	Status          Status      `json:"status" db:",default"`
	AccountType     AccountType `json:"account_type" db:",default"`
	AccessFrom      *date.Date  `json:"access_from"`
	AccessUntil     *date.Date  `json:"access_until"`
	DemoDays        *int64      `json:"demo_days"`
	DataFrom        *date.Date  `json:"data_from"`
	DataUntil       *date.Date  `json:"data_until"`
	FailedSignIns   int64       `json:"-" db:",default"`
	LockedUntil     *time.Time  `json:"locked_until"`
	SessionVersion  int64       `json:"-" db:",default"`
	FirstSignedInAt *time.Time  `json:"first_signed_in_at"`
	LastSignedInAt  *time.Time  `json:"last_signed_in_at"`
	LastSeenAt      *time.Time  `json:"last_seen_at"`
	CurrentBranchID *int64      `json:"current_branch_id"`
	ThemeMode       string      `json:"theme_mode" db:",default"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`

	Company  *Company `json:"company,omitzero" model:"belongs_to"`
	Branches []Branch `json:"branches,omitzero" model:"belongs_to_many"`
	Roles    []Role   `json:"roles,omitzero" model:"belongs_to_many"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Addr(u.Email, u.Name)
}

func (u User) IsLocked(now time.Time) bool {
	return u.LockedUntil != nil && u.LockedUntil.After(now)
}

// HasAccess reports whether the account may be used now, ignoring lockout. It
// needs the user's company loaded.
func (u User) HasAccess(ctx context.Context) bool {
	if u.Status != Active || u.Company == nil || u.Company.Status != Active {
		return false
	}

	today := u.Company.Today(ctx)

	switch u.AccountType {
	case StandardAccount:
		return true
	case TemporaryAccount:
		started := u.AccessFrom == nil || !today.Before(*u.AccessFrom)
		ended := u.AccessUntil != nil && today.After(*u.AccessUntil)

		return started && !ended
	case DemoAccount:
		ends := u.DemoEndsAt()

		return ends == nil || date.Now(ctx).Before(*ends)
	}

	return false
}

// StartsLater reports whether a temporary account's first day is still ahead.
func (u User) StartsLater(ctx context.Context) bool {
	return u.Status == Active && u.Company != nil && u.Company.Status == Active &&
		u.AccountType == TemporaryAccount && u.AccessFrom != nil && u.Company.Today(ctx).Before(*u.AccessFrom)
}

// DemoEndsAt is nil until the demo starts with the user's first sign-in.
func (u User) DemoEndsAt() *time.Time {
	if u.AccountType != DemoAccount || u.FirstSignedInAt == nil || u.DemoDays == nil {
		return nil
	}

	return new(u.FirstSignedInAt.Add(time.Duration(*u.DemoDays) * 24 * time.Hour))
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
