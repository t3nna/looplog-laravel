package habits

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
)

type entryTarget struct {
	Habit models.Habit
	Day   date.Date
	today date.Date
	repo  repositories.Habits
}

type entryForm struct {
	Status           validation.Sometimes[*models.DailyStatus] `json:"status"`
	Note             validation.Sometimes[*string]             `json:"note"`
	OriginalStatus   validation.Sometimes[*models.DailyStatus] `json:"original_status"`
	OriginalNoteHash string                                    `json:"original_note_hash"`
}

func (f *entryForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.In(models.DailyStatusDone, models.DailyStatusMissed)))
}

func (f entryForm) changes() repositories.EntryChanges {
	var changes repositories.EntryChanges
	// Browsers submit both controls. Compare with what the user opened so
	// saving one field from an older form leaves the other field alone.
	if status := valueOrEmpty(f.Status.Value); f.Status.Present &&
		(!f.OriginalStatus.Present || status != valueOrEmpty(f.OriginalStatus.Value)) {
		changes.Status = &status
	}
	if note := noteText(f.Note.Value); f.Note.Present &&
		(f.OriginalNoteHash == "" || noteHash(note) != f.OriginalNoteHash) {
		changes.Note = &note
	}
	return changes
}

type entryPage struct {
	Habit            habitSummary       `json:"habit"`
	Date             date.Date          `json:"date"`
	CalendarStart    string             `json:"calendarStart"`
	Status           models.DailyStatus `json:"status"`
	Note             string             `json:"note"`
	OriginalNoteHash string             `json:"originalNoteHash"`
	ReadOnly         bool               `json:"readOnly"`
}

func (d Dashboard) EditEntry(r *web.Request) *web.Response {
	target, err := d.dayTarget(r)
	if err != nil {
		return web.Fail(err)
	}
	if target.Habit.ArchivedOn == nil && !target.editable() {
		return web.Abort(http.StatusNotFound)
	}
	return target.show(r)
}

func (d Dashboard) SaveEntry(r *web.Request) *web.Response {
	target, err := d.dayTarget(r)
	if err != nil {
		return web.Fail(err)
	}
	if !target.editable() {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[entryForm]()
	if err != nil {
		return web.Fail(err)
	}
	return target.save(r, form.changes())
}

func (d Dashboard) MarkTodayDone(r *web.Request) *web.Response {
	today := date.TodayIn(r, d.HomeTimezone)
	target, err := findEntryTarget(r, today, today)
	if err != nil {
		return web.Fail(err)
	}
	if !target.editable() {
		return web.Abort(http.StatusNotFound)
	}
	return target.save(r, repositories.EntryChanges{Status: new(models.DailyStatusDone)})
}

func (d Dashboard) dayTarget(r *web.Request) (entryTarget, error) {
	dayText := r.PathValue("day")
	day, err := date.Parse(dayText)
	if err != nil || day.String() != dayText {
		return entryTarget{}, &web.Error{Status: http.StatusNotFound}
	}
	return findEntryTarget(r, day, date.TodayIn(r, d.HomeTimezone))
}

func findEntryTarget(r *web.Request, day, today date.Date) (entryTarget, error) {
	id, err := r.PathInt("habit")
	if err != nil {
		return entryTarget{}, err
	}
	repo := repositories.Habits{OwnerID: models.CurrentUser(r).ID}
	habit, err := repo.Find(r, id)
	if err != nil {
		return entryTarget{}, err
	}
	return entryTarget{Habit: habit, Day: day, today: today, repo: repo}, nil
}

func (target entryTarget) editable() bool {
	return target.Habit.ArchivedOn == nil && dayIsEligible(target.Day, target.Habit.StartDate, target.today)
}

func (target entryTarget) calendarStart(r *web.Request, latest calendarWindow) string {
	window := latest.containing(target.Day)
	if start := r.URL.Query().Get("start"); start != "" {
		selected, ok := latest.selectWindow(start, target.Habit.StartDate)
		if ok && !target.Day.Before(selected.start) && !target.Day.After(selected.end()) {
			return selected.start.String()
		}
	}
	if window.start != latest.start {
		return window.start.String()
	}
	return ""
}

func (target entryTarget) save(r *web.Request, changes repositories.EntryChanges) *web.Response {
	saved, err := target.repo.SaveEntry(r, target.Habit.ID, target.Day, changes)
	if err != nil {
		return web.Fail(err)
	}
	if !saved {
		return web.Abort(http.StatusNotFound)
	}
	return web.NoContent()
}

func (target entryTarget) show(r *web.Request) *web.Response {
	entry, err := target.repo.Entry(r, target.Habit.ID, target.Day)
	if err != nil {
		return web.Fail(err)
	}
	archived := target.Habit.ArchivedOn != nil
	if archived && !canReadArchivedDay(target.Habit, target.Day, entry) {
		return web.Abort(http.StatusNotFound)
	}
	latest, err := latestHabitWindow(r, target.repo, target.Habit, target.today)
	if err != nil {
		return web.Fail(err)
	}
	note := noteText(entry.Note)
	return web.JSON(entryPage{
		Habit:            summarize(target.Habit),
		Date:             target.Day,
		CalendarStart:    target.calendarStart(r, latest),
		Status:           valueOrEmpty(entry.Status),
		Note:             note,
		OriginalNoteHash: noteHash(note),
		ReadOnly:         archived,
	})
}

func valueOrEmpty[T ~string](value *T) T {
	if value == nil {
		return ""
	}
	return *value
}

func noteText(note *string) string {
	text := strings.ReplaceAll(valueOrEmpty(note), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

func noteHash(note string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(note)))
}
