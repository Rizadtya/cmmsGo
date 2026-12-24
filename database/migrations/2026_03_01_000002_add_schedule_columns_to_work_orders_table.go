package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addScheduleColumnsToWorkOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "work_orders", func(table *schema.Blueprint) {
		table.ForeignID("maintenance_schedule_id").Nullable().References("maintenance_schedules").RestrictOnDelete()
		table.Date("scheduled_for").Nullable()
		table.Unique("maintenance_schedule_id", "scheduled_for").Name("work_orders_schedule_occurrence_unique")
		table.Index("completed_at")
		table.Check("work_orders_schedule_pair_check", "(maintenance_schedule_id IS NULL) = (scheduled_for IS NULL)")
	})
}
