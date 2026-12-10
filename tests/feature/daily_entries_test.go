package feature_test

import (
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/models"
	"app/tests"
)

func TestDailyEntryOpensFromTheCalendarAndReloadsAfterSaving(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertRedirect("/")

	const readingDay = "/habits/1/days/2030-04-01"
	client.Get("/").AssertOK().AssertSeeHTML(`href="` + readingDay + `"`)
	client.Get(readingDay).AssertOK().AssertSee("Reading").AssertSee("Monday, April 1, 2030").
		AssertSeeHTML(`value="" selected`)
	client.Post(readingDay, url.Values{"status": {"done"}, "note": {"Read chapter one."}}).
		AssertStatus(http.StatusSeeOther).AssertRedirect("/")

	client.Get("/").AssertOK().AssertSee("Monday, April 1, 2030 · Done").
		AssertSee("Monday, April 1, 2030 · Unlogged")
	client.Get(readingDay).AssertOK().AssertSeeHTML(`value="done" selected`).AssertSee("Read chapter one.")
	client.Get("/habits/2/days/2030-04-01").AssertOK().AssertSeeHTML(`value="" selected`).
		AssertDontSee("Read chapter one.")
}

func TestDailyEntryFieldsCanBeEditedAndClearedIndependently(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	const day = "/habits/1/days/2030-04-01"
	const originalNote = "\nToo busy.\nTry again tomorrow. "
	client.Post(day, url.Values{"status": {"missed"}, "note": {originalNote}}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Monday, April 1, 2030 · Didn’t do it · Has note").
		AssertSeeHTML(`class="calendar-day missed"`)
	editor := client.Get(day).AssertOK().AssertSeeHTML(`name="original_status" value="missed"`)
	editor.AssertSeeHTML("<textarea id=\"note\" name=\"note\" rows=\"6\">\n" + originalNote + "</textarea>")
	noteBaseline := regexp.MustCompile(`name="original_note_hash" value="([^"]+)"`).FindStringSubmatch(editor.Body)
	if len(noteBaseline) != 2 {
		t.Fatal("the editor did not include the note's original value fingerprint")
	}
	originalNoteHash := noteBaseline[1]

	client.Post(day, url.Values{
		"status": {""}, "original_status": {"missed"},
		"note": {"\r\nToo busy.\r\nTry again tomorrow. "}, "original_note_hash": {originalNoteHash},
	}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Monday, April 1, 2030 · Unlogged · Has note").
		AssertSeeHTML(`class="calendar-day unlogged"`)
	client.Get(day).AssertOK().AssertSeeHTML(`value="" selected`).AssertSee("Try again tomorrow.")
	client.Get(day).AssertOK().AssertSeeHTML(`name="original_note_hash" value="` + originalNoteHash + `"`)

	client.Post("/habits/1/today/done", nil).AssertRedirect("/")
	client.Post(day, url.Values{
		"status": {""}, "original_status": {""},
		"note": {"Read before breakfast."}, "original_note_hash": {originalNoteHash},
	}).AssertRedirect("/")
	client.Get(day).AssertOK().AssertSeeHTML(`value="done" selected`).AssertSee("Read before breakfast.")

	client.Post(day, url.Values{"note": {""}}).AssertRedirect("/")
	client.Post("/habits/1/rename", habitName("Morning reading")).AssertRedirect("/")
	client.Get(day).AssertOK().AssertSee("Morning reading").AssertSeeHTML(`value="done" selected`).
		AssertDontSee("Read before breakfast.")
	client.Get("/").AssertOK().AssertSeeHTML(`class="calendar-day done"`).
		AssertDontSee("Monday, April 1, 2030 · Done · Has note")
}

func TestDailyEntryWritesRespectTheHabitStartDateAndHomeTimezone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 21, 50, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Travel(20 * time.Minute)

	const start = "/habits/1/days/2030-04-01"
	const today = "/habits/1/days/2030-04-02"
	const beforeStart = "/habits/1/days/2030-03-31"
	const future = "/habits/1/days/2030-04-03"
	const invalid = "/habits/1/days/2030-04-31"
	done := url.Values{"status": {"done"}}
	client.Get("/").AssertOK().AssertSeeHTML(`href="` + start + `"`).AssertSeeHTML(`href="` + today + `"`).
		AssertDontSee(beforeStart).AssertDontSee(future)
	for _, path := range []string{beforeStart, future, invalid} {
		client.Get(path).AssertNotFound()
		client.Post(path, done).AssertNotFound()
	}

	client.Post(today, url.Values{"status": {"maybe"}, "note": {"Draft note"}}).
		AssertStatus(http.StatusUnprocessableEntity).AssertSee("Draft note")
	client.Get(today).AssertOK().AssertSeeHTML(`value="" selected`).AssertDontSee("Draft note")
	client.Post(start, done).AssertRedirect("/")
	client.Post(today, done).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Monday, April 1, 2030 · Done").AssertSee("Tuesday, April 2, 2030 · Done")
}

func TestDayEditingAndQuickCheckInRequireTheHabitOwnerAndSameOrigin(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 10, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Private reading")).AssertRedirect("/")
	const edit = "/habits/1/days/2030-04-01"
	const quick = "/habits/1/today/done"
	note := url.Values{"note": {"Private entry"}}
	client.Post(edit, note).AssertRedirect("/")
	crossOrigin := client.WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("Origin", "http://other.example.test")
	crossOrigin.Post(edit, url.Values{"note": {"Cross-origin entry"}}).AssertForbidden()
	crossOrigin.Post(quick, nil).AssertForbidden()

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get(edit).AssertRedirect("/login")
	client.Post(edit, note).AssertRedirect("/login")
	client.Post(quick, nil).AssertRedirect("/login")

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
	client.Get(edit).AssertNotFound()
	client.Post(edit, url.Values{"note": {"Other account’s edit"}}).AssertNotFound()
	client.Post(quick, nil).AssertNotFound()

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Get(edit).AssertOK().AssertSee("Private entry").AssertSeeHTML(`value="" selected`)
}

func TestSavedEntryDatesStayFixedAfterChangingTheHomeTimezone(t *testing.T) {
	// Both app instances share only this test's on-disk database.
	databaseURL := "sqlite:" + filepath.Join(t.TempDir(), "looplog.sqlite")
	instant := time.Date(2030, 4, 1, 22, 10, 0, 0, time.UTC)
	appInTimezone := func(zone string) *laraveltest.Client {
		return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
			"APP_ENV": "testing", "DATABASE_URL": databaseURL, "LOOPLOG_HOME_TIMEZONE": zone,
		})).WithoutRedirects().TravelTo(instant)
	}
	warsaw := appInTimezone("Europe/Warsaw")
	warsaw.Command("migrate --force").AssertSuccessful()
	provisionOwner(warsaw)
	warsaw.Post("/login", credentials(testPassword)).AssertRedirect("/")
	warsaw.Post("/habits", habitName("Reading")).AssertRedirect("/")
	const savedDay = "/habits/1/days/2030-04-02"
	warsaw.Post(savedDay, url.Values{"note": {"Written in Warsaw"}}).AssertRedirect("/")
	warsaw.Post("/habits/1/today/done", nil).AssertRedirect("/")

	losAngeles := appInTimezone("America/Los_Angeles")
	losAngeles.Post("/login", credentials(testPassword)).AssertRedirect("/")
	losAngeles.Get("/").AssertOK().AssertSee("Tuesday, April 2, 2030 · Done · Future date · Has note").
		AssertDontSee(savedDay)
	losAngeles.Post("/habits/1/today/done", nil).AssertNotFound()
	losAngeles.Post(savedDay, url.Values{"note": {"Future update"}}).AssertNotFound()

	losAngeles.Travel(10 * time.Hour).Get(savedDay).AssertRedirect("/login")
	losAngeles.Post("/login", credentials(testPassword)).AssertRedirect("/")
	losAngeles.Get(savedDay).AssertOK().AssertSeeHTML(`value="done" selected`).AssertSee("Written in Warsaw")
}
