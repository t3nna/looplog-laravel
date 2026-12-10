package habits

import "go.laravel.com/date"

const (
	calendarWeeks = 12
	daysPerWeek   = 7
	calendarDays  = calendarWeeks * daysPerWeek
)

type calendarWindow struct {
	start date.Date
	today date.Date
}

type calendarDay struct {
	Date  date.Date
	Label string
	State string
}

func latestWindow(today date.Date) calendarWindow {
	daysSinceMonday := (int(today.Weekday()) + daysPerWeek - 1) % daysPerWeek
	return calendarWindow{
		start: today.AddDays(-daysSinceMonday - (calendarWeeks-1)*daysPerWeek),
		today: today,
	}
}

func (w calendarWindow) days(startDate date.Date) []calendarDay {
	days := make([]calendarDay, 0, calendarDays)
	for offset := range calendarDays {
		day := w.start.AddDays(offset)
		state, label := "unlogged", "Unlogged"
		switch {
		case day.After(w.today):
			state, label = "future", "Future date"
		case day.Before(startDate):
			state, label = "before-start", "Before habit started"
		}
		days = append(days, calendarDay{
			Date:  day,
			Label: day.Format("Monday, January 2, 2006") + " · " + label,
			State: state,
		})
	}
	return days
}
