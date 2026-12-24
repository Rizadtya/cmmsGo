package reports

import (
	"context"
	"math"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/assets"
	"app/handlers/workorders"
	"app/models"
	"app/policies"
)

const (
	perPage      = 15
	topAssetRows = 10
)

// Filters are the report query parameters. Invalid values are dropped by
// r.QueryInto. ParseFilters fills the defaults, so the filters sent to the UI
// and used by the export are the ones that apply.
type Filters struct {
	From       *date.Date           `json:"from"`
	To         *date.Date           `json:"to"`
	LocationID int64                `json:"location_id"`
	Type       models.WorkOrderType `json:"type"`
	Page       int                  `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.From, rule.Date),
		rule.Field(&f.To, rule.Date),
		rule.Field(&f.LocationID, rule.Min(1)),
		rule.Field(&f.Type, rule.In(models.WorkOrderTypes...)),
	)
}

// Options feeds the filter dropdowns.
type Options struct {
	Types     []models.WorkOrderType `json:"types"`
	Locations []models.Location      `json:"locations"`
}

// Summary counts the work orders in the filter. Every status and type is
// present, 0 when empty. MttrHours is nil without a completed corrective
// work order that has started_at.
type Summary struct {
	Total     int                            `json:"total"`
	Completed int                            `json:"completed"`
	Cancelled int                            `json:"cancelled"`
	Active    int                            `json:"active"`
	Overdue   int                            `json:"overdue"`
	MttrHours *float64                       `json:"mttr_hours"`
	ByStatus  map[models.WorkOrderStatus]int `json:"by_status"`
	ByType    map[models.WorkOrderType]int   `json:"by_type"`
}

type TopAsset struct {
	ID        int64               `json:"id"`
	AssetCode string              `json:"asset_code"`
	Name      string              `json:"name"`
	Location  *assets.LocationRef `json:"location"`
	Failures  int                 `json:"failures"`
}

type Page struct {
	Filters    Filters                                        `json:"filters"`
	Options    Options                                        `json:"options"`
	Summary    *inertia.Prop                                  `json:"summary"`
	TopAssets  *inertia.Prop                                  `json:"top_assets"`
	WorkOrders *pagination.Paginator[workorders.WorkOrderRow] `json:"work_orders"`
}

func (Page) Component() string { return "Reports/Index" }

// ParseFilters reads the query, applies the defaults (first of the current
// month to today, in WIB) and swaps a reversed range. Export uses it too.
func ParseFilters(r *web.Request) (Filters, error) {
	f := Filters{Page: 1}
	if err := r.QueryInto(&f); err != nil {
		return f, err
	}

	today := date.TodayIn(r, workorders.WIB)
	if f.To == nil {
		f.To = &today
	}
	if f.From == nil {
		first := date.Date{Year: today.Year, Month: today.Month, Day: 1}
		f.From = &first
	}
	if f.To.Before(*f.From) {
		f.From, f.To = f.To, f.From
	}
	return f, nil
}

// ReportQuery is the work order query for f, shared by Index and Export so
// both apply exactly the same filter. It loads the location tree only when a
// location filter is set.
func ReportQuery(ctx context.Context, f Filters) (*model.Builder[models.WorkOrder], error) {
	var ids []int64
	if f.LocationID != 0 {
		all, err := model.Query[models.Location]().Get(ctx)
		if err != nil {
			return nil, err
		}
		ids = models.WithDescendants(all, f.LocationID)
	}
	return applyReportFilters(model.Query[models.WorkOrder](), f, ids), nil
}

// applyReportFilters scopes q to created_at in [From 00:00, To+1 00:00) WIB,
// the type, and locationIDs (the chosen location and its descendants).
func applyReportFilters(q *model.Builder[models.WorkOrder], f Filters, locationIDs []int64) *model.Builder[models.WorkOrder] {
	if f.From != nil {
		q = q.Where("created_at", ">=", f.From.In(workorders.WIB))
	}
	if f.To != nil {
		q = q.Where("created_at", "<", f.To.AddDays(1).In(workorders.WIB))
	}
	if f.Type != "" {
		q = q.WhereEq("type", f.Type)
	}
	if f.LocationID != 0 {
		q = q.WhereIn("location_id", locationIDs)
	}
	return q
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewReports()); err != nil {
		return web.Fail(err)
	}

	filters, err := ParseFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var ids []int64
	if filters.LocationID != 0 {
		ids = models.WithDescendants(locations, filters.LocationID)
	}
	scoped := func() *model.Builder[models.WorkOrder] {
		return applyReportFilters(model.Query[models.WorkOrder](), filters, ids)
	}

	rows, err := paginate(r, scoped().With("asset").With("location").With("assignee").
		OrderByDesc("created_at").OrderByDesc("id"), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(Page{
		Filters: filters,
		Options: Options{Types: models.WorkOrderTypes, Locations: locations},
		// Rescue keeps the page up when an aggregate fails; the client shows its error state.
		Summary: inertia.Defer(func(ctx context.Context) (Summary, error) {
			return summarize(ctx, scoped)
		}).Rescue(),
		TopAssets: inertia.Defer(func(ctx context.Context) ([]TopAsset, error) {
			return topAssets(ctx, scoped())
		}).Rescue(),
		WorkOrders: rows,
	})
}

// paginate clamps a page number past the end to the last page.
func paginate(ctx context.Context, q *model.Builder[models.WorkOrder], pg pagination.Page) (*pagination.Paginator[workorders.WorkOrderRow], error) {
	page, err := q.Paginate(ctx, pg)
	if err != nil {
		return nil, err
	}
	if last := page.LastPage(); pg.Number > last {
		pg.Number = last
		if page, err = q.Paginate(ctx, pg); err != nil {
			return nil, err
		}
	}

	today := date.TodayIn(ctx, workorders.WIB)
	return page.Map(func(wo models.WorkOrder) workorders.WorkOrderRow { return workorders.ToRow(wo, today) }).WithQueryString(), nil
}

func summarize(ctx context.Context, scoped func() *model.Builder[models.WorkOrder]) (Summary, error) {
	type group struct {
		Status models.WorkOrderStatus
		Type   models.WorkOrderType
		Total  int
	}
	groups, err := scoped().Select("status", "type").SelectRaw("count(*) as total").
		GroupBy("status", "type").Get[group](ctx)
	if err != nil {
		return Summary{}, err
	}

	s := Summary{
		ByStatus: make(map[models.WorkOrderStatus]int, len(models.WorkOrderStatuses)),
		ByType:   make(map[models.WorkOrderType]int, len(models.WorkOrderTypes)),
	}
	for _, st := range models.WorkOrderStatuses {
		s.ByStatus[st] = 0
	}
	for _, t := range models.WorkOrderTypes {
		s.ByType[t] = 0
	}
	for _, g := range groups {
		s.ByStatus[g.Status] += g.Total
		s.ByType[g.Type] += g.Total
		s.Total += g.Total
	}
	s.Completed = s.ByStatus[models.StatusCompleted]
	s.Cancelled = s.ByStatus[models.StatusCancelled]
	s.Active = s.Total - s.Completed - s.Cancelled

	today := date.TodayIn(ctx, workorders.WIB)
	if s.Overdue, err = scoped().
		WhereNotIn("status", []models.WorkOrderStatus{models.StatusCompleted, models.StatusCancelled}).
		WhereLt("due_date", today).Count(ctx); err != nil {
		return Summary{}, err
	}

	if s.MttrHours, err = mttrHours(ctx, scoped()); err != nil {
		return Summary{}, err
	}
	return s, nil
}

// mttrHours averages completed_at - started_at over completed corrective
// work orders in q, rounded to one decimal. It returns nil without any.
func mttrHours(ctx context.Context, q *model.Builder[models.WorkOrder]) (*float64, error) {
	type result struct {
		Hours *float64
	}
	res, err := q.
		WhereEq("type", models.TypeCorrective).
		WhereEq("status", models.StatusCompleted).
		WhereNotNull("started_at").WhereNotNull("completed_at").
		Select().
		SelectRaw("(avg(extract(epoch from (completed_at - started_at))) / 3600.0)::float8 as hours").
		First[result](ctx)
	if err != nil || res.Hours == nil {
		return nil, err
	}
	rounded := math.Round(*res.Hours*10) / 10
	return &rounded, nil
}

// topAssets returns the assets with the most corrective work orders in q.
// Ties break on asset code; the sort runs in Go over the failing assets only.
func topAssets(ctx context.Context, q *model.Builder[models.WorkOrder]) ([]TopAsset, error) {
	type failure struct {
		AssetID  int64
		Failures int
	}
	counts, err := q.
		WhereEq("type", models.TypeCorrective).
		WhereNotNull("asset_id").
		Select("asset_id").
		SelectRaw("count(*) as failures").
		GroupBy("asset_id").
		Get[failure](ctx)
	if err != nil || len(counts) == 0 {
		return []TopAsset{}, err
	}

	ids := make([]int64, len(counts))
	failures := make(map[int64]int, len(counts))
	for i, c := range counts {
		ids[i] = c.AssetID
		failures[c.AssetID] = c.Failures
	}
	found, err := model.Query[models.Asset]().With("location").WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}

	sort.Slice(found, func(i, j int) bool {
		fi, fj := failures[found[i].ID], failures[found[j].ID]
		if fi != fj {
			return fi > fj
		}
		return found[i].AssetCode < found[j].AssetCode
	})
	found = found[:min(len(found), topAssetRows)]

	top := make([]TopAsset, len(found))
	for i, a := range found {
		top[i] = TopAsset{ID: a.ID, AssetCode: a.AssetCode, Name: a.Name, Failures: failures[a.ID]}
		if a.Location != nil {
			top[i].Location = &assets.LocationRef{ID: a.Location.ID, Code: a.Location.Code, Name: a.Location.Name}
		}
	}
	return top, nil
}
