package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var reportZone = func() *time.Location {
	zone, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	return zone
}()

// reportNow is the frozen clock of the report tests: 15 June 2026, noon WIB.
func reportNow() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, reportZone) }

type reportState = func(*factory.Faker, *models.WorkOrder)

func reportClient(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	client.TravelTo(reportNow())
	return client, admin
}

// reportWO stores a work order and then moves its created_at, which the
// factory and the model would otherwise stamp with the current time.
func reportWO(t *testing.T, client *laraveltest.Client, createdAt time.Time, f *factory.Factory[models.WorkOrder], states ...reportState) models.WorkOrder {
	t.Helper()
	wo := client.Create(f.State(states...))
	if err := model.Update(client.Context(), &wo, db.Values{"created_at": createdAt}); err != nil {
		t.Fatal(err)
	}
	wo.CreatedAt = createdAt
	return wo
}

func reportAt(day, hour, minute int) time.Time {
	return time.Date(2026, 6, day, hour, minute, 0, 0, reportZone)
}

func reportIn(location models.Location) reportState {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.LocationID = location.ID }
}

func reportOfType(typ models.WorkOrderType) reportState {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.Type = typ }
}

func reportDue(day int) reportState {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.DueDate = new(date.Of(reportAt(day, 0, 0))) }
}

func reportRan(start, end time.Time) reportState {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.StartedAt, w.CompletedAt = &start, &end }
}

// reportRowIDs lists the ids on the page of a report visit, in display order.
func reportRowIDs(client *laraveltest.Client, admin *models.User, path string) []int64 {
	res := inertiaVisit(client, admin, path)
	rows := res.Prop[[]struct {
		ID int64 `json:"id"`
	}]("work_orders.data")
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids
}

