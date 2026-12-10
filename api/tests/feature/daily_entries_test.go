package feature_test

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/tests"
)

type entryJSON struct {
	Habit            habitJSON `json:"habit"`
	Date             string    `json:"date"`
	CalendarStart    string    `json:"calendarStart"`
	Status           string    `json:"status"`
	Note             string    `json:"note"`
	OriginalNoteHash string    `json:"originalNoteHash"`
	ReadOnly         bool      `json:"readOnly"`
}

const april1 = "/api/habits/1/days/2030-04-01"

func saveEntry(client *laraveltest.Client, path string, fields map[string]any) {
	client.PostJSON(path, fields).AssertStatus(http.StatusNoContent)
}

func assertEntry(t *testing.T, client *laraveltest.Client, path, status, note string, readOnly bool) entryJSON {
	t.Helper()
	entry := decode[entryJSON](t, client.Get(path).AssertOK().Body)
	if entry.Status != status || entry.Note != note || entry.ReadOnly != readOnly {
		t.Fatalf("unexpected entry at %s: %+v", path, entry)
	}
	return entry
}

func TestOwnerCanRecordDailyStatusAndNoteForOneHabit(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	createHabit(client, "Skateboarding")

	if entry := assertEntry(t, client, april1, "", "", false); entry.Date != "2030-04-01" || entry.Habit.Name != "Reading" {
		t.Fatalf("unexpected entry date or habit: %+v", entry)
	}
	saveEntry(client, april1, map[string]any{"status": "done", "note": "Read chapter one."})
	assertEntry(t, client, april1, "done", "Read chapter one.", false)
	assertEntry(t, client, "/api/habits/2/days/2030-04-01", "", "", false)
	assertDayState(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2030-04-01", "done", true, true)
}

func TestDailyStatusAndNoteCanBeChangedOrClearedIndependently(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")

	const originalNote = "  Try again tomorrow. \n Start with one page.  "
	saveEntry(client, april1, map[string]any{"status": "missed", "note": originalNote})
	assertDayState(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2030-04-01", "missed", true, true)
	first := assertEntry(t, client, april1, "missed", originalNote, false)
	saveEntry(client, april1, map[string]any{
		"status": nil, "note": originalNote, "original_status": first.Status, "original_note_hash": first.OriginalNoteHash,
	})
	stale := assertEntry(t, client, april1, "", originalNote, false)
	assertDayState(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2030-04-01", "unlogged", true, true)

	client.Post("/api/habits/1/today/done", nil).AssertStatus(http.StatusNoContent)
	saveEntry(client, april1, map[string]any{
		"status": nil, "note": "Read before breakfast.", "original_status": nil, "original_note_hash": stale.OriginalNoteHash,
	})
	assertEntry(t, client, april1, "done", "Read before breakfast.", false)

	saveEntry(client, april1, map[string]any{"note": ""})
	client.PostJSON("/api/habits/1/rename", map[string]string{"name": "Morning reading"}).AssertStatus(http.StatusNoContent)
	if entry := assertEntry(t, client, april1, "done", "", false); entry.Habit.Name != "Morning reading" {
		t.Fatalf("entry lost its renamed habit: %+v", entry)
	}
	assertDayState(t, decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body), "2030-04-01", "done", true, false)
}

func TestDailyEntriesRejectInvalidDatesAndStatuses(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	client.TravelTo(time.Date(2030, 4, 2, 10, 0, 0, 0, time.UTC))
	signIn(client)

	days := []string{"2030-03-31", "2030-04-03", "2030-02-31", "invalid"}
	for _, date := range days {
		path := "/api/habits/1/days/" + date
		client.Get(path).AssertNotFound()
		client.PostJSON(path, map[string]string{"status": "done"}).AssertNotFound()
	}
	const today = "/api/habits/1/days/2030-04-02"
	client.PostJSON(today, map[string]string{"status": "invalid", "note": "Draft note"}).AssertStatus(http.StatusUnprocessableEntity)
	assertEntry(t, client, today, "", "", false)

	saveEntry(client, april1, map[string]any{"status": "done"})
	saveEntry(client, today, map[string]any{"status": "done"})
	calendar := decode[calendarJSON](t, client.Get(readingCalendar).AssertOK().Body)
	assertDayState(t, calendar, "2030-03-31", "before-start", false, false)
	assertDayState(t, calendar, "2030-04-01", "done", true, false)
	assertDayState(t, calendar, "2030-04-02", "done", true, false)
	assertDayState(t, calendar, "2030-04-03", "future", false, false)
}

func TestDailyEntriesAndQuickCheckInRequireTheOwnerAndSameOrigin(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Private reading")
	const quick = "/api/habits/1/today/done"
	note := map[string]any{"note": "Private entry"}
	saveEntry(client, april1, note)
	crossOrigin(client).PostJSON(april1, map[string]string{"note": "Cross-origin entry"}).AssertForbidden()
	crossOrigin(client).Post(quick, nil).AssertForbidden()

	signOut(client)
	client.Get(april1).AssertStatus(http.StatusUnauthorized)
	client.PostJSON(april1, note).AssertStatus(http.StatusUnauthorized)
	client.Post(quick, nil).AssertStatus(http.StatusUnauthorized)
	otherUser(t, client)
	client.Get(april1).AssertNotFound()
	client.PostJSON(april1, note).AssertNotFound()
	client.Post(quick, nil).AssertNotFound()

	signOut(client)
	signIn(client)
	assertEntry(t, client, april1, "", "Private entry", false)
}

func appsWithSharedDatabase(t *testing.T) func(string, time.Time) *laraveltest.Client {
	databaseURL := "sqlite:" + filepath.Join(t.TempDir(), "looplog.sqlite")
	return func(zone string, instant time.Time) *laraveltest.Client {
		return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
			"APP_ENV": "testing", "DATABASE_URL": databaseURL, "LOOPLOG_HOME_TIMEZONE": zone,
		})).WithoutRedirects().TravelTo(instant)
	}
}

func TestSavedEntryDatesStayFixedAfterChangingTheHomeTimezone(t *testing.T) {
	instant := time.Date(2030, 4, 1, 22, 10, 0, 0, time.UTC)
	appInTimezone := appsWithSharedDatabase(t)
	warsaw := appInTimezone("Europe/Warsaw", instant)
	warsaw.Command("migrate --force").AssertSuccessful()
	provisionOwner(warsaw)
	signIn(warsaw)
	createHabit(warsaw, "Reading")
	const savedDay = "/api/habits/1/days/2030-04-02"
	saveEntry(warsaw, savedDay, map[string]any{"note": "Written in Warsaw"})
	warsaw.Post("/api/habits/1/today/done", nil).AssertStatus(http.StatusNoContent)

	losAngeles := appInTimezone("America/Los_Angeles", instant)
	signIn(losAngeles)
	assertDayState(t, decode[calendarJSON](t, losAngeles.Get(readingCalendar).AssertOK().Body), "2030-04-02", "done", false, true)
	losAngeles.Post("/api/habits/1/today/done", nil).AssertNotFound()
	losAngeles.PostJSON(savedDay, map[string]string{"note": "Future update"}).AssertNotFound()

	losAngeles.Travel(10 * time.Hour).Get(savedDay).AssertStatus(http.StatusUnauthorized)
	signIn(losAngeles)
	assertEntry(t, losAngeles, savedDay, "done", "Written in Warsaw", false)
}
