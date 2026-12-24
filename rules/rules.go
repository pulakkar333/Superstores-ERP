package rules

import (
	"context"
	"regexp"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/settings"
)

// Username leaves out "@", so a username never looks like another person's email.
type Username struct{}

var username = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,59}$`)

func (Username) Validate(_ context.Context, field validation.Field) error {
	if !username.MatchString(field.String()) {
		return field.Fail("The :attribute must be 3 to 60 lowercase letters, numbers, dots, dashes or underscores, and start with a letter or number.")
	}

	return nil
}

// NewPassword checks a password against the length set by the Super Admin.
func NewPassword(ctx context.Context) ([]validation.Rule, error) {
	current, err := settings.Current(ctx)
	if err != nil {
		return nil, err
	}

	return []validation.Rule{rule.Required, rule.Password.Min(current.PasswordLength), hash.Password, rule.Confirmed}, nil
}
