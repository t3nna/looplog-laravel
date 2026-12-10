package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/tests"
)

func TestActivityCountsOnlyHabitsTrackedOnEachLocalDate(t *testing.T) {
	client := tests.New(t).WithoutRedirects().TravelTo(time.Date(2032, 2, 27, 21, 40, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	client.Post("/api/habits/1/today/done", nil).AssertStatus(http.StatusNoContent)

	client.TravelTo(time.Date(2032, 2, 28, 21, 40, 0, 0, time.UTC))
	signIn(client)
	createHabit(client, "Skating")
	createHabit(client, "Walking")
	createHabit(client, "Writing")
	client.Post("/api/habits/1/today/done", nil).AssertStatus(http.StatusNoContent)
	saveEntry(client, "/api/habits/2/days/2032-02-28", map[string]any{"status": "missed"})
	saveEntry(client, "/api/habits/3/days/2032-02-28", map[string]any{"note": "Note without a status"})
	client.Post(archiveAPI, nil).AssertStatus(http.StatusNoContent)

	client.Travel(2 * time.Hour) // February 29 in Warsaw, February 28 in UTC.
	signIn(client)
	dashboard := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body)
	if dashboard.Today != "2032-02-29" || dashboard.Activity[0].Date != "2031-03-01" || len(dashboard.Activity) != 366 {
		t.Fatalf("unexpected rolling year %s through %s (%d days)", dashboard.Activity[0].Date, dashboard.Today, len(dashboard.Activity))
	}
	want := []activityDayJSON{
		{Date: "2032-02-26", Done: 0, Tracked: 0},
		{Date: "2032-02-27", Done: 1, Tracked: 1},
		{Date: "2032-02-28", Done: 1, Tracked: 4},
		{Date: "2032-02-29", Done: 0, Tracked: 3},
	}
	for i, got := range dashboard.Activity[len(dashboard.Activity)-len(want):] {
		if got != want[i] {
			t.Errorf("activity = %+v, want %+v", got, want[i])
		}
	}
	client.Get("/api/activity/2032-02-28").AssertOK().AssertJSON([]map[string]string{
		{"id": "1", "name": "Reading", "status": "done"},
		{"id": "2", "name": "Skating", "status": "missed"},
		{"id": "3", "name": "Walking", "status": ""},
		{"id": "4", "name": "Writing", "status": ""},
	})
	client.Get("/api/activity/2032-02-26").AssertOK().AssertJSON([]any{})
	client.Get("/api/activity/2032-03-01").AssertNotFound()
	client.Get("/api/activity/2031-02-28").AssertNotFound()

	signOut(client)
	client.Get("/api/activity/2032-02-28").AssertStatus(http.StatusUnauthorized)
	otherUser(t, client)
	client.Get("/api/activity/2032-02-28").AssertOK().AssertJSON([]any{})
}
