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
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func woPath(id int64) string { return fmt.Sprintf("/work-orders/%d", id) }

// inertiaAs sends requests as an Inertia client, so followed redirects to
// pages missing from the Vite manifest still answer with page JSON.
func inertiaAs(client *laraveltest.Client, user *models.User) *laraveltest.Client {
	visit := client.ActingAs(user).WithHeader("X-Inertia", "true")
	version := visit.Get("/work-orders").Header.Get("X-Inertia-Version")
	return visit.WithHeader("X-Inertia-Version", version)
}

func TestWorkOrderShowScopesPropsPerRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	otherTech := client.Create(factories.User.State(factories.AsTechnician))
	stranger := client.Create(factories.User.State(factories.AsRequester))
	location := client.Create(factories.Location)
	asset := client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.LocationID, a.Status = location.ID, models.AssetOperational
	}))
	wo := client.Create(factories.WorkOrderIn(models.StatusInProgress).State(
		factories.AssignedTo(tech), factories.WithAsset(asset), factories.Urgent,
		func(_ *factory.Faker, w *models.WorkOrder) { w.RequesterID = requester.ID },
	))

	ctx := client.Context()
	for _, entry := range []models.ActivityLog{
		{UserID: &tech.ID, Action: "status_changed", EntityType: "work_order", EntityID: wo.ID},
		{UserID: &requester.ID, Action: "rejected_transition", EntityType: "work_order", EntityID: wo.ID},
	} {
		if err := model.Create(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}
	att := models.WorkOrderAttachment{
		WorkOrderID: wo.ID, Kind: models.AttachmentProblem, Path: "work-orders/hidden-disk-name.jpg",
		OriginalName: "pompa.jpg", Mime: "image/jpeg", SizeBytes: 100, UploadedBy: requester.ID,
	}
	if err := model.Create(ctx, &att); err != nil {
		t.Fatal(err)
	}

	for _, u := range []models.User{otherTech, stranger, admin} {
		path := woPath(wo.ID)
		if u.ID == admin.ID {
			path = woPath(999999)
		}
		inertiaVisit(client, &u, path).AssertNotFound()
	}

	res := inertiaVisit(client, &admin, woPath(wo.ID)).
		AssertInertia("WorkOrders/Show").
		AssertProp("work_order.id", wo.ID).
		AssertProp("work_order.requester.id", requester.ID).
		AssertProp("work_order.assignee_active", true).
		AssertProp("work_order.location_path.0.id", location.ID).
		AssertProp("work_order.asset_status", "operational").
		AssertProp("work_order.attachments.0.id", att.ID).
		AssertProp("work_order.attachments.0.can_delete", true).
		AssertProp("work_order.can.update", true).
		AssertProp("work_order.can.assign", true).
		AssertProp("work_order.can.complete", true).
		AssertProp("work_order.can.cancel", true).
		AssertProp("work_order.can.change_asset_status", true).
		AssertProp("work_order.can.start", false).
		AssertProp("work_order.can.hold", false).
		AssertProp("technicians.0.id", tech.ID).
		AssertDeferred("timeline")
	if hold := res.Prop[any]("work_order.asset_hold"); hold != nil {
		t.Fatalf("asset_hold = %v, want null", hold)
	}
	link := res.Prop[string]("work_order.attachments.0.url")
	if !strings.HasSuffix(link, fmt.Sprintf("/work-orders/%d/attachments/%d", wo.ID, att.ID)) {
		t.Fatalf("attachment url = %q", link)
	}
	if strings.Contains(res.Body, "hidden-disk-name") || strings.Contains(res.Body, "asset_status_before") {
		t.Fatalf("detail leaks storage path or raw hold columns: %s", res.Body)
	}
	channel := fmt.Sprintf(`"name":"work-orders.%d"`, wo.ID)
	if !strings.Contains(res.Body, `"liveProps"`) || !strings.Contains(res.Body, channel) {
		t.Fatalf("expected live props on %s, got %s", channel, res.Body)
	}
	inertiaVisit(client, &admin, woPath(wo.ID)).LoadDeferredProps().
		AssertProp("timeline.0.action", "rejected_transition").
		AssertProp("timeline.0.user.name", requester.Name).
		AssertProp("timeline.1.action", "status_changed")

	techPage := inertiaVisit(client, &tech, woPath(wo.ID)).
		AssertProp("work_order.can.hold", true).
		AssertProp("work_order.can.complete", true).
		AssertProp("work_order.can.change_asset_status", true).
		AssertProp("work_order.can.add_completion_photo", true).
		AssertProp("work_order.can.update", false).
		AssertProp("work_order.can.assign", false).
		AssertProp("work_order.can.cancel", false).
		AssertProp("work_order.attachments.0.can_delete", false).
		AssertPropMissing("work_order.assignee_active").
		AssertPropMissing("technicians")
	inertiaVisit(client, &tech, woPath(wo.ID)).LoadDeferredProps().
		AssertProp("timeline.0.action", "status_changed").
		AssertPropMissing("timeline.1")

	inertiaVisit(client, &requester, woPath(wo.ID)).
		AssertProp("work_order.can.cancel", false).
		AssertProp("work_order.can.hold", false).
		AssertProp("work_order.can.change_asset_status", false).
		AssertProp("work_order.can.add_problem_photo", false).
		AssertPropMissing("work_order.assignee_active").
		AssertPropMissing("technicians")

	// Loading the page never writes to the audit log.
	client.AssertDatabaseCount("activity_logs", 2)

	// After a reassign the old technician's live reload answers 404.
	wo.AssignedTo = &otherTech.ID
	if err := model.Save(ctx, &wo); err != nil {
		t.Fatal(err)
	}
	techPage.ReloadOnly("work_order").AssertNotFound()
	inertiaVisit(client, &otherTech, woPath(wo.ID)).AssertProp("work_order.id", wo.ID)
}

