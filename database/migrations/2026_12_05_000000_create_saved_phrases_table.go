package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSavedPhrasesTable(ctx context.Context) error {
	return schema.Create(ctx, "saved_phrases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("phrase_key")
		table.Timestamps()
		table.Unique("user_id", "phrase_key")
	})
}
