package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

// SetTheme changes a company's colors. nil goes back to the default color.
func SetTheme(ctx context.Context, company *models.Company, accent, sidebar *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		values := db.Values{"theme_accent": accent, "theme_sidebar": sidebar}
		changes := audit.Diff(db.Values{"theme_accent": company.ThemeAccent, "theme_sidebar": company.ThemeSidebar}, values)
		if err := model.Update(ctx, company, values); err != nil {
			return err
		}

		return recordChanges(ctx, "company.theme_changed", company, companySubject(company), changes)
	})
}
