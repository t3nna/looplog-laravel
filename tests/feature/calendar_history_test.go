package feature_test

import (
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestHabitCalendarBrowsesAdjacentWindowsAndEditsAnOlderEntry(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2029, 12, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertRedirect("/")

	client.TravelTo(time.Date(2030, 4, 15, 10, 0, 0, 0, time.UTC))
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	const calendar = "/habits/1/calendar"
	const previous = calendar + "?start=2029-11-05"
	const latestWindow = calendar + "?start=2030-01-28"
	const readingDay = "/habits/1/days/2030-01-10"
	const readingDayInWindow = readingDay + "?start=2029-11-05"
	const skatingDay = "/habits/2/days/2030-01-10"
	client.Post(readingDay, url.Values{"status": {"missed"}, "note": {"Started a new book."}}).AssertStatus(http.StatusSeeOther)
	client.Post(skatingDay, url.Values{"status": {"done"}, "note": {"Practiced skating."}}).AssertStatus(http.StatusSeeOther)

	client.Get("/").AssertOK().AssertSee("Latest 12 weeks").AssertSeeHTML(previous + `"`).
		AssertSeeHTML(`/habits/2/calendar?start=2029-11-05"`).AssertDontSee(readingDay)
	latest := client.Get(calendar).AssertOK().AssertSeeHTML(previous + `"`)
	earlier := client.Get(previous).AssertOK().AssertSeeHTML(latestWindow + `"`).
		AssertSeeHTML(`href="` + readingDayInWindow + `"`).AssertSee("Thursday, January 10, 2030 · Didn’t do it · Has note").
		AssertDontSee("Skateboarding").AssertDontSee(skatingDay)
	assertCalendarDays(t, latest.Body, "2030-01-28")
	assertCalendarDays(t, earlier.Body, "2029-11-05")

	client.Get(readingDayInWindow).AssertOK().AssertSee("Started a new book.").AssertSeeHTML(previous + `"`)
	client.Post(readingDayInWindow, url.Values{"status": {"done"}}).AssertStatus(http.StatusSeeOther).AssertRedirect(previous)
	client.Get(previous).AssertOK().AssertSee("Thursday, January 10, 2030 · Done · Has note")
	client.Get(readingDay).AssertOK().AssertSee("Started a new book.").AssertSeeHTML(`value="done" selected`)
	for _, invalidStart := range []string{"2029-08-13", "2030-02-04", "2029-11-06", "invalid"} {
		client.Get(calendar + "?start=" + invalidStart).AssertNotFound()
	}

	// The two windows also meet at the Sunday on which Warsaw switches to DST.
	client.TravelTo(time.Date(2030, 6, 17, 10, 0, 0, 0, time.UTC))
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	assertCalendarDays(t, client.Get(calendar).AssertOK().Body, "2030-04-01")
	assertCalendarDays(t, client.Get(calendar+"?start=2030-01-07").AssertOK().Body, "2030-01-07")
}

func TestCalendarWindowLinksKeepTheirDatesAcrossMondayMidnight(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2028, 8, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")

	// The first window is opened on Sunday night, before Warsaw enters 2029.
	client.TravelTo(time.Date(2028, 12, 31, 22, 59, 0, 0, time.UTC))
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	calendar := client.Get("/habits/1/calendar").AssertOK()
	assertCalendarDays(t, calendar.Body, "2028-10-09")
	earlier := calendarNavigationPath(t, calendar.Body, "Earlier 12 weeks")

	client.Travel(2 * time.Minute)
	previous := client.Get(earlier).AssertOK()
	assertCalendarDays(t, previous.Body, "2028-07-17")
	later := calendarNavigationPath(t, previous.Body, "Later 12 weeks")
	original := client.Get(later).AssertOK()
	assertCalendarDays(t, original.Body, "2028-10-09")
	current := calendarNavigationPath(t, original.Body, "Latest 12 weeks")
	assertCalendarDays(t, client.Get(current).AssertOK().Body, "2028-10-16")
	const lastDay = "/habits/1/days/2028-12-31?start=2028-10-09"
	original.AssertSeeHTML(`href="` + lastDay + `"`)
	client.Post(lastDay, url.Values{"status": {"done"}}).AssertRedirect(later)
}

func calendarNavigationPath(t *testing.T, body, label string) string {
	t.Helper()
	pattern := regexp.MustCompile(`<a href="([^"]+)">` + regexp.QuoteMeta(label) + `</a>`)
	match := pattern.FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatalf("calendar has no %q link", label)
	}
	link, err := url.Parse(match[1])
	if err != nil {
		t.Fatal(err)
	}
	return link.RequestURI()
}

func assertCalendarDays(t *testing.T, body, firstDay string) {
	t.Helper()
	days := regexp.MustCompile(`<time datetime="([0-9-]+)" title=`).FindAllStringSubmatch(body, -1)
	if len(days) != 84 {
		t.Fatalf("got %d days, want 84", len(days))
	}
	start, err := time.Parse(time.DateOnly, firstDay)
	if err != nil {
		t.Fatal(err)
	}
	for i, match := range days {
		want := start.AddDate(0, 0, i).Format(time.DateOnly)
		if match[1] != want {
			t.Fatalf("day %d is %s, want %s", i+1, match[1], want)
		}
	}
}
