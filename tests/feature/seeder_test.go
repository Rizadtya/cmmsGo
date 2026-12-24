package feature_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/commands"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func seederRun(client *laraveltest.Client) error {
	for _, s := range seeders.All {
		if s.Name == "cmms" {
			return s.Run(client.Context())
		}
	}
	return errors.New("seeder cmms tidak terdaftar")
}

func seederAssertCounts(t *testing.T, client *laraveltest.Client, users, locations, assets int) {
	t.Helper()
	client.AssertDatabaseCount("users", users)
	client.AssertDatabaseCount("locations", locations)
	client.AssertDatabaseCount("assets", assets)
}

func TestSeederCreatesDemoAccounts(t *testing.T) {
	client := tests.New(t).Seed("cmms")
	seederAssertCounts(t, client, 5, 10, 12)
	client.AssertDatabaseMissing("users", db.Values{"name": "Test User"})
	client.AssertDatabaseCount("activity_logs", 0)

	for email, role := range map[string]models.Role{
		"admin@cmms.test":       models.RoleAdmin,
		"technician@cmms.test":  models.RoleTechnician,
		"requester@cmms.test":   models.RoleRequester,
		"technician2@cmms.test": models.RoleTechnician,
		"requester2@cmms.test":  models.RoleRequester,
	} {
		t.Run(email, func(t *testing.T) {
			user, err := model.Query[models.User]().Where("email", "=", email).First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if user.Role != role || !user.IsActive {
				t.Fatalf("got role %q active %v, want %q active", user.Role, user.IsActive, role)
			}
			if user.Password == "" || user.Password == "password" {
				t.Fatalf("password must be stored as a hash, got %q", user.Password)
			}
			client.NewBrowser().Post("/login", loginForm(email, "password")).
				AssertRedirect("/dashboard").
				AssertAuthenticatedAs(&user)
		})
	}
}

func TestSeederCoversDemoLocationsAndAssets(t *testing.T) {
	client := tests.New(t).Seed("cmms")
	ctx := client.Context()

	locations, err := model.Query[models.Location]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertHierarchy(t, locations, 0)
	types := map[models.LocationType]int{}
	locationIDs := map[int64]bool{}
	for _, l := range locations {
		types[l.Type]++
		locationIDs[l.ID] = true
	}
	want := map[models.LocationType]int{models.LocationBuilding: 3, models.LocationFloor: 3, models.LocationArea: 4}
	if fmt.Sprint(types) != fmt.Sprint(want) {
		t.Fatalf("location types %v, want %v", types, want)
	}

	assets, err := model.Query[models.Asset]().OrderBy("asset_code").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	statuses := map[models.AssetStatus]bool{}
	criticalities := map[models.Criticality]bool{}
	categories := map[string]bool{}
	for i, a := range assets {
		if code := fmt.Sprintf("AST-%04d", i+1); a.AssetCode != code {
			t.Fatalf("asset %d has code %q, want %q", i, a.AssetCode, code)
		}
		if !locationIDs[a.LocationID] {
			t.Fatalf("asset %s is in location %d outside the demo locations", a.AssetCode, a.LocationID)
		}
		statuses[a.Status] = true
		criticalities[a.Criticality] = true
		categories[a.Category] = true
	}
	for _, s := range []models.AssetStatus{models.AssetOperational, models.AssetMaintenance, models.AssetDown, models.AssetRetired} {
		if !statuses[s] {
			t.Errorf("no demo asset has status %q", s)
		}
	}
	for _, c := range []models.Criticality{models.CriticalityLow, models.CriticalityMedium, models.CriticalityHigh, models.CriticalityCritical} {
		if !criticalities[c] {
			t.Errorf("no demo asset has criticality %q", c)
		}
	}
	if len(categories) < 6 {
		t.Errorf("demo assets cover %d categories, want at least 6: %v", len(categories), categories)
	}
}

func TestSeederIsIdempotent(t *testing.T) {
	client := tests.New(t).Seed("cmms")
	if err := seederRun(client); err != nil {
		t.Fatalf("second run: %v", err)
	}
	seederAssertCounts(t, client, 5, 10, 12)
	client.AssertDatabaseCount("activity_logs", 0)
}

var seederZone = time.FixedZone("WIB", 7*3600)

