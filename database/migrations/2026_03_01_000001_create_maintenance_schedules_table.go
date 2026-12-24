package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMaintenanceSchedulesTable(ctx context.Context) error {
	return schema.Create(ctx, "maintenance_schedules", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(140)
		table.Text("checklist").Nullable()
		table.ForeignID("asset_id").Nullable().References("assets").RestrictOnDelete()
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users").RestrictOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.Enum("priority", "low", "medium", "high", "urgent").Default("medium")
		table.Enum("frequency", "daily", "weekly", "monthly", "yearly", "custom")
		table.SmallInteger("interval_days").Nullable()
		table.Date("start_date")
		table.Date("next_due_at")
		table.Timestamp("last_generated_at").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("is_active", "next_due_at")
		table.Index("assignee_id")
		table.Index("asset_id")
		table.Index("location_id")
		table.Index("created_by")

		table.Check("maintenance_schedules_title_check", "btrim(title) <> ''")
		table.Check("maintenance_schedules_interval_check",
			"(frequency = 'custom') = (interval_days IS NOT NULL) AND "+
				"(interval_days IS NULL OR interval_days BETWEEN 1 AND 365)")
	})
}
