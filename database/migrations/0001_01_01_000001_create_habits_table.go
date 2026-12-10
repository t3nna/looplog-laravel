package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHabitsTable(ctx context.Context) error {
	return schema.Create(ctx, "habits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.Date("start_date")
		table.Timestamps()
		table.Index("user_id")
	})
}
