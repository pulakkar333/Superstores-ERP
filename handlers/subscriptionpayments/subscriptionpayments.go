package subscriptionpayments

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/subscriptions"
	"app/models"
)

type NewPayment struct {
	Plan      string          `json:"plan"`
	Amount    numeric.Decimal `json:"amount"`
	StartsOn  date.Date       `json:"starts_on"`
	EndsOn    date.Date       `json:"ends_on"`
	Note      *string         `json:"note"`
	WithToken bool            `json:"with_token"`
}

func (f *NewPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Plan, rule.Required, rule.Max(60)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 9_999_999_999)),
		rule.Field(&f.StartsOn, rule.Required).Label("first day"),
		rule.Field(&f.EndsOn, rule.Required, rule.AfterOrEqual(&f.StartsOn).Message("The last day can't be before the first.")).Label("last day"),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	company, err := subscriptions.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewPayment]()
	if err != nil {
		return web.Fail(err)
	}

	_, token, err := actions.RecordPayment(r, &company, actions.PaymentInput(form))
	if err != nil {
		return web.Fail(err)
	}
	if token != "" {
		return subscriptions.RedirectWithToken(r, company, token)
	}
	inertia.Flash(r, "toast", "Payment recorded.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	company, payment, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VoidPayment(r, &company, &payment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Payment voided. It no longer counts.")

	return web.Back()
}

// FromRoute finds the payment in the URL among those of the company in the URL.
func FromRoute(r *web.Request) (models.Company, models.SubscriptionPayment, error) {
	company, err := subscriptions.FromRoute(r)
	if err != nil {
		return company, models.SubscriptionPayment{}, err
	}
	payment, err := model.Query[models.SubscriptionPayment]().WhereEq("company_id", company.ID).FromRoute(r, "payment")

	return company, payment, err
}
