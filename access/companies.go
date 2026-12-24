package access

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// EnableStandardPages gives a new company the pages its admin needs to start.
func EnableStandardPages(ctx context.Context, companyID int64) error {
	ids, err := pageIDs(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	var rows []db.Values
	for _, page := range Pages {
		if id, ok := ids[page.Route]; ok && page.Standard {
			rows = append(rows, db.Values{
				"company_id": companyID, "page_id": id, "level": None, "created_at": now, "updated_at": now,
			})
		}
	}

	return upsert(ctx, "company_pages", rows, []string{"company_id", "page_id"}, []string{"updated_at"})
}

// ControlledPage is a page that each company may or may not use.
type ControlledPage struct {
	ID   int64
	Page Page
}

// ControlledPages returns the pages decided per company in the registry's order.
func ControlledPages(ctx context.Context) ([]ControlledPage, error) {
	modes, err := modes(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := pageIDs(ctx)
	if err != nil {
		return nil, err
	}

	pages := []ControlledPage{}
	for _, page := range Pages {
		if id, ok := ids[page.Route]; ok && modes[page.Route] == Controlled {
			pages = append(pages, ControlledPage{ID: id, Page: page})
		}
	}

	return pages, nil
}
