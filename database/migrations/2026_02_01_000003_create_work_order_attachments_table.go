package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkOrderAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "work_order_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("work_order_id").References("work_orders").RestrictOnDelete()
		table.Enum("kind", "problem", "completion")
		table.String("path").Unique()
		table.String("original_name").Length(255)
		table.String("mime").Length(100)
		table.Integer("size_bytes")
		table.ForeignID("uploaded_by").References("users").RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("work_order_id", "kind")
		table.Index("uploaded_by")
		table.Check("work_order_attachments_size_check", "size_bytes > 0 AND size_bytes <= 2097152")
	})
}
