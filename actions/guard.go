package actions

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

var (
	errBeyondAccess = web.Errorf(http.StatusForbidden, "This is beyond your own access.")

	// managementPages are the pages nobody may take from themselves.
	managementPages = []string{access.UsersPage, access.RolesPage, access.PageAccessPage}
)

// guarded runs a change to users, roles or access in one transaction. The rules
// that a change can break indirectly are checked on the result: the person keeps
// their own access to the management pages, and a Super Admin remains. Locking
// the company makes changes wait for each other, so two of them can't break a
// rule together.
func guarded(ctx context.Context, company *models.Company, change func(ctx context.Context, actor *access.Access) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Company]().LockForUpdate().Find(ctx, company.ID); err != nil {
			return err
		}

		before, err := actorAccess(ctx)
		if err != nil {
			return err
		}
		if err := change(ctx, before); err != nil {
			return err
		}

		after, err := actorAccess(ctx)
		if err != nil {
			return err
		}
		for _, page := range managementPages {
			if !after.Page(page).Allows(before.Page(page)) {
				return refuse("This would reduce your own access to Users, Roles or Page Access.")
			}
		}

		if !company.IsSystem {
			return nil
		}

		return requireSuperAdmin(ctx)
	})
}

// actorAccess reads the signed-in user's access as it is now. A console command
// has no user and may do everything.
func actorAccess(ctx context.Context) (*access.Access, error) {
	actor := currentUser(ctx)
	if actor == nil {
		return &access.Access{IsSuperAdmin: true}, nil
	}

	user, err := model.Find[models.User](ctx, actor.ID)
	if err != nil {
		return nil, err
	}

	return access.ForUser(ctx, &user)
}

func currentUser(ctx context.Context) *models.User {
	if auth.ID(ctx) == "" {
		return nil
	}

	return models.CurrentUser(ctx)
}

func isSelf(ctx context.Context, user *models.User) bool {
	actor := currentUser(ctx)

	return actor != nil && actor.ID == user.ID
}

// requireSuperAdmin counts only accounts that are active and never expire.
func requireSuperAdmin(ctx context.Context) error {
	left, err := model.Query[models.User]().
		WhereEq("status", models.Active).
		WhereEq("account_type", models.StandardAccount).
		WhereRelationEq("roles", "kind", models.SuperAdminRole).
		Count(ctx)
	if err != nil {
		return err
	}
	if left == 0 {
		return refuse("The system needs at least one active Super Admin whose access never ends.")
	}

	return nil
}
