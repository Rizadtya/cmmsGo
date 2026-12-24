package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	locInUse         = "Lokasi masih memiliki sub-lokasi atau aset."
	locBuildingRoot  = "Gedung tidak boleh memiliki induk."
	locFloorInside   = "Lantai harus berada di dalam gedung."
	locAreaInside    = "Area harus berada di dalam lantai atau gedung."
	locInvalidParent = "Induk tidak valid."
	locTypeLocked    = "Tipe tidak dapat diubah karena lokasi memiliki sub-lokasi."
)

func locForm(name, code, typ string, parentID int64) url.Values {
	form := url.Values{"name": {name}, "code": {code}, "type": {typ}}
	if parentID != 0 {
		form.Set("parent_id", strconv.FormatInt(parentID, 10))
	}
	return form
}

func locAdminClient(t *testing.T) (*laraveltest.Client, models.User) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	return client.ActingAs(&admin), admin
}

func locMake(client *laraveltest.Client, typ models.LocationType, parentID int64, code string) models.Location {
	return client.Create(factories.Location, func(l *models.Location) {
		l.Type = typ
		l.Code = code
		if parentID != 0 {
			l.ParentID = &parentID
		}
	})
}

func locStored(t *testing.T, client *laraveltest.Client, id int64) models.Location {
	t.Helper()
	l, err := model.Query[models.Location]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func locLogs(t *testing.T, client *laraveltest.Client, id int64) []models.ActivityLog {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", "location").WhereEq("entity_id", id).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func locToast(kind, message string) map[string]string {
	return map[string]string{"type": kind, "message": message}
}

func locPath(id int64) string { return fmt.Sprintf("/locations/%d", id) }

func TestLocationsStoreHierarchyCombinations(t *testing.T) {
	cases := []struct {
		typ        string
		parentType models.LocationType // "" = tanpa induk
		wantField  string
		wantMsg    string
	}{
		{"building", "", "", ""},
		{"building", models.LocationBuilding, "parent_id", locBuildingRoot},
		{"building", models.LocationFloor, "parent_id", locBuildingRoot},
		{"building", models.LocationArea, "parent_id", locBuildingRoot},
		{"floor", "", "parent_id", locFloorInside},
		{"floor", models.LocationBuilding, "", ""},
		{"floor", models.LocationFloor, "parent_id", locFloorInside},
		{"floor", models.LocationArea, "parent_id", locFloorInside},
		{"area", "", "parent_id", locAreaInside},
		{"area", models.LocationBuilding, "", ""},
		{"area", models.LocationFloor, "", ""},
		{"area", models.LocationArea, "parent_id", locAreaInside},
	}

	for _, tc := range cases {
		name := fmt.Sprintf("%s di bawah %q", tc.typ, tc.parentType)
		t.Run(name, func(t *testing.T) {
			client, admin := locAdminClient(t)

			var parentID int64
			if tc.parentType != "" {
				building := locMake(client, models.LocationBuilding, 0, "PB")
				switch tc.parentType {
				case models.LocationBuilding:
					parentID = building.ID
				case models.LocationFloor:
					parentID = locMake(client, models.LocationFloor, building.ID, "PF").ID
				case models.LocationArea:
					parentID = locMake(client, models.LocationArea, building.ID, "PA").ID
				}
			}
			before, err := model.Query[models.Location]().Count(client.Context())
			if err != nil {
				t.Fatal(err)
			}

			resp := client.Post("/locations", locForm("Lokasi Uji", "NEW-1", tc.typ, parentID))

			if tc.wantField != "" {
				resp.AssertInvalidMessage(tc.wantField, tc.wantMsg)
				client.AssertDatabaseMissing("locations", db.Values{"code": "NEW-1"})
				client.AssertDatabaseCount("activity_logs", 0)
				return
			}

			resp.AssertRedirect("/locations").AssertFlash("toast", locToast("success", "Lokasi berhasil dibuat."))
			created, err := model.Query[models.Location]().WhereEq("code", "NEW-1").First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if string(created.Type) != tc.typ {
				t.Fatalf("type = %q, want %q", created.Type, tc.typ)
			}
			if (created.ParentID == nil) != (parentID == 0) || (parentID != 0 && *created.ParentID != parentID) {
				t.Fatalf("parent_id = %v, want %d", created.ParentID, parentID)
			}
			if after, _ := model.Query[models.Location]().Count(client.Context()); after != before+1 {
				t.Fatalf("expected exactly one new location, %d -> %d", before, after)
			}
			logs := locLogs(t, client, created.ID)
			if len(logs) != 1 || logs[0].Action != "created" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
				t.Fatalf("expected one created log by the admin, got %+v", logs)
			}
		})
	}
}

