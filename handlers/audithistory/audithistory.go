package audithistory

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/lists"
	"app/models"
	"app/tenant"
)

type Filters struct {
	lists.Query
	Action string     `json:"action"`
	Type   string     `json:"type"`
	From   *date.Date `json:"from"`
	Until  *date.Date `json:"until"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := ViewerOf(r)
	if err != nil {
		return web.Fail(err)
	}

	entries, err := viewer.Entries(r, query).
		Scope(lists.Sort[models.AuditEntry](query.Sort, "-created_at", "created_at", "action", "actor_name")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	actions, err := options(r, "action")
	if err != nil {
		return web.Fail(err)
	}
	types, err := options(r, "subject_type")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("audit-history/Index", inertia.Props{
		"entries": entries.Map(viewer.props),
		"actions": actions,
		"types":   types,
		"query":   query,
	})
}

func options(ctx context.Context, column string) ([]string, error) {
	return model.Query[models.AuditEntry]().
		Scope(tenant.Visible[models.AuditEntry](ctx)).
		Distinct().
		OrderBy(column).
		Pluck[string](ctx, column)
}

// Viewer knows what the signed-in user may see of an entry. The history must
// not show a value that is hidden from them on the page it belongs to.
type Viewer struct {
	history  access.Fields
	subjects map[string]subject
}

type subject struct {
	readable bool
	fields   access.Fields
}

var subjectPages = map[string]string{
	"user":    access.UsersPage,
	"role":    access.RolesPage,
	"page":    access.PageAccessPage,
	"branch":  access.BranchesPage,
	"payment": access.SubscriptionPage,
}

func ViewerOf(ctx context.Context) (Viewer, error) {
	current, err := access.Of(ctx)
	if err != nil {
		return Viewer{}, err
	}
	history, err := access.FieldsOf(ctx, access.AuditPage)
	if err != nil {
		return Viewer{}, err
	}

	viewer := Viewer{history: history, subjects: map[string]subject{}}
	for name, page := range subjectPages {
		fields, err := access.FieldsOf(ctx, page)
		if err != nil {
			return Viewer{}, err
		}
		viewer.subjects[name] = subject{readable: current.Page(page).Allows(access.Read), fields: fields}
	}

	return viewer, nil
}

// Entries finds the entries the user may see, before sorting.
func (v Viewer) Entries(ctx context.Context, query Filters) *model.Builder[models.AuditEntry] {
	searched := []string{"subject_name", "actor_name"}
	if v.SeesIP() {
		searched = append(searched, "ip_address")
	}

	entries := model.Query[models.AuditEntry]().
		Scope(tenant.Visible[models.AuditEntry](ctx)).
		Scope(tenant.InDataPeriod[models.AuditEntry](ctx, "created_at")).
		Scope(lists.Search[models.AuditEntry](query.Search, searched...)).
		WhereEqIf(query.Action != "", "action", query.Action).
		WhereEqIf(query.Type != "", "subject_type", query.Type)

	location := Location(ctx)
	if query.From != nil {
		entries = entries.WhereGe("created_at", query.From.In(location).UTC())
	}
	if query.Until != nil {
		entries = entries.WhereLt("created_at", query.Until.AddDays(1).In(location).UTC())
	}

	return entries
}

func (v Viewer) SeesIP() bool {
	return v.history.Visible("ip_address")
}

// Changes returns the old and new values the user may see. The second result is
// false when some were left out.
func (v Viewer) Changes(entry models.AuditEntry) (map[string]models.AuditChange, bool) {
	all := entry.Changes.V
	subject, limited := v.subjects[entry.SubjectType]
	if !limited {
		return all, true
	}

	shown := map[string]models.AuditChange{}
	for name, change := range all {
		if subject.readable && subject.fields.Visible(name) {
			shown[name] = change
		}
	}

	return shown, len(shown) == len(all)
}

func (v Viewer) props(entry models.AuditEntry) map[string]any {
	changes, complete := v.Changes(entry)

	return v.history.Hide(map[string]any{
		"id":           entry.ID,
		"action":       entry.Action,
		"actor_name":   entry.ActorName,
		"company":      entry.CompanyName,
		"subject_type": entry.SubjectType,
		"subject_name": entry.SubjectName,
		"changes":      changes,
		"isComplete":   complete,
		"ip_address":   entry.IPAddress,
		"created_at":   entry.CreatedAt,
	})
}

// Location is the timezone the history shows its times in.
func Location(ctx context.Context) *time.Location {
	return tenant.From(ctx).Company.Location()
}
