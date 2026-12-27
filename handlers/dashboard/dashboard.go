package dashboard

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/handlers/workorders"
	"app/models"
	"app/policies"
)

const (
	pmDueSoonDays  = 7
	topAssetsDays  = 90
	topAssetsLimit = 5
	kpiThrottle    = 5 * time.Second
)

// AssetStats holds the number of assets per status; empty statuses are 0.
type AssetStats struct {
	Operational int `json:"operational"`
	Maintenance int `json:"maintenance"`
	Down        int `json:"down"`
	Retired     int `json:"retired"`
}

// Kpi holds the work order metrics visible to the current user.
// MttrHours is nil without data and always nil for requesters.
type Kpi struct {
	ActiveWorkOrders   int      `json:"active_work_orders"`
	OverdueWorkOrders  int      `json:"overdue_work_orders"`
	CompletedThisMonth int      `json:"completed_this_month"`
	MttrHours          *float64 `json:"mttr_hours"`
	PMDueSoon          *int     `json:"pm_due_soon,omitzero"`
}

type TopAsset struct {
	ID        int64                   `json:"id"`
	AssetCode string                  `json:"asset_code"`
	Name      string                  `json:"name"`
	Location  *workorders.LocationRef `json:"location"`
	Failures  int                     `json:"failures"`
}

type Page struct {
	UserName  string        `json:"user_name"`
	Stats     *inertia.Prop `json:"stats,omitzero"`
	Kpi       *inertia.Prop `json:"kpi"`
	TopAssets *inertia.Prop `json:"top_assets,omitzero"`
	// Exactly one of the three lists is sent, depending on what the role does.
	Attention     *inertia.Prop `json:"attention,omitzero"`
	MyWork        *inertia.Prop `json:"my_work,omitzero"`
	RecentReports *inertia.Prop `json:"recent_reports,omitzero"`
}

func (Page) Component() string { return "Dashboard" }

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	page := Page{UserName: user.Name}

	seeSchedules, _ := auth.Can(r, policies.ViewAnyMaintenanceSchedule())
	live := func(prop *inertia.Prop) *inertia.Prop {
		return prop.LiveOn(workorders.ListChannel(user), events.WorkOrderCreated{}, events.WorkOrderAssigned{},
			events.WorkOrderStatusUpdated{}, events.WorkOrderUpdated{}).Throttle(kpiThrottle)
	}
	page.Kpi = live(inertia.Defer(func(ctx context.Context) (Kpi, error) {
		return kpi(ctx, user, seeSchedules)
	}))

	list := func(load func(context.Context, *models.User) (WorkList, error)) *inertia.Prop {
		// Rescue keeps the rest of the dashboard up when a list query fails.
		return live(inertia.Defer(func(ctx context.Context) (WorkList, error) {
			return load(ctx, user)
		}).Rescue())
	}
	switch user.Role {
	case models.RoleAdmin:
		page.Attention = list(attention)
	case models.RoleTechnician:
		page.MyWork = list(myWork)
	case models.RoleRequester:
		page.RecentReports = list(recentReports)
	}

	if ok, _ := auth.Can(r, policies.ViewAssetDetails(nil)); ok {
		page.Stats = inertia.Defer(assetStats)
		page.TopAssets = inertia.Defer(topAssets)
	}

	return inertia.RenderPage(page)
}

func assetStats(ctx context.Context) (AssetStats, error) {
	var stats AssetStats
	counts := []struct {
		status models.AssetStatus
		into   *int
	}{
		{models.AssetOperational, &stats.Operational},
		{models.AssetMaintenance, &stats.Maintenance},
		{models.AssetDown, &stats.Down},
		{models.AssetRetired, &stats.Retired},
	}

	for _, c := range counts {
		n, err := model.Query[models.Asset]().WhereEq("status", c.status).Count(ctx)
		if err != nil {
			return AssetStats{}, err
		}
		*c.into = n
	}

	return stats, nil
}

type kpiRow struct {
	Active    int
	Overdue   int
	Completed int
	MttrHours *float64
}

