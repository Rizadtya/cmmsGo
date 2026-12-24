package feature_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

type integritySnapshot struct {
	locations []models.Location
	assets    []models.Asset
	logs      []models.ActivityLog
}

func integrityTake(t *testing.T, client *laraveltest.Client) integritySnapshot {
	t.Helper()
	ctx := client.Context()

	locations, err := model.Query[models.Location]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assets, err := model.Query[models.Asset]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	logs, err := model.Query[models.ActivityLog]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return integritySnapshot{locations, assets, logs}
}

// integrityVariant returns code with random letter case and random surrounding spaces.
func integrityVariant(rng *rand.Rand, code string) string {
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", rng.IntN(4)))
	for _, r := range code {
		if rng.IntN(2) == 0 {
			b.WriteString(strings.ToLower(string(r)))
		} else {
			b.WriteString(strings.ToUpper(string(r)))
		}
	}
	b.WriteString(strings.Repeat(" ", rng.IntN(4)))

	return b.String()
}

// integrityLocationCount returns the number of stored locations.
func integrityLocationCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	return len(integrityTake(t, client).locations)
}

// integrityCheckGraph fails on assets with a missing location and on locations with a missing parent.
func integrityCheckGraph(t *testing.T, locations []models.Location, assets []models.Asset, step int) {
	t.Helper()

	ids := map[int64]bool{}
	for _, l := range locations {
		ids[l.ID] = true
	}
	for _, l := range locations {
		if l.ParentID != nil && !ids[*l.ParentID] {
			t.Fatalf("step %d: location %d has orphan parent_id %d", step, l.ID, *l.ParentID)
		}
	}
	for _, a := range assets {
		if !ids[a.LocationID] {
			t.Fatalf("step %d: asset %d has orphan location_id %d", step, a.ID, a.LocationID)
		}
	}
	assertHierarchy(t, locations, step)
}

