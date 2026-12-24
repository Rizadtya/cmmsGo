package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/models"
)

var ErrScheduleHasWorkOrders = errors.New("maintenance schedule has work orders")

// ScheduleInput holds the editable schedule fields. The handler has already
// validated them and derived LocationID from the asset.
type ScheduleInput struct {
	Title        string
	Checklist    string
	AssetID      *int64
	LocationID   int64
	AssigneeID   *int64
	Priority     models.Priority
	Frequency    models.Frequency
	IntervalDays *int
	StartDate    date.Date
}

func recurrenceOf(s models.MaintenanceSchedule) models.Recurrence {
	return models.Recurrence{Start: s.StartDate, Frequency: s.Frequency, IntervalDays: intervalDays(s)}
}

// apply copies the input onto the schedule. A blank checklist is stored as NULL.
func (in ScheduleInput) apply(s *models.MaintenanceSchedule) {
	s.Title = in.Title
	s.Checklist = nil
	if strings.TrimSpace(in.Checklist) != "" {
		checklist := in.Checklist
		s.Checklist = &checklist
	}
	s.AssetID, s.LocationID, s.AssigneeID = in.AssetID, in.LocationID, in.AssigneeID
	s.Priority, s.Frequency, s.IntervalDays, s.StartDate = in.Priority, in.Frequency, in.IntervalDays, in.StartDate
}

func lockSchedule(ctx context.Context, id int64) (models.MaintenanceSchedule, error) {
	return model.Query[models.MaintenanceSchedule]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// CreateMaintenanceSchedule stores an active schedule for the current user and
// sets next_due_at to the first occurrence on or after today (WIB).
func CreateMaintenanceSchedule(ctx context.Context, schedule *models.MaintenanceSchedule, in ScheduleInput) error {
	ctx, span := tracing.Start(ctx, "maintenance_schedule.create")
	defer span.End()

	actor := models.CurrentUser(ctx)
	if actor == nil {
		return errNoActor
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		next := models.MaintenanceSchedule{CreatedBy: actor.ID, IsActive: true}
		in.apply(&next)
		next.NextDueAt = recurrenceOf(next).OnOrAfter(date.TodayIn(ctx, ticketZone))

		if err := model.Create(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionCreated, EntityMaintenanceSchedule, next.ID, models.Diff(nil, next.Audit())); err != nil {
			return err
		}
		*schedule = next

		return nil
	})
}

// UpdateMaintenanceSchedule saves the input on the locked row. A change to
// frequency, interval_days, or start_date recomputes next_due_at from today.
// created_by, is_active, and last_generated_at are left alone. Without any
// change nothing is saved or logged.
func UpdateMaintenanceSchedule(ctx context.Context, schedule *models.MaintenanceSchedule, in ScheduleInput) error {
	ctx, span := tracing.Start(ctx, "maintenance_schedule.update", "maintenance_schedule.id", schedule.ID)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := lockSchedule(ctx, schedule.ID)
		if err != nil {
			return err
		}

		next := current
		in.apply(&next)
		if recurrenceChanged(current, next) {
			next.NextDueAt = recurrenceOf(next).OnOrAfter(date.TodayIn(ctx, ticketZone))
		}

		diff := models.Diff(current.Audit(), next.Audit())
		if len(diff) == 0 {
			*schedule = current
			return nil
		}

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionUpdated, EntityMaintenanceSchedule, next.ID, diff); err != nil {
			return err
		}
		*schedule = next

		return nil
	})
}

func recurrenceChanged(before, after models.MaintenanceSchedule) bool {
	return before.Frequency != after.Frequency ||
		before.StartDate != after.StartDate ||
		intervalDays(before) != intervalDays(after)
}

func intervalDays(s models.MaintenanceSchedule) int {
	if s.IntervalDays == nil {
		return 0
	}
	return *s.IntervalDays
}

// SetScheduleActive turns the schedule on or off on the locked row. Turning it
// on recomputes next_due_at from today so a long-paused schedule does not
// produce a stale work order. Setting the current state changes nothing.
func SetScheduleActive(ctx context.Context, schedule *models.MaintenanceSchedule, active bool) error {
	ctx, span := tracing.Start(ctx, "maintenance_schedule.set_active", "maintenance_schedule.id", schedule.ID, "maintenance_schedule.active", active)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := lockSchedule(ctx, schedule.ID)
		if err != nil {
			return err
		}
		if current.IsActive == active {
			*schedule = current
			return nil
		}

		next := current
		next.IsActive = active
		action := ActionDeactivated
		if active {
			action = ActionActivated
			next.NextDueAt = recurrenceOf(next).OnOrAfter(date.TodayIn(ctx, ticketZone))
		}

		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, action, EntityMaintenanceSchedule, next.ID, models.Diff(current.Audit(), next.Audit())); err != nil {
			return err
		}
		*schedule = next

		return nil
	})
}

// DeleteMaintenanceSchedule removes a schedule that has never generated a work
// order; otherwise it returns ErrScheduleHasWorkOrders and logs nothing.
func DeleteMaintenanceSchedule(ctx context.Context, schedule *models.MaintenanceSchedule) error {
	ctx, span := tracing.Start(ctx, "maintenance_schedule.delete", "maintenance_schedule.id", schedule.ID)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := lockSchedule(ctx, schedule.ID)
		if err != nil {
			return err
		}

		hasWorkOrders, err := model.Query[models.WorkOrder]().WhereEq("maintenance_schedule_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasWorkOrders {
			return ErrScheduleHasWorkOrders
		}

		if err := model.Delete(ctx, &current); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionDeleted, EntityMaintenanceSchedule, current.ID, models.Diff(current.Audit(), nil)); err != nil {
			return err
		}
		*schedule = current

		return nil
	})
}
