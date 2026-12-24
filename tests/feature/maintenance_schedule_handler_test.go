package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	pmToday = "2026-06-10" // Wednesday; the clock is frozen at noon WIB

	pmChooseTarget   = "Pilih aset atau lokasi."
	pmAssetRetired   = "Aset sudah tidak digunakan."
	pmLocationDiffer = "Lokasi harus sama dengan lokasi aset."
	pmPickTechnician = "Pilih teknisi yang aktif."
	pmIntervalOnly   = "Interval hari hanya untuk frekuensi kustom."
	pmHasWorkOrders  = "Jadwal sudah menghasilkan work order. Nonaktifkan jadwal sebagai gantinya."
)

type pmWorld struct {
	client    *laraveltest.Client // the base client, frozen at pmToday
	admin     models.User
	tech      models.User
	otherTech models.User
	requester models.User
	location  models.Location
	asset     models.Asset
}

func newPMWorld(t *testing.T) *pmWorld {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 6, 10, 12, 0, 0, 0, generationZone))
	w := &pmWorld{client: client}
	w.admin = client.Create(factories.User.State(factories.AsAdmin))
	w.tech = client.Create(factories.User.State(factories.AsTechnician))
	w.otherTech = client.Create(factories.User.State(factories.AsTechnician))
	w.requester = client.Create(factories.User.State(factories.AsRequester))
	w.location = client.Create(factories.Location)
	w.asset = client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = w.location.ID, models.AssetOperational
	}))
	return w
}

// as acts as u and sends Inertia requests, so followed redirects answer with page JSON.
func (w *pmWorld) as(u models.User) *laraveltest.Client { return inertiaAs(w.client, &u) }

func (w *pmWorld) schedule(states ...func(*factory.Faker, *models.MaintenanceSchedule)) models.MaintenanceSchedule {
	return w.client.Create(factories.MaintenanceSchedule.State(states...))
}

func pmPath(id int64) string { return fmt.Sprintf("/maintenance-schedules/%d", id) }

func pmDate(t *testing.T, s string) date.Date {
	t.Helper()
	return ruleDate(t, s)
}

// form is a valid create form for a weekly schedule at the world's location.
// Values in over replace the defaults; an empty value removes the field.
func (w *pmWorld) form(over map[string]string) url.Values {
	form := url.Values{
		"title": {"Servis rutin"}, "priority": {"medium"}, "frequency": {"weekly"},
		"start_date": {"2026-01-05"}, "location_id": {fmt.Sprint(w.location.ID)},
	}
	for k, v := range over {
		if v == "" {
			form.Del(k)
		} else {
			form.Set(k, v)
		}
	}
	return form
}

func pmLogs(t *testing.T, ctx context.Context, id int64) []models.ActivityLog {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(actions.EntityMaintenanceSchedule)).WhereEq("entity_id", id).
		OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func pmLogCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	n, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(actions.EntityMaintenanceSchedule)).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func pmStored(t *testing.T, client *laraveltest.Client, id int64) models.MaintenanceSchedule {
	t.Helper()
	s, err := model.Query[models.MaintenanceSchedule]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func pmByTitle(t *testing.T, client *laraveltest.Client, title string) models.MaintenanceSchedule {
	t.Helper()
	s, err := model.Query[models.MaintenanceSchedule]().WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatalf("schedule %q: %v", title, err)
	}
	return s
}

