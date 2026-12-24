package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/access"
	"app/announcements"
	"app/models"
	"app/navigation"
	"app/settings"
	"app/subscription"
	"app/tenant"
	"app/theme"
)

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   nil,
	}

	current := tenant.From(r)
	if current == nil {
		return props, nil
	}

	menu, err := navigation.Menu(r)
	if err != nil {
		return nil, err
	}
	pageAccess, err := access.Shared(r, r.Route().Name)
	if err != nil {
		return nil, err
	}
	messages, err := announcements.For(r, current.User, current.Home)
	if err != nil {
		return nil, err
	}
	subscribed, err := subscriptionNotice(r, current)
	if err != nil {
		return nil, err
	}
	props["menu"] = menu
	props["access"] = pageAccess
	props["currentAnnouncements"] = messages
	props["subscriptionNotice"] = subscribed
	props["companyTheme"] = theme.CSS(current.Home)
	if current.IsSuperAdmin {
		props["allCompanies"] = inertia.Optional(companyOptions)
	}

	props["auth"] = map[string]any{
		"user": map[string]any{
			"id":        current.User.ID,
			"name":      current.User.Name,
			"username":  current.User.Username,
			"email":     current.User.Email,
			"themeMode": current.User.ThemeMode,
		},
		"isSuperAdmin": current.IsSuperAdmin,
		"company": map[string]any{
			"id":       current.Company.ID,
			"name":     current.Company.Name,
			"timezone": current.Company.Timezone,
		},
		"chosenCompany": current.Query(),
		"branch":        branchOption(current.Branch),
		"branches":      branchOptions(current),
	}

	return props, nil
}

type notice struct {
	subscription.State
	// CanRenew is whether the user may open the page where a token is entered.
	CanRenew bool `json:"canRenew"`
}

// subscriptionNotice tells everyone when the company is read-only, and those who
// can do something about it a few days before.
func subscriptionNotice(ctx context.Context, current *tenant.Tenant) (*notice, error) {
	state, err := subscription.Of(ctx, current.Company)
	if err != nil || state.Kind == subscription.Free {
		return nil, err
	}
	may, err := access.Of(ctx)
	if err != nil {
		return nil, err
	}
	limits, err := settings.Current(ctx)
	if err != nil {
		return nil, err
	}

	canRenew := may.Page(access.SubscriptionPage).Allows(access.Edit)
	if state.Kind == subscription.Lapsed || canRenew && state.EndsWithin(limits.WarningDays) {
		return &notice{State: state, CanRenew: canRenew}, nil
	}

	return nil, nil
}

func companyOptions(ctx context.Context) ([]option, error) {
	return db.Table("companies").Select("id", "name").OrderBy("name").Get[option](ctx)
}

type option struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

func branchOption(branch *models.Branch) *option {
	if branch == nil {
		return nil
	}

	return &option{ID: branch.ID, Name: branch.Name}
}

func branchOptions(current *tenant.Tenant) []option {
	options := []option{}
	for _, branch := range current.Branches {
		options = append(options, option{ID: branch.ID, Name: branch.Name})
	}

	return options
}

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "The page expired. Please try again.")
	}

	return nil
}

// rootTheme lets the first page load in the user's and the company's colors,
// before React starts.
func rootTheme(r *web.Request, next web.Next) *web.Response {
	if current := tenant.From(r); current != nil {
		inertia.ViewData(r, "theme", current.User.ThemeMode)
		inertia.ViewData(r, "companyTheme", theme.CSS(current.Home))
	}

	return next(r)
}
