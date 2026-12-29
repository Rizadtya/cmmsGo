package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"go.laravel.com/auth"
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

const maxSchedulesPerRun = 500

// GenerationResult counts what one run did.
type GenerationResult struct {
	Generated   int // work orders created
	Deactivated int // schedules switched off because their asset is retired
	Failed      int
}

type generationOutcome int

const (
	outcomeSkipped generationOutcome = iota
	outcomeGenerated
	outcomeDeactivated
)

// generationError names the schedule only. The wrapped database error can
// quote the failing row, which holds the schedule title, so it stays out of
// Error() and out of logs.
type generationError struct {
	ScheduleID int64
	err        error
}

func (e *generationError) Error() string {
	return fmt.Sprintf("generate preventive work order for maintenance_schedule.id=%d failed", e.ScheduleID)
}

func (e *generationError) Unwrap() error { return e.err }

// GeneratePreventiveWorkOrders creates one preventive work order per due
// schedule. It is safe to run repeatedly and concurrently: each schedule is
// locked and re-checked inside its own transaction, and a unique index on
// (maintenance_schedule_id, scheduled_for) is the last guard. A failing
// schedule is rolled back alone; the errors of all failures are joined.
func GeneratePreventiveWorkOrders(ctx context.Context) (GenerationResult, error) {
	ctx, span := tracing.Start(ctx, "pm.generate")
	defer span.End()

	// Generated work orders have no actor (D5). A command or scheduled task has
	// no auth guard at all, and models.CurrentUser panics without one, so the
	// run gets an explicit guest guard. This also ignores any user the caller
	// attached.
	ctx = auth.WithUser[models.User](ctx, nil)

	var result GenerationResult
	today := date.TodayIn(ctx, ticketZone)

	ids, err := model.Query[models.MaintenanceSchedule]().
		WhereEq("is_active", true).WhereLe("next_due_at", today).
		OrderBy("next_due_at").OrderBy("id").
		Limit(maxSchedulesPerRun).
		Pluck[int64](ctx, "id")
	if err != nil {
		span.SetStatus(codes.Error, "list due schedules failed")
		return result, err
	}

	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}

		outcome, err := generateOne(ctx, id, today)
		if err != nil {
			slog.ErrorContext(ctx, "preventive work order generation failed", "maintenance_schedule.id", id)
			result.Failed++
			failures = append(failures, &generationError{ScheduleID: id, err: err})
			continue
		}

		switch outcome {
		case outcomeGenerated:
			result.Generated++
		case outcomeDeactivated:
			result.Deactivated++
		}
	}

	span.SetAttributes(
		attribute.Int("pm.due", len(ids)),
		attribute.Int("pm.generated", result.Generated),
		attribute.Int("pm.deactivated", result.Deactivated),
		attribute.Int("pm.failed", result.Failed),
	)
	if len(failures) > 0 {
		span.SetStatus(codes.Error, "preventive generation had failures")
	}

	return result, errors.Join(failures...)
}

// generateOne handles one schedule in its own transaction. A schedule another
// runner already advanced, switched off, or moved to the future is skipped.
func generateOne(ctx context.Context, id int64, today date.Date) (generationOutcome, error) {
	outcome := outcomeSkipped

	err := db.Transaction(ctx, func(ctx context.Context) error {
		outcome = outcomeSkipped

		s, err := lockSchedule(ctx, id)
		if err != nil {
			return err
		}
		if !s.IsActive || s.NextDueAt.After(today) {
			return nil
		}

		var asset *models.Asset
		if s.AssetID != nil {
			a, err := model.Query[models.Asset]().WhereEq("id", *s.AssetID).First(ctx)
			if err != nil {
				return err
			}
			asset = &a
		}

		if asset != nil && asset.Status == models.AssetRetired {
			if err := deactivateForRetiredAsset(ctx, s); err != nil {
				return err
			}
			outcome = outcomeDeactivated
			return nil
		}

		var technician *models.User
		if s.AssigneeID != nil {
			if technician, err = findUser(ctx, *s.AssigneeID); err != nil {
				return err
			}
		}

		plan := recurrenceOf(s).Plan(s.NextDueAt, today)
		if plan.ScheduledFor.IsZero() {
			// next_due_at was not an occurrence and the next one is in the future.
			next := s
			next.NextDueAt = plan.Next
			return model.Save(ctx, &next)
		}

		// Activation or a recurrence edit can move next_due_at back to an
		// occurrence that already generated a work order. Treat the unique
		// occurrence row as authoritative and advance without duplicating it.
		consumed, err := model.Query[models.WorkOrder]().
			WhereEq("maintenance_schedule_id", s.ID).
			WhereEq("scheduled_for", plan.ScheduledFor).
			Exists(ctx)
		if err != nil {
			return err
		}
		if consumed {
			next := s
			next.NextDueAt = plan.Next
			return model.Save(ctx, &next)
		}

		if err := createScheduledWorkOrder(ctx, s, technician, plan); err != nil {
			return err
		}
		outcome = outcomeGenerated

		return nil
	})
	if err != nil {
		return outcomeSkipped, err
	}

	return outcome, nil
}

