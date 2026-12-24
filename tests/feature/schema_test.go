package feature_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// rejected runs fn in a savepoint so a failed statement doesn't abort the test's transaction.
func rejected(client *laraveltest.Client, fn func(ctx context.Context) error) error {
	return db.Transaction(client.Context(), fn)
}

func requireRejected(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected the database to reject the statement")
	}
}

func mustDate(t *testing.T, s string) *date.Date {
	t.Helper()

	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}

	return &d
}

func TestSchemaRejectsDuplicateUserEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	err := rejected(client, func(ctx context.Context) error {
		_, err := factories.User.Create(ctx, func(u *models.User) { u.Email = user.Email })
		return err
	})

	requireRejected(t, err)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected a unique violation, got %v", err)
	}
}

func TestSchemaRejectsDuplicateLocationCode(t *testing.T) {
	client := tests.New(t)
	location := client.Create(factories.Location)

	err := rejected(client, func(ctx context.Context) error {
		_, err := factories.Location.Create(ctx, func(l *models.Location) { l.Code = location.Code })
		return err
	})

	requireRejected(t, err)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected a unique violation, got %v", err)
	}
}

func TestSchemaRejectsDuplicateAssetCode(t *testing.T) {
	client := tests.New(t)
	asset := client.Create(factories.Asset)
	location := client.Create(factories.Location)

	err := rejected(client, func(ctx context.Context) error {
		_, err := factories.Asset.Create(ctx, func(a *models.Asset) {
			a.AssetCode = asset.AssetCode
			a.LocationID = location.ID
		})
		return err
	})

	requireRejected(t, err)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected a unique violation, got %v", err)
	}
}

func TestSchemaRestrictsDeletingALocationWithChildren(t *testing.T) {
	client := tests.New(t)
	building := client.Create(factories.Location)
	client.Create(factories.Location.State(factories.AsFloor), func(l *models.Location) { l.ParentID = &building.ID })

	err := rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM locations WHERE id = %d", building.ID))
		return err
	})

	requireRejected(t, err)
	client.AssertDatabaseHas("locations", db.Values{"id": building.ID})
}

func TestSchemaRestrictsDeletingALocationWithAssets(t *testing.T) {
	client := tests.New(t)
	asset := client.Create(factories.Asset)

	err := rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM locations WHERE id = %d", asset.LocationID))
		return err
	})

	requireRejected(t, err)
	client.AssertDatabaseHas("locations", db.Values{"id": asset.LocationID})
}

func TestSchemaRestrictsDeletingAUserWithActivityLogs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	entry := models.ActivityLog{UserID: &user.ID, Action: "created", EntityType: "asset", EntityID: 1}
	if err := model.Create(client.Context(), &entry); err != nil {
		t.Fatal(err)
	}

	err := rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM users WHERE id = %d", user.ID))
		return err
	})

	requireRejected(t, err)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestSchemaAcceptsWarrantyEqualToPurchaseDate(t *testing.T) {
	client := tests.New(t)

	asset := client.Create(factories.Asset, func(a *models.Asset) {
		a.PurchaseDate = mustDate(t, "2025-06-15")
		a.WarrantyUntil = mustDate(t, "2025-06-15")
	})

	client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
}

func TestSchemaAcceptsNullWarrantyAndPurchaseDates(t *testing.T) {
	client := tests.New(t)

	withoutWarranty := client.Create(factories.Asset, func(a *models.Asset) {
		a.PurchaseDate = mustDate(t, "2025-06-15")
	})
	withoutPurchase := client.Create(factories.Asset, func(a *models.Asset) {
		a.WarrantyUntil = mustDate(t, "2025-06-15")
	})
	withNeither := client.Create(factories.Asset)

	for _, asset := range []models.Asset{withoutWarranty, withoutPurchase, withNeither} {
		client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
	}
}

func TestSchemaRejectsWarrantyBeforePurchaseDate(t *testing.T) {
	client := tests.New(t)
	location := client.Create(factories.Location)

	err := rejected(client, func(ctx context.Context) error {
		_, err := factories.Asset.Create(ctx, func(a *models.Asset) {
			a.LocationID = location.ID
			a.PurchaseDate = mustDate(t, "2025-06-15")
			a.WarrantyUntil = mustDate(t, "2025-06-14")
		})
		return err
	})

	requireRejected(t, err)
}

func TestSchemaRejectsAnUnknownUserRole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	err := rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, fmt.Sprintf("UPDATE users SET role = 'superuser' WHERE id = %d", user.ID))
		return err
	})

	requireRejected(t, err)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "role": "requester"})
}

func TestSchemaRejectsALocationThatIsItsOwnParent(t *testing.T) {
	client := tests.New(t)
	building := client.Create(factories.Location)

	err := rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, fmt.Sprintf("UPDATE locations SET parent_id = id WHERE id = %d", building.ID))
		return err
	})

	requireRejected(t, err)
}

func TestSchemaRejectsABuildingWithAParent(t *testing.T) {
	client := tests.New(t)
	building := client.Create(factories.Location)

	err := rejected(client, func(ctx context.Context) error {
		_, err := factories.Location.Create(ctx, func(l *models.Location) { l.ParentID = &building.ID })
		return err
	})

	requireRejected(t, err)
}

func TestSchemaRejectsAFloorOrAreaWithoutAParent(t *testing.T) {
	client := tests.New(t)

	for name, state := range map[string]func(*models.Location){
		"floor": func(l *models.Location) { l.Type = models.LocationFloor },
		"area":  func(l *models.Location) { l.Type = models.LocationArea },
	} {
		t.Run(name, func(t *testing.T) {
			err := rejected(client, func(ctx context.Context) error {
				_, err := factories.Location.Create(ctx, state)
				return err
			})

			requireRejected(t, err)
		})
	}
}

func TestSchemaAcceptsALocationHierarchy(t *testing.T) {
	client := tests.New(t)
	building := client.Create(factories.Location)
	floor := client.Create(factories.Location.State(factories.AsFloor), func(l *models.Location) { l.ParentID = &building.ID })
	area := client.Create(factories.Location.State(factories.AsArea), func(l *models.Location) { l.ParentID = &floor.ID })

	client.AssertDatabaseHas("locations", db.Values{"id": area.ID, "parent_id": floor.ID})
}

func TestSchemaAllowsActivityLogsForEntitiesThatDoNotExist(t *testing.T) {
	client := tests.New(t)
	const missingAssetID = 987654321

	entry := models.ActivityLog{Action: "deleted", EntityType: "asset", EntityID: missingAssetID}
	if err := model.Create(client.Context(), &entry); err != nil {
		t.Fatalf("creating a log for a missing entity: %v", err)
	}

	client.AssertDatabaseHas("activity_logs", db.Values{"id": entry.ID, "entity_id": missingAssetID, "user_id": nil})
	client.AssertDatabaseMissing("assets", db.Values{"id": missingAssetID})
}
