package habits

import (
	"errors"
	"net/http"
	"slices"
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

type habitCard struct {
	habitCalendar
	CanMarkToday bool
}

type dashboardPage struct {
	Habits        []habitCard
	RenameID      int64
	AttemptedName string
}

type habitForm struct {
	Name string `json:"name"`
}

func (f *habitForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func (d Dashboard) Show(r *web.Request) *web.Response {
	return d.render(r, dashboardPage{}, nil)
}

func (d Dashboard) Create(r *web.Request) *web.Response {
	form, err := r.Validate[habitForm]()
	if err != nil {
		return d.render(r, dashboardPage{AttemptedName: form.Name}, err)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	startDate := date.TodayIn(r, d.HomeTimezone)
	if err := repo.Create(r, form.Name, startDate); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("dashboard").WithStatus(http.StatusSeeOther)
}

func (d Dashboard) Rename(r *web.Request) *web.Response {
	id, err := r.PathInt("habit")
	if err != nil {
		return web.Fail(err)
	}
	if id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[habitForm]()
	if err != nil {
		return d.render(r, dashboardPage{RenameID: id, AttemptedName: form.Name}, err)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	renamed, err := repo.Rename(r, id, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if !renamed {
		return web.Abort(http.StatusNotFound)
	}
	return web.RedirectRoute("dashboard").WithStatus(http.StatusSeeOther)
}

func (d Dashboard) render(r *web.Request, page dashboardPage, formErr error) *web.Response {
	var invalid *web.InputError
	if formErr != nil && !errors.As(formErr, &invalid) {
		return web.Fail(formErr)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habits, err := repo.ListActive(r)
	if err != nil {
		return web.Fail(err)
	}
	if page.RenameID != 0 && !slices.ContainsFunc(habits, func(habit models.Habit) bool {
		return habit.ID == page.RenameID
	}) {
		return web.Abort(http.StatusNotFound)
	}

	window := latestWindow(date.TodayIn(r, d.HomeTimezone))
	entries, err := repo.ActiveEntriesBetween(r, window.start, window.end())
	if err != nil {
		return web.Fail(err)
	}
	entriesByHabit := make(map[int64]map[date.Date]models.DailyEntry)
	for _, entry := range entries {
		if entriesByHabit[entry.HabitID] == nil {
			entriesByHabit[entry.HabitID] = make(map[date.Date]models.DailyEntry)
		}
		entriesByHabit[entry.HabitID][entry.EntryDate] = entry
	}
	page.Habits = make([]habitCard, 0, len(habits))
	for _, habit := range habits {
		page.Habits = append(page.Habits, habitCard{
			habitCalendar: window.calendar(habit, window, entriesByHabit[habit.ID]),
			CanMarkToday:  dayIsEligible(window.today, habit.StartDate, window.today),
		})
	}
	response := web.View("dashboard", page)
	if invalid != nil {
		return response.WithErrors(invalid).WithStatus(http.StatusUnprocessableEntity)
	}
	return response
}
