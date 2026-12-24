package subscriptions

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/companies"
	"app/lists"
	"app/models"
	"app/settings"
	"app/subscription"
	"app/tenant"
)

const endingSoon = "ending"

type filters struct {
	lists.Query
	State string `json:"state"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	companies := billable(r)
	if query.State != "" {
		ids, err := idsIn(r, query.State)
		if err != nil {
			return web.Fail(err)
		}
		companies = companies.WhereIn("id", ids)
	}

	found, err := companies.
		Scope(lists.Search[models.Company](query.Search, "name")).
		Scope(lists.Sort[models.Company](query.Sort, "name", "name", "trial_ends_on")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}
	states, err := subscription.All(r, found.Items())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("subscriptions/Index", inertia.Props{
		"companies": found.Map(func(company models.Company) map[string]any {
			return map[string]any{
				"id":            company.ID,
				"name":          company.Name,
				"trial_ends_on": company.TrialEndsOn,
				"state":         states[company.ID],
			}
		}),
		"query": query,
	})
}

func billable(ctx context.Context) *model.Builder[models.Company] {
	return model.Query[models.Company]().Scope(tenant.Chosen(ctx)).WhereEq("is_system", false)
}

// idsIn finds the companies in a state. The state depends on each company's
// date and payments, so the database can't filter by it.
func idsIn(ctx context.Context, state string) ([]int64, error) {
	companies, err := billable(ctx).Get(ctx)
	if err != nil {
		return nil, err
	}
	states, err := subscription.All(ctx, companies)
	if err != nil {
		return nil, err
	}
	current, err := settings.Current(ctx)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for id, found := range states {
		if string(found.Kind) == state || state == endingSoon && found.EndsWithin(current.WarningDays) {
			ids = append(ids, id)
		}
	}

	return ids, nil
}

func Edit(r *web.Request) *web.Response {
	company, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[HistoryQuery]()
	if err != nil {
		return web.Fail(err)
	}
	state, err := subscription.Of(r, company)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := History(r, company, query)
	if err != nil {
		return web.Fail(err)
	}
	if err := showToken(r); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("subscriptions/Edit", inertia.Props{
		"company": map[string]any{"id": company.ID, "name": company.Name},
		"state":   state,
		"billing": map[string]any{
			"enabled":       company.BillingEnabled != nil && *company.BillingEnabled,
			"trial_ends_on": company.TrialEndsOn,
		},
		"next":     nextPeriod(company.Today(r), state),
		"payments": payments,
		"query":    query,
	})
}

type period struct {
	StartsOn date.Date `json:"starts_on"`
	EndsOn   date.Date `json:"ends_on"`
}

// nextPeriod suggests the month that follows what's already covered.
func nextPeriod(today date.Date, state subscription.State) period {
	starts := today
	if state.EndsOn != nil && !state.EndsOn.Before(today) {
		starts = state.EndsOn.AddDays(1)
	}

	return period{StartsOn: starts, EndsOn: starts.AddMonths(1).AddDays(-1)}
}

type BillingForm struct {
	Enabled     bool       `json:"enabled"`
	TrialEndsOn *date.Date `json:"trial_ends_on"`
}

func (f *BillingForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TrialEndsOn, rule.Date).Label("end of the trial"))
}

func Update(r *web.Request) *web.Response {
	company, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BillingForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateBilling(r, &company, actions.BillingInput{Enabled: form.Enabled, TrialEndsOn: form.TrialEndsOn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Billing of "+company.Name+" saved.")

	return web.Back()
}

// FromRoute finds the company in the URL. Only a Super Admin gets this far.
func FromRoute(r *web.Request) (models.Company, error) {
	return companies.FromRoute(r)
}

const tokenKey = "payment_token"

// RedirectWithToken goes to the page that shows a new token. The session is
// stored, so it gets the token encrypted.
func RedirectWithToken(r *web.Request, company models.Company, token string) *web.Response {
	encrypted, err := crypt.EncryptString(r, token)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash(tokenKey, encrypted)

	return web.RedirectRoute("subscriptions.edit", "company", company.ID)
}

// showToken hands the token to the page once, outside of its props, so it stays
// out of the browser's history.
func showToken(r *web.Request) error {
	encrypted, ok := r.Session().Pull[string](tokenKey)
	if !ok {
		return nil
	}
	token, err := crypt.DecryptString(r, encrypted)
	if err != nil {
		return err
	}
	inertia.Flash(r, "token", token)

	return nil
}
