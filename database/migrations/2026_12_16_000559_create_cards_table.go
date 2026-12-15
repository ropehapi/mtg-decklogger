package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCardsTable(ctx context.Context) error {
	return schema.Create(ctx, "cards", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("oracle_id").Unique()
		table.String("name").Index()
		table.String("mana_cost").Nullable()
		table.Integer("cmc").Nullable()
		table.String("type_line").Nullable()
		table.String("colors").Nullable()
		table.Timestamps()
	})
}
