package models

import (
	"time"

	"go.laravel.com/date"
)

type WorkOrderStatus string
type Priority string
type WorkOrderType string

const (
	StatusOpen       WorkOrderStatus = "open"
	StatusAssigned   WorkOrderStatus = "assigned"
	StatusInProgress WorkOrderStatus = "in_progress"
	StatusOnHold     WorkOrderStatus = "on_hold"
	StatusCompleted  WorkOrderStatus = "completed"
	StatusCancelled  WorkOrderStatus = "cancelled"

	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"

	TypeCorrective WorkOrderType = "corrective"
	TypePreventive WorkOrderType = "preventive"
	TypeInspection WorkOrderType = "inspection"
)

var (
	WorkOrderStatuses = []WorkOrderStatus{StatusOpen, StatusAssigned, StatusInProgress, StatusOnHold, StatusCompleted, StatusCancelled}
	Priorities        = []Priority{PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent}
	WorkOrderTypes    = []WorkOrderType{TypeCorrective, TypePreventive, TypeInspection}
)

func (s WorkOrderStatus) Terminal() bool { return s == StatusCompleted || s == StatusCancelled }

type WorkOrder struct {
	ID                    int64           `json:"id"`
	TicketNumber          string          `json:"ticket_number"`
	Title                 string          `json:"title"`
	Description           string          `json:"description"`
	AssetID               *int64          `json:"asset_id"`
	LocationID            int64           `json:"location_id"`
	RequesterID           int64           `json:"requester_id"`
	AssignedTo            *int64          `json:"assigned_to"`
	Priority              Priority        `json:"priority"`
	Type                  WorkOrderType   `json:"type"`
	Status                WorkOrderStatus `json:"status"`
	DueDate               *date.Date      `json:"due_date"`
	StartedAt             *time.Time      `json:"started_at"`
	CompletedAt           *time.Time      `json:"completed_at"`
	CancelledAt           *time.Time      `json:"cancelled_at"`
	ResolutionNotes       *string         `json:"resolution_notes"`
	AssetStatusBefore     *AssetStatus    `json:"-"`
	AssetStatusApplied    *AssetStatus    `json:"-"`
	MaintenanceScheduleID *int64          `json:"-"`
	ScheduledFor          *date.Date      `json:"-"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`

	Asset     *Asset    `json:"asset,omitzero" model:"belongs_to"`
	Location  *Location `json:"location,omitzero" model:"belongs_to"`
	Requester *User     `json:"requester,omitzero" model:"belongs_to"`
	Assignee  *User     `json:"assignee,omitzero" model:"belongs_to,foreign_key=assigned_to"`
}

// Audit leaves out description: it is stored on the row and cannot be edited
// after creation, so it never needs a diff.
func (w WorkOrder) Audit() map[string]any {
	return map[string]any{
		"ticket_number": w.TicketNumber,
		"title":         w.Title,
		"asset_id":      deref(w.AssetID),
		"location_id":   w.LocationID,
		"requester_id":  w.RequesterID,
		"assigned_to":   deref(w.AssignedTo),
		"priority":      string(w.Priority),
		"type":          string(w.Type),
		"status":        string(w.Status),
		"due_date":      auditDate(w.DueDate),
	}
}