func TestLocationsStoreRejectsUnknownParent(t *testing.T) {
	client, _ := locAdminClient(t)

	client.Post("/locations", locForm("Lantai", "F-1", "floor", 999999)).AssertInvalid("parent_id")
	client.AssertDatabaseMissing("locations", db.Values{"code": "F-1"})
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsStoreValidatesFields(t *testing.T) {
	client, _ := locAdminClient(t)
	locMake(client, models.LocationBuilding, 0, "TAKEN")
	valid := func() url.Values { return locForm("Gedung A", "GA", "building", 0) }

	cases := []struct {
		name   string
		field  string
		mutate func(url.Values)
	}{
		{"name kosong", "name", func(f url.Values) { f.Set("name", "") }},
		{"name hanya spasi", "name", func(f url.Values) { f.Set("name", "   ") }},
		{"name 151 karakter", "name", func(f url.Values) { f.Set("name", strings.Repeat("a", 151)) }},
		{"code kosong", "code", func(f url.Values) { f.Set("code", "") }},
		{"code hanya spasi", "code", func(f url.Values) { f.Set("code", "   ") }},
		{"code 51 karakter", "code", func(f url.Values) { f.Set("code", strings.Repeat("A", 51)) }},
		{"code sudah dipakai", "code", func(f url.Values) { f.Set("code", "TAKEN") }},
		{"code sudah dipakai beda huruf", "code", func(f url.Values) { f.Set("code", "taken") }},
		{"code sudah dipakai dengan spasi", "code", func(f url.Values) { f.Set("code", "  taken ") }},
		{"type kosong", "type", func(f url.Values) { f.Set("type", "") }},
		{"type tidak valid", "type", func(f url.Values) { f.Set("type", "room") }},
		{"parent_id bukan angka", "parent_id", func(f url.Values) { f.Set("parent_id", "abc") }},
		{"parent_id tidak ada", "parent_id", func(f url.Values) { f.Set("parent_id", "999999") }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form := valid()
			tc.mutate(form)
			client.Post("/locations", form).AssertInvalid(tc.field)
		})
	}

	client.AssertDatabaseCount("locations", 1)
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsCodeBoundaryLengthsAreAccepted(t *testing.T) {
	client, _ := locAdminClient(t)

	client.Post("/locations", locForm(strings.Repeat("n", 150), strings.Repeat("a", 50), "building", 0)).AssertRedirect("/locations")
	client.AssertDatabaseHas("locations", db.Values{"code": strings.Repeat("A", 50)})
}

func TestLocationsStoreTrimsAndUppercasesCode(t *testing.T) {
	client, _ := locAdminClient(t)

	client.Post("/locations", locForm("Gedung A", "  gd-a1 ", "building", 0)).AssertRedirect("/locations")
	client.AssertDatabaseHas("locations", db.Values{"code": "GD-A1"})

	client.Post("/locations", locForm("Gedung Lain", "gd-A1", "building", 0)).AssertInvalid("code")
	client.AssertDatabaseCount("locations", 1)
}

func TestLocationsUpdateKeepsOwnCodeAndLogsChange(t *testing.T) {
	client, admin := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")

	client.Put(locPath(building.ID), locForm("Nama Baru", "gd-1", "building", 0)).
		AssertRedirect("/locations").
		AssertFlash("toast", locToast("success", "Lokasi berhasil diperbarui."))

	stored := locStored(t, client, building.ID)
	if stored.Name != "Nama Baru" || stored.Code != "GD-1" {
		t.Fatalf("update not saved: %+v", stored)
	}
	logs := locLogs(t, client, building.ID)
	if len(logs) != 1 || logs[0].Action != "updated" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one updated log by the admin, got %+v", logs)
	}
}

