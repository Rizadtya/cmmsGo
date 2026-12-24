package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"time"
	_ "time/tzdata" // already linked by go.laravel.com/date; explicit so the zone never depends on host zoneinfo

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"app/events"
	"app/models"
)

// Operation names a workflow operation in rejected_transition entries.
type Operation string

const (
	OpTransition  Operation = "transition"
	OpAssign      Operation = "assign"
	OpAssetStatus Operation = "asset_status"
)

// RejectedError is a state-machine rejection returned by a workflow action.
// Logged reports that the rejected_transition entry is already written, so the
// handler must not write another one.
type RejectedError struct {
	*models.TransitionError
	Logged bool
}

var (
	ErrTooManyAttachments = errors.New("too many attachments")
	ErrHasWorkOrders      = errors.New("record has work orders")
	ErrPastDueDate        = errors.New("due date is in the past")

	errNoActor = errors.New("work order action requires an authenticated user")
)

// WorkOrderInput holds the fields a reporter sets when creating a work order.
// The handler has already resolved LocationID from the asset and applied the
// per-role defaults for Type and DueDate.
type WorkOrderInput struct {
	Title       string
	Description string
	AssetID     *int64
	LocationID  int64
	Priority    models.Priority
	Type        models.WorkOrderType
	DueDate     *date.Date
}

// WorkOrderUpdate holds the planning fields an admin may change. A nil DueDate
// clears the deadline.
type WorkOrderUpdate struct {
	Priority       models.Priority
	DueDate        *date.Date
	ExpectedStatus models.WorkOrderStatus
}

// StoredFile is an upload already written to disk by the handler, which also
// deletes it when the action fails.
type StoredFile struct {
	Path         string
	OriginalName string
	Mime         string
	SizeBytes    int64
}

// Ticket periods follow WIB, not UTC.
var ticketZone = mustLoadLocation("Asia/Jakarta")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load time zone %q: %v", name, err))
	}
	return loc
}

// NextTicketNumber must run inside the transaction that inserts the work order.
// The upsert locks the period's counter row until that transaction ends, so
// concurrent creations get distinct numbers, and a rollback also undoes the
// increment, keeping committed numbers gap-free.
func NextTicketNumber(ctx context.Context, at time.Time) (string, error) {
	period := at.In(ticketZone).Format("200601")
	n, err := db.SelectOne[int64](ctx,
		`insert into work_order_counters (period, last_number) values (?, 1)
		 on conflict (period) do update set last_number = work_order_counters.last_number + 1
		 returning last_number`, period)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("WO-%s-%04d", period, n), nil
}

// insertSpec holds what differs between a work order reported by a user and
// one generated from a maintenance schedule.
type insertSpec struct {
	Requester    int64
	Status       models.WorkOrderStatus
	AssignedTo   *int64
	ScheduleID   *int64
	ScheduledFor *date.Date
}

// insertWorkOrder numbers and inserts the row. It must run inside a
// transaction (see NextTicketNumber) and writes no log, event, or attachment.
func insertWorkOrder(ctx context.Context, in WorkOrderInput, spec insertSpec) (models.WorkOrder, error) {
	ticket, err := NextTicketNumber(ctx, date.Now(ctx))
	if err != nil {
		return models.WorkOrder{}, err
	}

	wo := models.WorkOrder{
		TicketNumber:          ticket,
		Title:                 in.Title,
		Description:           in.Description,
		AssetID:               in.AssetID,
		LocationID:            in.LocationID,
		RequesterID:           spec.Requester,
		AssignedTo:            spec.AssignedTo,
		Priority:              in.Priority,
		Type:                  in.Type,
		Status:                spec.Status,
		DueDate:               in.DueDate,
		MaintenanceScheduleID: spec.ScheduleID,
		ScheduledFor:          spec.ScheduledFor,
	}
	if err := model.Create(ctx, &wo); err != nil {
		return models.WorkOrder{}, err
	}
	return wo, nil
}

// CreateWorkOrder stores a new open work order reported by the current user,
// together with its problem photos, the audit entry, and the broadcast.
func CreateWorkOrder(ctx context.Context, wo *models.WorkOrder, in WorkOrderInput, photos []StoredFile) error {
	ctx, span := tracing.Start(ctx, "workorder.create")
	defer span.End()

	actor := models.CurrentUser(ctx)
	if actor == nil {
		return errNoActor
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		next, err := insertWorkOrder(ctx, in, insertSpec{Requester: actor.ID, Status: models.StatusOpen})
		if err != nil {
			return err
		}
		span.SetAttributes(attribute.Int64("work_order.id", next.ID))

		for _, photo := range photos {
			att := models.WorkOrderAttachment{
				WorkOrderID:  next.ID,
				Kind:         models.AttachmentProblem,
				Path:         photo.Path,
				OriginalName: photo.OriginalName,
				Mime:         photo.Mime,
				SizeBytes:    photo.SizeBytes,
				UploadedBy:   actor.ID,
			}
			if err := model.Create(ctx, &att); err != nil {
				return err
			}
		}

		changes := models.Diff(nil, next.Audit())
		if len(photos) > 0 {
			changes["attachments"] = models.FieldChange{Old: 0, New: len(photos)}
		}
		if err := RecordActivity(ctx, ActionCreated, EntityWorkOrder, next.ID, changes); err != nil {
			return err
		}
		*wo = next

		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderCreated{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber,
			Status: next.Status, RequesterID: next.RequesterID,
		})
	})
}

