package feature_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/workorders"
	"app/models"
	"app/tests"
)

func TestDashboardStatsDeferredForStaff(t *testing.T) {
	for name, state := range map[string]func(*factory.Faker, *models.User){"admin": factories.AsAdmin, "technician": factories.AsTechnician} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User.State(state))
			location := client.Create(factories.Location)
			for _, status := range []models.AssetStatus{models.AssetOperational, models.AssetOperational, models.AssetDown} {
				client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
					a.LocationID, a.Status = location.ID, status
				}))
			}

			client.ActingAs(&user).Get("/dashboard").
				AssertInertia("Dashboard").
				AssertProp("user_name", user.Name).
				AssertDeferred("stats").
				LoadDeferredProps().
				AssertProp("stats.operational", 2).
				AssertProp("stats.maintenance", 0).
				AssertProp("stats.down", 1).
				AssertProp("stats.retired", 0)
		})
	}
}

func TestDashboardStatsAreZeroWithoutAssets(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))

	client.ActingAs(&admin).Get("/dashboard").
		AssertDeferred("stats").
		LoadDeferredProps().
		AssertProp("stats.operational", 0).
		AssertProp("stats.retired", 0)
}

func TestDashboardHidesStatsFromRequester(t *testing.T) {
	client := tests.New(t)
	requester := client.Create(factories.User.State(factories.AsRequester))

	client.ActingAs(&requester).Get("/dashboard").
		AssertInertia("Dashboard").
		AssertProp("user_name", requester.Name).
		AssertPropMissing("stats")
}

// dashWorld freezes the clock at noon WIB on 2026-06-10 and holds one user per
// role, so month and day bounds in the KPI tests do not depend on the real date.
type dashWorld struct {
	t         *testing.T
	client    *laraveltest.Client
	admin     models.User
	tech      models.User
	otherTech models.User
	requester models.User
	otherReq  models.User
	today     date.Date
	now       time.Time
}

func newDashWorld(t *testing.T) *dashWorld {
	t.Helper()
	client := tests.New(t)
	now := time.Date(2026, 6, 10, 12, 0, 0, 0, workorders.WIB)
	client.TravelTo(now)
	w := &dashWorld{t: t, client: client, now: now}
	w.admin = client.Create(factories.User.State(factories.AsAdmin))
	w.tech = client.Create(factories.User.State(factories.AsTechnician))
	w.otherTech = client.Create(factories.User.State(factories.AsTechnician))
	w.requester = client.Create(factories.User.State(factories.AsRequester))
	w.otherReq = client.Create(factories.User.State(factories.AsRequester))
	w.today = date.TodayIn(client.Context(), workorders.WIB)
	return w
}

func ownedBy(u models.User) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.RequesterID = u.ID }
}

func ofType(tp models.WorkOrderType) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.Type = tp }
}

func dueOn(d date.Date) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.DueDate = new(d) }
}

// finishedAt completes a ticket at completed after it ran for took.
func finishedAt(completed time.Time, took time.Duration) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) {
		w.StartedAt, w.CompletedAt = new(completed.Add(-took)), new(completed)
	}
}

func (w *dashWorld) wo(status models.WorkOrderStatus, states ...func(*factory.Faker, *models.WorkOrder)) models.WorkOrder {
	w.t.Helper()
	return w.client.Create(factories.WorkOrderIn(status).State(states...))
}

func (w *dashWorld) backdate(wo models.WorkOrder, createdAt time.Time) {
	w.t.Helper()
	if err := model.Update(w.client.Context(), &wo, db.Values{"created_at": createdAt}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *dashWorld) asset(code string) models.Asset {
	w.t.Helper()
	loc := w.client.Create(factories.Location)
	return w.client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.AssetCode, a.LocationID = code, loc.ID
	}))
}

func (w *dashWorld) visit(u models.User) *dashPage {
	return &dashPage{w: w, user: u}
}

type dashPage struct {
	w    *dashWorld
	user models.User
}

type kpiView struct {
	Active, Overdue, Completed int
	Mttr                       *float64
}

