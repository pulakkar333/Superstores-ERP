// Package outbox records every attempt to send an email.
package outbox

import (
	"context"
	"log/slog"
	"regexp"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/mail/resend"
	"go.laravel.com/mail/ses"
	"go.laravel.com/model"

	"app/models"
)

// Transport sends through another transport and records what happened. It stores
// no body, because bodies hold links that let people into an account.
type Transport struct {
	Through mail.Transport
}

// Mailers wraps the framework's own mailers, under the names that MAIL_MAILER
// selects.
func Mailers(cfg *config.Config) map[string]mail.Transport {
	return map[string]mail.Transport{
		"log":    Transport{mail.LogTransport{}},
		"resend": Transport{&resend.Transport{Key: cfg.Mail.Resend.Key}},
		"ses":    Transport{ses.New(cfg.Mail.SES)},
	}
}

// Send returns only the error of the other transport. Failing after the email
// left would make the queue send it again.
func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	err := t.Through.Send(ctx, email)
	if failure := record(ctx, email, err); failure != nil {
		slog.ErrorContext(ctx, "email delivery not recorded", "error", failure)
	}

	return err
}

func record(ctx context.Context, email *mail.Email, failure error) error {
	for _, recipient := range email.To {
		delivery := models.EmailDelivery{
			Recipient: recipient.Email,
			Subject:   shorten(email.Subject, 255),
			Type:      shorten(email.MailableName, 100),
			Status:    models.Sent,
			CreatedAt: date.Now(ctx),
		}
		if failure != nil {
			delivery.Status = models.Failed
			delivery.Error = new(shorten(links.ReplaceAllString(failure.Error(), "[link]"), 500))
		}

		user, err := models.UserByLogin(ctx, recipient.Email)
		if err != nil {
			return err
		}
		if user != nil {
			delivery.UserID = &user.ID
			delivery.CompanyID = &user.CompanyID
		}
		if err := model.Create(ctx, &delivery); err != nil {
			return err
		}
	}

	return nil
}

var links = regexp.MustCompile(`https?://\S+`)

func shorten(text string, longest int) string {
	letters := []rune(text)
	if len(letters) <= longest {
		return text
	}

	return string(letters[:longest-1]) + "…"
}
