package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/tests"
)

const archiveAPI = "/api/habits/1/archive"

func TestArchivedHabitMovesToReadOnlyHistoryAndArchiveCanBeRetried(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2029, 12, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	createHabit(client, "Skateboarding")

	client.TravelTo(time.Date(2030, 4, 15, 10, 0, 0, 0, time.UTC))
	signIn(client)
	const older = "/api/habits/1/days/2030-01-10?start=2029-11-05"
	const recent = "/api/habits/1/days/2030-04-15"
	saveEntry(client, older, map[string]any{"status": "missed", "note": "Started a new book."})
	saveEntry(client, recent, map[string]any{"note": "Last day of this habit."})
	assertEntry(t, client, older, "missed", "Started a new book.", false)

	for range 2 {
		client.Post(archiveAPI, nil).AssertStatus(http.StatusNoContent)
	}
	dashboard := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body)
	if len(dashboard.Habits) != 1 || dashboard.Habits[0].Name != "Skateboarding" {
		t.Fatalf("unexpected active habits: %+v", dashboard.Habits)
	}
	archived := decode[[]habitJSON](t, client.Get("/api/archive").AssertOK().Body)
	if len(archived) != 1 || archived[0].Name != "Reading" || archived[0].StartDate != "2029-12-01" || archived[0].ArchivedOn != "2030-04-15" {
		t.Fatalf("unexpected archived habits: %+v", archived)
	}

	calendar := decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body)
	assertDayState(t, calendar, "2030-04-15", "unlogged", true, true)
	assertDayState(t, calendar, "2030-04-16", "after-archive", false, false)
	earlier := decode[calendarJSON](t, client.Get(readingCalendar+"?start="+calendar.EarlierStart).AssertOK().Body)
	assertDayState(t, earlier, "2030-01-10", "missed", true, true)
	assertEntry(t, client, older, "missed", "Started a new book.", true)
	assertEntry(t, client, recent, "", "Last day of this habit.", true)

	client.PostJSON(older, map[string]string{"status": "done", "note": "Stale update"}).AssertNotFound()
	client.Post("/api/habits/1/today/done", nil).AssertNotFound()
	for _, name := range []string{"New name", ""} {
		client.PostJSON("/api/habits/1/rename", map[string]string{"name": name}).AssertNotFound()
	}
	assertEntry(t, client, older, "missed", "Started a new book.", true)

	client.Travel(24 * time.Hour)
	signIn(client)
	client.Post(archiveAPI, nil).AssertStatus(http.StatusNoContent)
	calendar = decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body)
	if calendar.Habit.ArchivedOn != "2030-04-15" {
		t.Fatalf("retry changed the archive date: %s", calendar.Habit.ArchivedOn)
	}
	client.Get("/api/habits/1/days/2030-04-16").AssertNotFound()
}

func TestArchiveRequiresTheOwnerAndSameOrigin(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Get("/api/archive").AssertStatus(http.StatusUnauthorized)
	client.Get(readingCalendar).AssertStatus(http.StatusUnauthorized)
	client.Post(archiveAPI, nil).AssertStatus(http.StatusUnauthorized)
	signIn(client)
	createHabit(client, "Private reading")
	saveEntry(client, april1, map[string]any{"note": "Private entry"})

	crossOrigin(client).Post(archiveAPI, nil).AssertForbidden()
	client.Get(dashboardAPI).AssertOK().AssertSee("Private reading")
	client.Post(archiveAPI, nil).AssertStatus(http.StatusNoContent)
	signOut(client)
	otherUser(t, client)
	client.Get("/api/archive").AssertOK().AssertSeeHTML("[]")
	client.Get(readingCalendar).AssertNotFound()
	client.Get(april1).AssertNotFound()
	client.Post(archiveAPI, nil).AssertNotFound()
}

func TestArchivedHistoryIncludesAnEntrySavedAheadOfTheNewHomeTimezone(t *testing.T) {
	appInTimezone := appsWithSharedDatabase(t)
	warsaw := appInTimezone("Europe/Warsaw", time.Date(2030, 3, 30, 10, 0, 0, 0, time.UTC))
	warsaw.Command("migrate --force").AssertSuccessful()
	provisionOwner(warsaw)
	signIn(warsaw)
	createHabit(warsaw, "Reading")

	instant := time.Date(2030, 3, 31, 22, 30, 0, 0, time.UTC)
	warsaw.TravelTo(instant)
	signIn(warsaw)
	saveEntry(warsaw, april1, map[string]any{"note": "Written in Warsaw"})

	losAngeles := appInTimezone("America/Los_Angeles", instant)
	signIn(losAngeles)
	losAngeles.Post(archiveAPI, nil).AssertStatus(http.StatusNoContent)
	assertDayState(t, decode[calendarJSON](t, losAngeles.Get(readingCalendar).AssertOK().Body), "2030-04-01", "unlogged", true, true)
	assertEntry(t, losAngeles, april1, "", "Written in Warsaw", true)
	losAngeles.PostJSON(april1, map[string]string{"note": "Edited in Los Angeles"}).AssertNotFound()
}
