package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func deleteGuardLogCount(t *testing.T, ctx context.Context, entity actions.Entity, id int64) int {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(entity)).
		WhereEq("entity_id", id).
		WhereEq("action", string(actions.ActionDeleted)).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return len(logs)
}

func TestDeleteGuardKeepsAssetWithWorkOrders(t *testing.T) {
	for _, status := range []models.WorkOrderStatus{models.StatusOpen, models.StatusCompleted, models.StatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			client := tests.New(t)
			admin := client.Create(factories.User.State(factories.AsAdmin))
			ctx := client.ActingAs(&admin).Context()
			asset := client.Create(factories.Asset)
			wo := client.Create(factories.WorkOrderIn(status).State(factories.WithAsset(asset)))

			photo, err := actions.DeleteAsset(ctx, &asset)
			if !errors.Is(err, actions.ErrHasWorkOrders) {
				t.Fatalf("expected ErrHasWorkOrders, got %v", err)
			}
			if photo != nil {
				t.Fatalf("expected no photo to remove, got %q", *photo)
			}
			if ok, err := model.Query[models.Asset]().WhereEq("id", asset.ID).Exists(ctx); err != nil || !ok {
				t.Fatalf("asset should remain (exists=%v err=%v)", ok, err)
			}
			stored, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).First(ctx)
			if err != nil || stored.AssetID == nil || *stored.AssetID != asset.ID || stored.Status != status {
				t.Fatalf("work order changed: %+v err=%v", stored, err)
			}
			if n := deleteGuardLogCount(t, ctx, actions.EntityAsset, asset.ID); n != 0 {
				t.Fatalf("expected no deleted log, got %d", n)
			}
		})
	}
}

func TestDeleteGuardKeepsLocationWithWorkOrders(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	wo := client.Create(factories.WorkOrderIn(models.StatusCancelled))
	location, err := model.Query[models.Location]().WhereEq("id", wo.LocationID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.DeleteLocation(ctx, &location); !errors.Is(err, actions.ErrHasWorkOrders) {
		t.Fatalf("expected ErrHasWorkOrders, got %v", err)
	}
	if ok, err := model.Query[models.Location]().WhereEq("id", location.ID).Exists(ctx); err != nil || !ok {
		t.Fatalf("location should remain (exists=%v err=%v)", ok, err)
	}
	stored, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).First(ctx)
	if err != nil || stored.LocationID != location.ID || stored.Status != models.StatusCancelled {
		t.Fatalf("work order changed: %+v err=%v", stored, err)
	}
	if n := deleteGuardLogCount(t, ctx, actions.EntityLocation, location.ID); n != 0 {
		t.Fatalf("expected no deleted log, got %d", n)
	}
}

func TestDeleteGuardAllowsAssetAndLocationWithoutWorkOrders(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	asset := client.Create(factories.Asset)
	client.Create(factories.WorkOrder)

	if _, err := actions.DeleteAsset(ctx, &asset); err != nil {
		t.Fatalf("delete asset: %v", err)
	}
	if n := deleteGuardLogCount(t, ctx, actions.EntityAsset, asset.ID); n != 1 {
		t.Fatalf("expected one deleted log for asset, got %d", n)
	}

	location, err := model.Query[models.Location]().WhereEq("id", asset.LocationID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteLocation(ctx, &location); err != nil {
		t.Fatalf("delete location: %v", err)
	}
	if n := deleteGuardLogCount(t, ctx, actions.EntityLocation, location.ID); n != 1 {
		t.Fatalf("expected one deleted log for location, got %d", n)
	}
}
