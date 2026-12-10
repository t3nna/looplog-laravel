package feature_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestOwnerCanCreateSeveralHabitsAndSeeThemAfterReloading(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")

	client.Post("/habits", habitName("  Reading  ")).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertStatus(http.StatusSeeOther).AssertRedirect("/")

	client.Get("/").AssertOK().AssertSee("Reading").AssertSee("Skateboarding").AssertDontSee("  Reading  ")
}

func TestEachHabitShowsTheLatestTwelveWeeksInTheHomeTimezone(t *testing.T) {
	// This instant is still Sunday in UTC and already Monday in Warsaw.
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 3, 31, 22, 30, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	client.Post("/habits", habitName("Skateboarding")).AssertRedirect("/")

	page := client.Get("/").AssertOK().
		AssertSeeHTML(`<time datetime="2030-04-01">2030-04-01</time>`).
		AssertSee("Sunday, March 31, 2030 · Before habit started").
		AssertSee("Monday, April 1, 2030 · Unlogged").
		AssertSee("Tuesday, April 2, 2030 · Future date")
	days := regexp.MustCompile(`<time datetime="([0-9-]+)" title=`).FindAllStringSubmatch(page.Body, -1)
	if len(days) != 168 {
		t.Fatalf("got %d day squares, want 84 in each of two calendars", len(days))
	}
	firstDay := time.Date(2030, 1, 14, 0, 0, 0, 0, time.UTC)
	for i, match := range days {
		want := firstDay.AddDate(0, 0, i%84).Format(time.DateOnly)
		if match[1] != want {
			t.Fatalf("day square %d shows %s, want %s", i+1, match[1], want)
		}
	}
}

func TestRenamingAHabitKeepsItsIdentityAndStartDate(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 8, 1, 21, 50, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")

	action := renameAction(t, client.Get("/").AssertOK().Body)
	client.Travel(30*time.Minute).Post(action, habitName("Morning reading")).
		AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	page := client.Get("/").AssertOK().AssertSee("Morning reading").AssertDontSee("Reading").
		AssertSeeHTML(`<time datetime="2030-08-01">2030-08-01</time>`).
		AssertSee("Friday, August 2, 2030 · Unlogged")
	if got := renameAction(t, page.Body); got != action {
		t.Errorf("renamed habit uses action %s, want the original action %s", got, action)
	}
}

func TestHabitStartDateUsesTheConfiguredHomeTimezone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "America/Los_Angeles"})).
		WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 1, 0, 0, 0, time.UTC))
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")

	client.Get("/").AssertOK().AssertSeeHTML(`<time datetime="2030-03-31">2030-03-31</time>`).
		AssertSee("Sunday, March 31, 2030 · Unlogged")
}

func TestHabitFormsRejectInvalidNames(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")

	client.Post("/habits", habitName(" \t ")).AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("The name field is required.")
	client.Get("/").AssertOK().AssertSee("Your habits will appear here.")

	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	action := renameAction(t, client.Get("/").AssertOK().Body)
	client.Post(action, habitName(strings.Repeat("a", 121))).AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("120 characters").AssertSeeHTML(`<details class="rename-habit" open>`)
	client.Get("/").AssertOK().AssertSee("Reading")
}

func TestHabitDashboardAndRenamingAreScopedToTheSignedInAccount(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Private reading")).AssertRedirect("/")
	ownerRename := renameAction(t, client.Get("/").AssertOK().Body)
	client.Post("/logout", nil).AssertRedirect("/login")

	// The setup command only provisions one account. Add a second test user to
	// exercise the account boundary through the regular sign-in flow.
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
	client.Post("/habits", habitName("Other exercise")).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Other exercise").AssertDontSee("Private reading").AssertDontSee(ownerRename)
	client.Post(ownerRename, habitName("Changed reading")).AssertNotFound()
	client.Post(ownerRename, habitName("")).AssertNotFound()

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Private reading").AssertDontSee("Changed reading").AssertDontSee("Other exercise")
}

func TestHabitWritesRequireSignInAndSameOrigin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.Post("/habits", habitName("Guest habit")).AssertRedirect("/login")
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	client.Post("/habits", habitName("Reading")).AssertRedirect("/")
	action := renameAction(t, client.Get("/").AssertOK().Body)

	crossOrigin := client.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("Origin", "http://other.example.test")
	crossOrigin.Post("/habits", habitName("Cross-origin habit")).AssertForbidden()
	crossOrigin.Post(action, habitName("Cross-origin rename")).AssertForbidden()
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post(action, habitName("Guest rename")).AssertRedirect("/login")
}

func renameAction(t *testing.T, body string) string {
	t.Helper()
	actions := regexp.MustCompile(`action="(/habits/[0-9]+/rename)"`).FindAllStringSubmatch(body, -1)
	if len(actions) != 1 {
		t.Fatalf("got %d rename forms, want one", len(actions))
	}
	return actions[0][1]
}

func habitName(name string) url.Values {
	return url.Values{"name": {name}}
}
