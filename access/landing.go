package access

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// LandingPage returns the route a user starts on: the first landing page among
// their roles that they can open, and otherwise the dashboard.
func LandingPage(ctx context.Context, user *models.User) (string, error) {
	current, err := ForUser(ctx, user)
	if err != nil {
		return "", err
	}

	pages, err := model.Query[models.Role]().
		WhereRelationEq("users", "id", user.ID).
		WhereNotNull("landing_page").
		OrderBy("name").
		Pluck[string](ctx, "landing_page")
	if err != nil {
		return "", err
	}

	for _, name := range append(pages, "dashboard") {
		if _, ok := Find(name); ok && current.Page(name).Allows(Read) {
			return name, nil
		}
	}

	return "profile.edit", nil
}
