// Package lists holds what every searchable, sortable list shares.
package lists

import (
	"slices"
	"strings"

	"go.laravel.com/model"
)

const PerPage = 25

type Query struct {
	Search string `json:"search"`
	// Sort names a column, with "-" in front for descending.
	Sort string `json:"sort"`
}

type scope[T any] = func(*model.Builder[T]) *model.Builder[T]

// Search keeps the rows with the text in one of the columns.
func Search[T any](text string, columns ...string) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		text = strings.TrimSpace(text)
		if text == "" || len(columns) == 0 {
			return q
		}

		return q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			for _, column := range columns {
				q = q.OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
					return q.WhereContains(column, text)
				})
			}

			return q
		})
	}
}

// Sort orders by one of the allowed columns, or by the fallback when the request
// names another. The ID keeps equal rows in the same order on every page.
func Sort[T any](sort, fallback string, allowed ...string) scope[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		column, descending := strings.CutPrefix(sort, "-")
		if !slices.Contains(allowed, column) {
			column, descending = strings.CutPrefix(fallback, "-")
		}

		if descending {
			return q.OrderByDesc(column).OrderByDesc("id")
		}

		return q.OrderBy(column).OrderBy("id")
	}
}
