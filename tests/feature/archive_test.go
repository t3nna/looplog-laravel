package feature_test

import (
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/models"
	"app/tests"
)

func TestArchivingPreservesRecentAndEarlierEntriesInReadOnlyHistory(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2029, 12, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertRedirect("/")

	const archive = "/habits/1/archive"
	const calendar = "/habits/1/calendar"
	const previous = calendar + "?start=2029-11-05"
	const olderDay = "/habits/1/days/2030-01-10"
	const olderDayInWindow = olderDay + "?start=2029-11-05"
	const recentDay = "/habits/1/days/2030-04-15"
	client.TravelTo(time.Date(2030, 4, 15, 10, 0, 0, 0, time.UTC))
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post(olderDay, url.Values{"status": {"missed"}, "note": {"Started a new book."}}).
		AssertStatus(http.StatusSeeOther)
	client.Post(recentDay, url.Values{"note": {"Last day of this habit."}}).AssertRedirect("/")
	client.Get(olderDay).AssertOK().AssertSee("Save entry")
	client.Get("/").AssertOK().AssertSeeHTML(`href="/archive"`).AssertSeeHTML(`action="` + archive + `"`)

	client.Post(archive, nil).AssertStatus(http.StatusSeeOther).AssertRedirect("/archive")
	client.Post(archive, nil).AssertStatus(http.StatusSeeOther).AssertRedirect("/archive")
	client.Get("/").AssertOK().AssertSee("Skateboarding").AssertDontSee("Reading")
	client.Get("/archive").AssertOK().AssertSee("Reading").AssertDontSee("Skateboarding").
		AssertSeeHTML(calendar + `"`).AssertSeeHTML(`<time datetime="2029-12-01">2029-12-01</time>`)

	client.Get(calendar).AssertOK().AssertSeeHTML(previous + `"`).
		AssertSeeHTML(`href="` + recentDay + `?start=`).AssertSee("Monday, April 15, 2030 · Unlogged · Has note").
		AssertDontSee("Mark today done")
	client.Get(previous).AssertOK().AssertSeeHTML(`href="` + olderDayInWindow + `"`).
		AssertSee("Thursday, January 10, 2030 · Didn’t do it · Has note")
	client.Get(olderDayInWindow).AssertOK().AssertSee("Didn’t do it").AssertSee("Started a new book.").
		AssertSeeHTML(previous + `"`).AssertDontSee("Save entry").AssertDontSee("<textarea")
	client.Get(recentDay).AssertOK().AssertSee("Unlogged").AssertSee("Last day of this habit.").
		AssertSeeHTML(calendar + `"`).AssertDontSee("Save entry")

	client.Post(olderDayInWindow, url.Values{"status": {"done"}, "note": {"Stale update"}}).AssertNotFound()
	client.Post("/habits/1/today/done", nil).AssertNotFound()
	client.Post("/habits/1/rename", habitName("New name")).AssertNotFound()
	client.Post("/habits/1/rename", habitName("")).AssertNotFound()
	client.Get(olderDay).AssertOK().AssertSee("Didn’t do it").AssertSee("Started a new book.").
		AssertDontSee("Stale update")
	client.Get(recentDay).AssertOK().AssertSee("Unlogged").AssertSee("Last day of this habit.")

	client.TravelTo(time.Date(2030, 10, 15, 10, 0, 0, 0, time.UTC))
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post(archive, nil).AssertRedirect("/archive")
	client.Get(calendar).AssertOK().AssertSeeHTML(`href="` + recentDay + `?start=`).
		AssertSee("Monday, April 15, 2030 · Unlogged · Has note").
		AssertSee("Tuesday, April 16, 2030 · After habit was archived").
		AssertDontSee("/habits/1/days/2030-04-16")
	client.Get("/habits/1/days/2030-04-16").AssertNotFound()
}

func TestCalendarHistoryAndArchiveAreScopedToTheHabitOwner(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 15, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	const calendar = "/habits/1/calendar"
	const archive = "/habits/1/archive"
	const entry = "/habits/1/days/2030-04-15"
	client.Get("/archive").AssertRedirect("/login")
	client.Get(calendar).AssertRedirect("/login")
	client.Post(archive, nil).AssertRedirect("/login")

	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Private reading")).AssertRedirect("/")
	client.Post(entry, url.Values{"note": {"Private entry"}}).AssertRedirect("/")
	crossOrigin := client.WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("Origin", "http://other.example.test")
	crossOrigin.Post(archive, nil).AssertForbidden()
	client.Get("/").AssertOK().AssertSee("Private reading")
	client.Post(archive, nil).AssertRedirect("/archive")
	client.Post("/logout", nil).AssertRedirect("/login")

	ctx := client.Context()
	password, err := hash.Make(ctx, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	other := models.User{Email: "other@example.test", Password: password}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	client.Post("/login", url.Values{"email": {other.Email}, "password": {testPassword}}).AssertRedirect("/")
	client.Get("/archive").AssertOK().AssertSee("No archived habits yet.").AssertDontSee("Private reading")
	client.Get(calendar).AssertNotFound()
	client.Get(entry).AssertNotFound()
	client.Post(archive, nil).AssertNotFound()
}

func TestArchivedHistoryIncludesAnEntrySavedAheadOfTheNewHomeTimezone(t *testing.T) {
	databaseURL := "sqlite:" + filepath.Join(t.TempDir(), "looplog.sqlite")
	appInTimezone := func(zone string, instant time.Time) *laraveltest.Client {
		return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
			"APP_ENV": "testing", "DATABASE_URL": databaseURL, "LOOPLOG_HOME_TIMEZONE": zone,
		})).WithoutRedirects().TravelTo(instant)
	}
	warsaw := appInTimezone("Europe/Warsaw", time.Date(2030, 3, 30, 10, 0, 0, 0, time.UTC))
	warsaw.Command("migrate --force").AssertSuccessful()
	provisionOwner(warsaw)
	warsaw.Post("/login", credentials(testPassword)).AssertRedirect("/")
	warsaw.Post("/habits", habitName("Reading")).AssertRedirect("/")

	// This is Monday, April 1 in Warsaw and Sunday, March 31 in Los Angeles.
	instant := time.Date(2030, 3, 31, 22, 30, 0, 0, time.UTC)
	warsaw.TravelTo(instant).Post("/login", credentials(testPassword)).AssertRedirect("/")
	const day = "/habits/1/days/2030-04-01"
	warsaw.Post(day, url.Values{"note": {"Written in Warsaw"}}).AssertRedirect("/")

	losAngeles := appInTimezone("America/Los_Angeles", instant)
	losAngeles.Post("/login", credentials(testPassword)).AssertRedirect("/")
	losAngeles.Post("/habits/1/archive", nil).AssertRedirect("/archive")
	losAngeles.Get("/habits/1/calendar").AssertOK().AssertSeeHTML(`href="` + day + `?start=`)
	losAngeles.Get(day).AssertOK().AssertSee("Written in Warsaw").AssertSee("Read-only entry")
	losAngeles.Post(day, url.Values{"note": {"Edited in Los Angeles"}}).AssertNotFound()
}
