package feature_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/commands"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

var generationZone = func() *time.Location {
	zone, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	return zone
}()

var ticketPattern = regexp.MustCompile(`^WO-202606-\d{4}$`)

// genWorld freezes the clock at noon WIB on Wednesday 2026-06-10, so "today"
// and the weekly occurrences in these tests do not depend on the real date.
type genWorld struct {
	t          *testing.T
	client     *laraveltest.Client
	broadcasts *broadcasttest.Fake
	today      date.Date
}

func newGenWorld(t *testing.T) *genWorld {
	t.Helper()
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	client.TravelTo(time.Date(2026, 6, 10, 12, 0, 0, 0, generationZone))
	w := &genWorld{t: t, client: client, broadcasts: broadcasts}
	w.today = date.TodayIn(w.ctx(), generationZone)
	return w
}

func (w *genWorld) ctx() context.Context { return w.client.Context() }

// schedule creates an active weekly schedule that starts (and is due) on start.
func (w *genWorld) schedule(start date.Date, states ...func(*factory.Faker, *models.MaintenanceSchedule)) models.MaintenanceSchedule {
	w.t.Helper()
	return w.client.Create(factories.MaintenanceSchedule.State(startingOn(start)).State(states...))
}

func startingOn(d date.Date) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.StartDate, s.NextDueAt = d, d }
}

func titled(title string) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.Title = title }
}

func (w *genWorld) run() actions.GenerationResult {
	w.t.Helper()
	result, err := actions.GeneratePreventiveWorkOrders(w.ctx())
	if err != nil {
		w.t.Fatalf("generate: %v", err)
	}
	return result
}

func (w *genWorld) reload(id int64) models.MaintenanceSchedule {
	w.t.Helper()
	s, err := model.Find[models.MaintenanceSchedule](w.ctx(), id)
	if err != nil {
		w.t.Fatal(err)
	}
	return s
}

func (w *genWorld) workOrders(scheduleID int64) []models.WorkOrder {
	w.t.Helper()
	list, err := model.Query[models.WorkOrder]().WhereEq("maintenance_schedule_id", scheduleID).OrderBy("id").Get(w.ctx())
	if err != nil {
		w.t.Fatal(err)
	}
	return list
}

func (w *genWorld) scheduleLogs(id int64) []models.ActivityLog {
	w.t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(actions.EntityMaintenanceSchedule)).WhereEq("entity_id", id).
		OrderBy("id").Get(w.ctx())
	if err != nil {
		w.t.Fatal(err)
	}
	return logs
}

func (w *genWorld) count(table string) int64 {
	w.t.Helper()
	n, err := db.SelectOne[int64](w.ctx(), "select count(*) from "+table)
	if err != nil {
		w.t.Fatal(err)
	}
	return n
}

func (w *genWorld) counterTotal() int64 {
	w.t.Helper()
	n, err := db.SelectOne[int64](w.ctx(), "select coalesce(sum(last_number), 0)::bigint from work_order_counters")
	if err != nil {
		w.t.Fatal(err)
	}
	return n
}

type genSnapshot struct{ workOrders, counter, logs int64 }

func (w *genWorld) snapshot() genSnapshot {
	return genSnapshot{w.count("work_orders"), w.counterTotal(), w.count("activity_logs")}
}

func (w *genWorld) assertBroadcasts(assigned, created int) {
	w.t.Helper()
	w.broadcasts.AssertBroadcastedTimes[events.WorkOrderAssigned](assigned)
	w.broadcasts.AssertBroadcastedTimes[events.WorkOrderCreated](created)
	if n := len(w.broadcasts.Broadcasts()); n != assigned+created {
		w.t.Fatalf("broadcasts = %d, want %d", n, assigned+created)
	}
}

// installFailingTrigger makes inserting a work order titled "PM: <title>"
// fail. The test runs in a transaction that is rolled back, so the DDL goes
// away with it (as in TestSeederRollsBackWhenAStepFails).
func (w *genWorld) installFailingTrigger(title string) {
	w.t.Helper()
	for _, statement := range []string{
		`CREATE FUNCTION fail_pm_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			IF NEW.title = 'PM: ` + title + `' THEN RAISE EXCEPTION 'insert ditolak'; END IF;
			RETURN NEW; END $$`,
		"CREATE TRIGGER fail_pm_work_orders BEFORE INSERT ON work_orders FOR EACH ROW EXECUTE FUNCTION fail_pm_insert()",
	} {
		if _, err := db.Exec(w.ctx(), statement); err != nil {
			w.t.Fatal(err)
		}
	}
}

