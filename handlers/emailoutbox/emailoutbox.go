package emailoutbox

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lists"
	"app/models"
	"app/tenant"
)

type filters struct {
	lists.Query
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	found, err := model.Query[models.EmailDelivery]().
		Scope(tenant.Visible[models.EmailDelivery](r)).
		Scope(lists.Search[models.EmailDelivery](query.Search, "recipient", "subject")).
		Scope(lists.Sort[models.EmailDelivery](query.Sort, "-created_at", "created_at", "recipient")).
		WhereEqIf(query.Status != "", "status", query.Status).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}
	users, err := existingUsers(r, found.Items())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("email-outbox/Index", inertia.Props{
		"emails": found.Map(func(email models.EmailDelivery) map[string]any {
			row := map[string]any{
				"id":         email.ID,
				"recipient":  email.Recipient,
				"subject":    email.Subject,
				"status":     email.Status,
				"error":      email.Error,
				"created_at": email.CreatedAt,
				"user":       nil,
			}
			if email.UserID != nil {
				if user, ok := users[*email.UserID]; ok {
					row["user"] = user
				}
			}

			return row
		}),
		"query": query,
	})
}

type recipient struct {
	ID        int64  `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	CompanyID int64  `json:"companyId" db:"company_id"`
	Company   string `json:"company" db:"company"`
}

// existingUsers leaves out the users who were deleted after the email.
func existingUsers(ctx context.Context, emails []models.EmailDelivery) (map[int64]recipient, error) {
	ids := []int64{}
	for _, email := range emails {
		if email.UserID != nil {
			ids = append(ids, *email.UserID)
		}
	}

	found, err := db.Table("users").
		Join("companies", "companies.id", "=", "users.company_id").
		WhereIn("users.id", ids).
		Select("users.id", "users.name", "users.company_id", "companies.name as company").
		Get[recipient](ctx)
	if err != nil {
		return nil, err
	}

	users := map[int64]recipient{}
	for _, user := range found {
		users[user.ID] = user
	}

	return users, nil
}
