package dashboard

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
	"app/settings"
	"app/subscription"
)

const mostUrgent = 8

type overview struct {
	Companies int `json:"companies"`
	Lapsed    int `json:"lapsed"`
	Ending    int `json:"ending"`
	// Urgent holds the lapsed companies first, then those that end soonest.
	Urgent []companyState `json:"urgent"`
}

type companyState struct {
	ID    int64              `json:"id"`
	Name  string             `json:"name"`
	State subscription.State `json:"state"`
}

// companyStates finds the companies whose subscription needs attention.
func companyStates(ctx context.Context) (overview, error) {
	found := overview{Urgent: []companyState{}}
	companies, err := model.Query[models.Company]().
		WhereEq("is_system", false).
		WhereEq("status", models.Active).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return found, err
	}
	states, err := subscription.All(ctx, companies)
	if err != nil {
		return found, err
	}
	current, err := settings.Current(ctx)
	if err != nil {
		return found, err
	}

	found.Companies = len(companies)
	for _, company := range companies {
		state := states[company.ID]
		switch {
		case state.Kind == subscription.Lapsed:
			found.Lapsed++
		case state.EndsWithin(current.WarningDays):
			found.Ending++
		default:
			continue
		}
		found.Urgent = append(found.Urgent, companyState{company.ID, company.Name, state})
	}

	slices.SortStableFunc(found.Urgent, func(a, b companyState) int {
		return cmp.Compare(urgency(a.State), urgency(b.State))
	})
	found.Urgent = found.Urgent[:min(mostUrgent, len(found.Urgent))]

	return found, nil
}

func urgency(state subscription.State) int {
	if state.Kind == subscription.Lapsed {
		return -1
	}

	return state.DaysLeft
}
