package companysubscriptions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/subscriptions"
	"app/subscription"
	"app/tenant"
)

// Show is a company's own view of its subscription.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[subscriptions.HistoryQuery]()
	if err != nil {
		return web.Fail(err)
	}

	company := tenant.From(r).Company
	state, err := subscription.Of(r, company)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := subscriptions.History(r, company, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("subscription/Show", inertia.Props{
		"company":  map[string]any{"name": company.Name, "isSystem": company.IsSystem},
		"state":    state,
		"payments": payments,
		"query":    query,
	})
}