// UpdateWorkOrder saves the planning fields on the locked row. It returns a
// *models.TransitionError (terminal_status or stale_status) when the work order
// changed since the admin loaded it; those are not workflow operations, so no
// rejected_transition entry is written. It returns ErrPastDueDate for a
// deadline before today (WIB) that differs from the stored one.
func UpdateWorkOrder(ctx context.Context, wo *models.WorkOrder, in WorkOrderUpdate) error {
	ctx, span := tracing.Start(ctx, "workorder.update", "work_order.id", wo.ID)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		reject := func(reason models.RejectReason) error {
			return &models.TransitionError{Reason: reason, From: current.Status, To: current.Status}
		}
		if current.Status.Terminal() {
			return reject(models.ReasonTerminalStatus)
		}
		if in.ExpectedStatus != "" && in.ExpectedStatus != current.Status {
			return reject(models.ReasonStaleStatus)
		}
		// An overdue deadline left untouched is accepted so the admin can still
		// change the priority; it is compared against the locked row.
		if in.DueDate != nil && in.DueDate.Before(date.TodayIn(ctx, ticketZone)) && !sameDate(in.DueDate, current.DueDate) {
			return ErrPastDueDate
		}

		before := current.Audit()
		next := current
		next.Priority, next.DueDate = in.Priority, in.DueDate

		diff := models.Diff(before, next.Audit())
		if len(diff) == 0 {
			*wo = current
			return nil
		}

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionUpdated, EntityWorkOrder, next.ID, diff); err != nil {
			return err
		}
		*wo = next

		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderUpdated{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber, Status: next.Status,
			RequesterID: next.RequesterID, AssigneeID: next.AssignedTo,
		})
	})
}

// AssignWorkOrder assigns (T1) or reassigns (T2) the work order after
// re-checking the state machine on the locked row. A rejection found under
// lock is logged once and returned as *RejectedError with Logged set.
func AssignWorkOrder(ctx context.Context, wo *models.WorkOrder, technicianID int64, expected models.WorkOrderStatus) error {
	ctx, span := tracing.Start(ctx, "workorder.assign", "work_order.id", wo.ID)
	defer span.End()

	var (
		rej   *models.TransitionError
		extra map[string]models.FieldChange
	)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		technician, err := findUser(ctx, technicianID)
		if err != nil {
			return err
		}

		if rej = models.CheckAssignment(models.ActorOf(models.CurrentUser(ctx)), current, technician, expected); rej != nil {
			extra = map[string]models.FieldChange{"assigned_to": {Old: deref(current.AssignedTo), New: technicianID}}
			return rej
		}

		next := current
		next.AssignedTo = &technician.ID
		if current.Status == models.StatusOpen {
			next.Status = models.StatusAssigned
		}
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		changes := models.Diff(current.Audit(), next.Audit())
		if err := RecordActivity(ctx, ActionAssigned, EntityWorkOrder, next.ID, changes); err != nil {
			return err
		}
		*wo = next

		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderAssigned{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber, Status: next.Status,
			RequesterID: next.RequesterID, AssigneeID: technician.ID, PreviousAssigneeID: current.AssignedTo,
		})
	})

	if rej != nil {
		return rejectUnderLock(ctx, span, wo, OpAssign, rej, extra)
	}
	if err != nil {
		return workflowFailed(ctx, span, OpAssign, wo.ID, err)
	}
	return nil
}

// TransitionInput is a status change request (T3–T9). A nil RestoreAsset
// means true: an asset held by the work order is restored unless the user
// opted out.
type TransitionInput struct {
	To              models.WorkOrderStatus
	ExpectedStatus  models.WorkOrderStatus
	ResolutionNotes string
	Note            string
	RestoreAsset    *bool
}

func (in TransitionInput) request() models.TransitionRequest {
	return models.TransitionRequest{To: in.To, ExpectedStatus: in.ExpectedStatus, ResolutionNotes: in.ResolutionNotes}
}