// Feature: cmms-sprint1-foundation, Property 8: Integritas referensial
// **Validates: Requirements 10.6, 10.7, 10.9, 10.10**
func TestPropertyLocationInUseCannotBeDeleted(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(800 + i))
			client, _ := usersAdminClient(t)
			ctx := client.Context()

			var locs []models.Location
			n := 0
			code := func() string { n++; return fmt.Sprintf("I%d-%d", i, n) }

			for range 1 + rng.IntN(3) {
				b := locMake(client, models.LocationBuilding, 0, code())
				locs = append(locs, b)
				for range rng.IntN(3) {
					f := locMake(client, models.LocationFloor, b.ID, code())
					locs = append(locs, f)
					for range rng.IntN(3) {
						locs = append(locs, locMake(client, models.LocationArea, f.ID, code()))
					}
				}
				if rng.IntN(2) == 0 {
					locs = append(locs, locMake(client, models.LocationArea, b.ID, code()))
				}
			}
			for range rng.IntN(6) {
				astIn(client, locs[rng.IntN(len(locs))].ID, code())
			}

			snap := integrityTake(t, client)
			hasChild := map[int64]bool{}
			for _, l := range snap.locations {
				if l.ParentID != nil {
					hasChild[*l.ParentID] = true
				}
			}
			hasAsset := map[int64]bool{}
			for _, a := range snap.assets {
				hasAsset[a.LocationID] = true
			}

			rng.Shuffle(len(locs), func(a, b int) { locs[a], locs[b] = locs[b], locs[a] })
			for k, l := range locs {
				if !hasChild[l.ID] && !hasAsset[l.ID] {
					continue
				}

				if k%2 == 0 {
					client.Delete(locPath(l.ID)).AssertRedirect("/locations").
						AssertFlash("toast", locToast("error", locInUse))
				} else if err := actions.DeleteLocation(ctx, &l); !errors.Is(err, actions.ErrLocationInUse) {
					t.Fatalf("location %d: err = %v, want ErrLocationInUse", l.ID, err)
				}

				if after := integrityTake(t, client); !reflect.DeepEqual(snap, after) {
					t.Fatalf("location %d: rejected delete changed stored data or logs", l.ID)
				}
			}
			client.AssertDatabaseMissing("activity_logs", db.Values{"action": "deleted"})

			// Once the assets and children are gone, every location can be deleted.
			for _, a := range snap.assets {
				if _, err := actions.DeleteAsset(ctx, &a); err != nil {
					t.Fatal(err)
				}
			}
			for {
				current := integrityTake(t, client).locations
				if len(current) == 0 {
					break
				}
				parents := map[int64]bool{}
				for _, l := range current {
					if l.ParentID != nil {
						parents[*l.ParentID] = true
					}
				}
				for _, l := range current {
					if !parents[l.ID] {
						client.Delete(locPath(l.ID)).AssertRedirect("/locations").
							AssertFlash("toast", locToast("success", "Lokasi berhasil dihapus."))
						client.AssertDatabaseMissing("locations", db.Values{"id": l.ID})
						break
					}
				}
			}
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 8: Integritas referensial
// **Validates: Requirements 6.12, 15.13**
func TestPropertyUserWithHistoryCannotBeDeleted(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(850 + i))
			client, admin := usersAdminClient(t)
			roles := []func() models.User{
				func() models.User { return client.Create(factories.User.State(factories.AsTechnician)) },
				func() models.User { return client.Create(factories.User.State(factories.AsRequester)) },
				func() models.User { return client.Create(factories.User.State(factories.AsAdmin)) },
			}

			for k := range 3 + rng.IntN(4) {
				user := roles[rng.IntN(len(roles))]()
				path := fmt.Sprintf("/users/%d", user.ID)
				withHistory := rng.IntN(2) == 0

				if withHistory {
					ctx := client.NewBrowser().ActingAs(&user).Context()
					var loc models.Location
					in := actions.LocationInput{Name: "Gedung", Code: fmt.Sprintf("H%d-%d", i, k), Type: models.LocationBuilding}
					if err := actions.CreateLocation(ctx, &loc, in); err != nil {
						t.Fatal(err)
					}
				}
				before := integrityTake(t, client)

				if !withHistory {
					client.Delete(path).AssertRedirect("/users").
						AssertFlash("toast", usersToast("success", "Pengguna berhasil dihapus."))
					client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
					continue
				}

				if rng.IntN(2) == 0 {
					client.Delete(path).AssertRedirect("/users").
						AssertFlash("toast", usersToast("error", usersHasHistory))
				} else if err := actions.DeleteUser(client.Context(), &user); !errors.Is(err, actions.ErrHasActivity) {
					t.Fatalf("user %d: err = %v, want ErrHasActivity", user.ID, err)
				}

				usersStored(t, client, user.ID)
				client.AssertDatabaseMissing("activity_logs", db.Values{"action": "deleted", "entity_type": "user", "entity_id": user.ID})
				if after := integrityTake(t, client); !reflect.DeepEqual(before, after) {
					t.Fatalf("user %d: rejected delete changed stored data or logs", user.ID)
				}
			}

			usersStored(t, client, admin.ID)
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 8: Integritas referensial
// **Validates: Requirements 10.12, 11.4, 11.5, 22.2, 22.3**
func TestPropertyCodesAreUniqueAfterNormalization(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(900 + i))
			client, _ := usersAdminClient(t)
			host := locMake(client, models.LocationBuilding, 0, fmt.Sprintf("HOST-%d", i))

			for k := range 6 {
				base := fmt.Sprintf("x%d-%d-%d", i, k, rng.IntN(1000))
				want := strings.ToUpper(base)

				// Location code.
				before := integrityLocationCount(t, client)
				first := integrityVariant(rng, base)
				client.Post("/locations", locForm("Gedung", first, "building", 0)).AssertRedirect("/locations")
				client.AssertDatabaseHas("locations", db.Values{"code": want})

				second := integrityVariant(rng, base)
				client.Post("/locations", locForm("Gedung Lain", second, "building", 0)).AssertInvalid("code")
				if after := integrityLocationCount(t, client); after != before+1 {
					t.Fatalf("location %q then %q: count %d -> %d, want +1", first, second, before, after)
				}

				// Asset code.
				first = integrityVariant(rng, base)
				client.Post("/assets", assetForm(first, host.ID, nil)).AssertRedirectContains("/assets/")
				client.AssertDatabaseHas("assets", db.Values{"asset_code": want})

				second = integrityVariant(rng, base)
				client.Post("/assets", assetForm(second, host.ID, nil)).AssertInvalid("asset_code")
				assets := integrityTake(t, client).assets
				matching := 0
				for _, a := range assets {
					if a.AssetCode == want {
						matching++
					}
				}
				if matching != 1 {
					t.Fatalf("asset %q then %q: %d rows with code %s, want 1", first, second, matching, want)
				}
			}
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 8: Integritas referensial
// **Validates: Requirements 10.6, 10.7, 10.9, 11.4**
func TestPropertyRandomOperationsKeepGraphConsistent(t *testing.T) {
	types := []models.LocationType{models.LocationBuilding, models.LocationFloor, models.LocationArea}

	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(950 + i))
			r := newAuditRun(t)

			for k := range 3 {
				var b models.Location
				in := actions.LocationInput{Name: "Gedung", Code: fmt.Sprintf("B%d-%d", i, k), Type: models.LocationBuilding}
				if err := actions.CreateLocation(r.ctx, &b, in); err != nil {
					t.Fatal(err)
				}
			}

			allAssets := func() []models.Asset {
				assets, err := model.Query[models.Asset]().OrderBy("id").Get(r.ctx)
				if err != nil {
					t.Fatal(err)
				}
				return assets
			}
			pickLocation := func(all []models.Location) int64 {
				if len(all) == 0 || rng.IntN(6) == 0 {
					return missingID
				}
				return all[rng.IntN(len(all))].ID
			}
			assetInput := func(code string, loc int64) actions.AssetInput {
				return actions.AssetInput{
					AssetCode: code, Name: "Aset", Category: "utility", LocationID: loc,
					Status: models.AssetOperational, Criticality: models.CriticalityMedium,
				}
			}
			tolerate := func(step int, err error, allowed ...error) {
				t.Helper()
				var locErr *actions.LocationError
				if err == nil || errors.As(err, &locErr) {
					return
				}
				for _, a := range allowed {
					if errors.Is(err, a) {
						return
					}
				}
				// Missing foreign keys surface as database errors; the next check proves nothing leaked.
				if strings.Contains(strings.ToLower(err.Error()), "constraint") || strings.Contains(strings.ToLower(err.Error()), "foreign") {
					return
				}
				t.Fatalf("step %d: unexpected error %v", step, err)
			}

			for step := range 60 {
				locations, assets := r.allLocations(), allAssets()
				code := fmt.Sprintf("S%d-%d", i, step)

				switch rng.IntN(6) {
				case 0:
					in := actions.LocationInput{Name: code, Code: code, Type: types[rng.IntN(len(types))]}
					if rng.IntN(5) != 0 {
						in.ParentID = ptr(pickLocation(locations))
					}
					var created models.Location
					tolerate(step, actions.CreateLocation(r.ctx, &created, in))
				case 1:
					var created models.Asset
					tolerate(step, actions.CreateAsset(r.ctx, &created, assetInput(code, pickLocation(locations))))
				case 2:
					if len(locations) == 0 {
						continue
					}
					target := locations[rng.IntN(len(locations))]
					inUse := false
					for _, l := range locations {
						inUse = inUse || (l.ParentID != nil && *l.ParentID == target.ID)
					}
					for _, a := range assets {
						inUse = inUse || a.LocationID == target.ID
					}
					err := actions.DeleteLocation(r.ctx, &target)
					if inUse != errors.Is(err, actions.ErrLocationInUse) || (!inUse && err != nil) {
						t.Fatalf("step %d: delete location %d inUse=%v err=%v", step, target.ID, inUse, err)
					}
				case 3:
					if len(assets) == 0 {
						continue
					}
					target := assets[rng.IntN(len(assets))]
					if _, err := actions.DeleteAsset(r.ctx, &target); err != nil {
						t.Fatalf("step %d: %v", step, err)
					}
				case 4:
					if len(assets) == 0 {
						continue
					}
					target := assets[rng.IntN(len(assets))]
					_, err := actions.UpdateAsset(r.ctx, &target, assetInput(target.AssetCode, pickLocation(locations)))
					tolerate(step, err)
				case 5:
					if len(locations) == 0 {
						continue
					}
					target := locations[rng.IntN(len(locations))]
					in := actions.LocationInput{Name: target.Name, Code: target.Code, Type: target.Type}
					if rng.IntN(4) != 0 {
						in.ParentID = ptr(pickLocation(locations))
					}
					tolerate(step, actions.UpdateLocation(r.ctx, &target, in))
				}

				integrityCheckGraph(t, r.allLocations(), allAssets(), step)
			}
		})
	}
}
