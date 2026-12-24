package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").RestrictOnDelete()
		table.String("action").Length(30)
		table.String("entity_type").Length(30)
		table.BigInteger("entity_id")
		table.JSONB("changes").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entity_type", "entity_id", "created_at")
		table.Index("user_id", "created_at")
		table.Index("created_at")
	})
}