func sameIDs(got []int64, want ...models.WorkOrder) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i].ID {
			return false
		}
	}
	return true
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.1, 10.2**
func TestReportIndexDefaultsToCurrentMonthInJakarta(t *testing.T) {
	client, admin := reportClient(t)
	// 17:00 UTC on 31 May is already 1 June in WIB.
	before := reportWO(t, client, time.Date(2026, 5, 31, 23, 59, 59, 0, reportZone), factories.WorkOrder)
	first := reportWO(t, client, time.Date(2026, 6, 1, 0, 0, 0, 0, reportZone), factories.WorkOrder)
	last := reportWO(t, client, time.Date(2026, 6, 15, 23, 59, 59, 0, reportZone), factories.WorkOrder)
	after := reportWO(t, client, time.Date(2026, 6, 16, 0, 0, 0, 0, reportZone), factories.WorkOrder)

	inertiaVisit(client, &admin, "/reports").
		AssertInertia("Reports/Index").
		AssertProp("filters.from", "2026-06-01").
		AssertProp("filters.to", "2026-06-15").
		AssertProp("filters.location_id", 0).
		AssertProp("filters.type", "").
		AssertProp("filters.page", 1).
		AssertProp("work_orders.total", 2).
		AssertProp("options.types.0", "corrective")
	if got := reportRowIDs(client, &admin, "/reports"); !sameIDs(got, last, first) {
		t.Fatalf("rows = %v, want [%d %d] without %d and %d", got, last.ID, first.ID, before.ID, after.ID)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.1, 10.2**
func TestReportIndexRangeBoundariesUseJakartaDays(t *testing.T) {
	client, admin := reportClient(t)
	dayBefore := reportWO(t, client, reportAt(9, 23, 59), factories.WorkOrder)
	from := reportWO(t, client, reportAt(10, 0, 0), factories.WorkOrder)
	to := reportWO(t, client, time.Date(2026, 6, 12, 23, 59, 59, 0, reportZone), factories.WorkOrder)
	dayAfter := reportWO(t, client, reportAt(13, 0, 0), factories.WorkOrder)

	for _, path := range []string{
		"/reports?from=2026-06-10&to=2026-06-12",
		"/reports?from=2026-06-12&to=2026-06-10", // reversed range is swapped
	} {
		inertiaVisit(client, &admin, path).
			AssertProp("filters.from", "2026-06-10").
			AssertProp("filters.to", "2026-06-12").
			AssertProp("work_orders.total", 2)
		if got := reportRowIDs(client, &admin, path); !sameIDs(got, to, from) {
			t.Errorf("%s: rows = %v, want [%d %d] without %d and %d", path, got, to.ID, from.ID, dayBefore.ID, dayAfter.ID)
		}
	}

	// A single day: from only, with to defaulting to today.
	inertiaVisit(client, &admin, "/reports?from=2026-06-13").
		AssertProp("filters.to", "2026-06-15").
		AssertProp("work_orders.total", 1)
	// Only to: from defaults to the first of the current month.
	inertiaVisit(client, &admin, "/reports?to=2026-06-09").
		AssertProp("filters.from", "2026-06-01").
		AssertProp("work_orders.total", 1)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.1**
func TestReportIndexIgnoresInvalidFilterValues(t *testing.T) {
	client, admin := reportClient(t)
	reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrder)
	reportWO(t, client, reportAt(6, 9, 0), factories.WorkOrder, reportOfType(models.TypePreventive))

	inertiaVisit(client, &admin, "/reports?from=bukan-tanggal&to=2026-02-30&location_id=abc&type=bogus&page=0").
		AssertProp("filters.from", "2026-06-01").
		AssertProp("filters.to", "2026-06-15").
		AssertProp("filters.location_id", 0).
		AssertProp("filters.type", "").
		AssertProp("filters.page", 1).
		AssertProp("work_orders.total", 2)
	inertiaVisit(client, &admin, "/reports?location_id=-4&page=-1").
		AssertProp("filters.location_id", 0).
		AssertProp("filters.page", 1).
		AssertProp("work_orders.total", 2)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.1**
func TestReportIndexLocationFilterIncludesDescendants(t *testing.T) {
	client, admin := reportClient(t)
	building := locMake(client, models.LocationBuilding, 0, "RP-GD")
	floor := locMake(client, models.LocationFloor, building.ID, "RP-LT")
	area := locMake(client, models.LocationArea, floor.ID, "RP-AR")
	other := locMake(client, models.LocationBuilding, 0, "RP-LAIN")

	inBuilding := reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder, reportIn(building))
	inFloor := reportWO(t, client, reportAt(4, 9, 0), factories.WorkOrder, reportIn(floor))
	inArea := reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrder, reportIn(area))
	inOther := reportWO(t, client, reportAt(6, 9, 0), factories.WorkOrder, reportIn(other))

	cases := []struct {
		location models.Location
		want     []models.WorkOrder
	}{
		{building, []models.WorkOrder{inArea, inFloor, inBuilding}},
		{floor, []models.WorkOrder{inArea, inFloor}},
		{area, []models.WorkOrder{inArea}},
		{other, []models.WorkOrder{inOther}},
	}
	for _, c := range cases {
		path := fmt.Sprintf("/reports?location_id=%d", c.location.ID)
		inertiaVisit(client, &admin, path).
			AssertProp("filters.location_id", c.location.ID).
			AssertProp("work_orders.total", len(c.want))
		if got := reportRowIDs(client, &admin, path); !sameIDs(got, c.want...) {
			t.Errorf("%s: rows = %v, want %v", c.location.Code, got, c.want)
		}
	}
	// A location that does not exist leaves nothing.
	inertiaVisit(client, &admin, "/reports?location_id=999999").AssertProp("work_orders.total", 0)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.1**
func TestReportIndexTypeFilter(t *testing.T) {
	client, admin := reportClient(t)
	corrective := reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder)
	preventive := reportWO(t, client, reportAt(4, 9, 0), factories.WorkOrder, reportOfType(models.TypePreventive))
	inspection := reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrder, reportOfType(models.TypeInspection))

	for typ, want := range map[models.WorkOrderType]models.WorkOrder{
		models.TypeCorrective: corrective, models.TypePreventive: preventive, models.TypeInspection: inspection,
	} {
		path := "/reports?type=" + string(typ)
		inertiaVisit(client, &admin, path).AssertProp("filters.type", string(typ)).AssertProp("work_orders.total", 1)
		if got := reportRowIDs(client, &admin, path); !sameIDs(got, want) {
			t.Errorf("type %s: rows = %v, want [%d]", typ, got, want.ID)
		}
	}
	inertiaVisit(client, &admin, "/reports").AssertProp("work_orders.total", 3)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.3, 10.4, 10.5**
func TestReportSummaryCounts(t *testing.T) {
	client, admin := reportClient(t)
	// today is 15 June in WIB.
	reportWO(t, client, reportAt(1, 9, 0), factories.WorkOrderIn(models.StatusOpen), reportDue(14))       // overdue
	reportWO(t, client, reportAt(2, 9, 0), factories.WorkOrderIn(models.StatusAssigned), reportDue(15))   // due today, not overdue
	reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrderIn(models.StatusInProgress), reportDue(16)) // not yet due
	reportWO(t, client, reportAt(4, 9, 0), factories.WorkOrderIn(models.StatusOnHold), reportDue(1),
		reportOfType(models.TypePreventive)) // overdue
	reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrderIn(models.StatusCompleted), reportDue(2)) // done late, not overdue
	reportWO(t, client, reportAt(6, 9, 0), factories.WorkOrderIn(models.StatusCancelled), reportDue(2),
		reportOfType(models.TypeInspection)) // closed, not overdue

	inertiaVisit(client, &admin, "/reports").AssertDeferred("summary", "top_assets").LoadDeferredProps().
		AssertProp("summary.total", 6).
		AssertProp("summary.completed", 1).
		AssertProp("summary.cancelled", 1).
		AssertProp("summary.active", 4).
		AssertProp("summary.overdue", 2).
		AssertProp("summary.by_status.open", 1).
		AssertProp("summary.by_status.assigned", 1).
		AssertProp("summary.by_status.in_progress", 1).
		AssertProp("summary.by_status.on_hold", 1).
		AssertProp("summary.by_status.completed", 1).
		AssertProp("summary.by_status.cancelled", 1).
		AssertProp("summary.by_type.corrective", 4).
		AssertProp("summary.by_type.preventive", 1).
		AssertProp("summary.by_type.inspection", 1)

	// The summary follows the filter.
	inertiaVisit(client, &admin, "/reports?type=preventive").LoadDeferredProps().
		AssertProp("summary.total", 1).
		AssertProp("summary.active", 1).
		AssertProp("summary.overdue", 1).
		AssertProp("summary.by_type.corrective", 0)
	inertiaVisit(client, &admin, "/reports?from=2026-06-03&to=2026-06-04").LoadDeferredProps().
		AssertProp("summary.total", 2)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.3**
