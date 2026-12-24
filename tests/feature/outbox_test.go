package feature_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/outbox"
	"app/tests"
)

type brokenMailer struct{ err error }

func (m brokenMailer) Send(context.Context, *mail.Email) error { return m.err }

func TestAFailedEmailIsRecordedWithoutLinks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	refused := errors.New("rejected https://example.com/reset-password/secret-token by the server")
	email := &mail.Email{
		MailableName: "auth.ResetPasswordEmail",
		To:           []mail.Address{{Email: user.Email}, {Email: "stranger@example.com"}},
		Subject:      "Reset your password",
		Text:         "Open https://example.com/reset-password/secret-token",
	}

	if err := (outbox.Transport{Through: brokenMailer{refused}}).Send(client.Context(), email); !errors.Is(err, refused) {
		t.Fatalf("the queue got %v instead of the mailer's error, so it can't retry", err)
	}

	attempts, err := model.Query[models.EmailDelivery]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Fatalf("%d attempts were recorded, not 2", len(attempts))
	}
	first, second := attempts[0], attempts[1]
	if first.Status != models.Failed || first.UserID == nil || *first.UserID != user.ID {
		t.Errorf("the failed attempt isn't linked to the user: %+v", first)
	}
	if first.Error == nil || strings.Contains(*first.Error, "secret-token") {
		t.Errorf("the error is missing or holds the link: %v", first.Error)
	}
	if second.UserID != nil || second.CompanyID != nil {
		t.Errorf("an unknown address was linked to a user: %+v", second)
	}
}