// kpi loads the dashboard as the user and returns the deferred KPI values.
func (p *dashPage) kpi() kpiView {
	p.w.t.Helper()
	res := inertiaVisit(p.w.client, &p.user, "/dashboard").LoadDeferredProps()
	return kpiView{
		Active:    res.Prop[int]("kpi.active_work_orders"),
		Overdue:   res.Prop[int]("kpi.overdue_work_orders"),
		Completed: res.Prop[int]("kpi.completed_this_month"),
		Mttr:      res.Prop[*float64]("kpi.mttr_hours"),
	}
}

func (w *dashWorld) wantKpi(u models.User, active, overdue, completed int, mttr *float64) {
	w.t.Helper()
	got := w.visit(u).kpi()
	if got.Active != active || got.Overdue != overdue || got.Completed != completed {
		w.t.Errorf("%s kpi = %+v, want active=%d overdue=%d completed=%d", u.Role, got, active, overdue, completed)
	}
	switch {
	case mttr == nil && got.Mttr != nil:
		w.t.Errorf("%s mttr = %v, want null", u.Role, *got.Mttr)
	case mttr != nil && (got.Mttr == nil || math.Abs(*got.Mttr-*mttr) > 1e-9):
		w.t.Errorf("%s mttr = %v, want %v", u.Role, got.Mttr, *mttr)
	}
}

func f64(v float64) *float64 { return &v }

func TestDashboardKpiPerRoleOnMixedData(t *testing.T) {
	w := newDashWorld(t)
	w.wo(models.StatusOpen, ownedBy(w.requester))
	w.wo(models.StatusAssigned, ownedBy(w.requester), factories.AssignedTo(w.tech))
	w.wo(models.StatusInProgress, ownedBy(w.otherReq), factories.AssignedTo(w.otherTech))
	w.wo(models.StatusCompleted, ownedBy(w.requester), factories.AssignedTo(w.tech),
		finishedAt(w.now.Add(-24*time.Hour), time.Hour))
	w.wo(models.StatusCancelled, ownedBy(w.otherReq))
	w.wo(models.StatusOpen, ownedBy(w.otherReq), dueOn(w.today.AddDays(-1)))

	w.wantKpi(w.admin, 4, 1, 1, f64(1))
	w.wantKpi(w.tech, 1, 0, 1, f64(1))
	w.wantKpi(w.otherTech, 1, 0, 0, nil)
	w.wantKpi(w.requester, 2, 0, 1, nil)
	w.wantKpi(w.otherReq, 2, 1, 0, nil)
}

func TestDashboardActiveExcludesCompletedAndCancelled(t *testing.T) {
	w := newDashWorld(t)
	for _, s := range models.WorkOrderStatuses {
		if s == models.StatusCompleted {
			w.wo(s, finishedAt(w.now.Add(-time.Hour), time.Hour))
			continue
		}
		w.wo(s)
	}
	w.wantKpi(w.admin, 4, 0, 1, f64(1))
}

func TestDashboardOverdueUsesWIBDayBoundary(t *testing.T) {
	w := newDashWorld(t)
	w.wo(models.StatusOpen, dueOn(w.today.AddDays(-1)))
	w.wo(models.StatusInProgress, dueOn(w.today.AddDays(-30)))
	w.wo(models.StatusOpen, dueOn(w.today))
	w.wo(models.StatusOpen, dueOn(w.today.AddDays(1)))
	w.wo(models.StatusOpen)
	w.wo(models.StatusCompleted, dueOn(w.today.AddDays(-5)), finishedAt(w.now.Add(-time.Hour), time.Hour))
	w.wo(models.StatusCancelled, dueOn(w.today.AddDays(-5)))

	w.wantKpi(w.admin, 5, 2, 1, f64(1))
}

func TestDashboardCompletedThisMonthUsesWIBMonthBounds(t *testing.T) {
	w := newDashWorld(t)
	at := func(y int, m time.Month, d, h, min int) time.Time {
		return time.Date(y, m, d, h, min, 0, 0, workorders.WIB)
	}
	w.wo(models.StatusCompleted, finishedAt(at(2026, 6, 1, 0, 0), time.Hour))
	w.wo(models.StatusCompleted, finishedAt(at(2026, 5, 31, 23, 59), time.Hour))
	w.wo(models.StatusCompleted, finishedAt(at(2026, 7, 1, 0, 0), time.Hour))
	w.wo(models.StatusCompleted, finishedAt(at(2026, 6, 30, 23, 59), 3*time.Hour))

	w.wantKpi(w.admin, 0, 0, 2, f64(2))
}