func TestReportSummaryWithoutDataHasZeroesAndNoMTTR(t *testing.T) {
	client, admin := reportClient(t)

	res := inertiaVisit(client, &admin, "/reports").LoadDeferredProps().
		AssertProp("summary.total", 0).
		AssertProp("summary.completed", 0).
		AssertProp("summary.cancelled", 0).
		AssertProp("summary.active", 0).
		AssertProp("summary.overdue", 0)
	for _, status := range models.WorkOrderStatuses {
		res.AssertProp("summary.by_status."+string(status), 0)
	}
	for _, typ := range models.WorkOrderTypes {
		res.AssertProp("summary.by_type."+string(typ), 0)
	}
	if mttr := res.Prop[*float64]("summary.mttr_hours"); mttr != nil {
		t.Fatalf("mttr_hours = %v, want null", *mttr)
	}
	if top := res.Prop[[]any]("top_assets"); len(top) != 0 {
		t.Fatalf("top_assets = %v, want empty", top)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.4**
func TestReportMTTR(t *testing.T) {
	client, admin := reportClient(t)
	completed := factories.WorkOrderIn(models.StatusCompleted)
	// 1h and 1h20m average 1.1667h, rounded to 1.2.
	reportWO(t, client, reportAt(2, 9, 0), completed, reportRan(reportAt(2, 9, 0), reportAt(2, 10, 0)))
	reportWO(t, client, reportAt(3, 9, 0), completed, reportRan(reportAt(3, 9, 0), reportAt(3, 10, 20)))
	// Not corrective, not completed, or never started: left out of the average.
	reportWO(t, client, reportAt(4, 9, 0), completed, reportOfType(models.TypePreventive), reportRan(reportAt(4, 9, 0), reportAt(4, 19, 0)))
	reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrderIn(models.StatusInProgress))

	mttr := func(path string) *float64 {
		return inertiaVisit(client, &admin, path).LoadDeferredProps().Prop[*float64]("summary.mttr_hours")
	}
	if got := mttr("/reports"); got == nil || *got != 1.2 {
		t.Fatalf("mttr = %v, want 1.2", got)
	}
	if got := mttr("/reports?type=corrective"); got == nil || *got != 1.2 {
		t.Fatalf("corrective mttr = %v, want 1.2", got)
	}
	if got := mttr("/reports?type=preventive"); got != nil {
		t.Fatalf("preventive mttr = %v, want null", *got)
	}
	if got := mttr("/reports?from=2026-06-04&to=2026-06-05"); got != nil {
		t.Fatalf("mttr without completed corrective = %v, want null", *got)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.6**
func TestReportTopAssets(t *testing.T) {
	client, admin := reportClient(t)
	location := client.Create(factories.Location)
	newAsset := func(code string) models.Asset {
		return client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
			a.AssetCode, a.LocationID = code, location.ID
		}))
	}
	fail := func(asset models.Asset, n int, states ...reportState) {
		for i := range n {
			reportWO(t, client, reportAt(1+i, 9, 0), factories.WorkOrder, append([]reportState{factories.WithAsset(asset)}, states...)...)
		}
	}

	// B and A tie on 3 failures, so the asset code decides: A first.
	fail(newAsset("RPT-B"), 3)
	fail(newAsset("RPT-A"), 3)
	// Only corrective work orders with an asset count.
	fail(newAsset("RPT-PREV"), 5, reportOfType(models.TypePreventive))
	for i := range 5 {
		reportWO(t, client, reportAt(1+i, 10, 0), factories.WorkOrder) // no asset
	}
	// Eleven more assets with a single failure, so 13 assets fail but only 10 are listed.
	for i := 1; i <= 11; i++ {
		fail(newAsset(fmt.Sprintf("RPT-C%02d", i)), 1)
	}

	inertiaVisit(client, &admin, "/reports").LoadDeferredProps().
		AssertProp("top_assets.0.asset_code", "RPT-A").
		AssertProp("top_assets.0.failures", 3).
		AssertProp("top_assets.0.location.code", location.Code).
		AssertProp("top_assets.1.asset_code", "RPT-B").
		AssertProp("top_assets.1.failures", 3).
		AssertProp("top_assets.2.asset_code", "RPT-C01").
		AssertProp("top_assets.2.failures", 1).
		AssertProp("top_assets.9.asset_code", "RPT-C08").
		AssertPropMissing("top_assets.10")

	// The ranking follows the filter, and preventive-only filters list nothing.
	inertiaVisit(client, &admin, "/reports?type=preventive").LoadDeferredProps().AssertPropMissing("top_assets.0")
	inertiaVisit(client, &admin, "/reports?from=2026-06-03&to=2026-06-03").LoadDeferredProps().
		AssertProp("top_assets.0.failures", 1)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.7**
func TestReportIndexOrdersAndPaginates(t *testing.T) {
	client, admin := reportClient(t)
	var orders []models.WorkOrder
	// 15 distinct minutes plus two work orders created at the same minute.
	for i := range 15 {
		orders = append(orders, reportWO(t, client, reportAt(3, 8, i), factories.WorkOrder))
	}
	older := reportWO(t, client, reportAt(2, 8, 0), factories.WorkOrder)
	tieFirst := reportWO(t, client, reportAt(3, 7, 0), factories.WorkOrder)
	tieSecond := reportWO(t, client, reportAt(3, 7, 0), factories.WorkOrder)

	// created_at desc, then id desc: the 15 newest, newest first.
	page1 := reportRowIDs(client, &admin, "/reports")
	if len(page1) != 15 {
		t.Fatalf("page 1 has %d rows, want 15", len(page1))
	}
	for i, id := range page1 {
		if want := orders[14-i].ID; id != want {
			t.Fatalf("page 1 row %d = %d, want %d", i, id, want)
		}
	}
	page2 := reportRowIDs(client, &admin, "/reports?page=2")
	if !sameIDs(page2, tieSecond, tieFirst, older) {
		t.Fatalf("page 2 = %v, want [%d %d %d]", page2, tieSecond.ID, tieFirst.ID, older.ID)
	}

	inertiaVisit(client, &admin, "/reports").
		AssertProp("work_orders.total", 18).
		AssertProp("work_orders.per_page", 15).
		AssertProp("work_orders.last_page", 2).
		AssertProp("work_orders.current_page", 1)
	// Past the end falls back to the last page; a page below 1 is ignored.
	inertiaVisit(client, &admin, "/reports?page=99").
		AssertProp("work_orders.current_page", 2).
		AssertProp("filters.page", 99)
	if got := reportRowIDs(client, &admin, "/reports?page=99"); !sameIDs(got, tieSecond, tieFirst, older) {
		t.Fatalf("clamped page = %v", got)
	}
	inertiaVisit(client, &admin, "/reports?page=0").AssertProp("work_orders.current_page", 1)
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.7**
func TestReportPaginationLinksKeepFilters(t *testing.T) {
	client, admin := reportClient(t)
	location := client.Create(factories.Location)
	for i := range 16 {
		reportWO(t, client, reportAt(3, 8, i), factories.WorkOrder, reportIn(location), reportOfType(models.TypeInspection))
	}
	path := fmt.Sprintf("/reports?from=2026-06-01&to=2026-06-10&type=inspection&location_id=%d", location.ID)

	res := inertiaVisit(client, &admin, path).AssertProp("work_orders.total", 16)
	next := res.Prop[string]("work_orders.next_page_url")
	for _, want := range []string{"page=2", "from=2026-06-01", "to=2026-06-10", "type=inspection", fmt.Sprintf("location_id=%d", location.ID)} {
		if !strings.Contains(next, want) {
			t.Errorf("next_page_url %q lacks %q", next, want)
		}
	}
}

// Feature: cmms-sprint3-pm-reports, Property 5: Matriks akses
// **Validates: Requirements 10.2, 11.1**
func TestReportIndexIsAdminOnly(t *testing.T) {
	client, admin := reportClient(t)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	requester := client.Create(factories.User.State(factories.AsRequester))
	reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder)

	for _, u := range []models.User{tech, requester} {
		inertiaVisit(client, &u, "/reports").AssertForbidden()
		client.ActingAs(&u).Get("/reports?type=corrective").AssertForbidden()
	}
	client.Get("/reports").AssertRedirect("/login")
	inertiaVisit(client, &admin, "/reports").AssertOK()
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 10.3, 10.6**
func TestReportAggregatesAreDeferred(t *testing.T) {
	client, admin := reportClient(t)
	reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder)

	inertiaVisit(client, &admin, "/reports").
		AssertDeferred("summary", "top_assets").
		AssertPropMissing("summary").
		AssertPropMissing("top_assets").
		AssertProp("work_orders.total", 1)
	inertiaVisit(client, &admin, "/reports").LoadDeferredProps().AssertProp("summary.total", 1)
}
