package readannouncements

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/tenant"
)

type MarkRead struct {
	IDs []int64 `json:"ids"`
}

func (f *MarkRead) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Max(100)).Label("announcements"))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MarkRead]()
	if err != nil {
		return web.Fail(err)
	}

	current := tenant.From(r)
	if err := actions.MarkAnnouncementsRead(r, current.User, current.Home, form.IDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
