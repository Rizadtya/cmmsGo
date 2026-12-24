package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func assetLogs(t *testing.T, ctx context.Context, id int64) []models.ActivityLog {
	t.Helper()

	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(actions.EntityAsset)).WhereEq("entity_id", id).
		OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func holdingAsset(before, applied models.AssetStatus) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) {
		w.AssetStatusBefore, w.AssetStatusApplied = &before, &applied
	}
}

func assetWithStatus(status models.AssetStatus) func(*factory.Faker, *models.Asset) {
	return func(_ *factory.Faker, a *models.Asset) { a.Status = status }
}

func TestTransitionWorkOrderStartHoldResumeComplete(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	wo := client.Create(factories.WorkOrder.State(factories.AssignedTo(tech)))
	ctx := client.ActingAs(&tech).Context()

	step := func(in actions.TransitionInput) {
		t.Helper()
		if err := actions.TransitionWorkOrder(ctx, &wo, in); err != nil {
			t.Fatalf("%s → %s: %v", in.ExpectedStatus, in.To, err)
		}
	}

	step(actions.TransitionInput{To: models.StatusInProgress, ExpectedStatus: models.StatusAssigned})
	if wo.StartedAt == nil {
		t.Fatal("start did not set started_at")
	}
	startedAt := *wo.StartedAt

	step(actions.TransitionInput{To: models.StatusOnHold, ExpectedStatus: models.StatusInProgress, Note: "  Tunggu suku cadang  "})
	step(actions.TransitionInput{To: models.StatusInProgress, ExpectedStatus: models.StatusOnHold})
	step(actions.TransitionInput{To: models.StatusCompleted, ExpectedStatus: models.StatusInProgress, ResolutionNotes: " Seal diganti. "})

	stored, err := model.Find[models.WorkOrder](ctx, wo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != models.StatusCompleted || stored.StartedAt == nil || !stored.StartedAt.Equal(startedAt) ||
		stored.CompletedAt == nil || stored.CompletedAt.Before(*stored.StartedAt) ||
		stored.ResolutionNotes == nil || *stored.ResolutionNotes != "Seal diganti." || stored.CancelledAt != nil {
		t.Errorf("stored = %+v, want completed with started_at kept and notes saved", stored)
	}

	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 4 {
		t.Fatalf("logs = %d, want 4", len(logs))
	}
	for _, l := range logs {
		if l.Action != string(actions.ActionStatusChanged) || l.UserID == nil || *l.UserID != tech.ID {
			t.Errorf("log = %+v, want status_changed by %d", l, tech.ID)
		}
	}
	if c := logs[0].Changes.V; len(c) != 1 || c["status"].Old != "assigned" || c["status"].New != "in_progress" {
		t.Errorf("start changes = %+v", c)
	}
	if c := logs[1].Changes.V; len(c) != 2 || c["note"].New != "Tunggu suku cadang" {
		t.Errorf("hold changes = %+v", c)
	}
	if c := logs[3].Changes.V; len(c) != 2 || c["resolution_notes"].Old != nil || c["resolution_notes"].New != "Seal diganti." {
		t.Errorf("complete changes = %+v", c)
	}

	broadcasts.AssertBroadcastedTimes[events.WorkOrderStatusUpdated](4)
	broadcasts.AssertBroadcasted(func(e events.WorkOrderStatusUpdated, _ broadcasttest.Broadcast) bool {
		return e.From == models.StatusInProgress && e.Status == models.StatusCompleted &&
			e.AssigneeID != nil && *e.AssigneeID == tech.ID
	})
}

func TestTransitionWorkOrderCancelSetsCancelledAt(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	own := client.Create(factories.WorkOrder)
	assigned := client.Create(factories.WorkOrderIn(models.StatusAssigned))
	requester, err := model.Find[models.User](client.ActingAs(&admin).Context(), own.RequesterID)
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.TransitionWorkOrder(client.ActingAs(&requester).Context(), &own,
		actions.TransitionInput{To: models.StatusCancelled, ExpectedStatus: models.StatusOpen}); err != nil {
		t.Fatal(err)
	}
	ctx := client.ActingAs(&admin).Context()
	if err := actions.TransitionWorkOrder(ctx, &assigned,
		actions.TransitionInput{To: models.StatusCancelled, ExpectedStatus: models.StatusAssigned, Note: "Duplikat"}); err != nil {
		t.Fatal(err)
	}

	for _, id := range []int64{own.ID, assigned.ID} {
		stored, err := model.Find[models.WorkOrder](ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Status != models.StatusCancelled || stored.CancelledAt == nil {
			t.Errorf("wo %d = %+v, want cancelled with cancelled_at", id, stored)
		}
	}
	if c := workOrderLogs(t, ctx, assigned.ID)[0].Changes.V; c["note"].New != "Duplikat" {
		t.Errorf("admin cancel changes = %+v, want note", c)
	}
	if c := workOrderLogs(t, ctx, own.ID)[0].Changes.V; len(c) != 1 {
		t.Errorf("requester cancel changes = %+v, want only status", c)
	}
}

func TestTransitionWorkOrderRejectionUnderLockLogsOnceAndChangesNothing(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	other := client.Create(factories.User.State(factories.AsTechnician))
	asset := client.Create(factories.Asset.State(assetWithStatus(models.AssetDown)))
	held := client.Create(factories.WorkOrder.State(factories.InStatus(models.StatusInProgress), factories.AssignedTo(tech),
		factories.Urgent, factories.WithAsset(asset), holdingAsset(models.AssetOperational, models.AssetDown)))
	done := client.Create(factories.WorkOrderIn(models.StatusCompleted))

	cases := []struct {
		name   string
		actor  models.User
		wo     models.WorkOrder
		in     actions.TransitionInput
		reason models.RejectReason
	}{
		{"terminal", admin, done, actions.TransitionInput{To: models.StatusCancelled, ExpectedStatus: models.StatusCompleted}, models.ReasonTerminalStatus},
		{"stale", tech, held, actions.TransitionInput{To: models.StatusOnHold, ExpectedStatus: models.StatusAssigned}, models.ReasonStaleStatus},
		{"invalid", tech, held, actions.TransitionInput{To: models.StatusInProgress, ExpectedStatus: models.StatusInProgress}, models.ReasonInvalidTransition},
		{"not assignee", other, held, actions.TransitionInput{To: models.StatusOnHold, ExpectedStatus: models.StatusInProgress}, models.ReasonNotAssignee},
		{"missing notes", tech, held, actions.TransitionInput{To: models.StatusCompleted, ExpectedStatus: models.StatusInProgress, ResolutionNotes: "   "}, models.ReasonMissingResolutionNotes},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := client.ActingAs(&c.actor).Context()
			before := len(workOrderLogs(t, ctx, c.wo.ID))
			wo := c.wo

			err := actions.TransitionWorkOrder(ctx, &wo, c.in)
			var rej *actions.RejectedError
			if !errors.As(err, &rej) || !rej.Logged || rej.Reason != c.reason {
				t.Fatalf("err = %v, want logged RejectedError %s", err, c.reason)
			}

			stored, err := model.Find[models.WorkOrder](ctx, c.wo.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != c.wo.Status || stored.CompletedAt != nil && c.wo.CompletedAt == nil ||
				(stored.AssetStatusApplied == nil) != (c.wo.AssetStatusApplied == nil) {
				t.Errorf("stored = %+v, want unchanged", stored)
			}

			logs := workOrderLogs(t, ctx, c.wo.ID)
			if len(logs) != before+1 {
				t.Fatalf("logs = %d, want %d", len(logs), before+1)
			}
			entry := logs[len(logs)-1]
			ch := entry.Changes.V
			if entry.Action != string(actions.ActionRejectedTransition) || entry.UserID == nil || *entry.UserID != c.actor.ID ||
				ch["operation"].New != "transition" || ch["reason"].New != string(c.reason) ||
				ch["status"].Old != string(c.wo.Status) || ch["status"].New != string(c.in.To) {
				t.Errorf("entry = %+v changes = %+v", entry, ch)
			}
		})
	}

	ctx := client.ActingAs(&admin).Context()
	stored, err := model.Find[models.Asset](ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != models.AssetDown || len(assetLogs(t, ctx, asset.ID)) != 0 {
		t.Errorf("asset = %s with %d logs, want down and untouched", stored.Status, len(assetLogs(t, ctx, asset.ID)))
	}
	broadcasts.AssertNothingBroadcasted()
}

func TestTransitionWorkOrderRestoresHeldAssetStatus(t *testing.T) {
	no := false
	cases := []struct {
		name       string
		to         models.WorkOrderStatus
		restore    *bool
		assetNow   models.AssetStatus
		wantAsset  models.AssetStatus
		wantKey    string
		wantChange models.FieldChange
	}{
		{"complete restores", models.StatusCompleted, nil, models.AssetDown, models.AssetOperational,
			"asset_status", models.FieldChange{Old: "down", New: "operational"}},
		{"cancel skipped by user", models.StatusCancelled, &no, models.AssetDown, models.AssetDown,
			"asset_restore", models.FieldChange{Old: nil, New: "skipped_by_user"}},
		{"changed elsewhere", models.StatusCompleted, nil, models.AssetMaintenance, models.AssetMaintenance,
			"asset_restore", models.FieldChange{Old: nil, New: "skipped_changed_elsewhere"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t)
			admin := client.Create(factories.User.State(factories.AsAdmin))
			asset := client.Create(factories.Asset.State(assetWithStatus(c.assetNow)))
			wo := client.Create(factories.WorkOrderIn(models.StatusInProgress).State(
				factories.Urgent, factories.WithAsset(asset), holdingAsset(models.AssetOperational, models.AssetDown)))
			ctx := client.ActingAs(&admin).Context()

			err := actions.TransitionWorkOrder(ctx, &wo, actions.TransitionInput{
				To: c.to, ExpectedStatus: models.StatusInProgress, ResolutionNotes: "Selesai.", RestoreAsset: c.restore,
			})
			if err != nil {
				t.Fatal(err)
			}

			stored, err := model.Find[models.WorkOrder](ctx, wo.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != c.to || stored.AssetStatusBefore != nil || stored.AssetStatusApplied != nil {
				t.Errorf("stored = %+v, want %s with asset hold cleared", stored, c.to)
			}

			storedAsset, err := model.Find[models.Asset](ctx, asset.ID)
			if err != nil {
				t.Fatal(err)
			}
			if storedAsset.Status != c.wantAsset {
				t.Errorf("asset status = %s, want %s", storedAsset.Status, c.wantAsset)
			}

			aLogs := assetLogs(t, ctx, asset.ID)
			if c.wantKey == "asset_status" {
				if len(aLogs) != 1 || aLogs[0].Action != string(actions.ActionUpdated) ||
					aLogs[0].UserID == nil || *aLogs[0].UserID != admin.ID ||
					aLogs[0].Changes.V["status"].New != string(c.wantAsset) {
					t.Errorf("asset logs = %+v, want one updated by %d", aLogs, admin.ID)
				}
			} else if len(aLogs) != 0 {
				t.Errorf("asset logs = %d, want 0", len(aLogs))
			}

			logs := workOrderLogs(t, ctx, wo.ID)
			if len(logs) != 1 || logs[0].Action != string(actions.ActionStatusChanged) {
				t.Fatalf("logs = %+v, want one status_changed", logs)
			}
			if got := logs[0].Changes.V[c.wantKey]; got != c.wantChange {
				t.Errorf("%s = %+v, want %+v", c.wantKey, got, c.wantChange)
			}
		})
	}
}
