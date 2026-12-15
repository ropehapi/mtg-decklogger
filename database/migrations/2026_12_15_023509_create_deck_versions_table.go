package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeckVersionsTable(ctx context.Context) error {
	return schema.Create(ctx, "deck_versions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deck_id").Constrained().CascadeOnDelete()
		table.Integer("version")
		table.Text("description").Nullable()
		table.Timestamps()

		table.Unique("deck_id", "version")
	})
}
