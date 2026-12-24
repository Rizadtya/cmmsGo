package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkOrderTransitionsHTTP(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	otherTech := client.Create(factories.User.State(factories.AsTechnician))
	requester := client.Create(factories.User.State(factories.AsRequester))
	ownedBy := func(_ *factory.Faker, w *models.WorkOrder) { w.RequesterID = requester.ID }
	assigned := client.Create(factories.WorkOrder.State(factories.AssignedTo(tech), ownedBy))
	working := client.Create(factories.WorkOrderIn(models.StatusInProgress).State(factories.AssignedTo(tech), ownedBy))
	path := func(id int64) string { return woPath(id) + "/transitions" }
	form := func(to, expected string) url.Values {
		return url.Values{"to": {to}, "expected_status": {expected}}
	}
	logs := func(id int64) []models.ActivityLog { return workOrderLogs(t, client.Context(), id) }
	rejection := func(id int64, before int, reason models.RejectReason) {
		t.Helper()
		got := logs(id)
		if len(got) != before+1 {
			t.Fatalf("logs = %+v, want exactly one new entry", got[before:])
		}
		if e := got[before]; e.Action != "rejected_transition" || e.Changes.V["reason"].New != string(reason) {
			t.Fatalf("entry = %+v, want rejected_transition %s", e, reason)
		}
	}

	t.Run("start", func(t *testing.T) {
		inertiaAs(client, &tech).Post(path(assigned.ID), form("in_progress", "assigned")).
			AssertRedirect(woPath(assigned.ID)).
			AssertFlash("toast", locToast("success", "Work order sedang dikerjakan."))
		client.AssertDatabaseHas("work_orders", map[string]any{"id": assigned.ID, "status": "in_progress"})
		got := logs(assigned.ID)
		if len(got) != 1 || got[0].Action != "status_changed" || got[0].UserID == nil || *got[0].UserID != tech.ID {
			t.Fatalf("logs = %+v, want one status_changed by the technician", got)
		}
	})

	t.Run("complete without resolution notes", func(t *testing.T) {
		before := len(logs(working.ID))
		inertiaAs(client, &tech).Post(path(working.ID), form("completed", "in_progress")).
			AssertInvalid("resolution_notes")
		rejection(working.ID, before, models.ReasonMissingResolutionNotes)
	})

	t.Run("stale expected status", func(t *testing.T) {
		before := len(logs(working.ID))
		inertiaAs(client, &tech).Post(path(working.ID), form("on_hold", "assigned")).AssertInvalid("status")
		rejection(working.ID, before, models.ReasonStaleStatus)
	})

	t.Run("requester holds", func(t *testing.T) {
		before := len(logs(working.ID))
		client.ActingAs(&requester).Post(path(working.ID), form("on_hold", "in_progress")).AssertForbidden()
		rejection(working.ID, before, models.ReasonRoleNotAllowed)
	})

	t.Run("other technician", func(t *testing.T) {
		before := len(logs(working.ID))
		client.ActingAs(&otherTech).Post(path(working.ID), form("on_hold", "in_progress")).AssertNotFound()
		if got := logs(working.ID); len(got) != before {
			t.Fatalf("logs = %+v, want none for an invisible work order", got[before:])
		}
	})

	t.Run("validation", func(t *testing.T) {
		before := len(logs(working.ID))
		inertiaAs(client, &tech).Post(path(working.ID), form("", "in_progress")).AssertInvalid("to")
		if got := logs(working.ID); len(got) != before {
			t.Fatalf("logs = %+v, want none for invalid input", got[before:])
		}
	})

	client.AssertDatabaseHas("work_orders", map[string]any{"id": working.ID, "status": "in_progress"})
}

