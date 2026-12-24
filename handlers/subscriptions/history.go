package subscriptions

import (
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/lists"
	"app/models"
)

type HistoryQuery struct {
	lists.Query
	Status string `json:"status"`
}

// History lists a company's payments, the latest period first.
func History(r *web.Request, company models.Company, query HistoryQuery) (*pagination.Paginator[map[string]any], error) {
	payments, err := model.Query[models.SubscriptionPayment]().
		WhereEq("company_id", company.ID).
		WhereEqIf(query.Status != "", "status", query.Status).
		Scope(lists.Search[models.SubscriptionPayment](query.Search, "plan", "note")).
		Scope(lists.Sort[models.SubscriptionPayment](query.Sort, "-starts_on", "starts_on", "amount", "created_at")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return nil, err
	}

	return payments.Map(func(payment models.SubscriptionPayment) map[string]any {
		return map[string]any{
			"id":         payment.ID,
			"plan":       payment.Plan,
			"amount":     payment.Amount,
			"starts_on":  payment.StartsOn,
			"ends_on":    payment.EndsOn,
			"note":       payment.Note,
			"status":     payment.Status,
			"created_at": payment.CreatedAt,
		}
	}), nil
}
