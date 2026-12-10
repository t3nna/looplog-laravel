package habits

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
)

type Dashboard struct {
	HomeTimezone *time.Location
}

type habitSummary struct {
	ID         int64      `json:"id,string"`
	Name       string     `json:"name"`
	StartDate  date.Date  `json:"startDate"`
	ArchivedOn *date.Date `json:"archivedOn"`
}

func summarize(habit models.Habit) habitSummary {
	return habitSummary{habit.ID, habit.Name, habit.StartDate, habit.ArchivedOn}
}

type habitCard struct {
	habitSummary
	TodayStatus  models.DailyStatus `json:"todayStatus"`
	CanMarkToday bool               `json:"canMarkToday"`
}

type dashboardPage struct {
	Today    date.Date     `json:"today"`
	Habits   []habitCard   `json:"habits"`
	Activity []activityDay `json:"activity"`
}

type habitForm struct {
	Name string `json:"name"`
}

func (f *habitForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func (d Dashboard) Create(r *web.Request) *web.Response {
	form, err := r.Validate[habitForm]()
	if err != nil {
		return web.Fail(err)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	if err := repo.Create(r, form.Name, date.TodayIn(r, d.HomeTimezone)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func (d Dashboard) Rename(r *web.Request) *web.Response {
	id, err := r.PathInt("habit")
	if err != nil {
		return web.Fail(err)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habit, err := repo.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if habit.ArchivedOn != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[habitForm]()
	if err != nil {
		return web.Fail(err)
	}
	renamed, err := repo.Rename(r, id, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if !renamed {
		return web.Abort(http.StatusNotFound)
	}
	return web.NoContent()
}

func (d Dashboard) Show(r *web.Request) *web.Response {
	today := date.TodayIn(r, d.HomeTimezone)
	start := activityStart(today)
	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habits, err := repo.List(r)
	if err != nil {
		return web.Fail(err)
	}
	statuses, err := repo.RecordedStatusesBetween(r, start, today)
	if err != nil {
		return web.Fail(err)
	}
	byDate := indexStatuses(statuses)
	page := dashboardPage{
		Today:    today,
		Habits:   make([]habitCard, 0),
		Activity: activityCalendar(start, today, habits, byDate),
	}
	for _, habit := range habits {
		if habit.ArchivedOn == nil {
			page.Habits = append(page.Habits, habitCard{
				habitSummary: summarize(habit),
				TodayStatus:  byDate[today][habit.ID],
				CanMarkToday: dayIsEligible(today, habit.StartDate, today),
			})
		}
	}
	return web.JSON(page)
}
