package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Habits handles habit persistence for one account.
type Habits struct {
	OwnerID int64
}

func (repo Habits) ListActive(ctx context.Context) ([]models.Habit, error) {
	return repo.active().OrderBy("id").Get(ctx)
}

func (repo Habits) ListArchived(ctx context.Context) ([]models.Habit, error) {
	return repo.owned().WhereNotNull("archived_on").OrderByDesc("archived_on").OrderBy("id").Get(ctx)
}

func (repo Habits) Find(ctx context.Context, id int64) (models.Habit, error) {
	return repo.owned().Find(ctx, id)
}

func (repo Habits) Create(ctx context.Context, name string, startDate date.Date) error {
	return model.Create(ctx, &models.Habit{UserID: repo.OwnerID, Name: name, StartDate: startDate})
}

func (repo Habits) Rename(ctx context.Context, id int64, name string) (bool, error) {
	count, err := repo.active().WhereEq("id", id).Update(ctx, db.Values{"name": name})
	return count > 0, err
}

func (repo Habits) Archive(ctx context.Context, id int64, day date.Date) (bool, error) {
	count, err := repo.active().WhereEq("id", id).Update(ctx, db.Values{"archived_on": day})
	if err != nil || count > 0 {
		return count > 0, err
	}
	// Retrying an archive keeps the original archive date.
	return repo.owned().WhereEq("id", id).Exists(ctx)
}

func (repo Habits) active() *model.Builder[models.Habit] {
	return repo.owned().WhereNull("archived_on")
}

func (repo Habits) owned() *model.Builder[models.Habit] {
	return model.Query[models.Habit]().WhereEq("user_id", repo.OwnerID)
}
