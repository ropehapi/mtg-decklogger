package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDecksTable(ctx context.Context) error {
	return schema.Create(ctx, "decks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("format")
		table.Text("description").Nullable()
		table.Timestamps()
	})
}
