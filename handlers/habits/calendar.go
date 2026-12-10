package habits

import (
	"cmp"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
)

const (
	calendarWeeks = 12
	daysPerWeek   = 7
	calendarDays  = calendarWeeks * daysPerWeek

	calendarDateFormat = "Monday, January 2, 2006"
)

type calendarWindow struct {
	start date.Date
	today date.Date
}

type habitCalendar struct {
	Habit        habitSummary  `json:"habit"`
	Today        date.Date     `json:"today"`
	Days         []calendarDay `json:"days"`
	Caption      string        `json:"caption"`
	EarlierStart string        `json:"earlierStart"`
	LaterStart   string        `json:"laterStart"`
	Start        date.Date     `json:"start"`
	ShowLatest   bool          `json:"showLatest"`
}

type calendarDay struct {
	Date    date.Date `json:"date"`
	Label   string    `json:"label"`
	State   string    `json:"state"`
	CanOpen bool      `json:"canOpen"`
	HasNote bool      `json:"hasNote"`
}

type dailyStatusOption struct {
	Value models.DailyStatus
	Label string
}

func (s dailyStatusOption) State() string {
	return cmp.Or(string(s.Value), "unlogged")
}

var (
	unloggedStatus     = dailyStatusOption{Label: "Unlogged"}
	dailyStatusOptions = []dailyStatusOption{
		unloggedStatus,
		{Value: models.DailyStatusDone, Label: "Done"},
		{Value: models.DailyStatusMissed, Label: "Didn’t do it"},
	}
)

func calendarStatus(value models.DailyStatus) dailyStatusOption {
	for _, status := range dailyStatusOptions {
		if status.Value == value {
			return status
		}
	}
	return unloggedStatus
}

func dayIsEligible(day, start, today date.Date) bool {
	return !day.Before(start) && !day.After(today)
}

func latestWindow(today date.Date) calendarWindow {
	daysSinceMonday := (int(today.Weekday()) + daysPerWeek - 1) % daysPerWeek
	return calendarWindow{
		start: today.AddDays(-daysSinceMonday - (calendarWeeks-1)*daysPerWeek),
		today: today,
	}
}

func (w calendarWindow) end() date.Date {
	return w.start.AddDays(calendarDays - 1)
}

func (w calendarWindow) containing(day date.Date) calendarWindow {
	daysBefore := day.DaysUntil(w.start)
	if daysBefore > 0 {
		windowsBack := (daysBefore-1)/calendarDays + 1
		w.start = w.start.AddDays(-windowsBack * calendarDays)
	}
	return w
}

func (latest calendarWindow) selectWindow(startText string, habitStart date.Date) (calendarWindow, bool) {
	if startText == "" {
		return latest, true
	}
	start, err := date.Parse(startText)
	if err != nil || start.String() != startText || start.Weekday() != time.Monday || start.After(latest.start) {
		return calendarWindow{}, false
	}
	window := calendarWindow{start: start, today: latest.today}
	return window, !window.end().Before(habitStart)
}

func (w calendarWindow) calendar(habit models.Habit, latest calendarWindow, entries map[date.Date]models.DailyEntry) habitCalendar {
	label := "Latest 12 weeks"
	isLatest := w.start == latest.start
	if !isLatest {
		label = "12-week window"
	}
	calendar := habitCalendar{
		Habit:   summarize(habit),
		Today:   w.today,
		Days:    w.days(habit, entries),
		Start:   w.start,
		Caption: label + " · " + w.start.Format("Jan 2, 2006") + " – " + w.end().Format("Jan 2, 2006"),
	}
	if habit.StartDate.Before(w.start) {
		calendar.EarlierStart = w.start.AddDays(-calendarDays).String()
	}
	nextStart := w.start.AddDays(calendarDays)
	if !nextStart.After(latest.start) {
		calendar.LaterStart = nextStart.String()
	} else if !isLatest {
		calendar.ShowLatest = true
	}
	return calendar
}

func (d Dashboard) Calendar(r *web.Request) *web.Response {
	habitID, err := r.PathInt("habit")
	if err != nil {
		return web.Fail(err)
	}
	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habit, err := repo.Find(r, habitID)
	if err != nil {
		return web.Fail(err)
	}
	latest, err := latestHabitWindow(r, repo, habit, date.TodayIn(r, d.HomeTimezone))
	if err != nil {
		return web.Fail(err)
	}
	window, ok := latest.selectWindow(r.URL.Query().Get("start"), habit.StartDate)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	entries, err := repo.HabitEntriesBetween(r, habit.ID, window.start, window.end())
	if err != nil {
		return web.Fail(err)
	}
	entriesByDate := make(map[date.Date]models.DailyEntry, len(entries))
	for _, entry := range entries {
		entriesByDate[entry.EntryDate] = entry
	}
	return web.JSON(window.calendar(habit, latest, entriesByDate))
}

func latestHabitWindow(r *web.Request, repo repositories.Habits, habit models.Habit, today date.Date) (calendarWindow, error) {
	if habit.ArchivedOn == nil {
		return latestWindow(today), nil
	}
	// Keep the most recent archived window anchored to when tracking stopped.
	// After a timezone change, a saved date can be later than the archive date.
	end := *habit.ArchivedOn
	lastEntry, err := repo.LastRecordedDate(r, habit.ID)
	if err != nil {
		return calendarWindow{}, err
	}
	if lastEntry != nil && lastEntry.After(end) {
		end = *lastEntry
	}
	window := latestWindow(end)
	window.today = today
	return window, nil
}

func isRecorded(entry models.DailyEntry) bool {
	return entry.Status != nil || entry.Note != nil
}

func canReadArchivedDay(habit models.Habit, day date.Date, entry models.DailyEntry) bool {
	return !day.Before(habit.StartDate) && (!day.After(*habit.ArchivedOn) || isRecorded(entry))
}

func (w calendarWindow) days(habit models.Habit, entries map[date.Date]models.DailyEntry) []calendarDay {
	days := make([]calendarDay, 0, calendarDays)
	for offset := range calendarDays {
		day := w.start.AddDays(offset)
		entry := entries[day]
		hasNote := entry.Note != nil
		canOpen := dayIsEligible(day, habit.StartDate, w.today)
		if habit.ArchivedOn != nil {
			canOpen = canReadArchivedDay(habit, day, entry)
		}
		status := calendarStatus(valueOrEmpty(entry.Status))
		state, label := status.State(), status.Label
		switch {
		case habit.ArchivedOn != nil && !canOpen && !day.Before(habit.StartDate):
			state, label = "after-archive", "After habit was archived"
		case day.After(w.today) && !isRecorded(entry) && habit.ArchivedOn == nil:
			state, label = "future", "Future date"
		case day.After(w.today):
			label += " · Future date"
		case day.Before(habit.StartDate):
			state, label = "before-start", "Before habit started"
		}
		if hasNote {
			label += " · Has note"
		}
		days = append(days, calendarDay{
			Date:    day,
			Label:   day.Format(calendarDateFormat) + " · " + label,
			State:   state,
			CanOpen: canOpen,
			HasNote: hasNote,
		})
	}
	return days
}
