package feature_test

import (
	"errors"
	"fmt"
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

func hold(w models.WorkOrder) string {
	if w.AssetStatusApplied == nil {
		return "none"
	}
	return fmt.Sprintf("%s→%s", *w.AssetStatusBefore, *w.AssetStatusApplied)
}

func emergencyOn(asset models.Asset, tech models.User) *factory.Factory[models.WorkOrder] {
	return factories.WorkOrder.State(factories.InStatus(models.StatusInProgress), factories.AssignedTo(tech),
		factories.Urgent, factories.WithAsset(asset))
}

func TestApplyAssetStatusHoldsAssetAndLogsBoth(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	asset := client.Create(factories.Asset.State(assetWithStatus(models.AssetOperational)))
	wo := client.Create(emergencyOn(asset, tech))
	ctx := client.ActingAs(&tech).Context()

	if err := actions.ApplyAssetStatus(ctx, &wo, models.AssetDown, models.StatusInProgress); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[models.WorkOrder](ctx, wo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != models.StatusInProgress || hold(stored) != "operational→down" || hold(wo) != "operational→down" {
		t.Errorf("stored = %s hold %s, want in_progress with operational→down", stored.Status, hold(stored))
	}

	storedAsset, err := model.Find[models.Asset](ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedAsset.Status != models.AssetDown {
		t.Errorf("asset status = %s, want down", storedAsset.Status)
	}

	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionAssetStatusChanged) ||
		logs[0].UserID == nil || *logs[0].UserID != tech.ID {
		t.Fatalf("logs = %+v, want one asset_status_changed by %d", logs, tech.ID)
	}
	ch := logs[0].Changes.V
	if len(ch) != 2 || ch["asset_status"] != (models.FieldChange{Old: "operational", New: "down"}) ||
		ch["asset_id"].Old != nil || fmt.Sprint(ch["asset_id"].New) != fmt.Sprint(asset.ID) {
		t.Errorf("changes = %+v", ch)
	}

	aLogs := assetLogs(t, ctx, asset.ID)
	if len(aLogs) != 1 || aLogs[0].Action != string(actions.ActionUpdated) ||
		aLogs[0].UserID == nil || *aLogs[0].UserID != tech.ID || aLogs[0].Changes.V["status"].New != "down" {
		t.Errorf("asset logs = %+v, want one updated status → down by %d", aLogs, tech.ID)
	}

	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)
}

func TestApplyAssetStatusRejectionUnderLockLogsOnceAndChangesNothing(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	other := client.Create(factories.User.State(factories.AsTechnician))
	asset := func(s models.AssetStatus) models.Asset {
		return client.Create(factories.Asset.State(assetWithStatus(s)))
	}

	eligible := client.Create(emergencyOn(asset(models.AssetOperational), tech))
	requester, err := model.Find[models.User](client.ActingAs(&admin).Context(), eligible.RequesterID)
	if err != nil {
		t.Fatal(err)
	}
	done := client.Create(factories.WorkOrderIn(models.StatusCompleted).State(factories.Urgent,
		factories.WithAsset(asset(models.AssetOperational))))
	noAsset := client.Create(factories.WorkOrder.State(factories.InStatus(models.StatusInProgress),
		factories.AssignedTo(tech), factories.Urgent))
	notUrgent := client.Create(factories.WorkOrder.State(factories.InStatus(models.StatusInProgress),
		factories.AssignedTo(tech), factories.WithAsset(asset(models.AssetOperational))))
	retired := client.Create(emergencyOn(asset(models.AssetRetired), tech))
	alreadyHeld := client.Create(emergencyOn(asset(models.AssetMaintenance), tech).
		State(holdingAsset(models.AssetOperational, models.AssetMaintenance)))
	shared := asset(models.AssetDown)
	client.Create(emergencyOn(shared, other).State(holdingAsset(models.AssetOperational, models.AssetDown)))
	second := client.Create(emergencyOn(shared, tech))
	alreadyDown := client.Create(emergencyOn(asset(models.AssetDown), tech))

	cases := []struct {
		name     string
		actor    models.User
		wo       models.WorkOrder
		choice   models.AssetStatus
		expected models.WorkOrderStatus
		reason   models.RejectReason
	}{
		{"terminal", admin, done, models.AssetDown, models.StatusCompleted, models.ReasonTerminalStatus},
		{"stale", tech, eligible, models.AssetDown, models.StatusAssigned, models.ReasonStaleStatus},
		{"requester", requester, eligible, models.AssetDown, models.StatusInProgress, models.ReasonRoleNotAllowed},
		{"not assignee", other, eligible, models.AssetDown, models.StatusInProgress, models.ReasonNotAssignee},
		{"no asset", tech, noAsset, models.AssetDown, models.StatusInProgress, models.ReasonAssetNotEligible},
		{"not urgent", tech, notUrgent, models.AssetDown, models.StatusInProgress, models.ReasonAssetNotEligible},
		{"retired asset", admin, retired, models.AssetDown, models.StatusInProgress, models.ReasonAssetNotEligible},
		{"maintenance to down keeps hold", tech, alreadyHeld, models.AssetDown, models.StatusInProgress, models.ReasonAssetNotEligible},
		{"held by other", tech, second, models.AssetMaintenance, models.StatusInProgress, models.ReasonAssetHeldByOther},
		{"unchanged", tech, alreadyDown, models.AssetDown, models.StatusInProgress, models.ReasonAssetStatusUnchanged},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := client.ActingAs(&c.actor).Context()
			before := len(workOrderLogs(t, ctx, c.wo.ID))
			var assetBefore models.Asset
			if c.wo.AssetID != nil {
				found, err := model.Find[models.Asset](ctx, *c.wo.AssetID)
				if err != nil {
					t.Fatal(err)
				}
				assetBefore = found
			}
			wo := c.wo

			err := actions.ApplyAssetStatus(ctx, &wo, c.choice, c.expected)
			var rej *actions.RejectedError
			if !errors.As(err, &rej) || !rej.Logged || rej.Reason != c.reason {
				t.Fatalf("err = %v, want logged RejectedError %s", err, c.reason)
			}

			stored, err := model.Find[models.WorkOrder](ctx, c.wo.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != c.wo.Status || hold(stored) != hold(c.wo) {
				t.Errorf("stored = %s hold %s, want %s hold %s", stored.Status, hold(stored), c.wo.Status, hold(c.wo))
			}

			logs := workOrderLogs(t, ctx, c.wo.ID)
			if len(logs) != before+1 {
				t.Fatalf("logs = %d, want %d", len(logs), before+1)
			}
			entry := logs[len(logs)-1]
			ch := entry.Changes.V
			if entry.Action != string(actions.ActionRejectedTransition) || entry.UserID == nil || *entry.UserID != c.actor.ID ||
				ch["operation"].New != "asset_status" || ch["reason"].New != string(c.reason) ||
				ch["status"].Old != string(c.wo.Status) || ch["status"].New != string(c.wo.Status) ||
				ch["asset_status"].New != string(c.choice) {
				t.Errorf("entry = %+v changes = %+v", entry, ch)
			}

			if c.wo.AssetID != nil {
				storedAsset, err := model.Find[models.Asset](ctx, *c.wo.AssetID)
				if err != nil {
					t.Fatal(err)
				}
				if storedAsset.Status != assetBefore.Status || len(assetLogs(t, ctx, storedAsset.ID)) != 0 {
					t.Errorf("asset = %s, want %s and no asset logs", storedAsset.Status, assetBefore.Status)
				}
				if ch["asset_status"].Old != string(assetBefore.Status) {
					t.Errorf("asset_status.old = %v, want %s", ch["asset_status"].Old, assetBefore.Status)
				}
			} else if ch["asset_status"].Old != nil {
				t.Errorf("asset_status.old = %v, want nil without asset", ch["asset_status"].Old)
			}
		})
	}

	broadcasts.AssertNothingBroadcasted()
}
