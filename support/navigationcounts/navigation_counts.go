package navigationcounts

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

const dueSoonDays = 7

type Counts struct {
	OverdueWorkOrders  *int `json:"overdue_work_orders,omitzero"`
	MaintenanceDueSoon *int `json:"maintenance_due_soon,omitzero"`
	LowStockSpareParts *int `json:"low_stock_spare_parts,omitzero"`
}

func Load(ctx context.Context, user *models.User, can policies.Permissions, today date.Date) (Counts, error) {
	var counts Counts

	if can.ViewWorkOrders {
		overdue, err := policies.ScopeWorkOrders(user, model.Query[models.WorkOrder]()).
			WhereNotIn("status", []models.WorkOrderStatus{models.StatusCompleted, models.StatusCancelled}).
			WhereLt("due_date", today).
			Count(ctx)
		if err != nil {
			return Counts{}, fmt.Errorf("count overdue work orders: %w", err)
		}
		counts.OverdueWorkOrders = &overdue
	}

	if can.ViewSchedules {
		dueSoon, err := policies.ScopeMaintenanceSchedules(user, model.Query[models.MaintenanceSchedule]()).
			WhereEq("is_active", true).
			WhereLe("next_due_at", today.AddDays(dueSoonDays)).
			Count(ctx)
		if err != nil {
			return Counts{}, fmt.Errorf("count maintenance schedules due soon: %w", err)
		}
		counts.MaintenanceDueSoon = &dueSoon
	}

	if can.ViewSpareParts {
		lowStock, err := model.Query[models.SparePart]().
			WhereColumn("stock", "<=", "min_stock").
			Count(ctx)
		if err != nil {
			return Counts{}, fmt.Errorf("count low-stock spare parts: %w", err)
		}
		counts.LowStockSpareParts = &lowStock
	}

	return counts, nil
}
