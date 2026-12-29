package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrHasSchedules blocks deleting an asset or location that a maintenance
// schedule still references.
var ErrHasSchedules = errors.New("record has maintenance schedules")

// AssetInput holds the editable asset fields.
//
// PhotoPath is only read when it is non-nil. On UpdateAsset a nil value keeps
// the stored photo, an empty string removes it, and any other value replaces
// it. On CreateAsset an empty string is treated like nil.
type AssetInput struct {
	AssetCode     string
	Name          string
	Category      string
	LocationID    int64
	Status        models.AssetStatus
	Criticality   models.Criticality
	Brand         *string
	Model         *string
	SerialNumber  *string
	PurchaseDate  *date.Date
	WarrantyUntil *date.Date
	Notes         *string
	PhotoPath     *string
}

func CreateAsset(ctx context.Context, asset *models.Asset, in AssetInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		next := models.Asset{
			AssetCode: in.AssetCode, Name: in.Name, Category: in.Category,
			LocationID: in.LocationID, Status: in.Status, Criticality: in.Criticality,
			Brand: in.Brand, Model: in.Model, SerialNumber: in.SerialNumber,
			PurchaseDate: in.PurchaseDate, WarrantyUntil: in.WarrantyUntil,
			Notes: in.Notes,
		}
		if in.PhotoPath != nil && *in.PhotoPath != "" {
			next.PhotoPath = in.PhotoPath
		}

		if err := model.Create(ctx, &next); err != nil {
			return err
		}
		*asset = next

		return RecordActivity(ctx, ActionCreated, EntityAsset, next.ID, models.Diff(nil, next.Audit()))
	})
}

// UpdateAsset saves the asset and returns the previous photo path when the
// photo was replaced or removed, so the handler can delete the file after the
// transaction commits. It returns nil when the photo is unchanged.
func UpdateAsset(ctx context.Context, target *models.Asset, in AssetInput) (*string, error) {
	var oldPhoto *string

	err := db.Transaction(ctx, func(ctx context.Context) error {
		oldPhoto = nil

		current, err := model.Query[models.Asset]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		before := current.Audit()
		next := current
		next.AssetCode, next.Name, next.Category = in.AssetCode, in.Name, in.Category
		next.LocationID, next.Status, next.Criticality = in.LocationID, in.Status, in.Criticality
		next.Brand, next.Model, next.SerialNumber = in.Brand, in.Model, in.SerialNumber
		next.PurchaseDate, next.WarrantyUntil, next.Notes = in.PurchaseDate, in.WarrantyUntil, in.Notes

		if in.PhotoPath != nil {
			if *in.PhotoPath == "" {
				next.PhotoPath = nil
			} else {
				next.PhotoPath = in.PhotoPath
			}

			if current.PhotoPath != nil && (next.PhotoPath == nil || *next.PhotoPath != *current.PhotoPath) {
				old := *current.PhotoPath
				oldPhoto = &old
			}
		}

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		*target = next

		diff := models.Diff(before, next.Audit())
		if oldPhoto != nil && next.PhotoPath != nil {
			diff["photo"] = models.FieldChange{Old: true, New: models.PhotoReplaced}
		}
		if len(diff) == 0 {
			return nil
		}

		return RecordActivity(ctx, ActionUpdated, EntityAsset, next.ID, diff)
	})
	if err != nil {
		return nil, err
	}

	return oldPhoto, nil
}

// RemoveAssetPhoto clears only the photo on the locked current row, preserving
// status or other fields that another work order may have changed concurrently.
func RemoveAssetPhoto(ctx context.Context, target *models.Asset) (*string, error) {
	var oldPhoto *string

	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.Asset]().WhereEq("id", target.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if current.PhotoPath == nil || *current.PhotoPath == "" {
			*target = current
			return nil
		}

		old := *current.PhotoPath
		oldPhoto = &old
		before := current.Audit()
		next := current
		next.PhotoPath = nil
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		*target = next

		return RecordActivity(ctx, ActionUpdated, EntityAsset, next.ID, models.Diff(before, next.Audit()))
	})
	if err != nil {
		return nil, err
	}

	return oldPhoto, nil
}

// DeleteAsset removes the asset and returns its photo path, if any, so the
// handler can delete the file after the transaction commits.
func DeleteAsset(ctx context.Context, target *models.Asset) (*string, error) {
	var photo *string

	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.Asset]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		hasWorkOrders, err := model.Query[models.WorkOrder]().WhereEq("asset_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasWorkOrders {
			return ErrHasWorkOrders
		}
		hasSchedules, err := model.Query[models.MaintenanceSchedule]().WhereEq("asset_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasSchedules {
			return ErrHasSchedules
		}

		if err := model.Delete(ctx, &current); err != nil {
			return err
		}

		photo = current.PhotoPath

		return RecordActivity(ctx, ActionDeleted, EntityAsset, current.ID, models.Diff(current.Audit(), nil))
	})
	if err != nil {
		return nil, err
	}

	return photo, nil
}
