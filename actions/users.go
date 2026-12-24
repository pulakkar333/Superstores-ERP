package actions

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

type UserInput struct {
	Name        string
	Username    string
	Email       string
	Phone       *string
	AccountType models.AccountType
	AccessFrom  *date.Date
	AccessUntil *date.Date
	DemoDays    *int64
	DataFrom    *date.Date
	DataUntil   *date.Date
	BranchIDs   []int64
	RoleIDs     []int64
}

// UserInputOf returns what the user's form holds now.
func UserInputOf(ctx context.Context, user *models.User) (UserInput, error) {
	branches, err := db.Table("branch_user").WhereEq("user_id", user.ID).OrderBy("branch_id").Pluck[int64](ctx, "branch_id")
	if err != nil {
		return UserInput{}, err
	}
	roles, err := db.Table("role_user").WhereEq("user_id", user.ID).OrderBy("role_id").Pluck[int64](ctx, "role_id")
	if err != nil {
		return UserInput{}, err
	}

	return UserInput{
		Name:        user.Name,
		Username:    user.Username,
		Email:       user.Email,
		Phone:       user.Phone,
		AccountType: user.AccountType,
		AccessFrom:  user.AccessFrom,
		AccessUntil: user.AccessUntil,
		DemoDays:    user.DemoDays,
		DataFrom:    user.DataFrom,
		DataUntil:   user.DataUntil,
		BranchIDs:   branches,
		RoleIDs:     roles,
	}, nil
}

// settled drops the dates that don't belong to the account type.
func (i UserInput) settled() UserInput {
	if i.AccountType != models.TemporaryAccount {
		i.AccessFrom, i.AccessUntil = nil, nil
	}
	if i.AccountType != models.DemoAccount {
		i.DemoDays = nil
	}

	return i
}

func (i UserInput) values() db.Values {
	i = i.settled()

	return db.Values{
		"name":         i.Name,
		"username":     i.Username,
		"email":        i.Email,
		"phone":        i.Phone,
		"account_type": i.AccountType,
		"access_from":  i.AccessFrom,
		"access_until": i.AccessUntil,
		"demo_days":    i.DemoDays,
		"data_from":    i.DataFrom,
		"data_until":   i.DataUntil,
	}
}

func (i UserInput) fill(user *models.User) {
	i = i.settled()
	user.Name = i.Name
	user.Username = i.Username
	user.Email = i.Email
	user.Phone = i.Phone
	user.AccountType = i.AccountType
	user.AccessFrom = i.AccessFrom
	user.AccessUntil = i.AccessUntil
	user.DemoDays = i.DemoDays
	user.DataFrom = i.DataFrom
	user.DataUntil = i.DataUntil
}

// sameLimits reports whether two inputs give the same roles, branches and dates.
func (i UserInput) sameLimits(other UserInput) bool {
	i, other = i.settled(), other.settled()

	return i.AccountType == other.AccountType &&
		same(i.AccessFrom, other.AccessFrom) &&
		same(i.AccessUntil, other.AccessUntil) &&
		same(i.DemoDays, other.DemoDays) &&
		same(i.DataFrom, other.DataFrom) &&
		same(i.DataUntil, other.DataUntil) &&
		sameSet(i.BranchIDs, other.BranchIDs) &&
		sameSet(i.RoleIDs, other.RoleIDs)
}

func same[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func sameSet(a, b []int64) bool {
	return slices.Equal(slices.Compact(slices.Sorted(slices.Values(a))), slices.Compact(slices.Sorted(slices.Values(b))))
}

// CreateUser adds a user whose password nobody knows. They choose their own
// through a password reset link.
func CreateUser(ctx context.Context, company *models.Company, input UserInput) (models.User, error) {
	hashed, err := hash.Make(ctx, str.Random(40))
	if err != nil {
		return models.User{}, err
	}

	return createUser(ctx, company, input, hashed)
}

func createUser(ctx context.Context, company *models.Company, input UserInput, hashed string) (models.User, error) {
	user := models.User{CompanyID: company.ID, Password: hashed}

	err := guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		branch, err := workingBranch(ctx, company, nil, input.BranchIDs)
		if err != nil {
			return err
		}
		user.CurrentBranchID = branch
		input.fill(&user)

		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		if err := syncMemberships(ctx, &user, input); err != nil {
			return err
		}
		if err := requireWithin(ctx, actor, &user); err != nil {
			return err
		}

		values, err := auditedUser(ctx, &user)
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Action:  "user.created",
			Company: company,
			Subject: userSubject(&user),
			Changes: audit.Created(values),
		})
	})

	return user, err
}