// kpi counts work orders visible to user. Day and month bounds are computed in
// WIB here and passed as arguments, so SQL needs no time zone expressions.
func kpi(ctx context.Context, user *models.User, seeSchedules bool) (Kpi, error) {
	today := date.TodayIn(ctx, workorders.WIB)
	monthStart := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	from, to := monthStart.In(workorders.WIB), monthStart.AddMonths(1).In(workorders.WIB)

	rows, err := workorders.VisibleTo(user, model.Query[models.WorkOrder]()).
		Select().
		SelectRaw("count(*) FILTER (WHERE status NOT IN ('completed', 'cancelled')) as active").
		SelectRaw("count(*) FILTER (WHERE status NOT IN ('completed', 'cancelled') AND due_date < ?) as overdue", today).
		SelectRaw("count(*) FILTER (WHERE status = 'completed' AND completed_at >= ? AND completed_at < ?) as completed", from, to).
		SelectRaw("round((avg(extract(epoch from (completed_at - started_at)) / 3600) FILTER ("+
			"WHERE type = 'corrective' AND status = 'completed' AND started_at IS NOT NULL "+
			"AND completed_at >= ? AND completed_at < ?))::numeric, 1)::float8 as mttr_hours", from, to).
		Get[kpiRow](ctx)
	if err != nil {
		return Kpi{}, err
	}

	var row kpiRow
	if len(rows) > 0 {
		row = rows[0]
	}
	k := Kpi{ActiveWorkOrders: row.Active, OverdueWorkOrders: row.Overdue, CompletedThisMonth: row.Completed}
	if user.Role != models.RoleRequester {
		k.MttrHours = row.MttrHours
	}

	if seeSchedules {
		q := model.Query[models.MaintenanceSchedule]().
			WhereEq("is_active", true).
			Where("next_due_at", "<=", today.AddDays(pmDueSoonDays))
		if user.Role == models.RoleTechnician {
			q = q.WhereEq("assignee_id", user.ID)
		}
		n, err := q.Count(ctx)
		if err != nil {
			return Kpi{}, err
		}
		k.PMDueSoon = &n
	}

	return k, nil
}

type topAssetRow struct {
	ID           int64
	AssetCode    string
	Name         string
	LocationID   int64
	LocationCode string
	LocationName string
	Failures     int
}

// topAssets is not scoped by VisibleTo: every staff member can see all assets.
func topAssets(ctx context.Context) ([]TopAsset, error) {
	since := date.TodayIn(ctx, workorders.WIB).AddDays(-topAssetsDays).In(workorders.WIB)

	rows, err := model.Query[models.WorkOrder]().
		Join("assets", "assets.id", "=", "work_orders.asset_id").
		Join("locations", "locations.id", "=", "assets.location_id").
		Where("work_orders.type", "=", models.TypeCorrective).
		WhereNotNull("work_orders.asset_id").
		Where("work_orders.created_at", ">=", since).
		Select().
		SelectRaw("assets.id as id").
		SelectRaw("assets.asset_code as asset_code").
		SelectRaw("assets.name as name").
		SelectRaw("locations.id as location_id").
		SelectRaw("locations.code as location_code").
		SelectRaw("locations.name as location_name").
		SelectRaw("count(*) as failures").
		GroupBy("assets.id", "assets.asset_code", "assets.name", "locations.id", "locations.code", "locations.name").
		OrderByDesc("failures").
		OrderBy("assets.asset_code").
		Limit(topAssetsLimit).
		Get[topAssetRow](ctx)
	if err != nil {
		return nil, err
	}

	top := make([]TopAsset, 0, len(rows))
	for _, r := range rows {
		top = append(top, TopAsset{
			ID: r.ID, AssetCode: r.AssetCode, Name: r.Name, Failures: r.Failures,
			Location: &workorders.LocationRef{ID: r.LocationID, Code: r.LocationCode, Name: r.LocationName},
		})
	}
	return top, nil
}