// TransitionWorkOrder moves the work order to in.To after re-checking the
// state machine on the locked row, restoring a held asset status (R1) on
// complete or cancel. A rejection found under lock is logged once and
// returned as *RejectedError with Logged set.
func TransitionWorkOrder(ctx context.Context, wo *models.WorkOrder, in TransitionInput) error {
	ctx, span := tracing.Start(ctx, "workorder.transition", "work_order.id", wo.ID, "work_order.to", string(in.To))
	defer span.End()

	var rej *models.TransitionError
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if rej = models.CheckTransition(models.ActorOf(models.CurrentUser(ctx)), current, in.request()); rej != nil {
			return rej
		}

		next, changes := applyTransition(ctx, current, in)
		if next.Status.Terminal() {
			if err := restoreAssetIfHeld(ctx, &next, in.RestoreAsset, changes); err != nil {
				return err
			}
		}
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionStatusChanged, EntityWorkOrder, next.ID, changes); err != nil {
			return err
		}
		*wo = next

		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderStatusUpdated{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber, From: current.Status, Status: next.Status,
			RequesterID: next.RequesterID, AssigneeID: next.AssignedTo,
		})
	})

	if rej != nil {
		return rejectUnderLock(ctx, span, wo, OpTransition, rej, nil)
	}
	if err != nil {
		return workflowFailed(ctx, span, OpTransition, wo.ID, err)
	}
	return nil
}

// applyTransition sets the status with its timestamp and notes, and returns
// the status_changed entry built so far.
func applyTransition(ctx context.Context, current models.WorkOrder, in TransitionInput) (models.WorkOrder, map[string]models.FieldChange) {
	now := date.Now(ctx)
	next := current
	next.Status = in.To
	changes := map[string]models.FieldChange{
		"status": {Old: string(current.Status), New: string(in.To)},
	}

	switch in.To {
	case models.StatusInProgress:
		if next.StartedAt == nil {
			next.StartedAt = &now
		}
	case models.StatusCompleted:
		notes := strings.TrimSpace(in.ResolutionNotes)
		next.CompletedAt, next.ResolutionNotes = &now, &notes
		changes["resolution_notes"] = models.FieldChange{Old: nil, New: notes}
	case models.StatusCancelled:
		next.CancelledAt = &now
	}

	if note := strings.TrimSpace(in.Note); note != "" && (in.To == models.StatusOnHold || in.To == models.StatusCancelled) {
		changes["note"] = models.FieldChange{Old: nil, New: note}
	}
	return next, changes
}

// restoreAssetIfHeld releases the asset status hold of a work order that is
// completing or cancelling (R1). The asset row is locked after the work order
// row, matching the lock order of ApplyAssetStatus.
func restoreAssetIfHeld(ctx context.Context, next *models.WorkOrder, restore *bool, changes map[string]models.FieldChange) error {
	if next.AssetStatusApplied == nil {
		return nil
	}
	applied, before := *next.AssetStatusApplied, *next.AssetStatusBefore
	next.AssetStatusBefore, next.AssetStatusApplied = nil, nil

	asset, err := model.Query[models.Asset]().WhereEq("id", *next.AssetID).LockForUpdate().First(ctx)
	if err != nil {
		return err
	}

	switch {
	case restore != nil && !*restore:
		changes["asset_restore"] = models.FieldChange{Old: nil, New: "skipped_by_user"}
	case asset.Status != applied:
		changes["asset_restore"] = models.FieldChange{Old: nil, New: "skipped_changed_elsewhere"}
	default:
		in := assetInput(asset)
		in.Status = before
		if _, err := UpdateAsset(ctx, &asset, in); err != nil {
			return err
		}
		changes["asset_status"] = models.FieldChange{Old: string(applied), New: string(before)}
	}
	return nil
}

// ApplyAssetStatus marks the work order's asset as maintenance or down (A1)
// and records the asset status it replaces, after re-checking the state
// machine on the locked rows. A rejection found under lock is logged once and
// returned as *RejectedError with Logged set.
func ApplyAssetStatus(ctx context.Context, wo *models.WorkOrder, choice models.AssetStatus, expected models.WorkOrderStatus) error {
	ctx, span := tracing.Start(ctx, "workorder.asset_status", "work_order.id", wo.ID, "asset.status", string(choice))
	defer span.End()

	var (
		rej   *models.TransitionError
		extra map[string]models.FieldChange
	)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		asset, heldElsewhere, err := lockHoldableAsset(ctx, current)
		if err != nil {
			return err
		}

		if rej = models.CheckAssetStatus(models.ActorOf(models.CurrentUser(ctx)), current, asset, choice, expected, heldElsewhere); rej != nil {
			var now any
			if asset != nil {
				now = string(asset.Status)
			}
			extra = map[string]models.FieldChange{"asset_status": {Old: now, New: string(choice)}}
			return rej
		}
		span.SetAttributes(attribute.Int64("asset.id", asset.ID))

		before := asset.Status
		next := current
		next.AssetStatusBefore, next.AssetStatusApplied = &before, &choice
		if err := model.Save(ctx, &next); err != nil {
			return err
		}

		in := assetInput(*asset)
		in.Status = choice
		if _, err := UpdateAsset(ctx, asset, in); err != nil {
			return err
		}

		changes := map[string]models.FieldChange{
			"asset_status": {Old: string(before), New: string(choice)},
			"asset_id":     {Old: nil, New: asset.ID},
		}
		if err := RecordActivity(ctx, ActionAssetStatusChanged, EntityWorkOrder, next.ID, changes); err != nil {
			return err
		}
		*wo = next

		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderUpdated{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber, Status: next.Status,
			RequesterID: next.RequesterID, AssigneeID: next.AssignedTo,
		})
	})

	if rej != nil {
		return rejectUnderLock(ctx, span, wo, OpAssetStatus, rej, extra)
	}
	if err != nil {
		return workflowFailed(ctx, span, OpAssetStatus, wo.ID, err)
	}
	return nil
}

