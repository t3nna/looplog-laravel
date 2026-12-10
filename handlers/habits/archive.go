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
	return web.View("archive", habits)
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
	return web.RedirectRoute("archive").WithStatus(http.StatusSeeOther)
}