func pmChangeKeys(log models.ActivityLog) []string {
	keys := make([]string, 0, len(log.Changes.V))
	for k := range log.Changes.V {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func pmToast(kind, message string) map[string]string { return locToast(kind, message) }

func TestMaintenanceScheduleStoreValidation(t *testing.T) {
	retired := func(w *pmWorld) models.Asset {
		return w.client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
			a.LocationID, a.Status = w.location.ID, models.AssetRetired
		}))
	}
	otherLocation := func(w *pmWorld) models.Location { return w.client.Create(factories.Location) }

	cases := []struct {
		name   string
		build  func(w *pmWorld) url.Values
		fields []string
		field  string // field whose message is checked, when set
		msg    string
	}{
		{"empty form", func(w *pmWorld) url.Values { return url.Values{} },
			[]string{"title", "priority", "frequency", "start_date"}, "", ""},
		{"several fields at once", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"title": "", "frequency": "custom", "priority": "bogus", "start_date": "bukan-tanggal"})
		}, []string{"title", "priority", "interval_days", "start_date"}, "", ""},
		{"custom without interval", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"frequency": "custom"})
		}, []string{"interval_days"}, "", ""},
		{"interval on weekly", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"interval_days": "7"})
		}, []string{"interval_days"}, "interval_days", pmIntervalOnly},
		{"interval on monthly", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"frequency": "monthly", "interval_days": "30"})
		}, []string{"interval_days"}, "interval_days", pmIntervalOnly},
		{"interval zero", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"frequency": "custom", "interval_days": "0"})
		}, []string{"interval_days"}, "", ""},
		{"interval 366", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"frequency": "custom", "interval_days": "366"})
		}, []string{"interval_days"}, "", ""},
		{"unknown frequency", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"frequency": "hourly"})
		}, []string{"frequency"}, "", ""},
		{"title too long", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"title": strings.Repeat("a", 141)})
		}, []string{"title"}, "", ""},
		{"no asset and no location", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"location_id": ""})
		}, []string{"location_id"}, "location_id", pmChooseTarget},
		{"retired asset", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"location_id": "", "asset_id": fmt.Sprint(retired(w).ID)})
		}, []string{"asset_id"}, "asset_id", pmAssetRetired},
		{"location differs from asset", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"asset_id": fmt.Sprint(w.asset.ID), "location_id": fmt.Sprint(otherLocation(w).ID)})
		}, []string{"location_id"}, "location_id", pmLocationDiffer},
		{"unknown asset", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"location_id": "", "asset_id": "999999"})
		}, []string{"asset_id"}, "", ""},
		{"unknown location", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"location_id": "999999"})
		}, []string{"location_id"}, "", ""},
		{"inactive technician", func(w *pmWorld) url.Values {
			off := w.client.Create(factories.User.State(factories.AsTechnician, factories.Inactive))
			return w.form(map[string]string{"assignee_id": fmt.Sprint(off.ID)})
		}, []string{"assignee_id"}, "assignee_id", pmPickTechnician},
		{"admin as assignee", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"assignee_id": fmt.Sprint(w.admin.ID)})
		}, []string{"assignee_id"}, "assignee_id", pmPickTechnician},
		{"requester as assignee", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"assignee_id": fmt.Sprint(w.requester.ID)})
		}, []string{"assignee_id"}, "assignee_id", pmPickTechnician},
		{"unknown assignee", func(w *pmWorld) url.Values {
			return w.form(map[string]string{"assignee_id": "999999"})
		}, []string{"assignee_id"}, "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newPMWorld(t)
			form := tc.build(w)
			res := w.as(w.admin).Post("/maintenance-schedules", form).AssertInvalid(tc.fields...)
			if tc.field != "" {
				res.AssertInvalidMessage(tc.field, tc.msg)
			}
			w.client.AssertDatabaseEmpty("maintenance_schedules")
			if n := pmLogCount(t, w.client); n != 0 {
				t.Fatalf("logs = %d, want 0", n)
			}
		})
	}
}

func TestMaintenanceScheduleUpdateValidationLeavesRowAndLogsUntouched(t *testing.T) {
	w := newPMWorld(t)
	s := w.schedule()
	w.as(w.admin).Put(pmPath(s.ID), w.form(map[string]string{"title": "", "frequency": "custom"})).
		AssertInvalid("title", "interval_days")
	w.as(w.admin).Put(pmPath(s.ID), w.form(map[string]string{"location_id": ""})).
		AssertInvalidMessage("location_id", pmChooseTarget)

	if got := pmStored(t, w.client, s.ID); got.Title != s.Title || got.Frequency != s.Frequency {
		t.Fatalf("row changed after failed update: %+v", got)
	}
	if n := pmLogCount(t, w.client); n != 0 {
		t.Fatalf("logs = %d, want 0", n)
	}
}

