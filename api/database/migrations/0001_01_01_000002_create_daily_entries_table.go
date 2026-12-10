package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDailyEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "daily_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("habit_id").Constrained().CascadeOnDelete()
		table.Date("entry_date")
		table.String("status").Nullable()
		table.Text("note").Nullable()
		table.Timestamps()
		table.Unique("habit_id", "entry_date")
	})
}
