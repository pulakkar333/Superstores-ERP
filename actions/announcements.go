package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/announcements"
	"app/audit"
	"app/models"
)

type AnnouncementInput struct {
	// Company is nil for an announcement to everyone.
	Company  *models.Company
	Level    models.AnnouncementLevel
	Title    string
	Body     *string
	StartsOn date.Date
	EndsOn   *date.Date
}

func (i AnnouncementInput) values() db.Values {
	values := db.Values{
		"company_id": nil,
		"level":      i.Level,
		"title":      i.Title,
		"body":       i.Body,
		"starts_on":  i.StartsOn,
		"ends_on":    i.EndsOn,
	}
	if i.Company != nil {
		values["company_id"] = i.Company.ID
	}

	return values
}

func CreateAnnouncement(ctx context.Context, input AnnouncementInput) (models.Announcement, error) {
	announcement := models.Announcement{
		Level:    input.Level,
		Title:    input.Title,
		Body:     input.Body,
		StartsOn: input.StartsOn,
		EndsOn:   input.EndsOn,
	}
	if input.Company != nil {
		announcement.CompanyID = &input.Company.ID
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &announcement); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Action:  "announcement.created",
			Company: input.Company,
			Subject: announcementSubject(&announcement),
			Changes: audit.Created(auditedAnnouncement(&announcement)),
		})
	})

	return announcement, err
}

func UpdateAnnouncement(ctx context.Context, announcement *models.Announcement, input AnnouncementInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before := auditedAnnouncement(announcement)
		if err := model.Update(ctx, announcement, input.values()); err != nil {
			return err
		}

		return recordChanges(ctx, "announcement.updated", input.Company, announcementSubject(announcement),
			audit.Diff(before, auditedAnnouncement(announcement)))
	})
}

func DeleteAnnouncement(ctx context.Context, announcement *models.Announcement) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := audit.Record(ctx, audit.Entry{
			Action:  "announcement.deleted",
			Company: announcement.Company,
			Subject: announcementSubject(announcement),
			Changes: audit.Deleted(auditedAnnouncement(announcement)),
		}); err != nil {
			return err
		}

		return model.Delete(ctx, announcement)
	})
}

// MarkAnnouncementsRead remembers that the user saw these announcements. It
// ignores the ones that aren't for them. Reading changes nothing that others
// see, so the history leaves it out.
func MarkAnnouncementsRead(ctx context.Context, user *models.User, company models.Company, ids []int64) error {
	visible, err := announcements.For(ctx, user, company)
	if err != nil {
		return err
	}

	chosen := map[int64]bool{}
	for _, id := range ids {
		chosen[id] = true
	}
	rows := []db.Values{}
	for _, item := range visible {
		if chosen[item.ID] && !item.IsRead {
			rows = append(rows, db.Values{
				"company_id": user.CompanyID, "user_id": user.ID, "announcement_id": item.ID, "read_at": date.Now(ctx),
			})
		}
	}
	if len(rows) == 0 {
		return nil
	}

	_, err = db.Table("announcement_reads").Upsert(ctx, rows, []string{"company_id", "user_id", "announcement_id"}, []string{"read_at"})

	return err
}

func announcementSubject(announcement *models.Announcement) audit.Subject {
	return audit.Subject{Type: "announcement", ID: announcement.ID, Name: announcement.Title}
}

func auditedAnnouncement(announcement *models.Announcement) db.Values {
	return db.Values{
		"company_id": announcement.CompanyID,
		"level":      announcement.Level,
		"title":      announcement.Title,
		"body":       announcement.Body,
		"starts_on":  announcement.StartsOn,
		"ends_on":    announcement.EndsOn,
	}
}