func deactivateForRetiredAsset(ctx context.Context, s models.MaintenanceSchedule) error {
	next := s
	next.IsActive = false
	if err := model.Save(ctx, &next); err != nil {
		return err
	}

	return RecordActivity(ctx, ActionDeactivated, EntityMaintenanceSchedule, s.ID, map[string]models.FieldChange{
		"is_active": {Old: true, New: false},
		"reason":    {Old: nil, New: "asset_retired"},
	})
}

// createScheduledWorkOrder inserts the work order for plan, advances the
// schedule, writes both log entries, and dispatches one broadcast. The work
// order is assigned only to an active technician (D6); otherwise it is open
// and the schedule log records assignee_fallback.
func createScheduledWorkOrder(ctx context.Context, s models.MaintenanceSchedule, technician *models.User, plan models.Plan) error {
	status, assignedTo, fallback := models.StatusOpen, (*int64)(nil), false
	switch {
	case technician != nil && technician.IsActive && technician.Role == models.RoleTechnician:
		status, assignedTo = models.StatusAssigned, &technician.ID
	case s.AssigneeID != nil:
		fallback = true
	}

	scheduledFor := plan.ScheduledFor
	wo, err := insertWorkOrder(ctx, WorkOrderInput{
		Title:       "PM: " + s.Title,
		Description: preventiveDescription(s.Checklist),
		AssetID:     s.AssetID,
		LocationID:  s.LocationID,
		Priority:    s.Priority,
		Type:        models.TypePreventive,
		DueDate:     &scheduledFor,
	}, insertSpec{
		Requester:    s.CreatedBy,
		Status:       status,
		AssignedTo:   assignedTo,
		ScheduleID:   &s.ID,
		ScheduledFor: &scheduledFor,
	})
	if err != nil {
		return err
	}

	next := s
	now := date.Now(ctx)
	next.NextDueAt, next.LastGeneratedAt = plan.Next, &now
	if err := model.Save(ctx, &next); err != nil {
		return err
	}

	created := models.Diff(nil, wo.Audit())
	created["maintenance_schedule_id"] = models.FieldChange{Old: nil, New: s.ID}
	if err := RecordActivity(ctx, ActionCreated, EntityWorkOrder, wo.ID, created); err != nil {
		return err
	}

	generated := map[string]models.FieldChange{
		"next_due_at":   {Old: s.NextDueAt.String(), New: plan.Next.String()},
		"work_order_id": {Old: nil, New: wo.ID},
	}
	if plan.Skipped > 0 {
		generated["skipped_occurrences"] = models.FieldChange{Old: nil, New: plan.Skipped}
	}
	if fallback {
		generated["assignee_fallback"] = models.FieldChange{Old: nil, New: true}
	}
	if err := RecordActivity(ctx, ActionGenerated, EntityMaintenanceSchedule, s.ID, generated); err != nil {
		return err
	}

	if assignedTo != nil {
		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderAssigned{
			WorkOrderID: wo.ID, TicketNumber: wo.TicketNumber, Status: wo.Status,
			RequesterID: wo.RequesterID, AssigneeID: *assignedTo,
		})
	}

	return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderCreated{
		WorkOrderID: wo.ID, TicketNumber: wo.TicketNumber, Status: wo.Status, RequesterID: wo.RequesterID,
	})
}

// preventiveDescription lists the checklist, one item per line, under a fixed
// first line. work_orders.description is NOT NULL, so it is never empty.
func preventiveDescription(checklist *string) string {
	const intro = "Jadwal pemeliharaan preventif."
	if checklist == nil {
		return intro
	}

	var items []string
	for line := range strings.SplitSeq(*checklist, "\n") {
		if item := strings.TrimSpace(line); item != "" {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return intro
	}

	return intro + "\n\nChecklist:\n" + strings.Join(items, "\n")
}
