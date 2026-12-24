package auditexports

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/handlers/audithistory"
	"app/models"
)

const batch = 500

// Show downloads the entries that the same filters show in Audit History.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[audithistory.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := audithistory.ViewerOf(r)
	if err != nil {
		return web.Fail(err)
	}

	location := audithistory.Location(r)
	entries := viewer.Entries(r, query).LazyByIDDesc(r, batch)
	name := "audit-history-" + date.Now(r).In(location).Format("2006-01-02") + ".csv"

	return web.StreamDownload(name, func(w io.Writer) error {
		rows := csv.NewWriter(w)
		header := []string{"When", "Company", "Who", "Action", "Record type", "Record", "Changes"}
		if viewer.SeesIP() {
			header = append(header, "IP address")
		}
		if err := rows.Write(header); err != nil {
			return err
		}

		for entry, err := range entries {
			if err != nil {
				return err
			}
			changes, _ := viewer.Changes(entry)
			row := []string{
				entry.CreatedAt.In(location).Format("2006-01-02 15:04:05"),
				text(entry.CompanyName), text(entry.ActorName), entry.Action,
				entry.SubjectType, text(entry.SubjectName), describe(changes),
			}
			if viewer.SeesIP() {
				row = append(row, text(entry.IPAddress))
			}
			for i := range row {
				row[i] = inert(row[i])
			}
			if err := rows.Write(row); err != nil {
				return err
			}
		}
		rows.Flush()

		return rows.Error()
	})
}

func describe(changes map[string]models.AuditChange) string {
	parts := []string{}
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		parts = append(parts, fmt.Sprintf("%s: %s -> %s", name, value(changes[name].Old), value(changes[name].New)))
	}

	return strings.Join(parts, "; ")
}

func value(v any) string {
	switch v := v.(type) {
	case nil:
		return "(empty)"
	case string:
		return v
	}

	encoded, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}

	return string(encoded)
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// inert keeps a spreadsheet from running a value as a formula.
func inert(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}

	return value
}
