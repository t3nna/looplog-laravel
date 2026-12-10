package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestQuickCheckInMarksTheHomeTimezoneDateDoneAndPreservesNotes(t *testing.T) {
	// April 2 begins in Warsaw while the UTC date is still April 1.
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 21, 50, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertRedirect("/")
	const yesterday = "/habits/1/days/2030-04-01"
	const today = "/habits/1/days/2030-04-02"
	const secondHabitToday = "/habits/2/days/2030-04-02"
	const quickCheckIn = "/habits/1/today/done"
	const secondQuickCheckIn = "/habits/2/today/done"

	client.Post(yesterday, url.Values{"status": {"missed"}, "note": {"Yesterday’s note"}}).AssertRedirect("/")
	client.Travel(20 * time.Minute)
	client.Post(today, url.Values{"note": {"Today’s note"}}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Mark today done").
		AssertSeeHTML(`action="` + quickCheckIn + `"`).
		AssertSeeHTML(`action="` + secondQuickCheckIn + `"`)

	for range 2 {
		client.Post(quickCheckIn, nil).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	}
	client.Get("/").AssertOK().AssertSee("Tuesday, April 2, 2030 · Done · Has note").
		AssertSee("Tuesday, April 2, 2030 · Unlogged")
	client.Get(today).AssertOK().AssertSeeHTML(`value="done" selected`).AssertSee("Today’s note")
	client.Get(yesterday).AssertOK().AssertSeeHTML(`value="missed" selected`).AssertSee("Yesterday’s note")
	client.Get(secondHabitToday).AssertOK().AssertSeeHTML(`value="" selected`).AssertDontSee("Today’s note")
	client.AssertDatabaseCount("daily_entries", 2)

	client.Post(secondQuickCheckIn, nil).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	client.Get(secondHabitToday).AssertOK().AssertSeeHTML(`value="done" selected`)
	client.AssertDatabaseCount("daily_entries", 3)
}