func UpdateUser(ctx context.Context, company *models.Company, user *models.User, input UserInput) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}

		current, err := UserInputOf(ctx, user)
		if err != nil {
			return err
		}
		if isSelf(ctx, user) && !current.sameLimits(input) {
			return refuse("You can't change your own roles, branches, access period or data period.")
		}

		before, err := auditedUser(ctx, user)
		if err != nil {
			return err
		}
		branch, err := workingBranch(ctx, company, user.CurrentBranchID, input.BranchIDs)
		if err != nil {
			return err
		}

		values := input.values()
		values["current_branch_id"] = branch
		if input.AccountType == models.DemoAccount && user.AccountType != models.DemoAccount {
			// The demo starts with the next sign-in, not the user's first ever.
			values["first_signed_in_at"] = nil
			values["session_version"] = user.SessionVersion + 1
		}
		if err := model.Update(ctx, user, values); err != nil {
			return err
		}
		if err := syncMemberships(ctx, user, input); err != nil {
			return err
		}
		if err := requireWithin(ctx, actor, user); err != nil {
			return err
		}

		after, err := auditedUser(ctx, user)
		if err != nil {
			return err
		}

		return recordChanges(ctx, "user.updated", company, userSubject(user), audit.Diff(before, after))
	})
}

// SetUserStatus activates, suspends or deactivates an account. Closing it also
// ends its sessions.
func SetUserStatus(ctx context.Context, company *models.Company, user *models.User, status models.Status) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if isSelf(ctx, user) {
			return refuse("You can't change your own status.")
		}
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}

		before := db.Values{"status": user.Status}
		values := db.Values{"status": status}
		if status != models.Active {
			values["session_version"] = user.SessionVersion + 1
			values["last_seen_at"] = nil
		}
		if err := model.Update(ctx, user, values); err != nil {
			return err
		}

		changes := audit.Diff(before, db.Values{"status": status})

		return recordChanges(ctx, "user.status_changed", company, userSubject(user), changes)
	})
}

func UnlockUser(ctx context.Context, company *models.Company, user *models.User) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}
		if err := model.Update(ctx, user, db.Values{"failed_sign_ins": 0, "locked_until": nil}); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{Action: "user.unlocked", Company: company, Subject: userSubject(user)})
	})
}

// EndUserSessions signs a user out everywhere by their next request.
func EndUserSessions(ctx context.Context, company *models.Company, user *models.User) error {
	return guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}
		if err := model.Update(ctx, user, db.Values{"session_version": user.SessionVersion + 1, "last_seen_at": nil}); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{Action: "user.signed_out", Company: company, Subject: userSubject(user)})
	})
}

func DeleteUser(ctx context.Context, company *models.Company, user *models.User) error {
	err := guarded(ctx, company, func(ctx context.Context, actor *access.Access) error {
		if isSelf(ctx, user) {
			return refuse("You can't delete yourself.")
		}
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}

		values, err := auditedUser(ctx, user)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, audit.Entry{
			Action:  "user.deleted",
			Company: company,
			Subject: userSubject(user),
			Changes: audit.Deleted(values),
		}); err != nil {
			return err
		}

		return model.Delete(ctx, user)
	})
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return refuse(user.Name + " has records in the system. Deactivate the account instead.")
	}

	return err
}

// SendResetLink sends the framework's password reset email. The framework
// ignores a second request within a minute.
func SendResetLink(r *web.Request, company *models.Company, user *models.User) error {
	user.Company = company
	if !user.HasAccess(r) && !user.StartsLater(r) {
		return refuse(user.Name + " can't sign in now, so a link would not work. Activate the account or change its dates first.")
	}

	err := guarded(r, company, func(ctx context.Context, actor *access.Access) error {
		if err := mayManage(ctx, actor, user); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{Action: "user.reset_link_sent", Company: company, Subject: userSubject(user)})
	})
	if err != nil {
		return err
	}

	return auth.SendResetLink[models.User](r, user.Email)
}

