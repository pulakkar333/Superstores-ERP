package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

// CompanyTable is a table whose rows go when their company is deleted.
type CompanyTable struct {
	Name string
	// Label names the rows in the summary shown before deleting. Links between
	// records have none.
	Label string
}

// CompanyTables lists every table with a company_id, those that refer to others
// first. A test fails when a new table is missing here.
var CompanyTables = []CompanyTable{
	{Name: "announcement_reads"},
	{Name: "announcements", Label: "Announcements"},
	{Name: "email_deliveries"},
	{Name: "subscription_payments", Label: "Payments"},
	{Name: "navigation_items"},
	{Name: "role_element_rules"},
	{Name: "element_rules"},
	{Name: "role_pages"},
	{Name: "company_pages"},
	{Name: "role_user"},
	{Name: "branch_user"},
	{Name: "roles", Label: "Roles"},
	{Name: "users", Label: "Users"},
	{Name: "branches", Label: "Branches"},
}

type Impact struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// CompanyImpact counts what deleting a company would delete.
func CompanyImpact(ctx context.Context, company *models.Company) ([]Impact, error) {
	impact := []Impact{}
	for _, table := range CompanyTables {
		if table.Label == "" {
			continue
		}
		count, err := db.Table(table.Name).WhereEq("company_id", company.ID).Count(ctx)
		if err != nil {
			return nil, err
		}
		impact = append(impact, Impact{Label: table.Label, Count: count})
	}

	return impact, nil
}

// DeleteCompany deletes a company with everything it owns. Only its audit
// history stays.
func DeleteCompany(ctx context.Context, company *models.Company) error {
	if company.IsSystem {
		return refuse("The system company can't be deleted.")
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Company]().LockForUpdate().Find(ctx, company.ID); err != nil {
			return err
		}

		impact, err := CompanyImpact(ctx, company)
		if err != nil {
			return err
		}
		values := auditedCompany(company)
		for _, table := range impact {
			values[table.Label] = table.Count
		}
		if err := audit.Record(ctx, audit.Entry{
			Action:  "company.deleted",
			Company: company,
			Subject: companySubject(company),
			Changes: audit.Deleted(values),
		}); err != nil {
			return err
		}

		if err := model.Update(ctx, company, db.Values{"main_branch_id": nil}); err != nil {
			return err
		}
		for _, table := range CompanyTables {
			if _, err := db.Table(table.Name).WhereEq("company_id", company.ID).Delete(ctx); err != nil {
				return err
			}
		}

		return model.Delete(ctx, company)
	})
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return refuse(company.Name + " has records that can't be deleted. Deactivate it instead.")
	}

	return err
}
