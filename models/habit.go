package models

import (
	"time"

	"go.laravel.com/date"
)

type Habit struct {
	ID         int64
	UserID     int64
	Name       string
	StartDate  date.Date
	ArchivedOn *date.Date
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
