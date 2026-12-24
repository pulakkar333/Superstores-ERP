// Package announcements finds the messages a user should see today.
package announcements

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const mostRecent = 20

type Item struct {
	ID       int64                    `json:"id" db:"id"`
	Level    models.AnnouncementLevel `json:"level" db:"level"`
	Title    string                   `json:"title" db:"title"`
	Body     *string                  `json:"body" db:"body"`
	StartsOn date.Date                `json:"startsOn" db:"starts_on"`
	IsRead   bool                     `json:"isRead" db:"is_read"`
}

// For returns the current announcements to the user's company or to everyone,
// the newest first.
func For(ctx context.Context, user *models.User, company models.Company) ([]Item, error) {
	today := company.Today(ctx)
	items := []Item{}

	err := db.Table("announcements").
		LeftJoinOn("announcement_reads", func(q *db.Query) *db.Query {
			return q.WhereColumn("announcement_reads.announcement_id", "=", "announcements.id").
				WhereEq("announcement_reads.company_id", user.CompanyID).
				WhereEq("announcement_reads.user_id", user.ID)
		}).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("announcements.company_id").OrWhereEq("announcements.company_id", company.ID)
		}).
		WhereLe("announcements.starts_on", today).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("announcements.ends_on").OrWhereGe("announcements.ends_on", today)
		}).
		OrderByDesc("announcements.starts_on").
		OrderByDesc("announcements.id").
		Limit(mostRecent).
		SelectRaw("announcements.id, announcements.level, announcements.title, announcements.body, announcements.starts_on, "+
			"announcement_reads.read_at is not null as is_read").
		GetInto(ctx, &items)

	return items, err
}
