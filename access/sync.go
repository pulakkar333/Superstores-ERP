package access

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type SyncResult struct {
	Added []string
	// Unknown lists routes that are in the database but no longer in the code.
	Unknown []string
}

// Sync copies the registry to the database. It keeps the modes the Super Admin
// chose, and deletes routes missing from the code only when prune is true,
// because that also deletes the access given to them.
func Sync(ctx context.Context, prune bool) (SyncResult, error) {
	var result SyncResult

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if result, err = Compare(ctx); err != nil {
			return err
		}

		if err := syncPages(ctx); err != nil {
			return err
		}
		if err := syncElements(ctx); err != nil {
			return err
		}
		if !prune || len(result.Unknown) == 0 {
			return nil
		}

		_, err = db.Table("pages").WhereIn("route", result.Unknown).Delete(ctx)

		return err
	})

	return result, err
}

// Compare finds the differences between the registry and the database.
func Compare(ctx context.Context) (SyncResult, error) {
	known, err := db.Table("pages").Pluck[string](ctx, "route")
	if err != nil {
		return SyncResult{}, err
	}

	result := SyncResult{Added: []string{}, Unknown: []string{}}
	for name := range routes {
		if !slices.Contains(known, name) {
			result.Added = append(result.Added, name)
		}
	}
	for _, name := range known {
		if _, ok := routes[name]; !ok {
			result.Unknown = append(result.Unknown, name)
		}
	}
	slices.Sort(result.Added)
	slices.Sort(result.Unknown)

	return result, nil
}

func syncPages(ctx context.Context) error {
	now := date.Now(ctx)
	row := func(name, title, section string, mode Mode, position int) db.Values {
		return db.Values{
			"route": name, "title": title, "section": section, "mode": mode, "position": position,
			"parent_id": nil, "created_at": now, "updated_at": now,
		}
	}

	var open, locked []db.Values
	for i, page := range Pages {
		values := row(page.Route, page.Title, page.Section, page.Mode, i)
		if page.Locked {
			locked = append(locked, values)
		} else {
			open = append(open, values)
		}
	}

	details := []string{"title", "section", "position", "parent_id", "updated_at"}
	if err := upsert(ctx, "pages", open, []string{"route"}, details); err != nil {
		return err
	}
	if err := upsert(ctx, "pages", locked, []string{"route"}, append(details, "mode")); err != nil {
		return err
	}

	ids, err := pageIDs(ctx)
	if err != nil {
		return err
	}

	var children []db.Values
	for i, page := range Pages {
		for _, action := range page.Children {
			title := action.Title
			if title == "" {
				title = page.Title
			}
			values := row(action.Route, title, page.Section, Child, i)
			values["parent_id"] = ids[page.Route]
			children = append(children, values)
		}
	}

	return upsert(ctx, "pages", children, []string{"route"}, append(details, "mode"))
}

func syncElements(ctx context.Context) error {
	ids, err := pageIDs(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	var rows []db.Values
	for _, page := range Pages {
		names := []string{}
		for i, element := range page.Elements {
			names = append(names, element.Name)
			var section *string
			if element.In != "" {
				section = &element.In
			}
			rows = append(rows, db.Values{
				"page_id": ids[page.Route], "name": element.Name, "label": element.Label, "kind": element.Kind,
				"section": section, "position": i, "created_at": now, "updated_at": now,
			})
		}

		if _, err := db.Table("page_elements").
			WhereEq("page_id", ids[page.Route]).
			WhereNotIn("name", names).
			Delete(ctx); err != nil {
			return err
		}
	}

	return upsert(ctx, "page_elements", rows, []string{"page_id", "name"}, []string{"label", "kind", "section", "position", "updated_at"})
}

func upsert(ctx context.Context, table string, rows []db.Values, by, update []string) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := db.Table(table).Upsert(ctx, rows, by, update)

	return err
}

func pageIDs(ctx context.Context) (map[string]int64, error) {
	var rows []struct {
		ID    int64  `db:"id"`
		Route string `db:"route"`
	}
	if err := db.Table("pages").Select("id", "route").GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	ids := map[string]int64{}
	for _, row := range rows {
		ids[row.Route] = row.ID
	}

	return ids, nil
}
