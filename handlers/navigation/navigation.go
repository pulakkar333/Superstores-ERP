package navigation

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/companies"
	"app/lists"
	"app/models"
	"app/navigation"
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
	found, err := model.Query[models.Company]().
		Scope(tenant.Chosen(r)).
		Scope(lists.Search[models.Company](query.Search, "name")).
		Scope(lists.Sort[models.Company](query.Sort, "name", "name")).
		Paginate(r, r.Page(lists.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	var rows []struct {
		CompanyID int64 `db:"company_id"`
		Entries   int   `db:"entries"`
	}
	if err := db.Table("navigation_items").
		GroupBy("company_id").
		SelectRaw("company_id, count(*) as entries").
		GetInto(r, &rows); err != nil {
		return web.Fail(err)
	}
	entries := map[int64]int{}
	for _, row := range rows {
		entries[row.CompanyID] = row.Entries
	}

	return inertia.Render("navigation/Index", inertia.Props{
		"companies": found.Map(func(company models.Company) map[string]any {
			return map[string]any{
				"id":      company.ID,
				"name":    company.Name,
				"status":  company.Status,
				"entries": entries[company.ID],
			}
		}),
		"query": query,
	})
}

type pageOption struct {
	Route   string `json:"route"`
	Title   string `json:"title"`
	Section string `json:"section"`
	Icon    string `json:"icon"`
	// Usable is false when nobody in the company can open the page now.
	Usable bool `json:"usable"`
}

func Edit(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := navigation.Tree(r, &company)
	if err != nil {
		return web.Fail(err)
	}
	isCustom, err := db.Table("navigation_items").WhereEq("company_id", company.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	usable, err := usablePages(r, company)
	if err != nil {
		return web.Fail(err)
	}

	pages := []pageOption{}
	for _, page := range access.Pages {
		if navigation.Suits(page, company.IsSystem) {
			pages = append(pages, pageOption{page.Route, page.Title, page.Section, page.Icon, usable[page.Route]})
		}
	}

	return inertia.Render("navigation/Form", inertia.Props{
		"company":  map[string]any{"id": company.ID, "name": company.Name},
		"entries":  entries,
		"isCustom": isCustom,
		"pages":    pages,
	})
}

// usablePages returns the pages that someone in the company may open.
func usablePages(r *web.Request, company models.Company) (map[string]bool, error) {
	kind := models.CompanyAdminRole
	if company.IsSystem {
		kind = models.SuperAdminRole
	}
	highest, err := access.ForRole(r, &models.Role{CompanyID: company.ID, Kind: kind})
	if err != nil {
		return nil, err
	}

	usable := map[string]bool{}
	for _, page := range access.Pages {
		usable[page.Route] = highest.Page(page.Route).Allows(access.Read)
	}

	return usable, nil
}

type SaveMenu struct {
	Entries []navigation.Entry `json:"entries"`
}

func Update(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[SaveMenu]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SaveNavigation(r, &company, form.Entries); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Menu of "+company.Name+" saved.")

	return web.Back()
}

// Destroy goes back to the default menu.
func Destroy(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ResetNavigation(r, &company); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", company.Name+" has the default menu again.")

	return web.Back()
}
