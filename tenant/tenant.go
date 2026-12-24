// Package tenant decides which company and branch a request works in. Both come
// from the signed-in user. Only a Super Admin may choose another company, with
// the "company" query parameter.
package tenant

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Tenant struct {
	User         *models.User
	IsSuperAdmin bool
	// Home is the user's own company. Company is another one only while a Super
	// Admin works in it.
	Home          models.Company
	Company       models.Company
	CompanyChosen bool
	Branch        *models.Branch
	Branches      []models.Branch
}

type contextKey struct{}

// From returns nil for a guest.
func From(ctx context.Context) *Tenant {
	current, _ := ctx.Value(contextKey{}).(*Tenant)

	return current
}

func With(ctx context.Context, current *Tenant) context.Context {
	return context.WithValue(ctx, contextKey{}, current)
}

type Resolve struct{}

func (Resolve) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	current, err := ForUser(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if chosen := r.URL.Query().Get("company"); chosen != "" && current.IsSuperAdmin {
		if err := current.choose(r, chosen); err != nil {
			return web.Fail(err)
		}
	}

	if err := markSeen(r, user); err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(With(r.Context(), current)))
}

// ForUser resolves the company and branch a user works in by default.
func ForUser(ctx context.Context, user *models.User) (*Tenant, error) {
	company, err := model.Find[models.Company](ctx, user.CompanyID)
	if err != nil {
		return nil, err
	}

	isSuperAdmin, err := IsSuperAdmin(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	branches, err := model.Query[models.Branch]().
		WhereEq("company_id", company.ID).
		WhereEq("status", models.Active).
		WhereRelationEq("users", "id", user.ID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return &Tenant{
		User:         user,
		IsSuperAdmin: isSuperAdmin,
		Home:         company,
		Company:      company,
		Branch:       pick(branches, user.CurrentBranchID, company.MainBranchID),
		Branches:     branches,
	}, nil
}

func IsSuperAdmin(ctx context.Context, userID int64) (bool, error) {
	return db.Table("role_user").
		Join("roles", "roles.id", "=", "role_user.role_id").
		Join("companies", "companies.id", "=", "roles.company_id").
		WhereEq("role_user.user_id", userID).
		WhereEq("roles.kind", models.SuperAdminRole).
		WhereEq("companies.is_system", true).
		Exists(ctx)
}

func (t *Tenant) choose(ctx context.Context, id string) error {
	company, err := model.Find[models.Company](ctx, id)
	if err != nil {
		return err
	}

	t.CompanyChosen = true
	if company.ID == t.Company.ID {
		return nil
	}

	branches, err := model.Query[models.Branch]().
		WhereEq("company_id", company.ID).
		WhereEq("status", models.Active).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return err
	}

	t.Company = company
	t.Branches = branches
	t.Branch = pick(branches, nil, company.MainBranchID)

	return nil
}

// Query returns the parameter that keeps a Super Admin in the chosen company.
func (t *Tenant) Query() string {
	if t == nil || !t.CompanyChosen {
		return ""
	}

	return strconv.FormatInt(t.Company.ID, 10)
}

func pick(branches []models.Branch, preferred ...*int64) *models.Branch {
	for _, id := range preferred {
		index := slices.IndexFunc(branches, func(branch models.Branch) bool {
			return id != nil && branch.ID == *id
		})
		if index >= 0 {
			return &branches[index]
		}
	}

	if len(branches) > 0 {
		return &branches[0]
	}

	return nil
}

const seenEvery = time.Minute

func markSeen(ctx context.Context, user *models.User) error {
	now := date.Now(ctx)
	if user.LastSeenAt != nil && now.Sub(*user.LastSeenAt) < seenEvery {
		return nil
	}

	_, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"last_seen_at": now})

	return err
}
