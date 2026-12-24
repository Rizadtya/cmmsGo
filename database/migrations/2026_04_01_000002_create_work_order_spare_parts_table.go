package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkOrderSparePartsTable(ctx context.Context) error {
	return schema.Create(ctx, "work_order_spare_parts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("work_order_id").References("work_orders").RestrictOnDelete()
		table.ForeignID("spare_part_id").References("spare_parts").RestrictOnDelete()
		table.Integer("quantity")
		table.ForeignID("used_by").References("users").RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("work_order_id")
		table.Index("spare_part_id")
		table.Check("work_order_spare_parts_quantity_check", "quantity > 0")
	})
}
