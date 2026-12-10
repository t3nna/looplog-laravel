package habits

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
)

func (d Dashboard) ArchiveIndex(r *web.Request) *web.Response {
	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habits, err := repo.ListArchived(r)
	if err != nil {
		return web.Fail(err)
	}
	archived := make([]habitSummary, 0, len(habits))
	for _, habit := range habits {
		archived = append(archived, summarize(habit))
	}
	return web.JSON(archived)
}

func (d Dashboard) Archive(r *web.Request) *web.Response {
	habitID, err := r.PathInt("habit")
	if err != nil {
		return web.Fail(err)
	}
	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	archived, err := repo.Archive(r, habitID, date.TodayIn(r, d.HomeTimezone))
	if err != nil {
		return web.Fail(err)
	}
	if !archived {
		return web.Abort(http.StatusNotFound)
	}
	return web.NoContent()
}
