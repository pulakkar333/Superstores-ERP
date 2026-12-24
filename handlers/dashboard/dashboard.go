package dashboard

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/access"
	"app/lists"
	"app/models"
	"app/subscription"
	"app/tenant"
)

// onlineFor is how long someone counts as online after their last request.
const onlineFor = 5 * time.Minute

func Index(r *web.Request) *web.Response {
	query, err := r.Query[lists.Query]()
	if err != nil {
		return web.Fail(err)
	}
	may, err := access.Of(r)
	if err != nil {
		return web.Fail(err)
	}

	current := tenant.From(r)
	allCompanies := current.IsSuperAdmin && !current.CompanyChosen
	props := inertia.Props{"query": query}

	if may.Page(access.UsersPage).Allows(access.Read) {
		if props["online"], err = online(r, query); err != nil {
			return web.Fail(err)
		}
		if props["people"], err = countPeople(r); err != nil {
			return web.Fail(err)
		}
		props["can"] = map[string]bool{
			"suspend":         may.Allows("users.status.update", "PUT"),
			"signOut":         may.Allows("users.sessions.destroy", "DELETE"),
			"signOutEveryone": !allCompanies && (may.IsSuperAdmin || may.IsCompanyAdmin),
		}
	}
	if !allCompanies && !current.Company.IsSystem && may.Page(access.SubscriptionPage).Allows(access.Read) {
		if props["subscription"], err = subscription.Of(r, current.Company); err != nil {
			return web.Fail(err)
		}
	}
	if allCompanies {
		if props["companyStates"], err = companyStates(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", props)
}

func online(r *web.Request, query lists.Query) (*pagination.Paginator[map[string]any], error) {
	fields, err := access.FieldsOf(r, access.UsersPage)
	if err != nil {
		return nil, err
	}

	users, err := seenRecently(r).
		Scope(lists.Search[models.User](query.Search, "name", "username")).
		Scope(lists.Sort[models.User](query.Sort, "name", "name", "last_seen_at")).
		With("company", "branches").
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return nil, err
	}

	return users.Map(func(user models.User) map[string]any {
		return fields.Hide(map[string]any{
			"id":           user.ID,
			"name":         user.Name,
			"username":     user.Username,
			"company":      user.Company.Name,
			"branches":     workingBranch(user),
			"last_seen_at": user.LastSeenAt,
		})
	}), nil
}

func workingBranch(user models.User) *string {
	for _, branch := range user.Branches {
		if user.CurrentBranchID != nil && branch.ID == *user.CurrentBranchID {
			return &branch.Name
		}
	}

	return nil
}

func seenRecently(ctx context.Context) *model.Builder[models.User] {
	return model.Query[models.User]().
		Scope(tenant.Visible[models.User](ctx)).
		WhereGt("last_seen_at", date.Now(ctx).Add(-onlineFor))
}

type people struct {
	Online int `json:"online"`
	Active int `json:"active"`
	Locked int `json:"locked"`
}

func countPeople(ctx context.Context) (people, error) {
	var counts people
	var err error
	if counts.Online, err = seenRecently(ctx).Count(ctx); err != nil {
		return counts, err
	}

	users := model.Query[models.User]().Scope(tenant.Visible[models.User](ctx))
	if counts.Active, err = users.WhereEq("status", models.Active).Count(ctx); err != nil {
		return counts, err
	}
	counts.Locked, err = users.WhereGt("locked_until", date.Now(ctx)).Count(ctx)

	return counts, err
}
