package habits

import (
	"cmp"

	"go.laravel.com/date"

	"app/models"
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

type calendarDay struct {
	Date     date.Date
	Label    string
	State    string
	Editable bool
	HasNote  bool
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

func (w calendarWindow) days(startDate date.Date, entries map[date.Date]models.DailyEntry) []calendarDay {
	days := make([]calendarDay, 0, calendarDays)
	for offset := range calendarDays {
		day := w.start.AddDays(offset)
		entry := entries[day]
		hasNote := entry.Note != nil
		editable := dayIsEligible(day, startDate, w.today)
		status := calendarStatus(valueOrEmpty(entry.Status))
		state, label := status.State(), status.Label
		switch {
		case day.After(w.today) && entry.Status == nil && !hasNote:
			state, label = "future", "Future date"
		case day.After(w.today):
			label += " · Future date"
		case day.Before(startDate):
			state, label = "before-start", "Before habit started"
		}
		if hasNote {
			label += " · Has note"
		}
		days = append(days, calendarDay{
			Date:     day,
			Label:    day.Format(calendarDateFormat) + " · " + label,
			State:    state,
			Editable: editable,
			HasNote:  hasNote,
		})
	}
	return days
}
