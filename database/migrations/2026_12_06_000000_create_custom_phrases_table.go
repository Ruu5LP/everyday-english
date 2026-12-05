package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCustomPhrasesTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_phrases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("text")
		table.Text("meaning").Nullable()
		table.Text("source_url").Nullable()
		table.Timestamps()
	})
}
