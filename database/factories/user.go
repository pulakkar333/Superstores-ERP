package factories

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// User makes a user whose password is "password" and who belongs to their
// company's main branch.
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Username:        fake.Unique().UserName(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
}).For(Company).AfterCreating(func(ctx context.Context, user *models.User) error {
	branch, err := db.Table("companies").WhereEq("id", user.CompanyID).Value[int64](ctx, "main_branch_id")
	if err != nil {
		return err
	}

	return db.Table("branch_user").Insert(ctx, db.Values{
		"company_id": user.CompanyID,
		"user_id":    user.ID,
		"branch_id":  branch,
	})
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Deactivated(_ *factory.Faker, user *models.User) {
	user.Status = models.Inactive
}

func Locked(fake *factory.Faker, user *models.User) {
	user.LockedUntil = new(fake.Now().Add(15 * time.Minute))
}

func Temporary(from, until *date.Date) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.AccountType = models.TemporaryAccount
		user.AccessFrom = from
		user.AccessUntil = until
	}
}

func Demo(days int64) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.AccountType = models.DemoAccount
		user.DemoDays = &days
	}
}