func TestMaintenanceScheduleStoreCreatesActiveScheduleForActor(t *testing.T) {
	const checklistText = "Periksa oli RAHASIA-CHECKLIST"

	cases := []struct {
		name  string
		over  map[string]string
		check func(*testing.T, models.MaintenanceSchedule)
		next  string
	}{
		{"past start weekly goes to the next Monday", nil, nil, "2026-06-15"},
		{"start today is kept", map[string]string{"start_date": pmToday}, nil, pmToday},
		{"future start is kept", map[string]string{"start_date": "2026-07-01", "frequency": "monthly"}, nil, "2026-07-01"},
		{"past start monthly", map[string]string{"frequency": "monthly"}, nil, "2026-07-05"},
		{"custom interval", map[string]string{"frequency": "custom", "interval_days": "365", "start_date": "2026-06-01"}, nil, "2027-06-01"},
		{"daily", map[string]string{"frequency": "daily"}, nil, pmToday},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newPMWorld(t)
			over := map[string]string{"title": "PM " + tc.name}
			for k, v := range tc.over {
				over[k] = v
			}
			over["created_by"], over["is_active"], over["next_due_at"] = fmt.Sprint(w.tech.ID), "false", "2030-01-01"

			w.as(w.admin).Post("/maintenance-schedules", w.form(over)).
				AssertRedirect(pmPath(pmByTitle(t, w.client, "PM "+tc.name).ID)).
				AssertFlash("toast", pmToast("success", "Jadwal PM berhasil dibuat."))

			s := pmByTitle(t, w.client, "PM "+tc.name)
			if s.CreatedBy != w.admin.ID || !s.IsActive || s.LastGeneratedAt != nil {
				t.Fatalf("created_by/is_active/last_generated_at taken from input: %+v", s)
			}
			if got := s.NextDueAt.Format(time.DateOnly); got != tc.next {
				t.Fatalf("next_due_at = %s, want %s", got, tc.next)
			}
			if s.LocationID != w.location.ID || s.Checklist != nil {
				t.Fatalf("location/checklist = %d/%v", s.LocationID, s.Checklist)
			}
			logs := pmLogs(t, w.client.Context(), s.ID)
			if len(logs) != 1 || logs[0].Action != "created" || logs[0].UserID == nil || *logs[0].UserID != w.admin.ID {
				t.Fatalf("logs = %+v", logs)
			}
		})
	}

	t.Run("asset derives the location and a checklist stays out of the log", func(t *testing.T) {
		w := newPMWorld(t)
		form := w.form(map[string]string{
			"location_id": "", "asset_id": fmt.Sprint(w.asset.ID), "assignee_id": fmt.Sprint(w.tech.ID),
			"checklist": "  " + checklistText + "\nLangkah dua  ", "priority": "high",
		})
		w.as(w.admin).Post("/maintenance-schedules", form).AssertRedirectContains("/maintenance-schedules/")

		s := pmByTitle(t, w.client, "Servis rutin")
		if s.LocationID != w.asset.LocationID || s.AssetID == nil || *s.AssetID != w.asset.ID ||
			s.AssigneeID == nil || *s.AssigneeID != w.tech.ID || s.Priority != models.PriorityHigh {
			t.Fatalf("stored = %+v", s)
		}
		if s.Checklist == nil || !strings.HasPrefix(*s.Checklist, checklistText) {
			t.Fatalf("checklist = %v", s.Checklist)
		}

		logs := pmLogs(t, w.client.Context(), s.ID)
		if len(logs) != 1 {
			t.Fatalf("logs = %d, want 1", len(logs))
		}
		raw, err := json.Marshal(logs[0].Changes.V)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "RAHASIA-CHECKLIST") {
			t.Fatalf("checklist text leaked into the log: %s", raw)
		}
		if got := logs[0].Changes.V["checklist"].New; got != true {
			t.Fatalf("checklist flag = %v, want true", got)
		}
		if got := logs[0].Changes.V["location_id"].New; got != float64(w.asset.LocationID) {
			t.Fatalf("location_id new = %v", got)
		}
	})

	t.Run("blank checklist is stored as NULL", func(t *testing.T) {
		w := newPMWorld(t)
		w.as(w.admin).Post("/maintenance-schedules", w.form(map[string]string{"checklist": " \n  "})).
			AssertRedirectContains("/maintenance-schedules/")
		if s := pmByTitle(t, w.client, "Servis rutin"); s.Checklist != nil {
			t.Fatalf("checklist = %q, want NULL", *s.Checklist)
		}
	})
}

