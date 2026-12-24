package models

import "time"

type LocationType string

const (
	LocationBuilding LocationType = "building"
	LocationFloor    LocationType = "floor"
	LocationArea     LocationType = "area"
)

// Level orders types from the top of the hierarchy: building, floor, area.
func (t LocationType) Level() int {
	switch t {
	case LocationBuilding:
		return 1
	case LocationFloor:
		return 2
	case LocationArea:
		return 3
	}

	return 0
}

type Location struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Code        string       `json:"code"`
	Type        LocationType `json:"type"`
	ParentID    *int64       `json:"parent_id"`
	Description *string      `json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (l Location) Audit() map[string]any {
	return map[string]any{
		"name":        l.Name,
		"code":        l.Code,
		"type":        string(l.Type),
		"parent_id":   deref(l.ParentID),
		"description": deref(l.Description),
	}
}

// WithDescendants returns id followed by the ids of all its descendants in locations.
func WithDescendants(locations []Location, id int64) []int64 {
	children := make(map[int64][]int64)
	for _, l := range locations {
		if l.ParentID != nil {
			children[*l.ParentID] = append(children[*l.ParentID], l.ID)
		}
	}

	ids := []int64{id}
	seen := map[int64]bool{id: true}
	for i := 0; i < len(ids); i++ {
		for _, child := range children[ids[i]] {
			if !seen[child] {
				seen[child] = true
				ids = append(ids, child)
			}
		}
	}

	return ids
}

// deref turns a nullable column into an audit value: nil stays nil, otherwise the pointed value.
func deref[T any](p *T) any {
	if p == nil {
		return nil
	}

	return *p
}