func TestDashboardMttr(t *testing.T) {
	t.Run("null without data", func(t *testing.T) {
		w := newDashWorld(t)
		w.wo(models.StatusOpen)
		w.wantKpi(w.admin, 1, 0, 0, nil)
	})

	t.Run("averages corrective completed this month", func(t *testing.T) {
		w := newDashWorld(t)
		done := w.now.Add(-48 * time.Hour)
		w.wo(models.StatusCompleted, finishedAt(done, time.Hour))
		w.wo(models.StatusCompleted, finishedAt(done, 2*time.Hour))
		w.wo(models.StatusCompleted, ofType(models.TypePreventive), finishedAt(done, 10*time.Hour))
		w.wo(models.StatusCompleted, ofType(models.TypeInspection), finishedAt(done, 20*time.Hour))
		w.wo(models.StatusCompleted, finishedAt(time.Date(2026, 5, 20, 12, 0, 0, 0, workorders.WIB), 50*time.Hour))

		w.wantKpi(w.admin, 0, 0, 4, f64(1.5))
	})

	t.Run("rounds to one decimal", func(t *testing.T) {
		w := newDashWorld(t)
		done := w.now.Add(-time.Hour)
		w.wo(models.StatusCompleted, finishedAt(done, time.Hour))
		w.wo(models.StatusCompleted, finishedAt(done, time.Hour))
		w.wo(models.StatusCompleted, finishedAt(done, 2*time.Hour))
		// (1 + 1 + 2) / 3 = 1.333...
		w.wantKpi(w.admin, 0, 0, 3, f64(1.3))
	})

	t.Run("requester never sees it", func(t *testing.T) {
		w := newDashWorld(t)
		w.wo(models.StatusCompleted, ownedBy(w.requester), finishedAt(w.now.Add(-time.Hour), time.Hour))
		w.wantKpi(w.requester, 0, 0, 1, nil)
	})

	// started_at is NOT NULL for completed work orders (work_orders_started_check),
	// so the "completed without started_at" case cannot exist.
}

type topAssetView struct {
	ID        int64  `json:"id"`
	AssetCode string `json:"asset_code"`
	Failures  int    `json:"failures"`
	Location  struct {
		Code string `json:"code"`
	} `json:"location"`
}

func TestDashboardTopAssets(t *testing.T) {
	w := newDashWorld(t)
	assets := map[string]models.Asset{}
	for _, code := range []string{"AST-A", "AST-B", "AST-C", "AST-D", "AST-E", "AST-F", "AST-G", "AST-H", "AST-I"} {
		assets[code] = w.asset(code)
	}
	fail := func(code string, n int, states ...func(*factory.Faker, *models.WorkOrder)) []models.WorkOrder {
		var out []models.WorkOrder
		for range n {
			out = append(out, w.wo(models.StatusOpen, append([]func(*factory.Faker, *models.WorkOrder){factories.WithAsset(assets[code])}, states...)...))
		}
		return out
	}
	fail("AST-C", 3)
	fail("AST-B", 2)
	fail("AST-A", 2)
	for _, code := range []string{"AST-G", "AST-F", "AST-E", "AST-D"} {
		fail(code, 1)
	}
	// Ignored: preventive, inspection, no asset, and tickets outside the 90-day window.
	fail("AST-H", 5, ofType(models.TypePreventive))
	fail("AST-H", 5, ofType(models.TypeInspection))
	w.wo(models.StatusOpen)
	for _, wo := range fail("AST-I", 4) {
		w.backdate(wo, w.now.AddDate(0, 0, -91))
	}

	for _, u := range []models.User{w.admin, w.tech} {
		res := inertiaVisit(w.client, &u, "/dashboard").AssertDeferred("kpi", "top_assets").LoadDeferredProps()
		got := res.Prop[[]topAssetView]("top_assets")
		want := []struct {
			code     string
			failures int
		}{{"AST-C", 3}, {"AST-A", 2}, {"AST-B", 2}, {"AST-D", 1}, {"AST-E", 1}}
		if len(got) != len(want) {
			t.Fatalf("%s top_assets = %+v, want %d rows", u.Role, got, len(want))
		}
		for i, row := range got {
			if row.AssetCode != want[i].code || row.Failures != want[i].failures || row.ID != assets[row.AssetCode].ID {
				t.Errorf("%s row %d = %+v, want %v", u.Role, i, row, want[i])
			}
			if row.Location.Code == "" {
				t.Errorf("%s row %d has no location", u.Role, i)
			}
		}
	}
}

