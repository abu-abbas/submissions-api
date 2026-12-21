package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Char("token_hash").Length(64).Unique()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("user_id")
		table.Index("expires_at")
	})
}