func TestMaintenanceScheduleUpdateRecomputesNextDueOnlyWhenRecurrenceChanges(t *testing.T) {
	// The stored schedule is weekly from Monday 2026-01-05 and is stale on purpose.
	cases := []struct {
		name string
		over map[string]string
		next string // empty keeps the stored 2026-01-05
		keys []string
	}{
		{"frequency", map[string]string{"frequency": "monthly"}, "2026-07-05", []string{"frequency", "next_due_at"}},
		{"interval", map[string]string{"frequency": "custom", "interval_days": "10"}, "2026-06-14", []string{"frequency", "interval_days", "next_due_at"}},
		{"start_date", map[string]string{"start_date": "2026-06-20"}, "2026-06-20", []string{"next_due_at", "start_date"}},
		{"title only", map[string]string{"title": "Judul baru"}, "", []string{"title"}},
		{"priority only", map[string]string{"priority": "urgent"}, "", []string{"priority"}},
		{"checklist added", map[string]string{"checklist": "Langkah satu"}, "", []string{"checklist"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newPMWorld(t)
			s := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.LocationID = w.location.ID })

			over := map[string]string{"title": s.Title}
			for k, v := range tc.over {
				over[k] = v
			}
			w.as(w.admin).Put(pmPath(s.ID), w.form(over)).
				AssertRedirect(pmPath(s.ID)).
				AssertFlash("toast", pmToast("success", "Jadwal PM berhasil diperbarui."))

			got := pmStored(t, w.client, s.ID)
			want := tc.next
			if want == "" {
				want = "2026-01-05"
			}
			if got.NextDueAt.Format(time.DateOnly) != want {
				t.Fatalf("next_due_at = %s, want %s", got.NextDueAt.Format(time.DateOnly), want)
			}
			if !got.IsActive || got.CreatedBy != s.CreatedBy {
				t.Fatalf("is_active/created_by changed: %+v", got)
			}
			logs := pmLogs(t, w.client.Context(), s.ID)
			if len(logs) != 1 || logs[0].Action != "updated" || logs[0].UserID == nil || *logs[0].UserID != w.admin.ID {
				t.Fatalf("logs = %+v", logs)
			}
			if keys := pmChangeKeys(logs[0]); !slices.Equal(keys, tc.keys) {
				t.Fatalf("changed fields = %v, want %v", keys, tc.keys)
			}
		})
	}

	t.Run("no change writes no log", func(t *testing.T) {
		w := newPMWorld(t)
		s := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.LocationID = w.location.ID })

		w.as(w.admin).Put(pmPath(s.ID), w.form(map[string]string{"title": s.Title})).
			AssertRedirect(pmPath(s.ID)).
			AssertFlash("toast", pmToast("success", "Jadwal PM berhasil diperbarui."))

		if got := pmStored(t, w.client, s.ID); got.NextDueAt != s.NextDueAt || got.Title != s.Title {
			t.Fatalf("row changed: %+v", got)
		}
		if n := pmLogCount(t, w.client); n != 0 {
			t.Fatalf("logs = %d, want 0", n)
		}
	})

	t.Run("a stale schedule keeps its due date when only the assignee changes", func(t *testing.T) {
		w := newPMWorld(t)
		s := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.LocationID = w.location.ID })

		w.as(w.admin).Put(pmPath(s.ID), w.form(map[string]string{"title": s.Title, "assignee_id": fmt.Sprint(w.tech.ID)})).
			AssertRedirect(pmPath(s.ID))

		got := pmStored(t, w.client, s.ID)
		if got.AssigneeID == nil || *got.AssigneeID != w.tech.ID || got.NextDueAt != s.NextDueAt {
			t.Fatalf("stored = %+v", got)
		}
		logs := pmLogs(t, w.client.Context(), s.ID)
		if len(logs) != 1 || !slices.Equal(pmChangeKeys(logs[0]), []string{"assignee_id"}) {
			t.Fatalf("logs = %+v", logs)
		}
	})
}

func TestMaintenanceScheduleActivation(t *testing.T) {
	w := newPMWorld(t)
	admin := w.as(w.admin)
	s := w.schedule(factories.ScheduleInactive)
	target := pmPath(s.ID) + "/activation"

	// Inactive stays inactive: nothing is written.
	admin.Delete(target).AssertRedirect(pmPath(s.ID)).
		AssertFlash("toast", pmToast("success", "Jadwal PM dinonaktifkan."))
	if n := pmLogCount(t, w.client); n != 0 {
		t.Fatalf("logs after no-op deactivate = %d, want 0", n)
	}

	// Activating a schedule paused since January moves it to the next occurrence.
	admin.Post(target, nil).AssertRedirect(pmPath(s.ID)).
		AssertFlash("toast", pmToast("success", "Jadwal PM diaktifkan."))
	got := pmStored(t, w.client, s.ID)
	if !got.IsActive || got.NextDueAt.Format(time.DateOnly) != "2026-06-15" {
		t.Fatalf("after activate: active=%t next=%s", got.IsActive, got.NextDueAt.Format(time.DateOnly))
	}
	logs := pmLogs(t, w.client.Context(), s.ID)
	if len(logs) != 1 || logs[0].Action != "activated" || logs[0].UserID == nil || *logs[0].UserID != w.admin.ID {
		t.Fatalf("logs = %+v", logs)
	}
	if keys := pmChangeKeys(logs[0]); !slices.Equal(keys, []string{"is_active", "next_due_at"}) {
		t.Fatalf("activate changes = %v", keys)
	}

	// Already active: nothing is written.
	admin.Post(target, nil).AssertRedirect(pmPath(s.ID))
	if n := pmLogCount(t, w.client); n != 1 {
		t.Fatalf("logs after no-op activate = %d, want 1", n)
	}

	// Deactivating keeps next_due_at.
	admin.Delete(target).AssertRedirect(pmPath(s.ID)).
		AssertFlash("toast", pmToast("success", "Jadwal PM dinonaktifkan."))
	got = pmStored(t, w.client, s.ID)
	if got.IsActive || got.NextDueAt.Format(time.DateOnly) != "2026-06-15" {
		t.Fatalf("after deactivate: active=%t next=%s", got.IsActive, got.NextDueAt.Format(time.DateOnly))
	}
	logs = pmLogs(t, w.client.Context(), s.ID)
	if len(logs) != 2 || logs[1].Action != "deactivated" || !slices.Equal(pmChangeKeys(logs[1]), []string{"is_active"}) {
		t.Fatalf("logs = %+v", logs)
	}
}