func TestWorkOrderAssignmentHTTP(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	open := client.Create(factories.WorkOrder)
	assigned := client.Create(factories.WorkOrder.State(factories.AssignedTo(tech)))
	path := func(id int64) string { return woPath(id) + "/assignment" }
	form := func(techID int64, expected string) url.Values {
		return url.Values{"assigned_to": {fmt.Sprint(techID)}, "expected_status": {expected}}
	}

	t.Run("admin assigns", func(t *testing.T) {
		inertiaAs(client, &admin).Post(path(open.ID), form(tech.ID, "open")).
			AssertRedirect(woPath(open.ID)).
			AssertFlash("toast", locToast("success", "Teknisi ditugaskan."))
		client.AssertDatabaseHas("work_orders", map[string]any{
			"id": open.ID, "status": "assigned", "assigned_to": tech.ID,
		})
		for _, e := range workOrderLogs(t, client.Context(), open.ID) {
			if e.Action == "rejected_transition" {
				t.Fatalf("unexpected rejection on success: %+v", e)
			}
		}
	})

	t.Run("unknown technician", func(t *testing.T) {
		inertiaAs(client, &admin).Post(path(assigned.ID), form(999999, "assigned")).AssertInvalid("assigned_to")
		got := workOrderLogs(t, client.Context(), assigned.ID)
		if len(got) != 1 || got[0].Action != "rejected_transition" ||
			got[0].Changes.V["reason"].New != string(models.ReasonTechnicianInvalid) {
			t.Fatalf("logs = %+v, want one technician_invalid rejection", got)
		}
		if _, ok := got[0].Changes.V["assigned_to"]; !ok {
			t.Fatalf("changes = %+v, want assigned_to", got[0].Changes.V)
		}
	})

	t.Run("technician assigns", func(t *testing.T) {
		before := len(workOrderLogs(t, client.Context(), assigned.ID))
		client.ActingAs(&tech).Post(path(assigned.ID), form(tech.ID, "assigned")).AssertForbidden()
		got := workOrderLogs(t, client.Context(), assigned.ID)
		if len(got) != before+1 || got[before].Action != "rejected_transition" ||
			got[before].Changes.V["reason"].New != string(models.ReasonRoleNotAllowed) {
			t.Fatalf("logs = %+v, want one role_not_allowed rejection", got[before:])
		}
	})

	client.AssertDatabaseHas("work_orders", map[string]any{"id": assigned.ID, "assigned_to": tech.ID})
}

func TestWorkOrderAssetStatusHTTP(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	other := client.Create(factories.User.State(factories.AsTechnician))
	asset := client.Create(factories.Asset.State(assetWithStatus(models.AssetOperational)))
	emergency := client.Create(emergencyOn(asset, tech))
	calm := client.Create(factories.Asset.State(assetWithStatus(models.AssetOperational)))
	notUrgent := client.Create(factories.WorkOrderIn(models.StatusInProgress).State(
		factories.AssignedTo(tech), factories.WithAsset(calm)))
	shared := client.Create(factories.Asset.State(assetWithStatus(models.AssetDown)))
	client.Create(emergencyOn(shared, other).State(holdingAsset(models.AssetOperational, models.AssetDown)))
	second := client.Create(emergencyOn(shared, tech))
	path := func(id int64) string { return woPath(id) + "/asset-status" }
	form := func(choice string) url.Values {
		return url.Values{"asset_status": {choice}, "expected_status": {"in_progress"}}
	}

	t.Run("emergency", func(t *testing.T) {
		inertiaAs(client, &tech).Post(path(emergency.ID), form("down")).
			AssertRedirect(woPath(emergency.ID)).
			AssertFlash("toast", locToast("success", "Status aset diubah menjadi Rusak."))
		client.AssertDatabaseHas("assets", map[string]any{"id": asset.ID, "status": "down"})
		stored, err := model.Find[models.WorkOrder](client.Context(), emergency.ID)
		if err != nil {
			t.Fatal(err)
		}
		if hold(stored) != "operational→down" {
			t.Fatalf("hold = %s, want operational→down", hold(stored))
		}
		if got := assetLogs(t, client.Context(), asset.ID); len(got) != 1 {
			t.Fatalf("asset logs = %+v, want one", got)
		}
	})

	t.Run("not urgent", func(t *testing.T) {
		inertiaAs(client, &tech).Post(path(notUrgent.ID), form("down")).AssertInvalid("asset_status")
		got := workOrderLogs(t, client.Context(), notUrgent.ID)
		if len(got) != 1 || got[0].Action != "rejected_transition" ||
			got[0].Changes.V["reason"].New != string(models.ReasonAssetNotEligible) {
			t.Fatalf("logs = %+v, want one asset_not_eligible rejection", got)
		}
		if _, ok := got[0].Changes.V["asset_status"]; !ok {
			t.Fatalf("changes = %+v, want asset_status", got[0].Changes.V)
		}
		client.AssertDatabaseHas("assets", map[string]any{"id": calm.ID, "status": "operational"})
	})

	// The policy cannot see other holds; the action rejects under lock and
	// logs itself, so the handler must not log a second time.
	t.Run("held by another work order", func(t *testing.T) {
		inertiaAs(client, &tech).Post(path(second.ID), form("maintenance")).AssertInvalid("asset_status")
		got := workOrderLogs(t, client.Context(), second.ID)
		if len(got) != 1 || got[0].Action != "rejected_transition" ||
			got[0].Changes.V["reason"].New != string(models.ReasonAssetHeldByOther) {
			t.Fatalf("logs = %+v, want one asset_held_by_other rejection", got)
		}
	})

	t.Run("retired is not a choice", func(t *testing.T) {
		before := len(workOrderLogs(t, client.Context(), notUrgent.ID))
		inertiaAs(client, &tech).Post(path(notUrgent.ID), form("retired")).AssertInvalid("asset_status")
		if got := workOrderLogs(t, client.Context(), notUrgent.ID); len(got) != before {
			t.Fatalf("logs = %+v, want none for invalid input", got[before:])
		}
	})
}