func TestLocationsUpdateRejectsCodeOfAnotherLocation(t *testing.T) {
	client, _ := locAdminClient(t)
	locMake(client, models.LocationBuilding, 0, "GD-1")
	other := locMake(client, models.LocationBuilding, 0, "GD-2")

	client.Put(locPath(other.ID), locForm(other.Name, "gd-1", "building", 0)).AssertInvalid("code")

	if locStored(t, client, other.ID).Code != "GD-2" {
		t.Fatal("code must not change")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsUpdateWithoutChangesWritesNoLog(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")

	client.Put(locPath(building.ID), locForm(building.Name, "GD-1", "building", 0)).AssertRedirect("/locations")
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsUpdateValidatesHierarchy(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	floor := locMake(client, models.LocationFloor, building.ID, "LT-1")

	client.Put(locPath(floor.ID), locForm(floor.Name, "LT-1", "floor", 0)).
		AssertInvalidMessage("parent_id", locFloorInside)
	client.Put(locPath(building.ID), locForm(building.Name, "GD-1", "building", floor.ID)).
		AssertInvalidMessage("parent_id", locInvalidParent)

	if p := locStored(t, client, floor.ID).ParentID; p == nil || *p != building.ID {
		t.Fatal("parent must not change")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsTypeCannotChangeWhenLocationHasChildren(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	locMake(client, models.LocationFloor, building.ID, "LT-1")

	client.Put(locPath(building.ID), locForm(building.Name, "GD-1", "floor", 0)).
		AssertInvalidMessage("type", locTypeLocked)

	if locStored(t, client, building.ID).Type != models.LocationBuilding {
		t.Fatal("type must not change")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsTypeCanChangeWhenLocationHasNoChildren(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	other := locMake(client, models.LocationBuilding, 0, "GD-2")

	client.Put(locPath(other.ID), locForm(other.Name, "GD-2", "floor", building.ID)).AssertRedirect("/locations")

	if locStored(t, client, other.ID).Type != models.LocationFloor {
		t.Fatal("type should have changed")
	}
}

func TestLocationsCannotBeTheirOwnParentOrUnderTheirDescendants(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	floor := locMake(client, models.LocationFloor, building.ID, "LT-1")
	area := locMake(client, models.LocationArea, floor.ID, "AR-1")

	// Diri sendiri.
	client.Put(locPath(floor.ID), locForm(floor.Name, "LT-1", "floor", floor.ID)).
		AssertInvalidMessage("parent_id", locInvalidParent)
	client.Put(locPath(area.ID), locForm(area.Name, "AR-1", "area", area.ID)).
		AssertInvalidMessage("parent_id", locInvalidParent)

	// Turunan langsung dan tidak langsung.
	client.Put(locPath(floor.ID), locForm(floor.Name, "LT-1", "floor", area.ID)).
		AssertInvalidMessage("parent_id", locInvalidParent)
	client.Put(locPath(building.ID), locForm(building.Name, "GD-1", "building", area.ID)).
		AssertInvalidMessage("parent_id", locInvalidParent)

	if p := locStored(t, client, floor.ID).ParentID; p == nil || *p != building.ID {
		t.Fatal("floor parent must not change")
	}
	if locStored(t, client, building.ID).ParentID != nil {
		t.Fatal("building must stay a root")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsDestroyIsRejectedWhenLocationHasChildren(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	locMake(client, models.LocationFloor, building.ID, "LT-1")

	client.Delete(locPath(building.ID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("error", locInUse))

	locStored(t, client, building.ID)
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsDestroyIsRejectedWhenLocationHasAssets(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	asset := client.Create(factories.Asset, func(a *models.Asset) { a.LocationID = building.ID })

	client.Delete(locPath(building.ID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("error", locInUse))

	locStored(t, client, building.ID)
	client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsDestroyRemovesLocationAndLogsDeleted(t *testing.T) {
	client, admin := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	floor := locMake(client, models.LocationFloor, building.ID, "LT-1")

	client.Delete(locPath(floor.ID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("success", "Lokasi berhasil dihapus."))

	client.AssertDatabaseMissing("locations", db.Values{"id": floor.ID})
	client.AssertDatabaseHas("locations", db.Values{"id": building.ID})

	logs := locLogs(t, client, floor.ID)
	if len(logs) != 1 || logs[0].Action != "deleted" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one deleted log by the admin, got %+v", logs)
	}
	if logs[0].CreatedAt.IsZero() {
		t.Fatal("log must have a timestamp")
	}

	// Setelah anak terakhir hilang, induknya bisa dihapus.
	client.Delete(locPath(building.ID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("success", "Lokasi berhasil dihapus."))
	client.AssertDatabaseMissing("locations", db.Values{"id": building.ID})
}

func TestLocationsDestroyReturnsNotFoundForUnknownLocation(t *testing.T) {
	client, _ := locAdminClient(t)

	client.Delete("/locations/999999").AssertNotFound()
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestLocationsShowListsPathChildrenAndAssetCount(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	floor := locMake(client, models.LocationFloor, building.ID, "LT-1")
	// Dibuat tidak berurutan agar urutan code terlihat.
	locMake(client, models.LocationArea, floor.ID, "AR-B")
	locMake(client, models.LocationArea, floor.ID, "AR-A")
	for range 3 {
		client.Create(factories.Asset, func(a *models.Asset) { a.LocationID = floor.ID })
	}
	client.Create(factories.Asset) // aset di lokasi lain tidak dihitung

	client.Get(locPath(floor.ID)).
		AssertInertia("Locations/Show").
		AssertProp("location.id", floor.ID).
		AssertProp("location.code", "LT-1").
		AssertProp("path.0.id", building.ID).
		AssertProp("path.0.code", "GD-1").
		AssertPropMissing("path.1").
		AssertProp("children.0.code", "AR-A").
		AssertProp("children.1.code", "AR-B").
		AssertPropMissing("children.2").
		AssertProp("asset_count", 3)

	client.Get(locPath(building.ID)).
		AssertPropMissing("path.0").
		AssertProp("children.0.code", "LT-1").
		AssertPropMissing("children.1").
		AssertProp("asset_count", 0)
}

func TestLocationsShowOrdersPathFromRootToParent(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")
	floor := locMake(client, models.LocationFloor, building.ID, "LT-1")
	area := locMake(client, models.LocationArea, floor.ID, "AR-1")

	client.Get(locPath(area.ID)).
		AssertProp("path.0.code", "GD-1").
		AssertProp("path.1.code", "LT-1").
		AssertPropMissing("path.2")
}

func TestLocationsShowReturnsNotFoundForUnknownLocation(t *testing.T) {
	client, _ := locAdminClient(t)

	client.Get("/locations/999999").AssertNotFound()
}

func TestLocationsIndexIsOrderedByCode(t *testing.T) {
	client, _ := locAdminClient(t)
	locMake(client, models.LocationBuilding, 0, "GD-C")
	locMake(client, models.LocationBuilding, 0, "GD-A")
	locMake(client, models.LocationBuilding, 0, "GD-B")

	client.Get("/locations").
		AssertInertia("Locations/Index").
		AssertProp("locations.0.code", "GD-A").
		AssertProp("locations.1.code", "GD-B").
		AssertProp("locations.2.code", "GD-C").
		AssertPropMissing("locations.3")
}

func TestLocationsFormPagesRenderForAdmin(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "GD-1")

	client.Get("/locations/create").
		AssertInertia("Locations/Create").
		AssertProp("location", nil).
		AssertProp("parents.0.id", building.ID)
	client.Get(locPath(building.ID)+"/edit").
		AssertInertia("Locations/Edit").
		AssertProp("location.id", building.ID).
		AssertProp("parents.0.id", building.ID)
}

func TestLocationsAreReadableButNotWritableByTechniciansAndRequesters(t *testing.T) {
	roles := map[string]func(*factory.Faker, *models.User){
		"technician": factories.AsTechnician,
		"requester":  factories.AsRequester,
	}

	for name, state := range roles {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			actor := client.Create(factories.User.State(state))
			building := locMake(client, models.LocationBuilding, 0, "GD-1")
			floor := locMake(client, models.LocationFloor, building.ID, "LT-1")
			empty := locMake(client, models.LocationBuilding, 0, "GD-KOSONG")
			client = client.ActingAs(&actor)

			client.Get("/locations").AssertOK().AssertProp("locations.0.code", "GD-1")
			client.Get(locPath(floor.ID)).AssertOK().AssertProp("location.code", "LT-1")

			client.Get("/locations/create").AssertForbidden()
			client.Post("/locations", locForm("Baru", "NEW-1", "building", 0)).AssertForbidden()
			client.Get(locPath(floor.ID) + "/edit").AssertForbidden()
			client.Put(locPath(floor.ID), locForm("Diubah", "LT-9", "floor", building.ID)).AssertForbidden()
			client.Delete(locPath(empty.ID)).AssertForbidden()

			client.AssertDatabaseCount("locations", 3)
			client.AssertDatabaseCount("activity_logs", 0)
			client.AssertDatabaseMissing("locations", db.Values{"code": "NEW-1"})
			client.AssertDatabaseHas("locations", db.Values{"id": empty.ID})
			if stored := locStored(t, client, floor.ID); stored.Name != floor.Name || stored.Code != "LT-1" {
				t.Fatalf("location must be untouched: %+v", stored)
			}
		})
	}
}