func TestMaintenanceScheduleDestroy(t *testing.T) {
	t.Run("without work orders", func(t *testing.T) {
		w := newPMWorld(t)
		s := w.schedule()

		w.as(w.admin).Delete(pmPath(s.ID)).AssertRedirect("/maintenance-schedules").
			AssertFlash("toast", pmToast("success", "Jadwal PM dihapus."))

		w.client.AssertDatabaseMissing("maintenance_schedules", db.Values{"id": s.ID})
		logs := pmLogs(t, w.client.Context(), s.ID)
		if len(logs) != 1 || logs[0].Action != "deleted" || logs[0].UserID == nil || *logs[0].UserID != w.admin.ID {
			t.Fatalf("logs = %+v", logs)
		}
	})

	t.Run("with a work order", func(t *testing.T) {
		w := newPMWorld(t)
		s := w.schedule()
		w.client.Create(factories.WorkOrder.State(func(_ *factory.Faker, wo *models.WorkOrder) {
			wo.MaintenanceScheduleID = &s.ID
			wo.ScheduledFor = &date.Date{Year: 2026, Month: 1, Day: 5}
		}))

		w.as(w.admin).Delete(pmPath(s.ID)).AssertRedirect(pmPath(s.ID)).
			AssertFlash("toast", pmToast("error", pmHasWorkOrders))

		w.client.AssertDatabaseHas("maintenance_schedules", db.Values{"id": s.ID})
		if n := pmLogCount(t, w.client); n != 0 {
			t.Fatalf("logs = %d, want 0", n)
		}
	})
}

func TestMaintenanceScheduleIndexScopesPerRole(t *testing.T) {
	w := newPMWorld(t)
	own1 := w.schedule(factories.ScheduleAssignedTo(w.tech), factories.DueOn(pmDate(t, "2026-06-01")))
	own2 := w.schedule(factories.ScheduleAssignedTo(w.tech), factories.Monthly, factories.DueOn(pmDate(t, "2026-06-20")))
	other := w.schedule(factories.ScheduleAssignedTo(w.otherTech), factories.DueOn(pmDate(t, "2026-06-05")))
	unassigned := w.schedule(factories.DueOn(pmDate(t, "2026-06-30")))

	admin := inertiaVisit(w.client, &w.admin, "/maintenance-schedules").
		AssertInertia("PreventiveMaintenance/Index").
		AssertProp("schedules.total", 4).
		AssertProp("schedules.per_page", 15).
		AssertProp("technicians.0.id", w.tech.ID).
		AssertProp("options.frequencies.0", "daily")
	// Ordered by next_due_at, then id.
	for i, want := range []int64{own1.ID, other.ID, own2.ID, unassigned.ID} {
		admin.AssertProp(fmt.Sprintf("schedules.data.%d.id", i), want)
	}

	inertiaVisit(w.client, &w.admin, fmt.Sprintf("/maintenance-schedules?assigned_to=%d", w.tech.ID)).
		AssertProp("schedules.total", 2).AssertProp("filters.assigned_to", w.tech.ID)

	// A technician only sees their own schedules and cannot widen the filter.
	for _, path := range []string{
		"/maintenance-schedules",
		fmt.Sprintf("/maintenance-schedules?assigned_to=%d", w.otherTech.ID),
		"/maintenance-schedules?assigned_to=999999",
	} {
		inertiaVisit(w.client, &w.tech, path).
			AssertProp("schedules.total", 2).
			AssertProp("schedules.data.0.id", own1.ID).
			AssertProp("schedules.data.1.id", own2.ID).
			AssertProp("filters.assigned_to", 0).
			AssertPropMissing("technicians")
	}
	inertiaVisit(w.client, &w.otherTech, "/maintenance-schedules").
		AssertProp("schedules.total", 1).AssertProp("schedules.data.0.id", other.ID)

	// Schedules without a technician are only visible to Admin.
	for _, u := range []models.User{w.tech, w.otherTech} {
		if res := inertiaVisit(w.client, &u, "/maintenance-schedules"); strings.Contains(res.Body, unassigned.Title) {
			t.Fatalf("technician sees the unassigned schedule")
		}
	}

	w.as(w.requester).Get("/maintenance-schedules").AssertForbidden()
	w.client.Get("/maintenance-schedules").AssertRedirect("/login")
}

