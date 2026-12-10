package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addArchivedOnToHabits(ctx context.Context) error {
	return schema.Alter(ctx, "habits", func(table *schema.Blueprint) {
		table.Date("archived_on").Nullable()
	})
}
