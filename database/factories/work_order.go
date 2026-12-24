package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// WorkOrder makes an open corrective ticket without an asset. Its ticket
// numbers use period 209901 so they never collide with NextTicketNumber.
var WorkOrder = factory.New(func(fake *factory.Faker) models.WorkOrder {
	return models.WorkOrder{
		TicketNumber: fmt.Sprintf("WO-209901-%04d", fake.Unique().Number(1, 999_999)),
		Title:        fake.Sentence(),
		Description:  fake.Paragraph(),
		Priority:     models.PriorityMedium,
		Type:         models.TypeCorrective,
		Status:       models.StatusOpen,
	}
}).For("location", Location).For("requester", User.State(AsRequester))

// WorkOrderIn makes a ticket in status with every column its CHECKs need. For
// a status that requires a technician it creates one, unless a later
// AssignedTo state (or an assigned_to override) supplies it.
func WorkOrderIn(status models.WorkOrderStatus) *factory.Factory[models.WorkOrder] {
	f := WorkOrder.State(InStatus(status))
	if needsTechnician(status) {
		f = f.For("assignee", User.State(AsTechnician))
	}
	return f
}

// AssignedTo sets the technician, moving an open ticket to assigned.
func AssignedTo(tech models.User) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) {
		w.AssignedTo = &tech.ID
		if w.Status == models.StatusOpen {
			w.Status = models.StatusAssigned
		}
	}
}

// InStatus sets status and its timestamps and resolution notes. It clears
// assigned_to for open but never sets it, so on its own it only satisfies the
// assignee CHECK for open and cancelled; use WorkOrderIn or AssignedTo for the
// other statuses.
func InStatus(status models.WorkOrderStatus) func(*factory.Faker, *models.WorkOrder) {
	return func(fake *factory.Faker, w *models.WorkOrder) {
		now := fake.Now()
		w.Status = status
		w.StartedAt, w.CompletedAt, w.CancelledAt, w.ResolutionNotes = nil, nil, nil, nil
		switch status {
		case models.StatusOpen:
			w.AssignedTo = nil
		case models.StatusInProgress, models.StatusOnHold:
			w.StartedAt = new(now.Add(-2 * time.Hour))
		case models.StatusCompleted:
			w.StartedAt = new(now.Add(-2 * time.Hour))
			w.CompletedAt = new(now.Add(-time.Hour))
			w.ResolutionNotes = new(fake.Sentence())
		case models.StatusCancelled:
			w.CancelledAt = new(now)
		}
	}
}

func Urgent(_ *factory.Faker, w *models.WorkOrder) {
	w.Priority = models.PriorityUrgent
}

// WithAsset links the asset and moves the ticket to the asset's location.
func WithAsset(asset models.Asset) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) {
		w.AssetID = &asset.ID
		w.LocationID = asset.LocationID
	}
}

func needsTechnician(status models.WorkOrderStatus) bool {
	return status != models.StatusOpen && status != models.StatusCancelled
}
