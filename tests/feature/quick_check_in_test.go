package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestQuickCheckInMarksTheHomeTimezoneDateDoneAndPreservesNotes(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LOOPLOG_HOME_TIMEZONE": "Europe/Warsaw"})).
		WithoutRedirects().TravelTo(time.Date(2030, 4, 1, 21, 50, 0, 0, time.UTC))
	provisionOwner(client)
	signIn(client)
	createHabit(client, "Reading")
	createHabit(client, "Skateboarding")
	const today = "/api/habits/1/days/2030-04-02"
	const secondHabitToday = "/api/habits/2/days/2030-04-02"

	saveEntry(client, april1, map[string]any{"status": "missed", "note": "Yesterday’s note"})
	client.Travel(20 * time.Minute)
	saveEntry(client, today, map[string]any{"note": "Today’s note"})
	before := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body)
	if before.Today != "2030-04-02" || !before.Habits[0].CanMarkToday || !before.Habits[1].CanMarkToday {
		t.Fatalf("unexpected check-in availability: %+v", before.Habits)
	}
	for range 2 {
		client.Post("/api/habits/1/today/done", nil).AssertStatus(http.StatusNoContent)
	}
	after := decode[dashboardJSON](t, client.Get(dashboardAPI).AssertOK().Body)
	if after.Habits[0].TodayStatus != "done" || after.Habits[1].TodayStatus != "" {
		t.Fatalf("unexpected check-in states: %+v", after.Habits)
	}
	assertEntry(t, client, today, "done", "Today’s note", false)
	assertEntry(t, client, april1, "missed", "Yesterday’s note", false)
	assertEntry(t, client, secondHabitToday, "", "", false)
	client.AssertDatabaseCount("daily_entries", 2)

	client.Post("/api/habits/2/today/done", nil).AssertStatus(http.StatusNoContent)
	assertEntry(t, client, secondHabitToday, "done", "", false)
	client.AssertDatabaseCount("daily_entries", 3)
}
