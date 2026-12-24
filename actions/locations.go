package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrLocationInUse = errors.New("Lokasi masih memiliki sub-lokasi atau aset.")

// LocationError is a hierarchy violation. Field is the input field the
// handler should attach the message to ("parent_id" or "type").
type LocationError struct {
	Field   string
	Message string
}

func (e *LocationError) Error() string { return e.Message }

func invalidParent(msg string) error { return &LocationError{Field: "parent_id", Message: msg} }

// LocationInput holds the editable location fields.
type LocationInput struct {
	Name        string
	Code        string
	Type        models.LocationType
	ParentID    *int64
	Description *string
}

// CheckLocationParent validates type and parent against the hierarchy rules.
// selfID is 0 when creating. It returns a *LocationError for rule violations.
func CheckLocationParent(ctx context.Context, in LocationInput, selfID int64) error {
	if selfID != 0 {
		current, err := model.Query[models.Location]().WhereEq("id", selfID).First(ctx)
		if err != nil {
			return err
		}

		if current.Type != in.Type {
			hasChildren, err := model.Query[models.Location]().WhereEq("parent_id", selfID).Exists(ctx)
			if err != nil {
				return err
			}
			if hasChildren {
				return &LocationError{Field: "type", Message: "Tipe tidak dapat diubah karena lokasi memiliki sub-lokasi."}
			}
		}

		if in.ParentID != nil {
			if *in.ParentID == selfID {
				return invalidParent("Induk tidak valid.")
			}

			all, err := model.Query[models.Location]().Get(ctx)
			if err != nil {
				return err
			}
			for _, id := range models.WithDescendants(all, selfID) {
				if id == *in.ParentID {
					return invalidParent("Induk tidak valid.")
				}
			}
		}
	}

	var parent *models.Location
	if in.ParentID != nil {
		exists, err := model.Query[models.Location]().WhereEq("id", *in.ParentID).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			return invalidParent("Induk tidak valid.")
		}

		p, err := model.Query[models.Location]().WhereEq("id", *in.ParentID).First(ctx)
		if err != nil {
			return err
		}
		parent = &p
	}

	switch in.Type {
	case models.LocationBuilding:
		if parent != nil {
			return invalidParent("Gedung tidak boleh memiliki induk.")
		}
	case models.LocationFloor:
		if parent == nil || parent.Type != models.LocationBuilding {
			return invalidParent("Lantai harus berada di dalam gedung.")
		}
	case models.LocationArea:
		if parent == nil || (parent.Type != models.LocationFloor && parent.Type != models.LocationBuilding) {
			return invalidParent("Area harus berada di dalam lantai atau gedung.")
		}
	default:
		return &LocationError{Field: "type", Message: "Tipe lokasi tidak valid."}
	}

	return nil
}

func CreateLocation(ctx context.Context, location *models.Location, in LocationInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := CheckLocationParent(ctx, in, 0); err != nil {
			return err
		}

		next := models.Location{
			Name: in.Name, Code: in.Code, Type: in.Type,
			ParentID: in.ParentID, Description: in.Description,
		}
		if err := model.Create(ctx, &next); err != nil {
			return err
		}
		*location = next

		return RecordActivity(ctx, ActionCreated, EntityLocation, next.ID, models.Diff(nil, next.Audit()))
	})
}

func UpdateLocation(ctx context.Context, target *models.Location, in LocationInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.Location]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		if err := CheckLocationParent(ctx, in, current.ID); err != nil {
			return err
		}

		before := current.Audit()
		next := current
		next.Name, next.Code, next.Type = in.Name, in.Code, in.Type
		next.ParentID, next.Description = in.ParentID, in.Description

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		*target = next

		diff := models.Diff(before, next.Audit())
		if len(diff) == 0 {
			return nil
		}

		return RecordActivity(ctx, ActionUpdated, EntityLocation, next.ID, diff)
	})
}

func DeleteLocation(ctx context.Context, target *models.Location) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.Location]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		hasWorkOrders, err := model.Query[models.WorkOrder]().WhereEq("location_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasWorkOrders {
			return ErrHasWorkOrders
		}
		hasSchedules, err := model.Query[models.MaintenanceSchedule]().WhereEq("location_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasSchedules {
			return ErrHasSchedules
		}
		hasChildren, err := model.Query[models.Location]().WhereEq("parent_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		hasAssets, err := model.Query[models.Asset]().WhereEq("location_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasChildren || hasAssets {
			return ErrLocationInUse
		}

		if err := model.Delete(ctx, &current); err != nil {
			return err
		}

		return RecordActivity(ctx, ActionDeleted, EntityLocation, current.ID, models.Diff(current.Audit(), nil))
	})
}