func TestMaintenanceScheduleIndexFiltersAndDueFlag(t *testing.T) {
	w := newPMWorld(t)
	due := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.Title = "Pompa air 100%" },
		factories.DueOn(pmDate(t, pmToday)))
	overdue := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.Title = "Genset" },
		factories.Monthly, factories.DueOn(pmDate(t, "2026-06-01")))
	future := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.Title = "Lift" },
		factories.Custom(14), factories.DueOn(pmDate(t, "2026-06-11")))
	paused := w.schedule(func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.Title = "Chiller" },
		factories.ScheduleInactive, factories.DueOn(pmDate(t, "2026-05-01")))

	total := func(query string) int {
		return inertiaVisit(w.client, &w.admin, "/maintenance-schedules"+query).Prop[int]("schedules.total")
	}
	cases := map[string]int{
		"":                                    4,
		"?status=active":                      3,
		"?status=inactive":                    1,
		"?status=bogus":                       4,
		"?frequency=weekly":                   2,
		"?frequency=monthly":                  1,
		"?frequency=custom":                   1,
		"?frequency=hourly":                   4,
		"?q=pompa":                            1,
		"?q=" + url.QueryEscape("100%"):       1,
		"?q=" + url.QueryEscape("%"):          1, // LIKE wildcards are plain text
		"?q=" + url.QueryEscape("_"):          0,
		"?q=xyz":                              0,
		"?q=" + url.QueryEscape("  genset  "): 1,
		"?status=active&frequency=weekly":     1,
		"?status=inactive&frequency=weekly":   1,
		"?status=inactive&frequency=monthly":  0,
		"?page=99":                            4,
		"?assigned_to=0&status=active&q=lift": 1,
	}
	for query, want := range cases {
		if got := total(query); got != want {
			t.Errorf("%s: total = %d, want %d", query, got, want)
		}
	}

	res := inertiaVisit(w.client, &w.admin, "/maintenance-schedules?status=bogus&frequency=hourly").
		AssertProp("filters.status", "").AssertProp("filters.frequency", "")
	flags := map[int64]bool{}
	for i := range 4 {
		flags[res.Prop[int64](fmt.Sprintf("schedules.data.%d.id", i))] = res.Prop[bool](fmt.Sprintf("schedules.data.%d.is_due", i))
	}
	want := map[int64]bool{due.ID: true, overdue.ID: true, future.ID: false, paused.ID: false}
	for id, flag := range want {
		if flags[id] != flag {
			t.Errorf("is_due of schedule %d = %t, want %t", id, flags[id], flag)
		}
	}
}

