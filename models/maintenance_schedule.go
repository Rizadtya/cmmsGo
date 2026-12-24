package models

import (
	"time"

	"go.laravel.com/date"
)

type Frequency string

const (
	FreqDaily   Frequency = "daily"
	FreqWeekly  Frequency = "weekly"
	FreqMonthly Frequency = "monthly"
	FreqYearly  Frequency = "yearly"
	FreqCustom  Frequency = "custom"
)

var Frequencies = []Frequency{FreqDaily, FreqWeekly, FreqMonthly, FreqYearly, FreqCustom}

type MaintenanceSchedule struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Checklist       *string    `json:"checklist"`
	AssetID         *int64     `json:"asset_id"`
	LocationID      int64      `json:"location_id"`
	AssigneeID      *int64     `json:"assignee_id"`
	CreatedBy       int64      `json:"created_by"`
	Priority        Priority   `json:"priority"`
	Frequency       Frequency  `json:"frequency"`
	IntervalDays    *int       `json:"interval_days"`
	StartDate       date.Date  `json:"start_date"`
	NextDueAt       date.Date  `json:"next_due_at"`
	LastGeneratedAt *time.Time `json:"last_generated_at"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Asset    *Asset    `json:"asset,omitzero" model:"belongs_to"`
	Location *Location `json:"location,omitzero" model:"belongs_to"`
	Assignee *User     `json:"assignee,omitzero" model:"belongs_to,foreign_key=assignee_id"`
	Creator  *User     `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}

// Audit records only whether a checklist exists, so long text stays out of
// activity_logs.
func (s MaintenanceSchedule) Audit() map[string]any {
	return map[string]any{
		"title":         s.Title,
		"asset_id":      deref(s.AssetID),
		"location_id":   s.LocationID,
		"assignee_id":   deref(s.AssigneeID),
		"priority":      string(s.Priority),
		"frequency":     string(s.Frequency),
		"interval_days": deref(s.IntervalDays),
		"start_date":    s.StartDate.Format(time.DateOnly),
		"next_due_at":   s.NextDueAt.Format(time.DateOnly),
		"is_active":     s.IsActive,
		"checklist":     s.Checklist != nil && *s.Checklist != "",
	}
}