func TestDashboardTopAssetsWindowIs90Days(t *testing.T) {
	w := newDashWorld(t)
	inside, outside := w.asset("AST-IN"), w.asset("AST-OUT")
	w.backdate(w.wo(models.StatusOpen, factories.WithAsset(inside)), w.now.AddDate(0, 0, -89))
	w.backdate(w.wo(models.StatusOpen, factories.WithAsset(outside)), w.now.AddDate(0, 0, -91))

	res := inertiaVisit(w.client, &w.admin, "/dashboard").LoadDeferredProps()
	got := res.Prop[[]topAssetView]("top_assets")
	if len(got) != 1 || got[0].AssetCode != "AST-IN" || got[0].Failures != 1 {
		t.Fatalf("top_assets = %+v, want only AST-IN", got)
	}
}

func TestDashboardTopAssetsEmptyList(t *testing.T) {
	w := newDashWorld(t)
	res := inertiaVisit(w.client, &w.admin, "/dashboard").LoadDeferredProps()
	if got := res.Prop[[]topAssetView]("top_assets"); len(got) != 0 {
		t.Fatalf("top_assets = %+v, want empty", got)
	}
}

func TestDashboardPMDueSoon(t *testing.T) {
	w := newDashWorld(t)
	sched := func(states ...func(*factory.Faker, *models.MaintenanceSchedule)) {
		w.client.Create(factories.MaintenanceSchedule.State(states...))
	}
	sched(factories.DueOn(w.today.AddDays(7)), factories.ScheduleAssignedTo(w.tech))
	sched(factories.DueOn(w.today.AddDays(8)), factories.ScheduleAssignedTo(w.tech))
	sched(factories.DueOn(w.today.AddDays(-3)), factories.ScheduleAssignedTo(w.otherTech))
	sched(factories.DueOn(w.today), factories.ScheduleAssignedTo(w.tech), factories.ScheduleInactive)
	sched(factories.DueOn(w.today.AddDays(1)))

	want := map[string]struct {
		user models.User
		n    int
	}{
		"admin":      {w.admin, 3},
		"tech":       {w.tech, 1},
		"other tech": {w.otherTech, 1},
	}
	for name, c := range want {
		res := inertiaVisit(w.client, &c.user, "/dashboard").LoadDeferredProps()
		if got := res.Prop[int]("kpi.pm_due_soon"); got != c.n {
			t.Errorf("%s pm_due_soon = %d, want %d", name, got, c.n)
		}
	}

	inertiaVisit(w.client, &w.requester, "/dashboard").LoadDeferredProps().AssertPropMissing("kpi.pm_due_soon")
}

func TestDashboardPMDueSoonIsZeroWithoutSchedules(t *testing.T) {
	w := newDashWorld(t)
	for _, u := range []models.User{w.admin, w.tech} {
		inertiaVisit(w.client, &u, "/dashboard").LoadDeferredProps().AssertProp("kpi.pm_due_soon", 0)
	}
}

func TestDashboardDeferredPropsAndLiveChannels(t *testing.T) {
	w := newDashWorld(t)

	res := inertiaVisit(w.client, &w.admin, "/dashboard").
		AssertPropMissing("kpi").AssertDeferred("kpi", "top_assets", "stats")
	if !strings.Contains(res.Body, `"liveProps"`) || !strings.Contains(res.Body, `"name":"work-orders"`) {
		t.Fatalf("admin kpi should listen on work-orders, got %s", res.Body)
	}

	for _, u := range []models.User{w.tech, w.requester} {
		res := inertiaVisit(w.client, &u, "/dashboard").AssertPropMissing("kpi").AssertDeferred("kpi")
		channel := fmt.Sprintf(`"name":"users.%d.work-orders"`, u.ID)
		if !strings.Contains(res.Body, `"liveProps"`) || !strings.Contains(res.Body, channel) ||
			strings.Contains(res.Body, `"name":"work-orders"`) {
			t.Fatalf("%s kpi should listen only on %s, got %s", u.Role, channel, res.Body)
		}
	}

	req := inertiaVisit(w.client, &w.requester, "/dashboard").AssertPropMissing("top_assets").AssertPropMissing("stats")
	if strings.Contains(req.Body, "top_assets") {
		t.Fatalf("requester page mentions top_assets: %s", req.Body)
	}
	inertiaVisit(w.client, &w.requester, "/dashboard").LoadDeferredProps().
		AssertPropMissing("top_assets").AssertPropMissing("stats")
}