func TestMaintenanceScheduleShowScopesAccessAndProps(t *testing.T) {
	w := newPMWorld(t)
	asset := w.asset
	own := w.schedule(factories.ScheduleAssignedTo(w.tech), factories.ScheduleWithAsset(asset),
		func(_ *factory.Faker, s *models.MaintenanceSchedule) {
			c := "Cek oli\n\n  Cek filter  \n"
			s.Checklist = &c
		})
	other := w.schedule(factories.ScheduleAssignedTo(w.otherTech))
	unassigned := w.schedule()

	// Work orders of the schedule: one for each technician and one unassigned.
	link := func(id int64, d string) func(*factory.Faker, *models.WorkOrder) {
		return func(_ *factory.Faker, wo *models.WorkOrder) {
			wo.MaintenanceScheduleID = &id
			day := pmDate(t, d)
			wo.ScheduledFor = &day
		}
	}
	mine := w.client.Create(factories.WorkOrderIn(models.StatusAssigned).State(factories.AssignedTo(w.tech), link(own.ID, "2026-05-04")))
	theirs := w.client.Create(factories.WorkOrderIn(models.StatusAssigned).State(factories.AssignedTo(w.otherTech), link(own.ID, "2026-05-11")))
	open := w.client.Create(factories.WorkOrder.State(link(own.ID, "2026-05-18")))

	// Timeline: the newest entry has no user (written by the generator).
	ctx := w.client.Context()
	for _, entry := range []models.ActivityLog{
		{UserID: &w.admin.ID, Action: "created", EntityType: "maintenance_schedule", EntityID: own.ID},
		{Action: "generated", EntityType: "maintenance_schedule", EntityID: own.ID},
	} {
		if err := model.Create(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}

	admin := inertiaVisit(w.client, &w.admin, pmPath(own.ID)).
		AssertInertia("PreventiveMaintenance/Show").
		AssertProp("schedule.id", own.ID).
		AssertProp("schedule.asset.id", asset.ID).
		AssertProp("schedule.location.id", asset.LocationID).
		AssertProp("schedule.assignee.id", w.tech.ID).
		AssertProp("schedule.creator.id", own.CreatedBy).
		AssertProp("schedule.start_date", "2026-01-05").
		AssertProp("schedule.can.update", true).
		AssertProp("schedule.can.delete", true).
		AssertProp("schedule.can.toggle", true).
		AssertProp("schedule.checklist_items.0", "Cek oli").
		AssertProp("schedule.checklist_items.1", "Cek filter").
		AssertPropMissing("schedule.checklist_items.2").
		AssertDeferred("timeline")
	for _, wo := range []models.WorkOrder{mine, theirs, open} {
		if !strings.Contains(admin.Body, wo.TicketNumber) {
			t.Errorf("admin does not see work order %s", wo.TicketNumber)
		}
	}
	// Newest first, and the entry without a user has a nil user.
	loaded := admin.LoadDeferredProps().
		AssertProp("timeline.0.action", "generated").
		AssertProp("timeline.1.action", "created").
		AssertProp("timeline.1.user.id", w.admin.ID)
	if user := loaded.Prop[any]("timeline.0.user"); user != nil {
		t.Fatalf("timeline.0.user = %v, want nil", user)
	}

	tech := inertiaVisit(w.client, &w.tech, pmPath(own.ID)).
		AssertProp("schedule.id", own.ID).
		AssertProp("schedule.can.update", false).
		AssertProp("schedule.can.delete", false).
		AssertProp("schedule.can.toggle", false)
	if !strings.Contains(tech.Body, mine.TicketNumber) {
		t.Errorf("technician does not see their own work order")
	}
	for _, wo := range []models.WorkOrder{theirs, open} {
		if strings.Contains(tech.Body, wo.TicketNumber) {
			t.Errorf("technician sees work order %s of someone else", wo.TicketNumber)
		}
	}

	// Not visible: 404, whether the schedule belongs to someone else or to nobody.
	for _, s := range []models.MaintenanceSchedule{other, unassigned} {
		w.as(w.tech).Get(pmPath(s.ID)).AssertNotFound()
	}
	w.as(w.requester).Get(pmPath(own.ID)).AssertNotFound()
	w.as(w.requester).Get(pmPath(unassigned.ID)).AssertNotFound()
	w.as(w.admin).Get(pmPath(unassigned.ID)).AssertOK()
	w.as(w.admin).Get(pmPath(999999)).AssertNotFound()
	w.client.Get(pmPath(own.ID)).AssertRedirect("/login")
}

func TestMaintenanceScheduleTechnicianAndRequesterCannotWrite(t *testing.T) {
	w := newPMWorld(t)
	own := w.schedule(factories.ScheduleAssignedTo(w.tech))
	other := w.schedule(factories.ScheduleAssignedTo(w.otherTech))
	unassigned := w.schedule()
	titles := map[int64]string{own.ID: own.Title, other.ID: other.Title, unassigned.ID: unassigned.Title}
	before := pmLogCount(t, w.client)

	// Order of checks: not visible is 404, visible but not manageable is 403.
	cases := []struct {
		user models.User
		id   int64
		want int
	}{
		{w.tech, own.ID, 403},
		{w.tech, other.ID, 404},
		{w.tech, unassigned.ID, 404},
		{w.requester, own.ID, 404},
		{w.requester, unassigned.ID, 404},
	}
	for _, tc := range cases {
		c := w.as(tc.user)
		p := pmPath(tc.id)
		responses := map[string]int{
			"edit":       c.Get(p + "/edit").Status,
			"update":     c.Put(p, w.form(map[string]string{"title": "Dibajak"})).Status,
			"destroy":    c.Delete(p).Status,
			"activate":   c.Post(p+"/activation", nil).Status,
			"deactivate": c.Delete(p + "/activation").Status,
		}
		for name, status := range responses {
			if status != tc.want {
				t.Errorf("%s %s schedule %d: status %d, want %d", tc.user.Role, name, tc.id, status, tc.want)
			}
		}
	}

	// Create and store have no record, so they are 403 for every non-admin.
	for _, u := range []models.User{w.tech, w.requester} {
		w.as(u).Get("/maintenance-schedules/create").AssertForbidden()
		w.as(u).Post("/maintenance-schedules", w.form(map[string]string{"title": "Dibajak"})).AssertForbidden()
	}

	n, err := model.Query[models.MaintenanceSchedule]().Count(w.client.Context())
	if err != nil || n != 3 {
		t.Fatalf("schedules = %d, err = %v, want 3", n, err)
	}
	for id, title := range titles {
		got := pmStored(t, w.client, id)
		if got.Title != title || !got.IsActive {
			t.Fatalf("schedule %d changed: %+v", id, got)
		}
	}
	if after := pmLogCount(t, w.client); after != before {
		t.Fatalf("logs %d -> %d after rejected requests", before, after)
	}
}

func TestMaintenanceScheduleFormPagesAreAdminOnlyAndOfferOnlyUsableOptions(t *testing.T) {
	w := newPMWorld(t)
	retired := w.client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = w.location.ID, models.AssetRetired
	}))
	off := w.client.Create(factories.User.State(factories.AsTechnician, factories.Inactive))
	s := w.schedule()

	create := inertiaVisit(w.client, &w.admin, "/maintenance-schedules/create").
		AssertInertia("PreventiveMaintenance/Create").
		AssertProp("assets.0.id", w.asset.ID)
	edit := inertiaVisit(w.client, &w.admin, pmPath(s.ID)+"/edit").
		AssertInertia("PreventiveMaintenance/Edit").
		AssertProp("schedule.id", s.ID)
	for name, res := range map[string]string{"create": create.Body, "edit": edit.Body} {
		if strings.Contains(res, retired.AssetCode) {
			t.Errorf("%s offers the retired asset", name)
		}
		if strings.Contains(res, off.Email) {
			t.Errorf("%s offers the inactive technician", name)
		}
		for _, u := range []models.User{w.tech, w.otherTech} {
			if !strings.Contains(res, u.Name) {
				t.Errorf("%s misses technician %s", name, u.Name)
			}
		}
		if strings.Contains(res, w.requester.Name) {
			t.Errorf("%s offers a requester", name)
		}
	}
}