func asNumber(t *testing.T, v any) int64 {
	t.Helper()
	f, ok := v.(float64)
	if !ok {
		t.Fatalf("value %#v is not a JSON number", v)
	}
	return int64(f)
}

// assertGenerated checks every invariant of one generated work order against
// the schedule as it was before the run, and the two log entries it left.
func (w *genWorld) assertGenerated(before models.MaintenanceSchedule, wo models.WorkOrder, plan models.Plan, assigned bool, technicianID int64) {
	t := w.t
	t.Helper()
	wantStatus := models.StatusOpen
	if assigned {
		wantStatus = models.StatusAssigned
	}
	if wo.Type != models.TypePreventive || wo.Status != wantStatus ||
		wo.RequesterID != before.CreatedBy || wo.Priority != before.Priority ||
		wo.Title != "PM: "+before.Title ||
		wo.DueDate == nil || *wo.DueDate != plan.ScheduledFor ||
		wo.ScheduledFor == nil || *wo.ScheduledFor != plan.ScheduledFor ||
		wo.MaintenanceScheduleID == nil || *wo.MaintenanceScheduleID != before.ID ||
		wo.LocationID != before.LocationID || !sameInt64(wo.AssetID, before.AssetID) ||
		!ticketPattern.MatchString(wo.TicketNumber) || wo.Description == "" {
		t.Fatalf("work order = %+v, want preventive %s for schedule %+v", wo, wantStatus, before)
	}
	if assigned && (wo.AssignedTo == nil || *wo.AssignedTo != technicianID) {
		t.Fatalf("assigned_to = %v, want %d", wo.AssignedTo, technicianID)
	}
	if !assigned && wo.AssignedTo != nil {
		t.Fatalf("assigned_to = %v, want none", *wo.AssignedTo)
	}

	woLogs := workOrderLogs(t, w.ctx(), wo.ID)
	if len(woLogs) != 1 || woLogs[0].Action != string(actions.ActionCreated) || woLogs[0].UserID != nil {
		t.Fatalf("work order logs = %+v, want one created entry without user", woLogs)
	}
	if c := woLogs[0].Changes.V["maintenance_schedule_id"]; c.Old != nil || asNumber(t, c.New) != before.ID {
		t.Errorf("created log maintenance_schedule_id = %+v, want {nil %d}", c, before.ID)
	}

	after := w.reload(before.ID)
	if after.NextDueAt != plan.Next || after.LastGeneratedAt == nil || !after.IsActive {
		t.Fatalf("schedule after = %+v, want next_due_at %s and last_generated_at set", after, plan.Next)
	}
	logs := w.scheduleLogs(before.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionGenerated) || logs[0].UserID != nil {
		t.Fatalf("schedule logs = %+v, want one generated entry without user", logs)
	}
	c := logs[0].Changes.V
	if c["next_due_at"].Old != before.NextDueAt.String() || c["next_due_at"].New != plan.Next.String() ||
		asNumber(t, c["work_order_id"].New) != wo.ID {
		t.Errorf("generated log = %+v", c)
	}
	if plan.Skipped > 0 {
		if asNumber(t, c["skipped_occurrences"].New) != int64(plan.Skipped) {
			t.Errorf("skipped_occurrences = %+v, want %d", c["skipped_occurrences"], plan.Skipped)
		}
	} else if _, ok := c["skipped_occurrences"]; ok {
		t.Errorf("skipped_occurrences logged without skips: %+v", c)
	}
	_, fallback := c["assignee_fallback"]
	if wantFallback := !assigned && before.AssigneeID != nil; fallback != wantFallback {
		t.Errorf("assignee_fallback logged = %v, want %v", fallback, wantFallback)
	}
}

