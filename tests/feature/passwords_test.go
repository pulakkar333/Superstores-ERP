package feature_test

import (
	"net/url"
	"path"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func resetToken(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()

	emails := mailtest.New(client)
	client.NewBrowser().Post("/forgot-password", url.Values{"email": {user.Email}})

	var token string
	emails.AssertQueued(func(m auth.ResetPasswordEmail, email mail.QueuedEmail) bool {
		link, err := url.Parse(m.URL)
		if err != nil {
			t.Fatal(err)
		}
		token = path.Base(link.Path)

		return email.HasTo(user.Email)
	})

	return token
}

func TestForgotPasswordNeverRevealsWhetherAnAccountExists(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	blocked := client.Create(factories.User.State(factories.Deactivated))

	for _, email := range []string{"nobody@example.com", blocked.Email} {
		client.NewBrowser().Post("/forgot-password", url.Values{"email": {email}}).AssertRedirect("/")
	}

	emails.AssertNothingSent()
}

func TestAResetLinkWorksOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := resetToken(t, client, user)
	form := url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"my-new-password"},
		"password_confirmation": {"my-new-password"},
	}

	client.NewBrowser().Post("/reset-password", form).AssertRedirect("/login")
	client.NewBrowser().Post("/reset-password", form).AssertInvalid("email")
}
