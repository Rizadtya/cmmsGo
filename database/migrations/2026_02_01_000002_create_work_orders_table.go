package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "work_orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("ticket_number").Length(20).Unique()
		table.String("title").Length(150)
		table.Text("description")
		table.ForeignID("asset_id").Nullable().References("assets").RestrictOnDelete()
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.ForeignID("requester_id").References("users").RestrictOnDelete()
		table.ForeignID("assigned_to").Nullable().References("users").RestrictOnDelete()
		table.Enum("priority", "low", "medium", "high", "urgent").Default("medium")
		table.Enum("type", "corrective", "preventive", "inspection").Default("corrective")
		table.Enum("status", "open", "assigned", "in_progress", "on_hold", "completed", "cancelled").Default("open")
		table.Date("due_date").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Text("resolution_notes").Nullable()
		table.Enum("asset_status_before", "operational", "maintenance", "down").Nullable()
		table.Enum("asset_status_applied", "maintenance", "down").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("assigned_to", "status")
		table.Index("requester_id", "created_at")
		table.Index("asset_id", "created_at")
		table.Index("location_id")
		table.Index("priority")
		table.Index("type")
		table.Index("due_date")
		table.Index("created_at")

		table.Check("work_orders_ticket_format_check", "ticket_number ~ '^WO-[0-9]{6}-[0-9]{4,}$'")
		table.Check("work_orders_assignee_check",
			"(status = 'open' AND assigned_to IS NULL) OR "+
				"(status IN ('assigned','in_progress','on_hold','completed') AND assigned_to IS NOT NULL) OR "+
				"status = 'cancelled'")
		table.Check("work_orders_started_check",
			"status NOT IN ('in_progress','on_hold','completed') OR started_at IS NOT NULL")
		table.Check("work_orders_completed_check",
			"((status = 'completed') = (completed_at IS NOT NULL)) AND "+
				"(status <> 'completed' OR (resolution_notes IS NOT NULL AND btrim(resolution_notes) <> ''))")
		table.Check("work_orders_cancelled_check", "(status = 'cancelled') = (cancelled_at IS NOT NULL)")
		table.Check("work_orders_time_order_check",
			"completed_at IS NULL OR started_at IS NULL OR completed_at >= started_at")
		table.Check("work_orders_asset_status_pair_check",
			"(asset_status_before IS NULL) = (asset_status_applied IS NULL)")
		table.Check("work_orders_asset_status_needs_asset_check",
			"asset_status_applied IS NULL OR asset_id IS NOT NULL")
	})
}