// mayManage lets people manage themselves and anyone whose access is within
// theirs.
func mayManage(ctx context.Context, actor *access.Access, user *models.User) error {
	if isSelf(ctx, user) {
		return nil
	}

	held, err := access.ForUser(ctx, user)
	if err != nil {
		return err
	}
	if !actor.Covers(held) {
		return errBeyondAccess
	}

	return nil
}

// requireWithin checks the access a user ended up with.
func requireWithin(ctx context.Context, actor *access.Access, user *models.User) error {
	if isSelf(ctx, user) {
		return nil
	}

	given, err := access.ForUser(ctx, user)
	if err != nil {
		return err
	}
	if !actor.Covers(given) {
		return refuse("You can only give roles, branches and dates within your own access.")
	}

	return nil
}

// workingBranch keeps the user's current branch if they still belong to it, and
// otherwise picks an active one of theirs.
func workingBranch(ctx context.Context, company *models.Company, current *int64, ids []int64) (*int64, error) {
	active, err := model.Query[models.Branch]().
		WhereEq("company_id", company.ID).
		WhereEq("status", models.Active).
		WhereIn("id", ids).
		OrderBy("name").
		Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}
	if len(active) == 0 {
		return nil, invalid("branch_ids", "Choose at least one active branch.")
	}
	if current != nil && slices.Contains(active, *current) {
		return current, nil
	}

	return &active[0], nil
}

func userSubject(user *models.User) audit.Subject {
	return audit.Subject{Type: "user", ID: user.ID, Name: user.Name}
}

func auditedUser(ctx context.Context, user *models.User) (db.Values, error) {
	branches, err := model.Query[models.Branch]().
		WhereRelationEq("users", "id", user.ID).
		OrderBy("name").
		Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}

	roles, err := model.Query[models.Role]().
		WhereRelationEq("users", "id", user.ID).
		OrderBy("name").
		Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}

	return db.Values{
		"name":         user.Name,
		"username":     user.Username,
		"email":        user.Email,
		"phone":        user.Phone,
		"status":       user.Status,
		"account_type": user.AccountType,
		"access_from":  user.AccessFrom,
		"access_until": user.AccessUntil,
		"demo_days":    user.DemoDays,
		"data_from":    user.DataFrom,
		"data_until":   user.DataUntil,
		"branches":     branches,
		"roles":        roles,
	}, nil
}

func syncMemberships(ctx context.Context, user *models.User, input UserInput) error {
	if err := syncBranches(ctx, user, input.BranchIDs); err != nil {
		return err
	}

	return syncRoles(ctx, user, input.RoleIDs)
}

func syncBranches(ctx context.Context, user *models.User, ids []int64) error {
	return syncMembership(ctx, "branch_user", "branch_id", user, ids)
}

func syncRoles(ctx context.Context, user *models.User, ids []int64) error {
	return syncMembership(ctx, "role_user", "role_id", user, ids)
}

// syncMembership writes company_id on every row, so the database refuses a
// branch or role of another company.
func syncMembership(ctx context.Context, table, column string, user *models.User, ids []int64) error {
	owned := db.Table(table).WhereEq("company_id", user.CompanyID).WhereEq("user_id", user.ID)

	if _, err := owned.WhereNotIn(column, ids).Delete(ctx); err != nil {
		return err
	}

	rows := make([]db.Values, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, db.Values{"company_id": user.CompanyID, "user_id": user.ID, column: id})
	}
	if len(rows) == 0 {
		return nil
	}

	_, err := db.Table(table).Upsert(ctx, rows, []string{"company_id", "user_id", column}, []string{column})

	return err
}

// CreateSuperAdmin adds a user with the Super Admin role to the system company.
func CreateSuperAdmin(ctx context.Context, input UserInput, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	company, err := models.SystemCompany(ctx)
	if err != nil {
		return models.User{}, err
	}
	role, err := model.Query[models.Role]().
		WhereEq("company_id", company.ID).
		WhereEq("kind", models.SuperAdminRole).
		Sole(ctx)
	if err != nil {
		return models.User{}, err
	}

	input.AccountType = models.StandardAccount
	input.BranchIDs = []int64{*company.MainBranchID}
	input.RoleIDs = []int64{role.ID}

	return createUser(ctx, &company, input, hashed)
}
