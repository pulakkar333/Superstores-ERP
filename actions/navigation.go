package actions

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/audit"
	"app/models"
	"app/navigation"
)

const (
	menuDepth  = 3
	menuLength = 200
)

// SaveNavigation replaces a company's menu.
func SaveNavigation(ctx context.Context, company *models.Company, entries []navigation.Entry) error {
	if len(entries) == 0 {
		return invalid("entries", "Add at least one entry, or go back to the default menu.")
	}
	if err := checkEntries(entries, 1); err != nil {
		return err
	}
	if len(outline(entries, "")) > menuLength {
		return invalid("entries", "A menu holds up to 200 entries.")
	}

	return changeNavigation(ctx, company, "navigation.updated", func(ctx context.Context) error {
		pages, err := db.Table("pages").WhereNull("parent_id").Select("id", "route").Get[pageRef](ctx)
		if err != nil {
			return err
		}
		ids := map[string]int64{}
		for _, page := range pages {
			ids[page.Route] = page.ID
		}

		return insertEntries(ctx, company, ids, nil, entries)
	})
}

type pageRef struct {
	ID    int64  `db:"id"`
	Route string `db:"route"`
}

// ResetNavigation goes back to the default menu, which follows the registry.
func ResetNavigation(ctx context.Context, company *models.Company) error {
	return changeNavigation(ctx, company, "navigation.reset", func(context.Context) error { return nil })
}

// CopyNavigation gives a company the menu that another one has now.
func CopyNavigation(ctx context.Context, company, from *models.Company) error {
	entries, err := navigation.Tree(ctx, from)
	if err != nil {
		return err
	}

	return SaveNavigation(ctx, company, entries)
}

func changeNavigation(ctx context.Context, company *models.Company, action string, insert func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before, err := navigation.Tree(ctx, company)
		if err != nil {
			return err
		}
		if _, err := db.Table("navigation_items").WhereEq("company_id", company.ID).Delete(ctx); err != nil {
			return err
		}
		if err := insert(ctx); err != nil {
			return err
		}
		after, err := navigation.Tree(ctx, company)
		if err != nil {
			return err
		}

		return recordChanges(ctx, action, company, audit.Subject{Type: "navigation", ID: company.ID, Name: company.Name},
			audit.Diff(db.Values{"menu": outline(before, "")}, db.Values{"menu": outline(after, "")}))
	})
}

func checkEntries(entries []navigation.Entry, depth int) error {
	if depth > menuDepth {
		return invalid("entries", "A menu goes up to three levels deep.")
	}

	for _, entry := range entries {
		label := strings.TrimSpace(entry.Label)
		if label == "" || utf8.RuneCountInString(label) > 60 || len(entry.Icon) > 40 {
			return invalid("entries", "Give every entry a name of up to 60 characters.")
		}
		if entry.Page == "" {
			if err := checkEntries(entry.Children, depth+1); err != nil {
				return err
			}

			continue
		}
		if page, ok := access.Find(entry.Page); !ok || !page.InMenu() {
			return invalid("entries", label+" opens a page that can't be in a menu.")
		}
		if len(entry.Children) > 0 {
			return invalid("entries", label+" opens a page, so it can't hold other entries.")
		}
	}

	return nil
}

func insertEntries(ctx context.Context, company *models.Company, pages map[string]int64, parent *int64, entries []navigation.Entry) error {
	for i, entry := range entries {
		item := models.NavigationItem{
			CompanyID: company.ID,
			ParentID:  parent,
			Label:     strings.TrimSpace(entry.Label),
			Position:  int64(i),
		}
		if entry.Icon != "" {
			item.Icon = &entry.Icon
		}
		if entry.Page != "" {
			id, ok := pages[entry.Page]
			if !ok {
				return invalid("entries", item.Label+" opens a page that isn't in the database yet. Run access:sync first.")
			}
			item.PageID = &id
		}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
		if err := insertEntries(ctx, company, pages, &item.ID, entry.Children); err != nil {
			return err
		}
	}

	return nil
}

// outline lists the entries as paths, such as "Sales > Orders".
func outline(entries []navigation.Entry, parent string) []string {
	paths := []string{}
	for _, entry := range entries {
		path := parent + entry.Label
		paths = append(paths, path)
		paths = append(paths, outline(entry.Children, path+" > ")...)
	}

	return paths
}
