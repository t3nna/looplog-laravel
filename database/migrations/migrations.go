package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_habits_table", Run: createHabitsTable},
	{Name: "0001_01_01_000002_create_daily_entries_table", Run: createDailyEntriesTable},
	{Name: "0001_01_01_000003_add_archived_on_to_habits", Run: addArchivedOnToHabits},
}
