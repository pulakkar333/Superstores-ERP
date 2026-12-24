// Package navigation builds the menu a user sees: the tree saved for their
// company, or else one entry for each page of the registry.
package navigation

import (
	"context"
	"net/url"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/access"
	"app/models"
	"app/tenant"
)

// Entry is one line of a menu. It opens a page, or it's a heading with entries
// under it.
type Entry struct {
	Label    string  `json:"label"`
	Icon     string  `json:"icon"`
	Page     string  `json:"page"`
	Children []Entry `json:"children"`
}

type Item struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	Href     string `json:"href"`
	Children []Item `json:"children"`
}

// Menu returns the entries the signed-in user may open, without empty headings.
func Menu(ctx context.Context) ([]Item, error) {
	current, err := access.Of(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := stored(ctx, tenant.From(ctx).User.CompanyID)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		entries = defaultTree(current.IsSuperAdmin)
	}

	return visible(ctx, current, entries, "")
}

func visible(ctx context.Context, current *access.Access, entries []Entry, parent string) ([]Item, error) {
	items := []Item{}
	for i, entry := range entries {
		item := Item{ID: parent + strconv.Itoa(i), Label: entry.Label, Icon: entry.Icon, Children: []Item{}}

		if entry.Page == "" {
			children, err := visible(ctx, current, entry.Children, item.ID+".")
			if err != nil {
				return nil, err
			}
			if len(children) == 0 {
				continue
			}
			item.Children = children
			items = append(items, item)

			continue
		}

		page, ok := access.Find(entry.Page)
		if !ok || !page.InMenu() || !current.Page(entry.Page).Allows(access.Read) {
			continue
		}
		href, err := path(ctx, entry.Page)
		if err != nil {
			return nil, err
		}
		item.Href = href
		items = append(items, item)
	}

	return items, nil
}

// Tree returns a company's menu before access is applied.
func Tree(ctx context.Context, company *models.Company) ([]Entry, error) {
	entries, err := stored(ctx, company.ID)
	if err != nil || len(entries) > 0 {
		return entries, err
	}

	return defaultTree(company.IsSystem), nil
}

func stored(ctx context.Context, companyID int64) ([]Entry, error) {
	items, err := model.Query[models.NavigationItem]().
		WhereEq("company_id", companyID).
		OrderBy("position").
		OrderBy("id").
		With("page").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	children := map[int64][]models.NavigationItem{}
	for _, item := range items {
		var parent int64
		if item.ParentID != nil {
			parent = *item.ParentID
		}
		children[parent] = append(children[parent], item)
	}

	return branch(children, 0), nil
}

func branch(children map[int64][]models.NavigationItem, parent int64) []Entry {
	entries := []Entry{}
	for _, item := range children[parent] {
		entry := Entry{Label: item.Label, Children: branch(children, item.ID)}
		if item.Icon != nil {
			entry.Icon = *item.Icon
		}
		if item.Page != nil {
			entry.Page = item.Page.Route
		}
		entries = append(entries, entry)
	}

	return entries
}

// Suits reports whether a page makes sense in the menu of the system company or
// of another one.
func Suits(page access.Page, system bool) bool {
	if system {
		return page.InMenu() && !page.Tenant
	}

	return page.InMenu() && page.Mode != access.Super
}

// defaultTree groups the registry's pages by section.
func defaultTree(system bool) []Entry {
	entries := []Entry{}
	for _, page := range access.Pages {
		if !Suits(page, system) {
			continue
		}
		if len(entries) == 0 || entries[len(entries)-1].Label != page.Section {
			entries = append(entries, Entry{Label: page.Section})
		}

		group := &entries[len(entries)-1]
		group.Children = append(group.Children, Entry{Label: page.Title, Icon: page.Icon, Page: page.Route, Children: []Entry{}})
	}

	return entries
}

func path(ctx context.Context, name string) (string, error) {
	link, err := urls.Route(ctx, name)
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", err
	}

	return parsed.Path, nil
}
