package factories

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/access"
	"app/models"
)

// Company makes a company with a main branch, a Company Admin role, the standard
// pages and no bill to pay.
var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{
		Name:           fake.Unique().Company(),
		BillingEnabled: new(false),
	}
}).AfterCreating(func(ctx context.Context, company *models.Company) error {
	branch := models.Branch{CompanyID: company.ID, Name: "Main Branch", Code: "MAIN"}
	if err := model.Create(ctx, &branch); err != nil {
		return err
	}
	if err := model.Update(ctx, company, db.Values{"main_branch_id": branch.ID}); err != nil {
		return err
	}

	if err := access.EnableStandardPages(ctx, company.ID); err != nil {
		return err
	}

	return model.Create(ctx, &models.Role{
		CompanyID: company.ID,
		Name:      "Company Admin",
		Kind:      models.CompanyAdminRole,
	})
})

var Branch = factory.New(func(fake *factory.Faker) models.Branch {
	return models.Branch{
		Name: fake.Unique().Company() + " Branch",
		Code: strings.ToUpper(str.Random(8)),
	}
}).For(Company)

var Role = factory.New(func(fake *factory.Faker) models.Role {
	return models.Role{Name: fake.Unique().Company() + " Team"}
}).For(Company)