// lockHoldableAsset locks the work order's asset (after the work order row,
// as in R1) and only then checks for another active hold, so two concurrent
// A1 actions on one asset cannot both see it free. A work order without an
// asset returns a nil asset for CheckAssetStatus to reject.
func lockHoldableAsset(ctx context.Context, wo models.WorkOrder) (*models.Asset, bool, error) {
	if wo.AssetID == nil {
		return nil, false, nil
	}
	asset, err := model.Query[models.Asset]().WhereEq("id", *wo.AssetID).LockForUpdate().First(ctx)
	if err != nil {
		return nil, false, err
	}
	held, err := model.Query[models.WorkOrder]().
		WhereEq("asset_id", asset.ID).WhereNe("id", wo.ID).WhereNotNull("asset_status_applied").
		WhereNotIn("status", []string{string(models.StatusCompleted), string(models.StatusCancelled)}).
		Exists(ctx)
	if err != nil {
		return nil, false, err
	}
	return &asset, held, nil
}

// assetInput copies the asset's editable fields; PhotoPath stays nil so
// UpdateAsset keeps the stored photo.
func assetInput(a models.Asset) AssetInput {
	return AssetInput{
		AssetCode: a.AssetCode, Name: a.Name, Category: a.Category,
		LocationID: a.LocationID, Status: a.Status, Criticality: a.Criticality,
		Brand: a.Brand, Model: a.Model, SerialNumber: a.SerialNumber,
		PurchaseDate: a.PurchaseDate, WarrantyUntil: a.WarrantyUntil, Notes: a.Notes,
	}
}

// RecordRejection writes one rejected_transition entry for a workflow
// operation. Call it with the caller's ctx after the change transaction has
// rolled back (D4): in production that ctx is outside any transaction, so the
// entry survives. db.Outside is avoided because under RefreshDatabase it runs
// on another connection that cannot see the test's uncommitted user row.
func RecordRejection(ctx context.Context, wo *models.WorkOrder, op Operation, rej *models.TransitionError, extra map[string]models.FieldChange) error {
	changes := map[string]models.FieldChange{
		"operation": {Old: nil, New: string(op)},
		"status":    {Old: string(rej.From), New: string(rej.To)},
		"reason":    {Old: nil, New: string(rej.Reason)},
	}
	maps.Copy(changes, extra)
	return RecordActivity(ctx, ActionRejectedTransition, EntityWorkOrder, wo.ID, changes)
}

// rejectUnderLock finishes an action whose re-check under lock failed. ctx
// must be the action's outer ctx, not the transaction's.
func rejectUnderLock(ctx context.Context, span tracing.Span, wo *models.WorkOrder, op Operation, rej *models.TransitionError, extra map[string]models.FieldChange) error {
	span.SetAttributes(
		attribute.String("work_order.outcome", "rejected"),
		attribute.String("work_order.reason", string(rej.Reason)),
	)
	if err := RecordRejection(ctx, wo, op, rej, extra); err != nil {
		// Not wrapping rej keeps errors.As(*TransitionError) false, so the
		// handler answers 500 instead of treating this as a plain rejection.
		return workflowFailed(ctx, span, op, wo.ID, fmt.Errorf("record %s rejection (%s): %w", op, rej.Reason, err))
	}
	return &RejectedError{TransitionError: rej, Logged: true}
}

func workflowFailed(ctx context.Context, span tracing.Span, op Operation, id int64, err error) error {
	span.SetAttributes(attribute.String("work_order.outcome", "error"))
	span.SetStatus(codes.Error, "work order "+string(op)+" failed")
	slog.ErrorContext(ctx, "work order action failed", "operation", string(op), "work_order.id", id, "error", err)
	return err
}

// findUser returns nil without error when the user does not exist, so the
// state machine can reject it as technician_invalid.
func findUser(ctx context.Context, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func deref(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func sameDate(a, b *date.Date) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
