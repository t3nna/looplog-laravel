package models

import "go.laravel.com/date"

type DailyStatus string

const (
	DailyStatusDone   DailyStatus = "done"
	DailyStatusMissed DailyStatus = "missed"
)

type DailyEntry struct {
	ID        int64
	HabitID   int64
	EntryDate date.Date
	Status    *DailyStatus
	Note      *string
}
