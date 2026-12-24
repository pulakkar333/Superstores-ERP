// Package audit records who changed what. Entries hold no foreign keys, so they
// outlive the records they describe.
package audit

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var ErrNoTransaction = errors.New("audit: record an entry in the same transaction as the change it describes")

type Changes map[string]models.AuditChange

type Entry struct {
	Action  string
	Company *models.Company
	Subject Subject
	Changes Changes
}

type Subject struct {
	Type string
	ID   int64
	Name string
}

func Record(ctx context.Context, entry Entry) error {
	if !db.InTransaction(ctx) {
		return ErrNoTransaction
	}

	row := models.AuditEntry{
		Action:      entry.Action,
		SubjectType: entry.Subject.Type,
		SubjectID:   optional(entry.Subject.ID),
		SubjectName: optional(entry.Subject.Name),
		Changes:     db.NewJSON(redact(entry.Changes)),
		IPAddress:   optional(origin(ctx)),
		CreatedAt:   date.Now(ctx),
	}

	if entry.Company != nil {
		row.CompanyID = &entry.Company.ID
		row.CompanyName = &entry.Company.Name
	}

	if auth.ID(ctx) == "" {
		row.ActorName = new("Console or guest")
	} else {
		actor := models.CurrentUser(ctx)
		row.ActorID = &actor.ID
		row.ActorName = &actor.Name
	}

	return model.Create(ctx, &row)
}

// Diff lists the values that differ, by name.
func Diff(old, next db.Values) Changes {
	changes := Changes{}
	for name, value := range next {
		before, after := plain(old[name]), plain(value)
		if !reflect.DeepEqual(before, after) {
			changes[name] = models.AuditChange{Old: before, New: after}
		}
	}

	return changes
}

func Created(values db.Values) Changes {
	return Diff(db.Values{}, values)
}

func Deleted(values db.Values) Changes {
	changes := Changes{}
	for name, value := range values {
		if before := plain(value); before != nil {
			changes[name] = models.AuditChange{Old: before}
		}
	}

	return changes
}

func redact(changes Changes) map[string]models.AuditChange {
	safe := map[string]models.AuditChange{}
	for name, change := range changes {
		if isSecret(name) {
			change = models.AuditChange{Old: hidden(change.Old), New: hidden(change.New)}
		}
		safe[name] = change
	}

	return safe
}

func isSecret(name string) bool {
	for _, word := range []string{"password", "token", "secret", "hash"} {
		if name == word || strings.HasSuffix(name, "_"+word) {
			return true
		}
	}

	return false
}

func hidden(value any) any {
	if value == nil {
		return nil
	}

	return "[hidden]"
}

func plain(value any) any {
	v := reflect.ValueOf(value)
	for v.IsValid() && v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if !v.IsValid() {
		return nil
	}

	if moment, ok := v.Interface().(time.Time); ok {
		return moment.UTC().Truncate(time.Second)
	}

	return v.Interface()
}

func optional[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}

	return &value
}

type originKey struct{}

// CaptureOrigin remembers the caller's IP address for entries recorded later in
// the request.
type CaptureOrigin struct{}

func (CaptureOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(context.WithValue(r.Context(), originKey{}, r.IP())))
}

func origin(ctx context.Context) string {
	ip, _ := ctx.Value(originKey{}).(string)

	return ip
}
