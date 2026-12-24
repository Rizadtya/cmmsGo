package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkOrderCountersTable(ctx context.Context) error {
	return schema.Create(ctx, "work_order_counters", func(table *schema.Blueprint) {
		table.ID()
		table.String("period").Length(6).Unique()
		table.Integer("last_number").Default(0)

		table.Check("work_order_counters_period_check", "period ~ '^[0-9]{6}$'")
		table.Check("work_order_counters_last_number_check", "last_number >= 0")
	})
}
