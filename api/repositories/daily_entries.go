package repositories

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func (repo Habits) RecordedStatusesBetween(ctx context.Context, start, end date.Date) ([]models.DailyEntry, error) {
	return repo.entries().Select("habit_id", "entry_date", "status").WhereNotNull("status").
		WhereBetween("entry_date", start, end).Get[models.DailyEntry](ctx)
}

func (repo Habits) HabitEntriesBetween(ctx context.Context, habitID int64, start, end date.Date) ([]models.DailyEntry, error) {
	return repo.entries().WhereEq("habit_id", habitID).WhereBetween("entry_date", start, end).Get(ctx)
}

func (repo Habits) LastRecordedDate(ctx context.Context, habitID int64) (*date.Date, error) {
	return repo.entries().WhereEq("habit_id", habitID).
		WhereRaw("(status IS NOT NULL OR note IS NOT NULL)").Max[*date.Date](ctx, "entry_date")
}

func (repo Habits) Entry(ctx context.Context, habitID int64, day date.Date) (models.DailyEntry, error) {
	entry, err := repo.entries().WhereEq("habit_id", habitID).WhereEq("entry_date", day).First(ctx)
	var missing *db.NotFoundError
	if errors.As(err, &missing) {
		return models.DailyEntry{}, nil
	}
	return entry, err
}

// EntryChanges uses nil to leave a field unchanged and an empty value to clear it.
type EntryChanges struct {
	Status *models.DailyStatus
	Note   *string
}

func (repo Habits) SaveEntry(ctx context.Context, habitID int64, day date.Date, changes EntryChanges) (bool, error) {
	if changes.Status == nil && changes.Note == nil {
		return true, nil
	}

	// Scope both insertion and conflict updates to an active, owned habit. The upsert
	// changes only submitted fields so simultaneous edits to different fields compose.
	now := date.Now(ctx)
	result, err := db.Exec(ctx, `
		INSERT INTO daily_entries (habit_id, entry_date, status, note, created_at, updated_at)
		SELECT id, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?
		FROM habits
		WHERE id = ? AND user_id = ? AND archived_on IS NULL
		ON CONFLICT (habit_id, entry_date) DO UPDATE SET
			status = CASE WHEN ? THEN excluded.status ELSE daily_entries.status END,
			note = CASE WHEN ? THEN excluded.note ELSE daily_entries.note END,
			updated_at = excluded.updated_at
	`, day, changes.Status, changes.Note, now, now, habitID, repo.OwnerID, changes.Status != nil, changes.Note != nil)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (repo Habits) entries() *model.Builder[models.DailyEntry] {
	return model.Query[models.DailyEntry]().WhereIn("habit_id", repo.owned().Select("id"))
}
