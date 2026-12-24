package companypages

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
	"app/handlers/companies"
	"app/lists"
	"app/models"
	"app/tenant"
)

type filters struct {
	lists.Query
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	pages, err := access.ControlledPages(r)
	if err != nil {
		return web.Fail(err)
	}
	enabled, err := enabledCounts(r, pages)
	if err != nil {
		return web.Fail(err)
	}

	found, err := model.Query[models.Company]().
		Scope(tenant.Chosen(r)).
		Scope(lists.Search[models.Company](query.Search, "name")).
		Scope(lists.Sort[models.Company](query.Sort, "name", "name")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("company-pages/Index", inertia.Props{
		"companies": found.Map(func(company models.Company) map[string]any {
			return map[string]any{
				"id":      company.ID,
				"name":    company.Name,
				"status":  company.Status,
				"enabled": enabled[company.ID],
			}
		}),
		"available": len(pages),
		"query":     query,
	})
}

func enabledCounts(ctx context.Context, pages []access.ControlledPage) (map[int64]int, error) {
	ids := []int64{}
	for _, page := range pages {
		ids = append(ids, page.ID)
	}

	var rows []struct {
		CompanyID int64 `db:"company_id"`
		Pages     int   `db:"pages"`
	}
	if err := db.Table("company_pages").
		WhereIn("page_id", ids).
		GroupBy("company_id").
		SelectRaw("company_id, count(*) as pages").
		GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	counts := map[int64]int{}
	for _, row := range rows {
		counts[row.CompanyID] = row.Pages
	}

	return counts, nil
}

type pageOption struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Section string `json:"section"`
}

func Edit(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := access.ControlledPages(r)
	if err != nil {
		return web.Fail(err)
	}
	enabled, err := access.EnabledPages(r, company.ID)
	if err != nil {
		return web.Fail(err)
	}

	options, ids := []pageOption{}, []int64{}
	for _, page := range pages {
		options = append(options, pageOption{page.ID, page.Page.Title, page.Page.Section})
	}
	for _, page := range enabled {
		ids = append(ids, page.ID)
	}

	return inertia.Render("company-pages/Form", inertia.Props{
		"company": map[string]any{"id": company.ID, "name": company.Name},
		"pages":   options,
		"enabled": ids,
	})
}

type CompanyPages struct {
	PageIDs []int64 `json:"page_ids"`
}

func (f *CompanyPages) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PageIDs, rule.Max(1000), rule.Each(rule.Distinct)).Label("pages"))
}

func Update(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CompanyPages]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetCompanyPages(r, &company, form.PageIDs); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Pages of "+company.Name+" saved.")

	return web.Back()
}
