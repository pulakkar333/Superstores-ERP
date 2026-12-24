package tenant

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// ForNewRecord returns the company a new record belongs to. A Super Admin has to
// choose one, so nothing lands in the system company by accident.
func ForNewRecord(ctx context.Context) (models.Company, error) {
	current := From(ctx)
	if current == nil || current.IsSuperAdmin && !current.CompanyChosen {
		return models.Company{}, &web.InputError{Fields: validation.Errors{
			{Field: "action", Messages: []string{"Choose a company first."}},
		}}
	}

	return current.Company, nil
}
