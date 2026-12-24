package paymenttokens

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/subscriptionpayments"
	"app/handlers/subscriptions"
)

// Store replaces the token of a payment, such as when the company lost it.
func Store(r *web.Request) *web.Response {
	company, payment, err := subscriptionpayments.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	token, err := actions.ReissueToken(r, &company, &payment)
	if err != nil {
		return web.Fail(err)
	}

	return subscriptions.RedirectWithToken(r, company, token)
}
