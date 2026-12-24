// Package subscription works out what a company has paid for today.
package subscription

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type Kind string

const (
	// Free companies aren't billed.
	Free  Kind = "free"
	Trial Kind = "trial"
	Paid  Kind = "paid"
	// Lapsed companies can read everything but change nothing.
	Lapsed Kind = "lapsed"
)

type State struct {
	Kind Kind   `json:"kind"`
	Plan string `json:"plan"`
	// EndsOn is the last day that's covered without a gap. For a lapsed company
	// it's the last day that was, or nil when there never was one.
	EndsOn *date.Date `json:"endsOn"`
	// DaysLeft is 0 on the last day.
	DaysLeft int `json:"daysLeft"`
}

// EndsWithin reports whether the company has at most this many days left.
func (s State) EndsWithin(days int) bool {
	return (s.Kind == Trial || s.Kind == Paid) && s.DaysLeft <= days
}

func Of(ctx context.Context, company models.Company) (State, error) {
	states, err := All(ctx, []models.Company{company})

	return states[company.ID], err
}

// All returns the state of each company by its ID.
func All(ctx context.Context, companies []models.Company) (map[int64]State, error) {
	billed := []int64{}
	for _, company := range companies {
		if isBilled(company) {
			billed = append(billed, company.ID)
		}
	}

	payments := map[int64][]models.SubscriptionPayment{}
	if len(billed) > 0 {
		found, err := model.Query[models.SubscriptionPayment]().
			WhereIn("company_id", billed).
			WhereEq("status", models.ActivePayment).
			OrderBy("starts_on").
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, payment := range found {
			payments[payment.CompanyID] = append(payments[payment.CompanyID], payment)
		}
	}

	states := map[int64]State{}
	for _, company := range companies {
		states[company.ID] = on(company.Today(ctx), company, payments[company.ID])
	}

	return states, nil
}

func isBilled(company models.Company) bool {
	return !company.IsSystem && company.BillingEnabled != nil && *company.BillingEnabled
}

// on works out the state for a day from payments in the order they start.
func on(today date.Date, company models.Company, payments []models.SubscriptionPayment) State {
	if !isBilled(company) {
		return State{Kind: Free}
	}

	state := State{Kind: Lapsed}
	until := today.AddDays(-1)
	last := company.TrialEndsOn
	if last != nil && last.After(until) {
		state.Kind = Trial
		until = *last
	}

	for _, payment := range payments {
		if !payment.StartsOn.After(today) && !payment.EndsOn.Before(today) {
			state.Kind = Paid
			state.Plan = payment.Plan
		}
		if !payment.StartsOn.After(until.AddDays(1)) && payment.EndsOn.After(until) {
			until = payment.EndsOn
		}
		if payment.EndsOn.Before(today) && (last == nil || payment.EndsOn.After(*last)) {
			last = &payment.EndsOn
		}
	}

	if state.Kind == Lapsed {
		state.EndsOn = last

		return state
	}
	state.EndsOn = &until
	state.DaysLeft = today.DaysUntil(until)

	return state
}
