package dashboard

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/handlers/workorders"
	"app/models"
)

const (
	attentionLimit = 5
	myWorkLimit    = 10
	recentLimit    = 5
)

// WorkList is a short list of work orders. Total counts every match, so the
// page can say how many are not shown.
type WorkList struct {
	Items []workorders.WorkOrderRow `json:"items"`
	Total int                       `json:"total"`
}

// Every list starts from workorders.VisibleTo, the single place that scopes
// rows per role. Extra OR conditions must stay inside WhereGroup so they cannot
// widen that scope.
func visibleOrders(user *models.User) *model.Builder[models.WorkOrder] {
	return workorders.VisibleTo(user, model.Query[models.WorkOrder]())
}

func activeOrders(user *models.User) *model.Builder[models.WorkOrder] {
	return visibleOrders(user).WhereNotIn("status",
		[]models.WorkOrderStatus{models.StatusCompleted, models.StatusCancelled})
}

// attention lists active work orders that are overdue or urgent.
func attention(ctx context.Context, user *models.User) (WorkList, error) {
	today := date.TodayIn(ctx, workorders.WIB)
	matching := func() *model.Builder[models.WorkOrder] {
		return activeOrders(user).WhereGroup(func(g *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
			return g.Where("due_date", "<", today).OrWhereEq("priority", models.PriorityUrgent)
		})
	}
	return workList(ctx, matching, byUrgency(matching(), today), today, attentionLimit)
}

// myWork lists a technician's active work orders, most urgent first. Work on
// hold is waiting on something else, so it goes last.
func myWork(ctx context.Context, user *models.User) (WorkList, error) {
	today := date.TodayIn(ctx, workorders.WIB)
	matching := func() *model.Builder[models.WorkOrder] { return activeOrders(user) }
	ordered := matching().OrderByRaw("CASE WHEN status = ? THEN 1 ELSE 0 END", models.StatusOnHold)
	return workList(ctx, matching, byUrgency(ordered, today), today, myWorkLimit)
}

// recentReports lists the newest work orders the user can see, in any status.
func recentReports(ctx context.Context, user *models.User) (WorkList, error) {
	matching := func() *model.Builder[models.WorkOrder] { return visibleOrders(user) }
	ordered := matching().OrderByDesc("created_at").OrderByDesc("id")
	return workList(ctx, matching, ordered, date.TodayIn(ctx, workorders.WIB), recentLimit)
}

// byUrgency orders emergencies first, then overdue work, then by priority and
// nearest deadline. Emergencies lead so a capped list never drops them.
func byUrgency(q *model.Builder[models.WorkOrder], today date.Date) *model.Builder[models.WorkOrder] {
	return q.
		OrderByRaw("CASE WHEN priority = ? THEN 0 ELSE 1 END", models.PriorityUrgent).
		OrderByRaw("CASE WHEN due_date < ? THEN 0 ELSE 1 END", today).
		OrderByRaw("CASE priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END").
		OrderByRaw("due_date ASC NULLS LAST").
		OrderBy("id")
}

// workList counts with a fresh filter query (no ordering) and loads the first
// limit rows of the ordered one.
func workList(ctx context.Context, matching func() *model.Builder[models.WorkOrder],
	ordered *model.Builder[models.WorkOrder], today date.Date, limit int,
) (WorkList, error) {
	total, err := matching().Count(ctx)
	if err != nil {
		return WorkList{}, err
	}
	rows, err := ordered.With("asset").With("location").With("assignee").Limit(limit).Get(ctx)
	if err != nil {
		return WorkList{}, err
	}
	list := WorkList{Items: make([]workorders.WorkOrderRow, 0, len(rows)), Total: total}
	for _, wo := range rows {
		list.Items = append(list.Items, workorders.ToRow(wo, today))
	}
	return list, nil
}
