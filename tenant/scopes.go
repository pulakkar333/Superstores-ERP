package tenant

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

type scope[T any] = func(*model.Builder[T]) *model.Builder[T]

// Owned keeps the records of the company the request works in.
func Owned[T any](ctx context.Context) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		current := From(ctx)
		if current == nil {
			return nothing(q)
		}

		return q.WhereEq("company_id", current.Company.ID)
	}
}

// Visible is Owned, except that a Super Admin who chose no company sees the
// records of every company.
func Visible[T any](ctx context.Context) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		if current := From(ctx); current != nil && current.IsSuperAdmin && !current.CompanyChosen {
			return q
		}

		return q.Scope(Owned[T](ctx))
	}
}

// Chosen lists companies for a Super Admin: the one they chose, or else all.
func Chosen(ctx context.Context) scope[models.Company] {
	return func(q *model.Builder[models.Company]) *model.Builder[models.Company] {
		current := From(ctx)
		if current == nil || !current.IsSuperAdmin {
			return nothing(q)
		}

		return q.WhereEqIf(current.CompanyChosen, "id", current.Company.ID)
	}
}

// InBranch keeps the records of the branch the user works in.
func InBranch[T any](ctx context.Context) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		current := From(ctx)
		if current == nil || current.Branch == nil {
			return nothing(q)
		}

		return q.WhereEq("company_id", current.Company.ID).WhereEq("branch_id", current.Branch.ID)
	}
}

// InDataPeriod keeps the records whose timestamp column falls in the days the
// user may see, counted in the company's timezone.
func InDataPeriod[T any](ctx context.Context, column string) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		current := From(ctx)
		if current == nil {
			return nothing(q)
		}

		from, until := DataPeriod(current.User, current.Company)
		if from != nil {
			q = q.WhereGe(column, *from)
		}
		if until != nil {
			q = q.WhereLt(column, *until)
		}

		return q
	}
}

func nothing[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.WhereRaw("1 = 0")
}

// DataPeriod returns the first moment a user may see and the first they may not.
func DataPeriod(user *models.User, company models.Company) (from, until *time.Time) {
	location := company.Location()
	if user.DataFrom != nil {
		from = new(user.DataFrom.In(location).UTC())
	}
	if user.DataUntil != nil {
		until = new(user.DataUntil.AddDays(1).In(location).UTC())
	}

	return from, until
}