func sameInt64(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func recurrenceFor(s models.MaintenanceSchedule) models.Recurrence {
	r := models.Recurrence{Start: s.StartDate, Frequency: s.Frequency}
	if s.IntervalDays != nil {
		r.IntervalDays = *s.IntervalDays
	}
	return r
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 15.1, 15.2**
func TestMaintenanceGenerationCreatesAssignedWorkOrder(t *testing.T) {
	w := newGenWorld(t)
	tech := w.client.Create(factories.User.State(factories.AsTechnician))
	asset := w.client.Create(factories.Asset)
	checklist := "Cek oli\n\n  Ganti filter  \n"
	s := w.schedule(w.today,
		factories.ScheduleWithAsset(asset), factories.ScheduleAssignedTo(tech), titled("Servis genset"),
		func(_ *factory.Faker, s *models.MaintenanceSchedule) {
			s.Priority, s.Checklist = models.PriorityHigh, &checklist
		})

	if got := w.run(); got != (actions.GenerationResult{Generated: 1}) {
		t.Fatalf("result = %+v, want 1 generated", got)
	}
	list := w.workOrders(s.ID)
	if len(list) != 1 {
		t.Fatalf("work orders = %d, want 1", len(list))
	}
	plan := recurrenceFor(s).Plan(s.NextDueAt, w.today)
	w.assertGenerated(s, list[0], plan, true, tech.ID)
	if list[0].TicketNumber != "WO-202606-0001" || list[0].AssetID == nil || *list[0].AssetID != asset.ID || list[0].LocationID != asset.LocationID {
		t.Errorf("work order = %+v, want ticket WO-202606-0001 on asset %d", list[0], asset.ID)
	}
	if want := "Checklist:\nCek oli\nGanti filter"; !strings.Contains(list[0].Description, want) {
		t.Errorf("description = %q, want it to contain %q", list[0].Description, want)
	}
	if next := w.today.AddDays(7); w.reload(s.ID).NextDueAt != next {
		t.Errorf("next_due_at = %s, want %s", w.reload(s.ID).NextDueAt, next)
	}
	w.assertBroadcasts(1, 0)
	w.broadcasts.AssertBroadcasted(func(e events.WorkOrderAssigned, _ broadcasttest.Broadcast) bool {
		return e.WorkOrderID == list[0].ID && e.AssigneeID == tech.ID && e.RequesterID == s.CreatedBy
	})
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.3, 3.4, 3.5, 3.7**
func TestMaintenanceGenerationFallsBackToOpenWithoutUsableTechnician(t *testing.T) {
	cases := []struct {
		name     string
		assignee func(w *genWorld) *models.User
	}{
		{"inactive technician", func(w *genWorld) *models.User {
			u := w.client.Create(factories.User.State(factories.AsTechnician, factories.Inactive))
			return &u
		}},
		{"admin", func(w *genWorld) *models.User {
			u := w.client.Create(factories.User.State(factories.AsAdmin))
			return &u
		}},
		{"requester", func(w *genWorld) *models.User {
			u := w.client.Create(factories.User.State(factories.AsRequester))
			return &u
		}},
		{"no technician", func(*genWorld) *models.User { return nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newGenWorld(t)
			var states []func(*factory.Faker, *models.MaintenanceSchedule)
			if user := tc.assignee(w); user != nil {
				states = append(states, factories.ScheduleAssignedTo(*user))
			}
			s := w.schedule(w.today, states...)
			if got := w.run(); got.Generated != 1 || got.Failed != 0 {
				t.Fatalf("result = %+v", got)
			}
			list := w.workOrders(s.ID)
			if len(list) != 1 {
				t.Fatalf("work orders = %d, want 1", len(list))
			}
			w.assertGenerated(s, list[0], recurrenceFor(s).Plan(s.NextDueAt, w.today), false, 0)
			w.assertBroadcasts(0, 1)
			w.broadcasts.AssertBroadcasted(func(e events.WorkOrderCreated, _ broadcasttest.Broadcast) bool {
				return e.WorkOrderID == list[0].ID && e.RequesterID == s.CreatedBy
			})
		})
	}
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.1, 3.8**
func TestMaintenanceGenerationLeavesInactiveAndFutureSchedulesAlone(t *testing.T) {
	w := newGenWorld(t)
	inactive := w.schedule(w.today.AddDays(-14), factories.ScheduleInactive)
	future := w.schedule(w.today.AddDays(1))

	if got := w.run(); got != (actions.GenerationResult{}) {
		t.Fatalf("result = %+v, want nothing done", got)
	}
	for _, before := range []models.MaintenanceSchedule{inactive, future} {
		after := w.reload(before.ID)
		if after.NextDueAt != before.NextDueAt || after.IsActive != before.IsActive ||
			after.LastGeneratedAt != nil || !after.UpdatedAt.Equal(before.UpdatedAt) {
			t.Errorf("schedule %d changed: before %+v after %+v", before.ID, before, after)
		}
	}
	if n := w.count("work_orders"); n != 0 {
		t.Errorf("work orders = %d, want 0", n)
	}
	if n := w.counterTotal(); n != 0 {
		t.Errorf("counter total = %d, want 0", n)
	}
	w.client.AssertDatabaseCount("activity_logs", 0)
	w.broadcasts.AssertNothingBroadcasted()
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.1, 3.6, 3.7**
func TestMaintenanceGenerationCatchesUpWithOneWorkOrder(t *testing.T) {
	w0 := newGenWorld(t)
	today := w0.today
	cases := []struct {
		name        string
		state       func(*factory.Faker, *models.MaintenanceSchedule)
		start       date.Date
		wantSkipped int // -1: only compare with the oracle
	}{
		{"weekly three periods late", factories.Weekly, today.AddDays(-23), 3},
		{"custom ten days", factories.Custom(10), today.AddDays(-47), -1},
		{"monthly", factories.Monthly, today.AddDays(-100), -1},
		{"weekly due today", factories.Weekly, today, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newGenWorld(t)
			s := w.schedule(tc.start, tc.state)
			plan := recurrenceFor(s).Plan(s.NextDueAt, w.today)
			if plan.ScheduledFor.After(w.today) || !plan.Next.After(w.today) || (tc.wantSkipped >= 0 && plan.Skipped != tc.wantSkipped) {
				t.Fatalf("oracle plan = %+v is not what the case expects", plan)
			}
			if got := w.run(); got.Generated != 1 || got.Failed != 0 {
				t.Fatalf("result = %+v", got)
			}
			list := w.workOrders(s.ID)
			if len(list) != 1 {
				t.Fatalf("work orders = %d, want exactly one for %d missed periods", len(list), plan.Skipped)
			}
			w.assertGenerated(s, list[0], plan, false, 0)
		})
	}
	// The weekly case from the requirement: three periods late means the last
	// occurrence is two days ago, three occurrences are skipped.
	s := w0.schedule(today.AddDays(-23))
	plan := recurrenceFor(s).Plan(s.NextDueAt, today)
	if plan.ScheduledFor != today.AddDays(-2) || plan.Next != today.AddDays(5) || plan.Skipped != 3 {
		t.Errorf("weekly plan = %+v", plan)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 2: Generator idempoten
// **Validates: Requirements 3.8, 4.1, 4.2, 4.4**
func TestMaintenanceGenerationSecondRunDoesNothing(t *testing.T) {
	w := newGenWorld(t)
	tech := w.client.Create(factories.User.State(factories.AsTechnician))
	s := w.schedule(w.today, factories.ScheduleAssignedTo(tech))

	if got := w.run(); got.Generated != 1 {
		t.Fatalf("first run = %+v", got)
	}
	first := w.snapshot()
	afterFirst := w.reload(s.ID)
	for range 2 {
		if got := w.run(); got != (actions.GenerationResult{}) {
			t.Fatalf("repeat run = %+v, want nothing", got)
		}
		if err := commands.GeneratePreventive(w.ctx()); err != nil {
			t.Fatal(err)
		}
	}
	if got := w.snapshot(); got != first {
		t.Fatalf("after repeats %+v, want %+v", got, first)
	}
	if again := w.reload(s.ID); again.NextDueAt != afterFirst.NextDueAt || !again.UpdatedAt.Equal(afterFirst.UpdatedAt) {
		t.Errorf("schedule changed by repeat run: %+v -> %+v", afterFirst, again)
	}
	w.assertBroadcasts(1, 0)

	// The next occurrence produces a new work order.
	w.client.TravelTo(time.Date(2026, 6, 17, 9, 0, 0, 0, generationZone))
	if got := w.run(); got.Generated != 1 {
		t.Fatalf("run on next occurrence = %+v", got)
	}
	list := w.workOrders(s.ID)
	if len(list) != 2 || list[1].DueDate == nil || *list[1].DueDate != w.today.AddDays(7) || list[1].TicketNumber != "WO-202606-0002" {
		t.Fatalf("work orders = %+v, want a second one due %s", list, w.today.AddDays(7))
	}
	if n := w.counterTotal(); n != 2 {
		t.Errorf("counter total = %d, want 2", n)
	}
	w.assertBroadcasts(2, 0)
}

func TestMaintenanceGenerationAdvancesOccurrenceConsumedBeforeReactivation(t *testing.T) {
	w := newGenWorld(t)
	s := w.schedule(w.today)

	if got := w.run(); got.Generated != 1 {
		t.Fatalf("first run = %+v", got)
	}
	generated := w.reload(s.ID)
	if generated.LastGeneratedAt == nil {
		t.Fatal("first run did not set last_generated_at")
	}
	lastGenerated := *generated.LastGeneratedAt

	admin := w.client.Create(factories.User.State(factories.AsAdmin))
	actorCtx := w.client.ActingAs(&admin).Context()
	if err := actions.SetScheduleActive(actorCtx, &generated, false); err != nil {
		t.Fatal(err)
	}
	if err := actions.SetScheduleActive(actorCtx, &generated, true); err != nil {
		t.Fatal(err)
	}
	if generated.NextDueAt != w.today {
		t.Fatalf("reactivated next_due_at = %s, want consumed occurrence %s", generated.NextDueAt, w.today)
	}

	if got := w.run(); got != (actions.GenerationResult{}) {
		t.Fatalf("recovery run = %+v, want no duplicate", got)
	}
	after := w.reload(s.ID)
	if after.NextDueAt != w.today.AddDays(7) {
		t.Errorf("next_due_at = %s, want %s", after.NextDueAt, w.today.AddDays(7))
	}
	if after.LastGeneratedAt == nil || !after.LastGeneratedAt.Equal(lastGenerated) {
		t.Errorf("last_generated_at changed while advancing consumed occurrence: %v -> %v", lastGenerated, after.LastGeneratedAt)
	}
	if len(w.workOrders(s.ID)) != 1 || w.counterTotal() != 1 {
		t.Fatalf("work orders = %d, counter = %d; want 1, 1", len(w.workOrders(s.ID)), w.counterTotal())
	}
	w.assertBroadcasts(0, 1)
}

// Feature: cmms-sprint3-pm-reports, Property 2: Generator idempoten
// **Validates: Requirements 4.1, 4.2, 4.3, 4.4**
//
// Limitation: tests run inside one never-committed transaction on one
// connection, so db.Concurrent goroutines take turns on that connection and
// the loser sees the winner's committed savepoint. This checks the lock and
// re-check logic under concurrent callers, not row-lock contention between
// separate PostgreSQL connections. The unique index is checked directly below
// because it is the guard that holds across connections.
func TestMaintenanceGenerationConcurrentRunsCreateOneWorkOrder(t *testing.T) {
	w := newGenWorld(t)
	s := w.schedule(w.today)

	const runners = 8
	results := make([]actions.GenerationResult, runners)
	errs := make([]error, runners)
	var wg sync.WaitGroup
	for i := range runners {
		wg.Go(func() { results[i], errs[i] = actions.GeneratePreventiveWorkOrders(db.Concurrent(w.ctx())) })
	}
	wg.Wait()

	generated := 0
	for i := range runners {
		if errs[i] != nil || results[i].Failed != 0 {
			t.Fatalf("runner %d: result %+v, err %v", i, results[i], errs[i])
		}
		generated += results[i].Generated
	}
	if generated != 1 {
		t.Fatalf("generated total = %d, want 1", generated)
	}
	list := w.workOrders(s.ID)
	if len(list) != 1 || w.counterTotal() != 1 || w.count("activity_logs") != 2 {
		t.Fatalf("work orders %d, counter %d, logs %d; want 1, 1, 2", len(list), w.counterTotal(), w.count("activity_logs"))
	}
	w.assertBroadcasts(0, 1)

	duplicate := list[0]
	duplicate.ID, duplicate.TicketNumber = 0, "WO-999999-0001"
	err := db.Transaction(w.ctx(), func(ctx context.Context) error { return model.Create(ctx, &duplicate) })
	if err == nil || !strings.Contains(err.Error(), "work_orders_schedule_occurrence_unique") {
		t.Fatalf("second work order for the same occurrence: err = %v, want unique violation", err)
	}
	if n := len(w.workOrders(s.ID)); n != 1 {
		t.Fatalf("work orders = %d after rejected duplicate, want 1", n)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.9, 3.10**
func TestMaintenanceGenerationDeactivatesScheduleOfRetiredAsset(t *testing.T) {
	w := newGenWorld(t)
	asset := w.client.Create(factories.Asset.State(assetWithStatus(models.AssetRetired)))
	s := w.schedule(w.today, factories.ScheduleWithAsset(asset))

	got := w.run()
	if got != (actions.GenerationResult{Deactivated: 1}) {
		t.Fatalf("result = %+v, want 1 deactivated", got)
	}
	after := w.reload(s.ID)
	if after.IsActive || after.NextDueAt != s.NextDueAt || after.LastGeneratedAt != nil {
		t.Errorf("schedule after = %+v, want inactive with next_due_at unchanged", after)
	}
	logs := w.scheduleLogs(s.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionDeactivated) || logs[0].UserID != nil {
		t.Fatalf("logs = %+v, want one deactivated entry without user", logs)
	}
	c := logs[0].Changes.V
	if c["reason"].New != "asset_retired" || c["is_active"].Old != true || c["is_active"].New != false {
		t.Errorf("changes = %+v", c)
	}
	if w.count("work_orders") != 0 || w.counterTotal() != 0 {
		t.Error("a retired asset must not get a work order or a ticket number")
	}
	w.broadcasts.AssertNothingBroadcasted()

	// An inactive schedule stays out of later runs.
	if again := w.run(); again != (actions.GenerationResult{}) {
		t.Errorf("second run = %+v", again)
	}
	w.client.AssertDatabaseCount("activity_logs", 1)
}

// Feature: cmms-sprint3-pm-reports, Property 3: WO otomatis memenuhi invarian
// **Validates: Requirements 3.1â€“3.7, 15.1, 15.2**
//
// Random mix of schedules, frequencies, and assignee kinds, each checked
// against the same invariants and one broadcast per work order.
func TestPropertyMaintenanceGenerationInvariants(t *testing.T) {
	for seed := range 8 {
		t.Run(fmt.Sprintf("seed %02d", seed), func(t *testing.T) {
			rng := newRand(uint64(3300 + seed))
			w := newGenWorld(t)
			pool := map[string]models.User{
				"active":    w.client.Create(factories.User.State(factories.AsTechnician)),
				"inactive":  w.client.Create(factories.User.State(factories.AsTechnician, factories.Inactive)),
				"requester": w.client.Create(factories.User.State(factories.AsRequester)),
			}
			kinds := []string{"none", "active", "inactive", "requester"}
			asset := w.client.Create(factories.Asset)

			type planned struct {
				schedule models.MaintenanceSchedule
				plan     models.Plan
				kind     string
			}
			var all []planned
			for range 2 + rng.IntN(5) {
				kind := kinds[rng.IntN(len(kinds))]
				freq := []func(*factory.Faker, *models.MaintenanceSchedule){
					factories.Weekly, factories.Monthly, factories.Custom(1 + rng.IntN(30)),
				}[rng.IntN(3)]
				states := []func(*factory.Faker, *models.MaintenanceSchedule){freq}
				if user, ok := pool[kind]; ok {
					states = append(states, factories.ScheduleAssignedTo(user))
				}
				if rng.IntN(2) == 0 {
					states = append(states, factories.ScheduleWithAsset(asset))
				}
				s := w.schedule(w.today.AddDays(-rng.IntN(70)), states...)
				all = append(all, planned{s, recurrenceFor(s).Plan(s.NextDueAt, w.today), kind})
			}

			if got := w.run(); got.Generated != len(all) || got.Failed != 0 || got.Deactivated != 0 {
				t.Fatalf("result = %+v, want %d generated", got, len(all))
			}
			assigned := 0
			for _, p := range all {
				list := w.workOrders(p.schedule.ID)
				if len(list) != 1 {
					t.Fatalf("schedule %d has %d work orders, want 1", p.schedule.ID, len(list))
				}
				active := p.kind == "active"
				if active {
					assigned++
				}
				w.assertGenerated(p.schedule, list[0], p.plan, active, pool["active"].ID)
			}
			w.assertBroadcasts(assigned, len(all)-assigned)
			if n := w.counterTotal(); n != int64(len(all)) {
				t.Errorf("counter total = %d, want %d", n, len(all))
			}
			w.client.AssertDatabaseCount("activity_logs", 2*len(all))
		})
	}
}

const failingTitle = "RAHASIA-gagal"

// Feature: cmms-sprint3-pm-reports, Property 4: Kegagalan terisolasi dan atomik
// **Validates: Requirements 3.9, 4.5**
func TestMaintenanceGenerationFailureIsIsolatedAndAtomic(t *testing.T) {
	w := newGenWorld(t)
	w.installFailingTrigger(failingTitle)
	// The failing schedule sorts first, so its ticket number is taken before
	// the insert fails; a rolled-back counter lets the other schedule get 0001.
	bad := w.schedule(w.today.AddDays(-7), titled(failingTitle))
	good := w.schedule(w.today, titled("Servis biasa"))

	result, err := actions.GeneratePreventiveWorkOrders(w.ctx())
	if result != (actions.GenerationResult{Generated: 1, Failed: 1}) {
		t.Fatalf("result = %+v, want 1 generated and 1 failed", result)
	}
	if err == nil {
		t.Fatal("err = nil, want the failure")
	}
	if msg := err.Error(); !strings.Contains(msg, fmt.Sprintf("maintenance_schedule.id=%d", bad.ID)) ||
		strings.Contains(msg, failingTitle) || strings.Contains(msg, "Servis biasa") || strings.Contains(msg, "insert ditolak") {
		t.Errorf("error = %q, want the schedule id only", msg)
	}

	after := w.reload(bad.ID)
	if after.NextDueAt != bad.NextDueAt || after.LastGeneratedAt != nil || !after.IsActive || !after.UpdatedAt.Equal(bad.UpdatedAt) {
		t.Errorf("failed schedule changed: %+v", after)
	}
	if len(w.workOrders(bad.ID)) != 0 || len(w.scheduleLogs(bad.ID)) != 0 {
		t.Error("failed schedule left a work order or a log")
	}
	goodOrders := w.workOrders(good.ID)
	if len(goodOrders) != 1 || goodOrders[0].TicketNumber != "WO-202606-0001" {
		t.Fatalf("good work orders = %+v, want one numbered WO-202606-0001", goodOrders)
	}
	w.assertGenerated(good, goodOrders[0], recurrenceFor(good).Plan(good.NextDueAt, w.today), false, 0)
	if w.count("work_orders") != 1 || w.counterTotal() != 1 || w.count("activity_logs") != 2 {
		t.Errorf("work orders %d, counter %d, logs %d; want 1, 1, 2", w.count("work_orders"), w.counterTotal(), w.count("activity_logs"))
	}
	w.assertBroadcasts(0, 1)

	if err := commands.GeneratePreventive(w.ctx()); err == nil || !strings.Contains(err.Error(), fmt.Sprint(bad.ID)) {
		t.Errorf("GeneratePreventive err = %v, want the failing schedule id", err)
	}
}

// **Validates: Requirements 5.1, 5.3, 5.4**
func TestPMGenerateCommandReportsResult(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		w := newGenWorld(t)
		w.schedule(w.today)
		w.client.Command("pm:generate").
			AssertSuccessful().
			AssertOutputContains("Dibuat: 1, Dinonaktifkan: 0, Gagal: 0")
		w.client.AssertDatabaseCount("work_orders", 1)

		w.client.Command("pm:generate").
			AssertSuccessful().
			AssertOutputContains("Dibuat: 0, Dinonaktifkan: 0, Gagal: 0")
		w.client.AssertDatabaseCount("work_orders", 1)
	})

	t.Run("failure", func(t *testing.T) {
		w := newGenWorld(t)
		w.installFailingTrigger(failingTitle)
		bad := w.schedule(w.today, titled(failingTitle))
		w.schedule(w.today, titled("Servis biasa"))

		w.client.Command("pm:generate").
			AssertFailed().
			AssertOutputContains("Dibuat: 1, Dinonaktifkan: 0, Gagal: 1").
			AssertErrorOutputContains(fmt.Sprintf("maintenance_schedule.id=%d", bad.ID))
		w.client.AssertDatabaseCount("work_orders", 1)
	})

	t.Run("is registered with a description", func(t *testing.T) {
		var found bool
		for _, c := range commands.All {
			if c.Name() == "pm:generate" {
				found = c.Description() == "Buat work order preventive dari jadwal PM yang jatuh tempo"
			}
		}
		if !found {
			t.Error("pm:generate is not registered in commands.All with the expected description")
		}
	})
}
