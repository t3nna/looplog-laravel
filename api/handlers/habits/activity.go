package habits

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
)

type activityDay struct {
	Date    date.Date `json:"date"`
	Done    int       `json:"done"`
	Tracked int       `json:"tracked"`
}

type activityHabit struct {
	ID     int64              `json:"id,string"`
	Name   string             `json:"name"`
	Status models.DailyStatus `json:"status"`
}

type statusesByDate map[date.Date]map[int64]models.DailyStatus

func activityStart(today date.Date) date.Date {
	return today.AddYears(-1).AddDays(1)
}

func trackedOn(habit models.Habit, day date.Date) bool {
	return !day.Before(habit.StartDate) && (habit.ArchivedOn == nil || !day.After(*habit.ArchivedOn))
}

func indexStatuses(entries []models.DailyEntry) statusesByDate {
	index := make(statusesByDate)
	for _, entry := range entries {
		if index[entry.EntryDate] == nil {
			index[entry.EntryDate] = make(map[int64]models.DailyStatus)
		}
		index[entry.EntryDate][entry.HabitID] = valueOrEmpty(entry.Status)
	}
	return index
}

func activityCalendar(start, today date.Date, habits []models.Habit, statuses statusesByDate) []activityDay {
	days := make([]activityDay, 0, start.DaysUntil(today)+1)
	for day := start; !day.After(today); day = day.AddDays(1) {
		activity := activityDay{Date: day}
		for _, habit := range habits {
			if trackedOn(habit, day) {
				activity.Tracked++
				if statuses[day][habit.ID] == models.DailyStatusDone {
					activity.Done++
				}
			}
		}
		days = append(days, activity)
	}
	return days
}

func (d Dashboard) ActivityDay(r *web.Request) *web.Response {
	today := date.TodayIn(r, d.HomeTimezone)
	dayText := r.PathValue("day")
	day, err := date.Parse(dayText)
	if err != nil || day.String() != dayText || day.Before(activityStart(today)) || day.After(today) {
		return web.Abort(http.StatusNotFound)
	}

	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habits, err := repo.List(r)
	if err != nil {
		return web.Fail(err)
	}
	statuses, err := repo.RecordedStatusesBetween(r, day, day)
	if err != nil {
		return web.Fail(err)
	}
	byDay := indexStatuses(statuses)[day]
	details := make([]activityHabit, 0)
	for _, habit := range habits {
		if trackedOn(habit, day) {
			details = append(details, activityHabit{habit.ID, habit.Name, byDay[habit.ID]})
		}
	}
	return web.JSON(details)
}