func TestDashboardStatsUnchangedBesideKpi(t *testing.T) {
	w := newDashWorld(t)
	loc := w.client.Create(factories.Location)
	w.client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = loc.ID, models.AssetDown
	}))
	w.wo(models.StatusOpen)

	inertiaVisit(w.client, &w.admin, "/dashboard").LoadDeferredProps().
		AssertProp("stats.operational", 0).
		AssertProp("stats.down", 1).
		AssertProp("kpi.active_work_orders", 1)
}

// TestDashboardKpiMatchesOracle is a fixed-seed version of Property 6: each KPI
// for admin, one technician, and one requester equals a recomputation in Go over
// the stored rows.
func TestDashboardKpiMatchesOracle(t *testing.T) {
	w := newDashWorld(t)
	rng := newRand(6)
	ctx := w.client.Context()
	techs := []models.User{w.tech, w.otherTech}
	reqs := []models.User{w.requester, w.otherReq}

	for range 30 {
		status := models.WorkOrderStatuses[rng.IntN(len(models.WorkOrderStatuses))]
		states := []func(*factory.Faker, *models.WorkOrder){
			ownedBy(reqs[rng.IntN(2)]),
			ofType(models.WorkOrderTypes[rng.IntN(3)]),
		}
		if status != models.StatusOpen && status != models.StatusCancelled {
			states = append(states, factories.AssignedTo(techs[rng.IntN(2)]))
		}
		if rng.IntN(3) > 0 {
			states = append(states, dueOn(w.today.AddDays(rng.IntN(9)-4)))
		}
		if status == models.StatusCompleted {
			ago := time.Duration(rng.IntN(60*24)) * time.Hour
			took := time.Duration(1+rng.IntN(8)) * 30 * time.Minute
			states = append(states, finishedAt(w.now.Add(-ago), took))
		}
		w.wo(status, states...)
	}

	all, err := model.Query[models.WorkOrder]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	monthStart := time.Date(2026, 6, 1, 0, 0, 0, 0, workorders.WIB)
	monthEnd := time.Date(2026, 7, 1, 0, 0, 0, 0, workorders.WIB)

	oracle := func(u models.User) (kpiView, int) {
		var k kpiView
		var sum float64
		var n int
		for _, o := range all {
			switch u.Role {
			case models.RoleTechnician:
				if o.AssignedTo == nil || *o.AssignedTo != u.ID {
					continue
				}
			case models.RoleRequester:
				if o.RequesterID != u.ID {
					continue
				}
			}
			open := o.Status != models.StatusCompleted && o.Status != models.StatusCancelled
			if open {
				k.Active++
				if o.DueDate != nil && o.DueDate.Before(w.today) {
					k.Overdue++
				}
			}
			if o.Status == models.StatusCompleted && !o.CompletedAt.Before(monthStart) && o.CompletedAt.Before(monthEnd) {
				k.Completed++
				if o.Type == models.TypeCorrective && o.StartedAt != nil {
					sum += o.CompletedAt.Sub(*o.StartedAt).Hours()
					n++
				}
			}
		}
		if n > 0 && u.Role != models.RoleRequester {
			k.Mttr = f64(sum / float64(n))
		}
		return k, n
	}

	for _, u := range []models.User{w.admin, w.tech, w.requester} {
		want, _ := oracle(u)
		got := w.visit(u).kpi()
		if got.Active != want.Active || got.Overdue != want.Overdue || got.Completed != want.Completed {
			t.Errorf("%s kpi = %+v, oracle = %+v", u.Role, got, want)
		}
		switch {
		case want.Mttr == nil && got.Mttr != nil:
			t.Errorf("%s mttr = %v, want null", u.Role, *got.Mttr)
		case want.Mttr != nil && (got.Mttr == nil || math.Abs(*got.Mttr-*want.Mttr) > 0.05+1e-9):
			t.Errorf("%s mttr = %v, oracle %v", u.Role, got.Mttr, *want.Mttr)
		}
	}
}
