package themes

import (
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/companies"
	"app/lists"
	"app/models"
	"app/tenant"
	"app/theme"
)

const sixDigits = `^#[0-9a-fA-F]{6}$`

func Index(r *web.Request) *web.Response {
	query, err := r.Query[lists.Query]()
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

	return inertia.Render("themes/Index", inertia.Props{
		"companies": found.Map(func(company models.Company) map[string]any {
			accent, sidebar := theme.Colors(company)

			return map[string]any{
				"id":        company.ID,
				"name":      company.Name,
				"accent":    accent,
				"sidebar":   sidebar,
				"isDefault": company.ThemeAccent == nil && company.ThemeSidebar == nil,
			}
		}),
		"query": query,
	})
}

// draft is the pair of colors on the form, which the page previews before they
// are saved.
type draft struct {
	Accent  string `json:"accent"`
	Sidebar string `json:"sidebar"`
}

func Edit(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	colors, err := r.Query[draft]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("themes/Edit", inertia.Props{
		"company":  map[string]any{"id": company.ID, "name": company.Name},
		"values":   map[string]any{"accent": company.ThemeAccent, "sidebar": company.ThemeSidebar},
		"defaults": map[string]any{"accent": theme.DefaultAccent, "sidebar": theme.DefaultSidebar},
		"preview":  preview(company, colors),
	})
}

var color = regexp.MustCompile(sixDigits)

func preview(company models.Company, colors draft) theme.Variables {
	accent, sidebar := theme.Colors(company)
	if color.MatchString(colors.Accent) {
		accent = colors.Accent
	}
	if color.MatchString(colors.Sidebar) {
		sidebar = colors.Sidebar
	}

	return theme.Of(accent, sidebar)
}

type ThemeForm struct {
	Accent  *string `json:"accent" transform:"lowercase"`
	Sidebar *string `json:"sidebar" transform:"lowercase"`
}

func (f *ThemeForm) Rules() validation.Rules {
	valid := rule.Regex(sixDigits).Message("Enter a color such as #147a43.")

	return validation.For(f, rule.Field(&f.Accent, valid), rule.Field(&f.Sidebar, valid))
}

func Update(r *web.Request) *web.Response {
	company, err := companies.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ThemeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetTheme(r, &company, form.Accent, form.Sidebar); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Theme of "+company.Name+" saved.")

	return web.RedirectRoute("themes.edit", "company", company.ID)
}