// Feature: cmms-sprint3-pm-reports, Property 8: tiap operasi bermakna menulis
// tepat satu log, operasi tanpa perubahan tidak menulis apa pun.
func TestMaintenanceSchedulePropertyOneLogPerMeaningfulOperation(t *testing.T) {
	w := newPMWorld(t)
	admin := w.as(w.admin)

	steps := []struct {
		name string
		do   func(id int64)
		want int // log delta
	}{
		{"invalid update", func(id int64) {
			admin.Put(pmPath(id), w.form(map[string]string{"title": ""})).AssertInvalid("title")
		}, 0},
		{"update title", func(id int64) {
			admin.Put(pmPath(id), w.form(map[string]string{"title": "B"})).AssertRedirect(pmPath(id))
		}, 1},
		{"repeat update", func(id int64) {
			admin.Put(pmPath(id), w.form(map[string]string{"title": "B"})).AssertRedirect(pmPath(id))
		}, 0},
		{"update recurrence", func(id int64) {
			admin.Put(pmPath(id), w.form(map[string]string{"title": "B", "frequency": "monthly"})).AssertRedirect(pmPath(id))
		}, 1},
		{"deactivate", func(id int64) { admin.Delete(pmPath(id) + "/activation").AssertRedirect(pmPath(id)) }, 1},
		{"deactivate again", func(id int64) { admin.Delete(pmPath(id) + "/activation").AssertRedirect(pmPath(id)) }, 0},
		{"activate", func(id int64) { admin.Post(pmPath(id)+"/activation", nil).AssertRedirect(pmPath(id)) }, 1},
		{"activate again", func(id int64) { admin.Post(pmPath(id)+"/activation", nil).AssertRedirect(pmPath(id)) }, 0},
		{"delete", func(id int64) { admin.Delete(pmPath(id)).AssertRedirect("/maintenance-schedules") }, 1},
	}

	admin.Post("/maintenance-schedules", w.form(map[string]string{"title": "A"})).AssertRedirectContains("/maintenance-schedules/")
	id := pmByTitle(t, w.client, "A").ID
	if n := pmLogCount(t, w.client); n != 1 {
		t.Fatalf("logs after create = %d, want 1", n)
	}
	for _, step := range steps {
		before := pmLogCount(t, w.client)
		step.do(id)
		if got := pmLogCount(t, w.client) - before; got != step.want {
			t.Fatalf("%s: log delta = %d, want %d", step.name, got, step.want)
		}
	}

	actionsSeen := []string{}
	for _, l := range pmLogs(t, w.client.Context(), id) {
		actionsSeen = append(actionsSeen, l.Action)
		if l.UserID == nil || *l.UserID != w.admin.ID {
			t.Fatalf("log %d user = %v, want %d", l.ID, l.UserID, w.admin.ID)
		}
	}
	want := []string{"created", "updated", "updated", "deactivated", "activated", "deleted"}
	if !slices.Equal(actionsSeen, want) {
		t.Fatalf("actions = %v, want %v", actionsSeen, want)
	}
}
