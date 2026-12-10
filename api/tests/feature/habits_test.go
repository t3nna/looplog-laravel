package feature_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const dashboardAPI = "/api/dashboard"

type habitJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	StartDate    string `json:"startDate"`
	ArchivedOn   string `json:"archivedOn"`
	TodayStatus  string `json:"todayStatus"`
	CanMarkToday bool   `json:"canMarkToday"`
}

type dashboardJSON struct {
	Today    string            `json:"today"`
	Habits   []habitJSON       `json:"habits"`
	Activity []activityDayJSON `json:"activity"`
}

type activityDayJSON struct {
	Date    string `json:"date"`
	Done    int    `json:"done"`
	Tracked int    `json:"tracked"`
}

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var value T
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return value
}

func signIn(client *laraveltest.Client) {
	client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)
}

func signOut(client *laraveltest.Client) {
	client.Post("/api/logout", nil).AssertStatus(http.StatusNoContent)
}

func createHabit(client *laraveltest.Client, name string) {
	client.PostJSON("/api/habits", map[string]string{"name": name}).AssertStatus(http.StatusNoContent)
}

func otherUser(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	ctx := client.Context()
	password, err := hash.Make(ctx, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	other := models.User{Email: "other@example.test", Password: password}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	client.Post("/api/login", url.Values{"email": {other.Email}, "password": {testPassword}}).AssertStatus(http.StatusNoContent)
}

func crossOrigin(client *laraveltest.Client) *laraveltest.Client {
	return client.WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("Origin", "http://other.example.test")
}

func TestOwnerCanCreateSeveralHabitsAndSeeThemAfterReloading(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	signIn(client)
	createHabit(client, "  Reading  ")
	createHabit(client, "Skateboarding")

	h := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body).Habits
	if len(h) != 2 || h[0].Name != "Reading" || h[1].Name != "Skateboarding" {
		t.Fatalf("unexpected habits: %+v", h)
	}
}

func TestEachHabitShowsTheLatestTwelveWeeksInTheHomeTimezone(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 3, 31, 22, 30, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	createHabit(client, "Skateboarding")

	for _, path := range []string{"/api/habits/1/calendar", "/api/habits/2/calendar"} {
		calendar := decode[calendarJSON](t, client.Get(path).AssertOK().Body)
		assertCalendarDays(t, calendar, "2030-01-14")
		if calendar.Habit.StartDate != "2030-04-01" || calendar.Today != "2030-04-01" {
			t.Fatalf("unexpected Warsaw dates: %+v, today %s", calendar.Habit, calendar.Today)
		}
		assertDayState(t, calendar, "2030-03-31", "before-start", false, false)
		assertDayState(t, calendar, "2030-04-01", "unlogged", true, false)
		assertDayState(t, calendar, "2030-04-02", "future", false, false)
	}
}

func TestRenamingAHabitKeepsItsIdentityAndStartDate(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2030, 8, 1, 21, 50, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	before := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body).Habits[0]

	client.Travel(30*time.Minute).PostJSON("/api/habits/1/rename", map[string]string{"name": "Morning reading"}).AssertStatus(http.StatusNoContent)
	after := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body).Habits[0]
	if after.Name != "Morning reading" || after.ID != before.ID || after.StartDate != "2030-08-01" {
		t.Fatalf("rename changed unexpected fields: before %+v, after %+v", before, after)
	}
}

func TestHabitStartDateUsesTheConfiguredHomeTimezone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "America/Los_Angeles"})).
		WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 1, 0, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	dashboard := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body)
	if dashboard.Today != "2030-03-31" || dashboard.Habits[0].StartDate != dashboard.Today {
		t.Fatalf("unexpected Los Angeles dates: %+v, today %s", dashboard.Habits[0], dashboard.Today)
	}
}

func TestHabitFormsRejectInvalidNames(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	signIn(client)
	client.PostJSON("/api/habits", map[string]string{"name": " \t "}).AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("The name field is required.")
	client.Get(dashboardAPI).AssertOK().AssertSeeHTML(`"habits":[]`)

	createHabit(client, "Reading")
	client.PostJSON("/api/habits/1/rename", map[string]string{"name": strings.Repeat("a", 121)}).
		AssertStatus(http.StatusUnprocessableEntity).AssertSee("120 characters")
	client.Get(dashboardAPI).AssertOK().AssertSee("Reading")
}

func TestHabitDashboardAndRenamingAreScopedToTheSignedInAccount(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Private reading")
	signOut(client)

	otherUser(t, client)
	createHabit(client, "Other exercise")
	client.Get(dashboardAPI).AssertOK().AssertSee("Other exercise").AssertDontSee("Private reading")
	for _, name := range []string{"Changed reading", ""} {
		client.PostJSON("/api/habits/1/rename", map[string]string{"name": name}).AssertNotFound()
	}
	signOut(client)
	signIn(client)
	client.Get(dashboardAPI).AssertOK().AssertSee("Private reading").AssertDontSee("Other exercise").AssertDontSee("Changed reading")
}

func TestHabitWritesRequireSignInAndSameOrigin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.PostJSON("/api/habits", map[string]string{"name": "Guest habit"}).AssertStatus(http.StatusUnauthorized)
	signIn(client)
	createHabit(client, "Reading")

	crossOrigin(client).PostJSON("/api/habits", map[string]string{"name": "Cross-origin habit"}).AssertForbidden()
	crossOrigin(client).PostJSON("/api/habits/1/rename", map[string]string{"name": "Cross-origin rename"}).AssertForbidden()
	signOut(client)
	client.PostJSON("/api/habits/1/rename", map[string]string{"name": "Guest rename"}).AssertStatus(http.StatusUnauthorized)
}
