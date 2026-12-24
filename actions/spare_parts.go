package actions

import (
	"context"
	"errors"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/events"
	"app/models"
)

var (
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrSparePartInUse    = errors.New("spare part is used by work orders")
	ErrStockBelowZero    = errors.New("stock would drop below zero")
	ErrUsageNotAllowed   = errors.New("spare part usage not allowed on this work order")
)

type SparePartInput struct {
	PartNumber  string
	Name        string
	Unit        string
	Stock       int
	MinStock    int
	Description *string
}

// CreateSparePart stores the part with its opening stock.
func CreateSparePart(ctx context.Context, part *models.SparePart, in SparePartInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		next := models.SparePart{
			PartNumber: in.PartNumber, Name: in.Name, Unit: in.Unit,
			Stock: in.Stock, MinStock: in.MinStock, Description: in.Description,
		}
		if err := model.Create(ctx, &next); err != nil {
			return err
		}
		*part = next

		return RecordActivity(ctx, ActionCreated, EntitySparePart, next.ID, models.Diff(nil, next.Audit()))
	})
}

// UpdateSparePart changes the catalog fields. Stock moves only through
// AdjustStock, UseSparePart and ReturnSparePart, so every change is logged
// with its reason.
func UpdateSparePart(ctx context.Context, target *models.SparePart, in SparePartInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.SparePart]().WhereEq("id", target.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		before := current.Audit()
		next := current
		next.PartNumber, next.Name, next.Unit = in.PartNumber, in.Name, in.Unit
		next.MinStock, next.Description = in.MinStock, in.Description

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		*target = next

		diff := models.Diff(before, next.Audit())
		if len(diff) == 0 {
			return nil
		}

		return RecordActivity(ctx, ActionUpdated, EntitySparePart, next.ID, diff)
	})
}

func DeleteSparePart(ctx context.Context, target *models.SparePart) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.SparePart]().WhereEq("id", target.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		used, err := model.Query[models.WorkOrderSparePart]().WhereEq("spare_part_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return ErrSparePartInUse
		}

		if err := model.Delete(ctx, &current); err != nil {
			return err
		}

		return RecordActivity(ctx, ActionDeleted, EntitySparePart, current.ID, models.Diff(current.Audit(), nil))
	})
}

// AdjustStock adds delta (negative to remove) to the part under a row lock and
// refuses to go below zero.
func AdjustStock(ctx context.Context, target *models.SparePart, delta int) error {
	ctx, span := tracing.Start(ctx, "sparepart.stock.adjust", "spare_part.id", target.ID)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.SparePart]().WhereEq("id", target.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		next := current
		next.Stock += delta
		if next.Stock < 0 {
			return ErrStockBelowZero
		}
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		*target = next

		return RecordActivity(ctx, ActionStockAdjusted, EntitySparePart, next.ID,
			map[string]models.FieldChange{"stock": {Old: current.Stock, New: next.Stock}})
	})
}

// UseSparePart withdraws quantity from stock for the work order. The work order
// row is locked first and the part row second in every action that touches
// both, so concurrent calls cannot deadlock or oversell.
func UseSparePart(ctx context.Context, wo *models.WorkOrder, partID int64, quantity int) error {
	ctx, span := tracing.Start(ctx, "workorder.spareparts.use",
		"work_order.id", wo.ID, "spare_part.id", partID)
	defer span.End()

	actor := models.CurrentUser(ctx)
	if actor == nil {
		return errNoActor
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := lockUsableWorkOrder(ctx, actor, wo.ID)
		if err != nil {
			return err
		}

		part, err := model.Query[models.SparePart]().WhereEq("id", partID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if part.Stock < quantity {
			return ErrInsufficientStock
		}

		next := part
		next.Stock -= quantity
		if err := model.Save(ctx, &next); err != nil {
			return err
		}

		usage := models.WorkOrderSparePart{
			WorkOrderID: current.ID, SparePartID: part.ID, Quantity: quantity, UsedBy: actor.ID,
		}
		if err := model.Create(ctx, &usage); err != nil {
			return err
		}

		if err := RecordActivity(ctx, ActionStockAdjusted, EntitySparePart, part.ID,
			map[string]models.FieldChange{"stock": {Old: part.Stock, New: next.Stock}}); err != nil {
			return err
		}
		changes := map[string]models.FieldChange{"spare_part": {New: usageRef(part, quantity)}}
		if err := RecordActivity(ctx, ActionPartUsed, EntityWorkOrder, current.ID, changes); err != nil {
			return err
		}
		*wo = current

		return dispatchPartsChanged(ctx, current)
	})
}

// ReturnSparePart deletes a usage row and puts its quantity back into stock.
func ReturnSparePart(ctx context.Context, wo *models.WorkOrder, usageID int64) error {
	ctx, span := tracing.Start(ctx, "workorder.spareparts.return",
		"work_order.id", wo.ID, "usage.id", usageID)
	defer span.End()

	actor := models.CurrentUser(ctx)
	if actor == nil {
		return errNoActor
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := lockUsableWorkOrder(ctx, actor, wo.ID)
		if err != nil {
			return err
		}

		usage, err := model.Query[models.WorkOrderSparePart]().
			WhereEq("id", usageID).WhereEq("work_order_id", current.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if actor.Role != models.RoleAdmin && usage.UsedBy != actor.ID {
			return ErrUsageNotAllowed
		}

		part, err := model.Query[models.SparePart]().WhereEq("id", usage.SparePartID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		next := part
		next.Stock += usage.Quantity
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := model.Delete(ctx, &usage); err != nil {
			return err
		}

		if err := RecordActivity(ctx, ActionStockAdjusted, EntitySparePart, part.ID,
			map[string]models.FieldChange{"stock": {Old: part.Stock, New: next.Stock}}); err != nil {
			return err
		}
		changes := map[string]models.FieldChange{"spare_part": {Old: usageRef(part, usage.Quantity)}}
		if err := RecordActivity(ctx, ActionPartReturned, EntityWorkOrder, current.ID, changes); err != nil {
			return err
		}
		*wo = current

		return dispatchPartsChanged(ctx, current)
	})
}

// lockUsableWorkOrder re-reads the work order under lock and repeats the
// policy rule: only an admin or the assigned technician may change usage, and
// only while the work order is in progress.
func lockUsableWorkOrder(ctx context.Context, actor *models.User, id int64) (models.WorkOrder, error) {
	current, err := model.Query[models.WorkOrder]().WhereEq("id", id).LockForUpdate().First(ctx)
	if err != nil {
		return current, err
	}
	assignee := actor.Role == models.RoleTechnician && current.AssignedTo != nil && *current.AssignedTo == actor.ID
	if current.Status != models.StatusInProgress || (actor.Role != models.RoleAdmin && !assignee) {
		return current, ErrUsageNotAllowed
	}
	return current, nil
}

func usageRef(part models.SparePart, quantity int) map[string]any {
	return map[string]any{"id": part.ID, "part_number": part.PartNumber, "name": part.Name, "unit": part.Unit, "quantity": quantity}
}

func dispatchPartsChanged(ctx context.Context, wo models.WorkOrder) error {
	return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderUpdated{
		WorkOrderID: wo.ID, TicketNumber: wo.TicketNumber, Status: wo.Status,
		RequesterID: wo.RequesterID, AssigneeID: wo.AssignedTo,
	})
}
