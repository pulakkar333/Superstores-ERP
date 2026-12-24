package applicationpages

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/lists"
	"app/models"
)

type filters struct {
	lists.Query
	Mode    string `json:"mode"`
	Section string `json:"section"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	pages, err := model.Query[models.Page]().
		WhereNull("parent_id").
		Scope(lists.Search[models.Page](query.Search, "title", "route")).
		Scope(lists.Sort[models.Page](query.Sort, "position", "title", "section", "mode", "route")).
		WhereEqIf(query.Mode != "", "mode", query.Mode).
		WhereEqIf(query.Section != "", "section", query.Section).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	companies, err := companyCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	sections, err := model.Query[models.Page]().WhereNull("parent_id").Distinct().OrderBy("section").Pluck[string](r, "section")
	if err != nil {
		return web.Fail(err)
	}
	differences, err := access.Compare(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("application-pages/Index", inertia.Props{
		"pages": pages.Map(func(page models.Page) map[string]any {
			registered, known := access.Find(page.Route)

			return map[string]any{
				"id":        page.ID,
				"title":     page.Title,
				"route":     page.Route,
				"section":   page.Section,
				"mode":      page.Mode,
				"isLocked":  registered.Locked,
				"isKnown":   known,
				"elements":  len(registered.Elements),
				"companies": companies[page.ID],
			}
		}),
		"sections": sections,
		"added":    differences.Added,
		"unknown":  differences.Unknown,
		"query":    query,
	})
}

func companyCounts(ctx context.Context) (map[int64]int, error) {
	var rows []struct {
		PageID    int64 `db:"page_id"`
		Companies int   `db:"companies"`
	}
	if err := db.Table("company_pages").
		GroupBy("page_id").
		SelectRaw("page_id, count(*) as companies").
		GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	counts := map[int64]int{}
	for _, row := range rows {
		counts[row.PageID] = row.Companies
	}

	return counts, nil
}

type element struct {
	Name  string      `json:"name"`
	Label string      `json:"label"`
	Kind  access.Kind `json:"kind"`
	In    string      `json:"in"`
}

func Edit(r *web.Request) *web.Response {
	page, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	registered, known := access.Find(page.Route)

	routes, err := model.Query[models.Page]().WhereEq("parent_id", page.ID).OrderBy("id").Pluck[string](r, "route")
	if err != nil {
		return web.Fail(err)
	}
	companies, err := db.Table("companies").
		Join("company_pages", "company_pages.company_id", "=", "companies.id").
		WhereEq("company_pages.page_id", page.ID).
		OrderBy("companies.name").
		Pluck[string](r, "companies.name")
	if err != nil {
		return web.Fail(err)
	}

	elements := []element{}
	for _, item := range registered.Elements {
		elements = append(elements, element{item.Name, item.Label, item.Kind, item.In})
	}

	return inertia.Render("application-pages/Form", inertia.Props{
		"page": map[string]any{
			"id":       page.ID,
			"title":    page.Title,
			"route":    page.Route,
			"section":  page.Section,
			"mode":     page.Mode,
			"isLocked": registered.Locked,
			"isKnown":  known,
		},
		"actions":   routes,
		"elements":  elements,
		"companies": companies,
	})
}

type PageForm struct {
	Mode access.Mode `json:"mode"`
}

func (f *PageForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In(access.ModeOptions...)))
}

func Update(r *web.Request) *web.Response {
	page, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PageForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetPageMode(r, &page, form.Mode); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", page.Title+" saved.")

	return web.Back()
}

func fromRoute(r *web.Request) (models.Page, error) {
	return model.Query[models.Page]().WhereNull("parent_id").FromRoute(r)
}