// seederSchedules seeds on a fixed day and returns the demo schedules by title.
func seederSchedules(t *testing.T, client *laraveltest.Client) (map[string]models.MaintenanceSchedule, date.Date) {
	t.Helper()
	list, err := model.Query[models.MaintenanceSchedule]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	byTitle := make(map[string]models.MaintenanceSchedule, len(list))
	for _, s := range list {
		byTitle[s.Title] = s
	}
	return byTitle, date.TodayIn(client.Context(), seederZone)
}

func seederUserID(t *testing.T, client *laraveltest.Client, email string) int64 {
	t.Helper()
	u, err := model.Query[models.User]().Where("email", "=", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func seederSeededOnFixedDay(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 6, 10, 12, 0, 0, 0, seederZone))
	return client.Seed("cmms")
}

func seederCounterTotal(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()
	n, err := db.SelectOne[int64](client.Context(), "select coalesce(sum(last_number), 0)::bigint from work_order_counters")
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSeederCreatesDemoSchedules(t *testing.T) {
	client := seederSeededOnFixedDay(t)
	schedules, today := seederSchedules(t, client)
	adminID := seederUserID(t, client, "admin@cmms.test")

	if len(schedules) != 5 {
		t.Fatalf("got %d schedules, want 5", len(schedules))
	}
	client.AssertDatabaseCount("maintenance_schedules", 5)
	seederAssertCounts(t, client, 5, 10, 12)
	client.AssertDatabaseCount("work_orders", 8)
	client.AssertDatabaseCount("activity_logs", 0)
	if n, err := model.Query[models.WorkOrder]().WhereNotNull("maintenance_schedule_id").Count(client.Context()); err != nil || n != 0 {
		t.Fatalf("work orders linked to a schedule = %d (err %v), want 0", n, err)
	}

	active, noAsset, noTech, dueToday, late := 0, 0, 0, 0, 0
	for title, s := range schedules {
		if s.CreatedBy != adminID {
			t.Errorf("%s created_by = %d, want admin %d", title, s.CreatedBy, adminID)
		}
		if got := (models.Recurrence{Start: s.StartDate, Frequency: s.Frequency, IntervalDays: derefInt(s.IntervalDays)}).OnOrAfter(s.NextDueAt); got != s.NextDueAt {
			t.Errorf("%s next_due_at %v is not an occurrence of start_date %v", title, s.NextDueAt, s.StartDate)
		}
		if s.IsActive {
			active++
		}
		if s.AssetID == nil {
			noAsset++
		}
		if s.AssigneeID == nil {
			noTech++
		}
		switch s.NextDueAt {
		case today:
			dueToday++
		case today.AddDays(-2):
			late++
		}
	}
	if active != 4 || noAsset != 1 || noTech != 2 || dueToday != 1 || late != 1 {
		t.Errorf("active %d, no asset %d, no technician %d, due today %d, late %d; want 4, 1, 2, 1, 1",
			active, noAsset, noTech, dueToday, late)
	}

	gp, err := model.Query[models.Location]().Where("code", "=", "GP").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	apar := schedules["Pengecekan APAR gedung produksi"]
	if apar.AssetID != nil || apar.LocationID != gp.ID {
		t.Errorf("APAR schedule asset %v location %d, want no asset in GP (%d)", apar.AssetID, apar.LocationID, gp.ID)
	}
	if s := schedules["Kalibrasi CNC tahunan"]; s.IsActive || s.NextDueAt != today.AddDays(90) {
		t.Errorf("CNC schedule active %v due %v, want inactive and +90 days", s.IsActive, s.NextDueAt)
	}
	if s := schedules["Pembersihan filter AC kantor"]; s.Frequency != models.FreqCustom || s.IntervalDays == nil || *s.IntervalDays != 14 || s.NextDueAt != today.AddDays(5) {
		t.Errorf("AC schedule = %+v, want custom 14 days due +5", s)
	}
	if s := schedules["Inspeksi genset mingguan"]; s.NextDueAt != today || s.Frequency != models.FreqWeekly {
		t.Errorf("genset schedule = %+v, want weekly due today", s)
	}
	if s := schedules["Servis kompresor bulanan"]; s.NextDueAt != today.AddDays(-2) || s.Frequency != models.FreqMonthly {
		t.Errorf("compressor schedule = %+v, want monthly due today-2", s)
	}
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func TestSeederSchedulesAreIdempotent(t *testing.T) {
	client := seederSeededOnFixedDay(t)
	counters := seederCounterTotal(t, client)
	before, _ := seederSchedules(t, client)

	if err := seederRun(client); err != nil {
		t.Fatalf("second run: %v", err)
	}
	after, _ := seederSchedules(t, client)
	client.AssertDatabaseCount("maintenance_schedules", 5)
	client.AssertDatabaseCount("work_orders", 8)
	client.AssertDatabaseCount("activity_logs", 0)
	seederAssertCounts(t, client, 5, 10, 12)
	if got := seederCounterTotal(t, client); got != counters {
		t.Errorf("work_order_counters total %d, want %d", got, counters)
	}
	for title, s := range before {
		if after[title].ID != s.ID {
			t.Errorf("%s was recreated: id %d to %d", title, s.ID, after[title].ID)
		}
	}
}

func TestSeededSchedulesGenerateOnlyDueWorkOrders(t *testing.T) {
	client := seederSeededOnFixedDay(t)
	tech := seederUserID(t, client, "technician@cmms.test")
	tech2 := seederUserID(t, client, "technician2@cmms.test")
	schedules, today := seederSchedules(t, client)

	if err := commands.GeneratePreventive(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("work_orders", 10)

	wos, err := model.Query[models.WorkOrder]().WhereNotNull("maintenance_schedule_id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(wos) != 2 {
		t.Fatalf("got %d generated work orders, want 2", len(wos))
	}
	want := map[string]int64{"Inspeksi genset mingguan": tech2, "Servis kompresor bulanan": tech}
	for title, assignee := range want {
		s := schedules[title]
		found := false
		for _, wo := range wos {
			if wo.MaintenanceScheduleID == nil || *wo.MaintenanceScheduleID != s.ID {
				continue
			}
			found = true
			if wo.Type != models.TypePreventive || wo.Status != models.StatusAssigned || wo.AssignedTo == nil || *wo.AssignedTo != assignee {
				t.Errorf("%s: work order %+v, want preventive assigned to %d", title, wo, assignee)
			}
		}
		if !found {
			t.Errorf("no work order generated for %s", title)
		}
	}

	after, _ := seederSchedules(t, client)
	for _, title := range []string{"Pembersihan filter AC kantor", "Pengecekan APAR gedung produksi", "Kalibrasi CNC tahunan"} {
		if after[title].NextDueAt != schedules[title].NextDueAt || after[title].LastGeneratedAt != nil {
			t.Errorf("%s was touched by the generator", title)
		}
	}
	for title := range want {
		if !after[title].NextDueAt.After(today) {
			t.Errorf("%s next_due_at %v must move past today", title, after[title].NextDueAt)
		}
	}

	if err := seederRun(client); err != nil {
		t.Fatalf("reseed: %v", err)
	}
	client.AssertDatabaseCount("maintenance_schedules", 5)
	client.AssertDatabaseCount("work_orders", 10)
}

func TestSeederRefusesToRunInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	if err := seederRun(client); !errors.Is(err, seeders.ErrProduction) {
		t.Fatalf("got %v, want ErrProduction", err)
	}
	seederAssertCounts(t, client, 0, 0, 0)
	client.AssertDatabaseCount("activity_logs", 0)
	client.AssertDatabaseCount("work_orders", 0)
	client.AssertDatabaseCount("work_order_counters", 0)
	client.AssertDatabaseCount("maintenance_schedules", 0)
}

func TestSeederRollsBackWhenAStepFails(t *testing.T) {
	client := tests.New(t)
	for _, statement := range []string{
		"CREATE FUNCTION fail_asset_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'aset ditolak'; END $$",
		"CREATE TRIGGER fail_assets BEFORE INSERT ON assets FOR EACH ROW EXECUTE FUNCTION fail_asset_insert()",
	} {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	err := seederRun(client)
	if err == nil {
		t.Fatal("seeder must fail when an asset can't be created")
	}
	if msg := err.Error(); !strings.Contains(msg, "AST-0001") || !strings.Contains(msg, "aset ditolak") {
		t.Fatalf("error must name the failing step and its cause, got %q", msg)
	}
	seederAssertCounts(t, client, 0, 0, 0)
	client.AssertDatabaseCount("work_orders", 0)
	client.AssertDatabaseCount("maintenance_schedules", 0)
}