func TestWorkOrderShowReportsAssetHoldAndInactiveAssignee(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician, func(_ *factory.Faker, u *models.User) {
		u.IsActive = false
	}))
	asset := client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.Status = models.AssetDown
	}))
	wo := client.Create(factories.WorkOrderIn(models.StatusInProgress).State(
		factories.AssignedTo(tech), factories.WithAsset(asset), factories.Urgent,
		func(_ *factory.Faker, w *models.WorkOrder) {
			w.AssetStatusBefore, w.AssetStatusApplied = new(models.AssetOperational), new(models.AssetDown)
		},
	))

	inertiaVisit(client, &admin, woPath(wo.ID)).
		AssertProp("work_order.asset_hold.before", "operational").
		AssertProp("work_order.asset_hold.applied", "down").
		AssertProp("work_order.assignee_active", false).
		AssertProp("work_order.can.change_asset_status", false).
		AssertPropMissing("technicians.0")
}

func TestWorkOrderUpdatePlanning(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	wo := client.Create(factories.WorkOrder.State(factories.AssignedTo(tech), func(_ *factory.Faker, w *models.WorkOrder) {
		w.RequesterID = requester.ID
	}))
	done := client.Create(factories.WorkOrderIn(models.StatusCompleted))

	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	today := date.TodayIn(client.Context(), jakarta)
	form := func(priority, due, expected string) url.Values {
		return url.Values{"priority": {priority}, "due_date": {due}, "expected_status": {expected}}
	}

	client.ActingAs(&tech).Put(woPath(wo.ID), form("urgent", "", "assigned")).AssertForbidden()
	client.ActingAs(&requester).Put(woPath(wo.ID), form("urgent", "", "assigned")).AssertForbidden()
	client.ActingAs(&admin).Put(woPath(done.ID), form("urgent", "", "completed")).AssertForbidden()
	client.ActingAs(&admin).Put(woPath(wo.ID), url.Values{}).AssertInvalid("priority", "expected_status")
	client.ActingAs(&admin).Put(woPath(wo.ID), form("high", "2000-01-01", "assigned")).
		AssertInvalidMessage("due_date", "Tenggat tidak boleh di masa lalu.")
	client.ActingAs(&admin).Put(woPath(wo.ID), form("high", "", "in_progress")).
		AssertInvalidMessage("status", "Status work order sudah berubah. Muat ulang halaman.")

	// Saving the current values changes nothing and logs nothing.
	inertiaAs(client, &admin).Put(woPath(wo.ID), form("medium", "", "assigned")).AssertRedirect(woPath(wo.ID))
	client.AssertDatabaseCount("activity_logs", 0)

	inertiaAs(client, &admin).Patch(woPath(wo.ID), form("urgent", today.String(), "assigned")).
		AssertRedirect(woPath(wo.ID)).
		AssertFlash("toast", locToast("success", "Perencanaan work order disimpan."))
	client.AssertDatabaseCount("activity_logs", 1).
		AssertDatabaseHas("work_orders", map[string]any{"id": wo.ID, "priority": "urgent"}).
		AssertDatabaseHas("activity_logs", map[string]any{
			"user_id": admin.ID, "action": "updated", "entity_type": "work_order", "entity_id": wo.ID,
		})

	// An overdue deadline left untouched does not block a priority change.
	yesterday := today.AddDays(-1)
	overdue := client.Create(factories.WorkOrder.State(func(_ *factory.Faker, w *models.WorkOrder) {
		w.Priority, w.DueDate = models.PriorityMedium, new(yesterday)
	}))
	status := string(overdue.Status)
	inertiaAs(client, &admin).Put(woPath(overdue.ID), form("high", yesterday.String(), status)).
		AssertRedirect(woPath(overdue.ID)).
		AssertFlash("toast", locToast("success", "Perencanaan work order disimpan."))
	logs := workOrderLogs(t, client.Context(), overdue.ID)
	if len(logs) != 1 || logs[0].Action != "updated" {
		t.Fatalf("logs = %+v, want one updated", logs)
	}
	if changes := logs[0].Changes.V; len(changes) != 1 || changes["priority"].New != "high" {
		t.Fatalf("changes = %+v, want only priority", changes)
	}

	client.ActingAs(&admin).Put(woPath(overdue.ID), form("high", today.AddDays(-2).String(), status)).
		AssertInvalidMessage("due_date", "Tenggat tidak boleh di masa lalu.")
	client.AssertDatabaseCount("activity_logs", 2).
		AssertDatabaseHas("work_orders", map[string]any{"id": overdue.ID, "due_date": yesterday.String()})

	inertiaAs(client, &admin).Put(woPath(overdue.ID), form("high", "", status)).AssertRedirect(woPath(overdue.ID))
	client.AssertDatabaseCount("activity_logs", 3).
		AssertDatabaseHas("work_orders", map[string]any{"id": overdue.ID, "due_date": nil})
}

func TestWorkOrderStoreRedirectsToNewTicket(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	location := client.Create(factories.Location)

	res := inertiaAs(client, &admin).Post("/work-orders", url.Values{
		"title": {"Pintu macet"}, "description": {"Engsel patah."}, "priority": {"low"},
		"location_id": {fmt.Sprint(location.ID)}, "ticket_number": {"WO-000000-0001"},
	})

	wo, err := model.Query[models.WorkOrder]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(woPath(wo.ID)).
		AssertFlash("toast", locToast("success", fmt.Sprintf("Laporan %s berhasil dibuat.", wo.TicketNumber)))
	if wo.TicketNumber == "WO-000000-0001" || wo.RequesterID != admin.ID || wo.Status != models.StatusOpen {
		t.Fatalf("unexpected stored work order: %+v", wo)
	}
	client.AssertDatabaseCount("work_orders", 1)
}
