// Package settings holds the values the Super Admin can change while the
// system runs.
package settings

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Settings struct {
	PasswordLength  int `json:"password_length" db:"password_length"`
	LockoutAttempts int `json:"lockout_attempts" db:"lockout_attempts"`
	LockoutMinutes  int `json:"lockout_minutes" db:"lockout_minutes"`
	TrialDays       int `json:"trial_days" db:"trial_days"`
	WarningDays     int `json:"warning_days" db:"warning_days"`
}

func Defaults() Settings {
	return Settings{
		PasswordLength:  10,
		LockoutAttempts: 5,
		LockoutMinutes:  15,
		TrialDays:       14,
		WarningDays:     7,
	}
}

var Current = laravel.Once(Load)

// Load reads the settings without the per-request memo.
func Load(ctx context.Context) (Settings, error) {
	current := Defaults()

	var rows []struct {
		Name  string `db:"name"`
		Value int    `db:"value"`
	}
	if err := db.Table("settings").GetInto(ctx, &rows); err != nil {
		return Settings{}, err
	}

	fields := current.fields()
	for _, row := range rows {
		if field, ok := fields[row.Name]; ok {
			*field = row.Value
		}
	}

	return current, nil
}

func Save(ctx context.Context, next Settings) error {
	now := date.Now(ctx)
	rows := []db.Values{}
	for name, value := range next.fields() {
		rows = append(rows, db.Values{"name": name, "value": *value, "created_at": now, "updated_at": now})
	}

	_, err := db.Table("settings").Upsert(ctx, rows, []string{"name"}, []string{"value", "updated_at"})

	return err
}

// Values returns the settings by the name they're stored under.
func (s Settings) Values() db.Values {
	values := db.Values{}
	for name, value := range s.fields() {
		values[name] = *value
	}

	return values
}

func (s *Settings) fields() map[string]*int {
	return map[string]*int{
		"password_length":  &s.PasswordLength,
		"lockout_attempts": &s.LockoutAttempts,
		"lockout_minutes":  &s.LockoutMinutes,
		"trial_days":       &s.TrialDays,
		"warning_days":     &s.WarningDays,
	}
}
