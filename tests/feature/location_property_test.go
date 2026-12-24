package feature_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func (r *auditRun) allLocations() []models.Location {
	r.t.Helper()

	locations, err := model.Query[models.Location]().OrderBy("id").Get(r.ctx)
	if err != nil {
		r.t.Fatal(err)
	}

	return locations
}

// wantLocationError returns the field an input must be rejected on, or "" when it is valid.
// selfID is 0 when creating.
func wantLocationError(all []models.Location, in actions.LocationInput, selfID int64) string {
	byID := map[int64]models.Location{}
	for _, l := range all {
		byID[l.ID] = l
	}

	if selfID != 0 {
		if byID[selfID].Type != in.Type {
			for _, l := range all {
				if l.ParentID != nil && *l.ParentID == selfID {
					return "type"
				}
			}
		}
		if in.ParentID != nil {
			for _, id := range models.WithDescendants(all, selfID) {
				if id == *in.ParentID {
					return "parent_id"
				}
			}
		}
	}

	var parent *models.Location
	if in.ParentID != nil {
		p, ok := byID[*in.ParentID]
		if !ok {
			return "parent_id"
		}
		parent = &p
	}

	switch in.Type {
	case models.LocationBuilding:
		if parent != nil {
			return "parent_id"
		}
	case models.LocationFloor:
		if parent == nil || parent.Type != models.LocationBuilding {
			return "parent_id"
		}
	case models.LocationArea:
		if parent == nil || (parent.Type != models.LocationFloor && parent.Type != models.LocationBuilding) {
			return "parent_id"
		}
	default:
		return "type"
	}

	return ""
}

// assertHierarchy checks the stored hierarchy invariants on every location.
func assertHierarchy(t *testing.T, all []models.Location, step int) {
	t.Helper()

	byID := map[int64]models.Location{}
	for _, l := range all {
		byID[l.ID] = l
	}

	for _, l := range all {
		if l.Type.Level() == 0 {
			t.Fatalf("step %d: location %d has invalid type %q", step, l.ID, l.Type)
		}
		if l.Type == models.LocationBuilding && l.ParentID != nil {
			t.Fatalf("step %d: building %d has parent %d", step, l.ID, *l.ParentID)
		}
		if l.Type != models.LocationBuilding && l.ParentID == nil {
			t.Fatalf("step %d: %s %d has no parent", step, l.Type, l.ID)
		}
		if l.ParentID != nil {
			parent, ok := byID[*l.ParentID]
			if !ok {
				t.Fatalf("step %d: location %d has missing parent %d", step, l.ID, *l.ParentID)
			}
			if parent.Type.Level() >= l.Type.Level() {
				t.Fatalf("step %d: level(parent %s) >= level(child %s) for location %d", step, parent.Type, l.Type, l.ID)
			}
		}

		// Walking up must reach a root within the number of locations (no cycle).
		seen := 0
		for cur := l; cur.ParentID != nil; cur = byID[*cur.ParentID] {
			if seen++; seen > len(all) {
				t.Fatalf("step %d: cycle through location %d", step, l.ID)
			}
		}
	}
}

// Feature: cmms-sprint1-foundation, Property 6: Hierarki lokasi
// **Validates: Requirements 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 9.10**
func TestPropertyLocationHierarchy(t *testing.T) {
	types := []models.LocationType{models.LocationBuilding, models.LocationFloor, models.LocationArea, "room"}

	for i := range 12 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(600 + i))
			r := newAuditRun(t)

			// pickParent mixes valid ids, nil, and an id that does not exist.
			pickParent := func() *int64 {
				all := r.allLocations()
				switch n := rng.IntN(6); {
				case n == 0 || len(all) == 0:
					return nil
				case n == 1:
					return ptr(int64(999999))
				default:
					return ptr(all[rng.IntN(len(all))].ID)
				}
			}

			for step := range 50 {
				all := r.allLocations()
				in := actions.LocationInput{
					Name:     fmt.Sprintf("Lokasi %d-%d", i, step),
					Code:     fmt.Sprintf("L%d-%d", i, step),
					Type:     types[rng.IntN(len(types))],
					ParentID: pickParent(),
				}

				var err error
				var selfID int64
				if len(all) > 0 && rng.IntN(2) == 0 {
					target := all[rng.IntN(len(all))]
					selfID = target.ID
					// Often aim at the location itself or one of its descendants.
					if rng.IntN(3) == 0 {
						ids := models.WithDescendants(all, selfID)
						in.ParentID = ptr(ids[rng.IntN(len(ids))])
					}
					err = actions.UpdateLocation(r.ctx, &target, in)
				} else {
					var created models.Location
					err = actions.CreateLocation(r.ctx, &created, in)
				}

				want := wantLocationError(all, in, selfID)
				after := r.allLocations()

				if want == "" {
					if err != nil {
						t.Fatalf("step %d: valid input %+v (self %d) rejected: %v", step, in, selfID, err)
					}
				} else {
					var locErr *actions.LocationError
					if !errors.As(err, &locErr) {
						t.Fatalf("step %d: input %+v (self %d) err = %v, want LocationError on %s", step, in, selfID, err, want)
					}
					if locErr.Field != want {
						t.Fatalf("step %d: error field = %s, want %s", step, locErr.Field, want)
					}
					if !reflect.DeepEqual(all, after) {
						t.Fatalf("step %d: rejected input changed stored locations", step)
					}
				}

				assertHierarchy(t, after, step)
			}
		})
	}
}
