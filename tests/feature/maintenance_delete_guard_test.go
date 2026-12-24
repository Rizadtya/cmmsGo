package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func createSchedule(t *testing.T, ctx context.Context, assetID *int64, locationID int64, assigneeID *int64, createdBy int64) models.MaintenanceSchedule {
	t.Helper()
	start, err := date.Parse("2030-01-01")
	if err != nil {
		t.Fatal(err)
	}
	s := models.MaintenanceSchedule{
		Title: "Servis rutin", AssetID: assetID, LocationID: locationID,
		AssigneeID: assigneeID, CreatedBy: createdBy,
		Priority: models.PriorityMedium, Frequency: models.FreqMonthly,
		StartDate: start, NextDueAt: start, IsActive: true,
	}
	if err := model.Create(ctx, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDeleteGuardKeepsAssetWithSchedules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	asset := client.Create(factories.Asset)
	createSchedule(t, ctx, &asset.ID, asset.LocationID, nil, admin.ID)

	if _, err := actions.DeleteAsset(ctx, &asset); !errors.Is(err, actions.ErrHasSchedules) {
		t.Fatalf("expected ErrHasSchedules, got %v", err)
	}
	if ok, err := model.Query[models.Asset]().WhereEq("id", asset.ID).Exists(ctx); err != nil || !ok {
		t.Fatalf("asset should remain (exists=%v err=%v)", ok, err)
	}
	if n := deleteGuardLogCount(t, ctx, actions.EntityAsset, asset.ID); n != 0 {
		t.Fatalf("expected no deleted log, got %d", n)
	}
}

func TestDeleteGuardKeepsLocationWithSchedules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	location := client.Create(factories.Location)
	createSchedule(t, ctx, nil, location.ID, nil, admin.ID)

	if err := actions.DeleteLocation(ctx, &location); !errors.Is(err, actions.ErrHasSchedules) {
		t.Fatalf("expected ErrHasSchedules, got %v", err)
	}
	if ok, err := model.Query[models.Location]().WhereEq("id", location.ID).Exists(ctx); err != nil || !ok {
		t.Fatalf("location should remain (exists=%v err=%v)", ok, err)
	}
	if n := deleteGuardLogCount(t, ctx, actions.EntityLocation, location.ID); n != 0 {
		t.Fatalf("expected no deleted log, got %d", n)
	}
}

func TestDeleteGuardWorkOrdersTakePrecedenceOverSchedules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	asset := client.Create(factories.Asset)
	client.Create(factories.WorkOrder.State(factories.WithAsset(asset)))
	createSchedule(t, ctx, &asset.ID, asset.LocationID, nil, admin.ID)

	if _, err := actions.DeleteAsset(ctx, &asset); !errors.Is(err, actions.ErrHasWorkOrders) {
		t.Fatalf("asset: expected ErrHasWorkOrders, got %v", err)
	}

	wo := client.Create(factories.WorkOrder)
	location, err := model.Query[models.Location]().WhereEq("id", wo.LocationID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	createSchedule(t, ctx, nil, location.ID, nil, admin.ID)
	if err := actions.DeleteLocation(ctx, &location); !errors.Is(err, actions.ErrHasWorkOrders) {
		t.Fatalf("location: expected ErrHasWorkOrders, got %v", err)
	}
}

func TestDeleteGuardKeepsUserReferencedBySchedule(t *testing.T) {
	t.Run("creator", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.AsAdmin))
		creator := client.Create(factories.User.State(factories.AsAdmin))
		ctx := client.ActingAs(&admin).Context()
		asset := client.Create(factories.Asset)
		createSchedule(t, ctx, &asset.ID, asset.LocationID, nil, creator.ID)

		if err := actions.DeleteUser(ctx, &creator); !errors.Is(err, actions.ErrHasActivity) {
			t.Fatalf("expected ErrHasActivity, got %v", err)
		}
		if ok, err := model.Query[models.User]().WhereEq("id", creator.ID).Exists(ctx); err != nil || !ok {
			t.Fatalf("user should remain (exists=%v err=%v)", ok, err)
		}
	})

	t.Run("assignee", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.AsAdmin))
		tech := client.Create(factories.User.State(factories.AsTechnician))
		ctx := client.ActingAs(&admin).Context()
		asset := client.Create(factories.Asset)
		createSchedule(t, ctx, &asset.ID, asset.LocationID, &tech.ID, admin.ID)

		if err := actions.DeleteUser(ctx, &tech); !errors.Is(err, actions.ErrHasActivity) {
			t.Fatalf("expected ErrHasActivity, got %v", err)
		}
	})
}

func TestDeleteGuardAllowsRecordsWithoutScheduleReferences(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	ctx := client.ActingAs(&admin).Context()
	asset := client.Create(factories.Asset)
	other := client.Create(factories.Asset)
	createSchedule(t, ctx, &other.ID, other.LocationID, nil, admin.ID)

	if _, err := actions.DeleteAsset(ctx, &asset); err != nil {
		t.Fatalf("delete asset: %v", err)
	}
	if err := actions.DeleteUser(ctx, &tech); err != nil {
		t.Fatalf("delete user: %v", err)
	}
}
