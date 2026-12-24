package announcements

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lists"
	"app/models"
	"app/tenant"
)

type filters struct {
	lists.Query
	Level string `json:"level"`
	State string `json:"state"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	current := tenant.From(r)
	today := current.Company.Today(r)
	found, err := model.Query[models.Announcement]().
		Scope(lists.Search[models.Announcement](query.Search, "title", "body")).
		Scope(lists.Sort[models.Announcement](query.Sort, "-starts_on", "starts_on", "title")).
		Scope(inState(query.State, today)).
		With("company").
		WhereEqIf(query.Level != "", "level", query.Level).
		When(current.CompanyChosen, func(q *model.Builder[models.Announcement]) *model.Builder[models.Announcement] {
			return q.WhereEq("company_id", current.Company.ID)
		}).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("announcements/Index", inertia.Props{
		"announcements": found.Map(func(announcement models.Announcement) map[string]any {
			return map[string]any{
				"id":         announcement.ID,
				"company_id": announcement.CompanyID,
				"company":    companyName(announcement),
				"level":      announcement.Level,
				"title":      announcement.Title,
				"body":       announcement.Body,
				"starts_on":  announcement.StartsOn,
				"ends_on":    announcement.EndsOn,
				"state":      stateOn(today, announcement),
			}
		}),
		"today": today,
		"query": query,
	})
}

func companyName(announcement models.Announcement) *string {
	if announcement.Company == nil {
		return nil
	}

	return &announcement.Company.Name
}

const (
	scheduled = "scheduled"
	showing   = "showing"
	ended     = "ended"
)

func stateOn(today date.Date, announcement models.Announcement) string {
	if announcement.StartsOn.After(today) {
		return scheduled
	}
	if announcement.EndsOn != nil && announcement.EndsOn.Before(today) {
		return ended
	}

	return showing
}

func inState(state string, today date.Date) func(*model.Builder[models.Announcement]) *model.Builder[models.Announcement] {
	return func(q *model.Builder[models.Announcement]) *model.Builder[models.Announcement] {
		switch state {
		case scheduled:
			return q.WhereGt("starts_on", today)
		case ended:
			return q.WhereLt("ends_on", today)
		case showing:
			return q.WhereLe("starts_on", today).WhereGroup(func(q *model.Builder[models.Announcement]) *model.Builder[models.Announcement] {
				return q.WhereNull("ends_on").OrWhereGe("ends_on", today)
			})
		}

		return q
	}
}

type AnnouncementForm struct {
	CompanyID *int64                   `json:"company_id"`
	Level     models.AnnouncementLevel `json:"level"`
	Title     string                   `json:"title"`
	Body      *string                  `json:"body"`
	StartsOn  date.Date                `json:"starts_on"`
	EndsOn    *date.Date               `json:"ends_on"`
}

func (f *AnnouncementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyID, model.Exists[models.Company]("id")).Label("company"),
		rule.Field(&f.Level, rule.Required, rule.In(models.Information, models.Warning)),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Body, rule.Max(2000)).Label("message"),
		rule.Field(&f.StartsOn, rule.Required).Label("first day"),
		rule.Field(&f.EndsOn, rule.AfterOrEqual(&f.StartsOn).Message("The last day can't be before the first.")).Label("last day"),
	)
}

func (f *AnnouncementForm) input(r *web.Request) (actions.AnnouncementInput, error) {
	input := actions.AnnouncementInput{Level: f.Level, Title: f.Title, Body: f.Body, StartsOn: f.StartsOn, EndsOn: f.EndsOn}
	if f.CompanyID == nil {
		return input, nil
	}

	company, err := model.Find[models.Company](r, *f.CompanyID)
	input.Company = &company

	return input, err
}

func Store(r *web.Request) *web.Response {
	input, err := inputFrom(r)
	if err != nil {
		return web.Fail(err)
	}

	announcement, err := actions.CreateAnnouncement(r, input)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "“"+announcement.Title+"” added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	announcement, err := model.FromRoute[models.Announcement](r)
	if err != nil {
		return web.Fail(err)
	}
	input, err := inputFrom(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateAnnouncement(r, &announcement, input); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "“"+announcement.Title+"” saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	announcement, err := model.Query[models.Announcement]().With("company").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteAnnouncement(r, &announcement); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "“"+announcement.Title+"” deleted.")

	return web.Back()
}

func inputFrom(r *web.Request) (actions.AnnouncementInput, error) {
	form, err := r.Validate[AnnouncementForm]()
	if err != nil {
		return actions.AnnouncementInput{}, err
	}

	return form.input(r)
}
