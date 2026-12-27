package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// scheduleStart is the default start_date and next_due_at. It is a fixed past
// date (a Monday) because a factory has no ctx for date.Today, which keeps
// rows deterministic. Tests that depend on the schedule being due or not due
// set the date with DueOn.
var scheduleStart = date.Date{Year: 2026, Month: 1, Day: 5}

// MaintenanceSchedule makes an active weekly, medium-priority schedule without
// an asset or technician, due on scheduleStart.
var MaintenanceSchedule = factory.New(func(fake *factory.Faker) models.MaintenanceSchedule {
	return models.MaintenanceSchedule{
		Title:     "PM " + fake.Unique().Alphanumeric(10),
		Priority:  models.PriorityMedium,
		Frequency: models.FreqWeekly,
		StartDate: scheduleStart,
		NextDueAt: scheduleStart,
		IsActive:  true,
	}
}).For(Location, "location").For(User.State(AsAdmin), "creator")

func Weekly(_ *factory.Faker, s *models.MaintenanceSchedule) {
	s.Frequency, s.IntervalDays = models.FreqWeekly, nil
}

func Monthly(_ *factory.Faker, s *models.MaintenanceSchedule) {
	s.Frequency, s.IntervalDays = models.FreqMonthly, nil
}

// Custom repeats every n days (1 to 365, as the CHECK requires).
func Custom(n int) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) {
		s.Frequency, s.IntervalDays = models.FreqCustom, &n
	}
}

// DueOn sets next_due_at, and moves start_date back to d when it would
// otherwise come after the next due date.
func DueOn(d date.Date) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) {
		s.NextDueAt = d
		if s.StartDate.After(d) {
			s.StartDate = d
		}
	}
}

// ScheduleInactive, ScheduleAssignedTo, and ScheduleWithAsset carry a Schedule
// prefix because Inactive, AssignedTo, and WithAsset are already work order
// and user states in this package.
func ScheduleInactive(_ *factory.Faker, s *models.MaintenanceSchedule) {
	s.IsActive = false
}

func ScheduleAssignedTo(user models.User) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) {
		s.AssigneeID = &user.ID
	}
}

// ScheduleWithAsset links the asset and moves the schedule to its location.
func ScheduleWithAsset(asset models.Asset) func(*factory.Faker, *models.MaintenanceSchedule) {
	return func(_ *factory.Faker, s *models.MaintenanceSchedule) {
		s.AssetID = &asset.ID
		s.LocationID = asset.LocationID
	}
}
