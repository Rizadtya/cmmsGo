package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// inertiaVisit loads path as an Inertia client visit, which answers with the
// page JSON instead of the HTML shell, so it does not depend on the pages
// being in the built Vite manifest.
func inertiaVisit(client *laraveltest.Client, user *models.User, path string) *webtest.Response {
	visit := client.ActingAs(user).WithHeader("X-Inertia", "true")
	version := visit.Get(path).Header.Get("X-Inertia-Version")
	return visit.WithHeader("X-Inertia-Version", version).Get(path)
}

func TestWorkOrderIndexScopesRowsPerRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	location := client.Create(factories.Location)
	asset := client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.AssetCode, a.Name, a.LocationID = "PMP_9", "Pompa Air", location.ID
	}))

	own := client.Create(factories.WorkOrder.State(func(_ *factory.Faker, w *models.WorkOrder) {
		w.RequesterID = requester.ID
	}, factories.WithAsset(asset), factories.AssignedTo(tech)))
	client.Create(factories.WorkOrder)
	client.Create(factories.WorkOrderIn(models.StatusCompleted))

	res := inertiaVisit(client, &admin, "/work-orders").
		AssertInertia("WorkOrders/Index").
		AssertProp("work_orders.total", 3).
		AssertProp("work_orders.per_page", 15).
		AssertProp("technicians.0.id", tech.ID).
		AssertDeferred("status_counts")
	if !strings.Contains(res.Body, `"liveProps"`) || !strings.Contains(res.Body, `"name":"work-orders"`) {
		t.Fatalf("expected work_orders to listen on the admin channel, got %s", res.Body)
	}

	for _, u := range []models.User{requester, tech} {
		res := inertiaVisit(client, &u, "/work-orders?assigned_to=999999").
			AssertProp("work_orders.total", 1).
			AssertProp("work_orders.data.0.id", own.ID).
			AssertProp("work_orders.data.0.asset.asset_code", "PMP_9").
			AssertProp("work_orders.data.0.assignee.id", tech.ID).
			AssertProp("filters.assigned_to", 0).
			AssertPropMissing("technicians")
		channel := fmt.Sprintf(`"name":"users.%d.work-orders"`, u.ID)
		if !strings.Contains(res.Body, channel) || strings.Contains(res.Body, `"name":"work-orders"`) {
			t.Fatalf("expected %s to listen only on %s, got %s", u.Role, channel, res.Body)
		}

		inertiaVisit(client, &u, "/work-orders?status=open").LoadDeferredProps().
			AssertProp("status_counts.assigned", 1).
			AssertProp("status_counts.open", 0).
			AssertProp("status_counts.completed", 0)
	}

	total := func(path string) int {
		return inertiaVisit(client, &admin, path).Prop[int]("work_orders.total")
	}
	cases := map[string]int{
		"/work-orders?q=" + url.QueryEscape("pmp_"):       1, // LIKE wildcards are plain text
		"/work-orders?q=" + url.QueryEscape("%"):          0,
		"/work-orders?q=pompa":                            1,
		"/work-orders?q=" + own.TicketNumber:              1,
		"/work-orders?status=completed":                   1,
		"/work-orders?status=bogus&priority=x":            3,
		"/work-orders?assigned_to=" + fmt.Sprint(tech.ID): 1,
	}
	for path, want := range cases {
		if got := total(path); got != want {
			t.Errorf("%s: total = %d, want %d", path, got, want)
		}
	}
	inertiaVisit(client, &admin, "/work-orders?page=99").AssertProp("work_orders.current_page", 1)
}

func TestWorkOrderIndexDateRangeAndOverdueUseJakartaDays(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	today := date.TodayIn(client.Context(), jakarta)

	client.Create(factories.WorkOrder.State(func(_ *factory.Faker, w *models.WorkOrder) {
		w.DueDate = new(today)
	}))
	client.Create(factories.WorkOrder.State(func(_ *factory.Faker, w *models.WorkOrder) {
		w.DueDate = new(today.AddDays(-1))
	}))

	res := inertiaVisit(client, &admin, "/work-orders").AssertProp("work_orders.total", 2)
	overdue := 0
	for i := range 2 {
		if res.Prop[bool](fmt.Sprintf("work_orders.data.%d.is_overdue", i)) {
			overdue++
		}
	}
	if overdue != 1 {
		t.Fatalf("expected exactly one overdue row, got %d", overdue)
	}

	// A reversed range is swapped, so it still covers today.
	from, to := today.AddDays(-1).String(), today.AddDays(1).String()
	inertiaVisit(client, &admin, "/work-orders?created_from="+to+"&created_to="+from).
		AssertProp("work_orders.total", 2).
		AssertProp("filters.created_from", from)
	inertiaVisit(client, &admin, "/work-orders?created_from="+to).AssertProp("work_orders.total", 0)
	inertiaVisit(client, &admin, "/work-orders?created_to=2000-01-01").AssertProp("work_orders.total", 0)
	inertiaVisit(client, &admin, "/work-orders?created_to=2026-02-30").AssertProp("work_orders.total", 2)
}

func TestWorkOrderCreatePageAndStoreRules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	location := client.Create(factories.Location)
	other := client.Create(factories.Location)
	asset := client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = location.ID, models.AssetOperational
	}))
	retired := client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = location.ID, models.AssetRetired
	}))

	inertiaVisit(client, &admin, "/work-orders/create").
		AssertInertia("WorkOrders/Create").
		AssertProp("assets.0.id", asset.ID).
		AssertPropMissing("assets.1").
		AssertProp("can_choose_type", true)
	inertiaVisit(client, &requester, "/work-orders/create").AssertProp("can_choose_type", false)
	inertiaVisit(client, &tech, "/work-orders/create").AssertForbidden()

	form := func(extra map[string]string) url.Values {
		v := url.Values{"title": {"Pompa bocor"}, "description": {"Air menetes."}, "priority": {"high"}}
		for k, val := range extra {
			v.Set(k, val)
		}
		return v
	}
	id := func(n int64) string { return fmt.Sprint(n) }

	client.ActingAs(&tech).Post("/work-orders", form(map[string]string{"location_id": id(location.ID)})).AssertForbidden()
	client.ActingAs(&admin).Post("/work-orders", url.Values{}).AssertInvalid("title", "description", "priority")
	client.ActingAs(&admin).Post("/work-orders", form(nil)).
		AssertInvalidMessage("location_id", "Pilih aset atau lokasi.")
	client.ActingAs(&admin).Post("/work-orders", form(map[string]string{"asset_id": id(retired.ID)})).
		AssertInvalidMessage("asset_id", "Aset sudah tidak digunakan.")
	client.ActingAs(&admin).Post("/work-orders", form(map[string]string{
		"asset_id": id(asset.ID), "location_id": id(other.ID),
	})).AssertInvalidMessage("location_id", "Lokasi harus sama dengan lokasi aset.")
	client.ActingAs(&admin).Post("/work-orders", form(map[string]string{
		"location_id": id(location.ID), "due_date": "2000-01-01",
	})).AssertInvalidMessage("due_date", "Tenggat tidak boleh di masa lalu.")

	client.AssertDatabaseCount("work_orders", 0).AssertDatabaseCount("work_order_counters", 0)
}
