package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

type BranchInput struct {
	Name    string
	Code    string
	Phone   *string
	Address *string
	Status  models.Status
}

func CreateBranch(ctx context.Context, company *models.Company, input BranchInput) (models.Branch, error) {
	branch := models.Branch{
		CompanyID: company.ID,
		Name:      input.Name,
		Code:      input.Code,
		Phone:     input.Phone,
		Address:   input.Address,
		Status:    input.Status,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &branch); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Action:  "branch.created",
			Company: company,
			Subject: branchSubject(&branch),
			Changes: audit.Created(auditedBranch(&branch)),
		})
	})

	return branch, err
}

func UpdateBranch(ctx context.Context, company *models.Company, branch *models.Branch, input BranchInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if input.Status != models.Active {
			if err := mayCloseBranch(ctx, company, branch); err != nil {
				return err
			}
		}

		before := auditedBranch(branch)
		values := db.Values{
			"name":    input.Name,
			"code":    input.Code,
			"phone":   input.Phone,
			"address": input.Address,
			"status":  input.Status,
		}
		if err := model.Update(ctx, branch, values); err != nil {
			return err
		}

		return recordChanges(ctx, "branch.updated", company, branchSubject(branch), audit.Diff(before, values))
	})
}

func MakeMainBranch(ctx context.Context, company *models.Company, branch *models.Branch) error {
	if branch.Status != models.Active {
		return refuse("Only an active branch can be the main branch.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		previous, err := model.Query[models.Branch]().Find(ctx, *company.MainBranchID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, company, db.Values{"main_branch_id": branch.ID}); err != nil {
			return err
		}

		return recordChanges(ctx, "company.main_branch_changed", company, companySubject(company), audit.Diff(
			db.Values{"main_branch": previous.Name},
			db.Values{"main_branch": branch.Name},
		))
	})
}

func DeleteBranch(ctx context.Context, company *models.Company, branch *models.Branch) error {
	if isMainBranch(company, branch) {
		return refuse("The main branch can't be deleted. Make another branch the main one first.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		members, err := db.Table("branch_user").WhereEq("company_id", company.ID).WhereEq("branch_id", branch.ID).Count(ctx)
		if err != nil {
			return err
		}
		if members > 0 {
			return refuse(fmt.Sprintf("%s still has %s. Move them to another branch first.", branch.Name, people(members)))
		}

		if err := audit.Record(ctx, audit.Entry{
			Action:  "branch.deleted",
			Company: company,
			Subject: branchSubject(branch),
			Changes: audit.Deleted(auditedBranch(branch)),
		}); err != nil {
			return err
		}

		return model.Delete(ctx, branch)
	})
}

// mayCloseBranch refuses to leave the company without an active main branch, or
// a user without a branch to work in.
func mayCloseBranch(ctx context.Context, company *models.Company, branch *models.Branch) error {
	if isMainBranch(company, branch) {
		return refuse("The main branch can't be deactivated. Make another branch the main one first.")
	}

	stranded, err := db.Table("branch_user").
		WhereEq("company_id", company.ID).
		WhereEq("branch_id", branch.ID).
		WhereNotExists(db.Table("branch_user as other").
			Join("branches", "branches.id", "=", "other.branch_id").
			WhereColumn("other.user_id", "=", "branch_user.user_id").
			WhereNe("other.branch_id", branch.ID).
			WhereEq("branches.status", models.Active)).
		Count(ctx)
	if err != nil {
		return err
	}
	if stranded > 0 {
		return refuse(fmt.Sprintf("%s is the only active branch of %s. Give them another branch first.", branch.Name, people(stranded)))
	}

	return nil
}

func isMainBranch(company *models.Company, branch *models.Branch) bool {
	return company.MainBranchID != nil && *company.MainBranchID == branch.ID
}

func people(count int) string {
	if count == 1 {
		return "1 user"
	}

	return fmt.Sprintf("%d users", count)
}

func branchSubject(branch *models.Branch) audit.Subject {
	return audit.Subject{Type: "branch", ID: branch.ID, Name: branch.Name}
}

func auditedBranch(branch *models.Branch) db.Values {
	return db.Values{
		"name":    branch.Name,
		"code":    branch.Code,
		"phone":   branch.Phone,
		"address": branch.Address,
		"status":  branch.Status,
	}
}
