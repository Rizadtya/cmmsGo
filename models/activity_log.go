package models

import (
	"reflect"
	"time"

	"go.laravel.com/db"
)

type FieldChange struct {
	Old any `json:"old"`
	New any `json:"new"`
}

type ActivityLog struct {
	ID         int64                           `json:"id"`
	UserID     *int64                          `json:"user_id"`
	Action     string                          `json:"action"`
	EntityType string                          `json:"entity_type"`
	EntityID   int64                           `json:"entity_id"`
	Changes    db.JSON[map[string]FieldChange] `json:"changes"`
	CreatedAt  time.Time                       `json:"created_at" db:",default"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// Diff compares two Audit() snapshots and returns the fields that differ.
// A nil before yields a created entry, a nil after yields a deleted entry.
func Diff(before, after map[string]any) map[string]FieldChange {
	changes := make(map[string]FieldChange)

	for key, old := range before {
		if next, ok := after[key]; !ok {
			changes[key] = FieldChange{Old: old}
		} else if !reflect.DeepEqual(old, next) {
			changes[key] = FieldChange{Old: old, New: next}
		}
	}

	for key, next := range after {
		if _, ok := before[key]; !ok {
			changes[key] = FieldChange{New: next}
		}
	}

	return changes
}
