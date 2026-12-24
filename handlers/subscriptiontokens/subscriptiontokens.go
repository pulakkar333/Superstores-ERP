package subscriptiontokens

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/tenant"
)

type EnterToken struct {
	Token string `json:"token"`
}

func (f *EnterToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	company, err := tenant.ForNewRecord(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EnterToken]()
	if err != nil {
		return web.Fail(err)
	}

	payment, err := actions.RedeemToken(r, &company, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Thank you. "+payment.Plan+" is active until "+payment.EndsOn.Format("2 January 2006")+".")

	return web.Back()
}
