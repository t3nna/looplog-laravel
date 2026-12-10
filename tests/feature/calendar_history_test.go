package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/tests"
)

type dayJSON struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	State   string `json:"state"`
	CanOpen bool   `json:"canOpen"`
	HasNote bool   `json:"hasNote"`
}

type calendarJSON struct {
	Habit        habitJSON `json:"habit"`
	Today        string    `json:"today"`
	Start        string    `json:"start"`
	EarlierStart string    `json:"earlierStart"`
	LaterStart   string    `json:"laterStart"`
	ShowLatest   bool      `json:"showLatest"`
	Days         []dayJSON `json:"days"`
}

const readingCalendar = "/api/habits/1/calendar"

func TestHabitCalendarBrowsesAdjacentWindowsAndEditsAnOlderEntry(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2029, 12, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	createHabit(client, "Skateboarding")

	client.TravelTo(time.Date(2030, 4, 15, 10, 0, 0, 0, time.UTC))
	signIn(client)
	const readingDay = "/api/habits/1/days/2030-01-10?start=2029-11-05"
	client.PostJSON(readingDay, map[string]string{"status": "missed", "note": "Started a new book."}).AssertStatus(http.StatusNoContent)
	client.PostJSON("/api/habits/2/days/2030-01-10", map[string]string{"status": "done", "note": "Practiced skating."}).AssertStatus(http.StatusNoContent)

	latest := decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body)
	assertCalendarDays(t, latest, "2030-01-28")
	if latest.EarlierStart != "2029-11-05" {
		t.Fatalf("earlier start = %q", latest.EarlierStart)
	}
	previous := readingCalendar + "?start=" + latest.EarlierStart
	earlier := decode[calendarJSON](t, client.Get(previous).AssertOK().AssertDontSee("Skateboarding").Body)
	assertCalendarDays(t, earlier, latest.EarlierStart)
	assertDayState(t, earlier, "2030-01-10", "missed", true, true)
	if earlier.LaterStart != latest.Start {
		t.Fatalf("later start = %q, want %q", earlier.LaterStart, latest.Start)
	}

	editor := decode[entryJSON](t, client.Get(readingDay).AssertOK().Body)
	if editor.CalendarStart != latest.EarlierStart || editor.Note != "Started a new book." {
		t.Fatalf("unexpected editor: %+v", editor)
	}
	client.PostJSON(readingDay, map[string]string{"status": "done"}).AssertStatus(http.StatusNoContent)
	assertDayState(t, decode[calendarJSON](t, client.Get(previous).AssertOK().Body), "2030-01-10", "done", true, true)
	for _, invalidStart := range []string{"2029-08-13", "2030-02-04", "2029-11-06", "invalid"} {
		client.Get(readingCalendar + "?start=" + invalidStart).AssertNotFound()
	}

	client.TravelTo(time.Date(2030, 6, 17, 10, 0, 0, 0, time.UTC))
	signIn(client)
	assertCalendarDays(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2030-04-01")
	assertCalendarDays(t, decode[calendarJSON](t, client.Get(readingCalendar+"?start=2030-01-07").AssertOK().Body), "2030-01-07")
}

func TestCalendarWindowLinksKeepTheirDatesAcrossMondayMidnight(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2028, 8, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")

	client.TravelTo(time.Date(2028, 12, 31, 22, 59, 0, 0, time.UTC))
	signIn(client)
	calendar := decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body)
	assertCalendarDays(t, calendar, "2028-10-09")

	client.Travel(2 * time.Minute)
	previous := decode[calendarJSON](t, client.Get(readingCalendar+"?start="+calendar.EarlierStart).AssertOK().Body)
	assertCalendarDays(t, previous, "2028-07-17")
	original := decode[calendarJSON](t, client.Get(readingCalendar+"?start="+previous.LaterStart).AssertOK().Body)
	assertCalendarDays(t, original, "2028-10-09")
	if !original.ShowLatest {
		t.Fatal("expected a return to the current window")
	}
	assertCalendarDays(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2028-10-16")
	const lastDay = "/api/habits/1/days/2028-12-31?start=2028-10-09"
	if editor := decode[entryJSON](t, client.Get(lastDay).AssertOK().Body); editor.CalendarStart != "2028-10-09" {
		t.Fatalf("calendar back window = %q", editor.CalendarStart)
	}
	client.PostJSON(lastDay, map[string]string{"status": "done"}).AssertStatus(http.StatusNoContent)
}

func assertCalendarDays(t *testing.T, calendar calendarJSON, firstDay string) {
	t.Helper()
	if len(calendar.Days) != 84 || calendar.Start != firstDay {
		t.Fatalf("got %d days starting %s, want 84 starting %s", len(calendar.Days), calendar.Start, firstDay)
	}
	start, err := time.Parse(time.DateOnly, firstDay)
	if err != nil {
		t.Fatal(err)
	}
	for i, day := range calendar.Days {
		if want := start.AddDate(0, 0, i).Format(time.DateOnly); day.Date != want {
			t.Fatalf("day %d is %s, want %s", i+1, day.Date, want)
		}
	}
}

func assertDayState(t *testing.T, calendar calendarJSON, date, state string, canOpen, hasNote bool) {
	t.Helper()
	for _, day := range calendar.Days {
		if day.Date == date {
			if day.State != state || day.CanOpen != canOpen || day.HasNote != hasNote || day.Label == "" {
				t.Fatalf("unexpected state on %s: %+v", date, day)
			}
			return
		}
	}
	t.Fatalf("missing day %s", date)
}
