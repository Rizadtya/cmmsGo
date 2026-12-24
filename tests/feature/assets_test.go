package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func astMake(client *laraveltest.Client, mutate func(*models.Asset)) models.Asset {
	return client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
		a.Name = "Plain"
		mutate(a)
	}))
}

func astIn(client *laraveltest.Client, loc int64, code string) models.Asset {
	return astMake(client, func(a *models.Asset) { a.AssetCode, a.LocationID = code, loc })
}

func astPath(id int64) string { return fmt.Sprintf("/assets/%d", id) }

func astStored(t *testing.T, client *laraveltest.Client, code string) models.Asset {
	t.Helper()
	a, err := model.Query[models.Asset]().WhereEq("asset_code", code).First(client.Context())
	if err != nil {
		t.Fatalf("asset %s: %v", code, err)
	}
	return a
}

func astLogs(t *testing.T, client *laraveltest.Client, id int64) []models.ActivityLog {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", "asset").WhereEq("entity_id", id).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func TestAssetStoreRejectsInvalidInput(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	astIn(client, location.ID, "TAKEN-1")
	before, _ := model.Query[models.Asset]().Count(client.Context())

	cases := []struct {
		name  string
		field string
		extra map[string]string
	}{
		{"kode kosong", "asset_code", map[string]string{"asset_code": ""}},
		{"kode 51 karakter", "asset_code", map[string]string{"asset_code": strings.Repeat("A", 51)}},
		{"kode bentrok beda huruf", "asset_code", map[string]string{"asset_code": " taken-1 "}},
		{"kode berspasi", "asset_code", map[string]string{"asset_code": "AB C"}},
		{"kode bertitik", "asset_code", map[string]string{"asset_code": "AB.1"}},
		{"kode bergaris miring", "asset_code", map[string]string{"asset_code": "AB/1"}},
		{"kode non-ASCII", "asset_code", map[string]string{"asset_code": "ÄB1"}},
		{"nama kosong", "name", map[string]string{"name": ""}},
		{"nama 151 karakter", "name", map[string]string{"name": strings.Repeat("n", 151)}},
		{"kategori tidak valid", "category", map[string]string{"category": "robot"}},
		{"kategori kosong", "category", map[string]string{"category": ""}},
		{"status tidak valid", "status", map[string]string{"status": "broken"}},
		{"kritikalitas tidak valid", "criticality", map[string]string{"criticality": "urgent"}},
		{"lokasi tidak ada", "location_id", map[string]string{"location_id": "999999"}},
		{"lokasi bukan angka", "location_id", map[string]string{"location_id": "abc"}},
		{"lokasi kosong", "location_id", map[string]string{"location_id": ""}},
		{"brand 101 karakter", "brand", map[string]string{"brand": strings.Repeat("b", 101)}},
		{"model 101 karakter", "model", map[string]string{"model": strings.Repeat("m", 101)}},
		{"serial 101 karakter", "serial_number", map[string]string{"serial_number": strings.Repeat("s", 101)}},
		{"catatan 2001 karakter", "notes", map[string]string{"notes": strings.Repeat("c", 2001)}},
		{"tanggal beli format salah", "purchase_date", map[string]string{"purchase_date": "31-12-2030"}},
		{"tanggal beli tidak ada", "purchase_date", map[string]string{"purchase_date": "2030-02-30"}},
		{"garansi bukan tanggal", "warranty_until", map[string]string{"warranty_until": "abc"}},
		{"garansi sebelum tanggal beli", "warranty_until", map[string]string{"purchase_date": "2030-01-02", "warranty_until": "2030-01-01"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			extra := map[string]string{}
			for k, v := range tc.extra {
				extra[k] = v
			}
			form := assetForm("NEW-1", location.ID, extra)
			client.Post("/assets", form).AssertInvalid(tc.field)
		})
	}

	if after, _ := model.Query[models.Asset]().Count(client.Context()); after != before {
		t.Fatalf("no asset may be stored, %d -> %d", before, after)
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestAssetStoreAcceptsBoundaryLengths(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)

	client.Post("/assets", assetForm(strings.Repeat("a", 50), location.ID, map[string]string{
		"name": strings.Repeat("n", 150), "brand": strings.Repeat("b", 100), "model": strings.Repeat("m", 100),
		"serial_number": strings.Repeat("s", 100), "notes": strings.Repeat("c", 2000),
	})).AssertRedirectContains("/assets/")
	client.AssertDatabaseHas("assets", db.Values{"asset_code": strings.Repeat("A", 50)})
}

func TestAssetStoreCreatesWithToastRedirectAndLog(t *testing.T) {
	client, admin := locAdminClient(t)
	location := client.Create(factories.Location)

	res := client.Post("/assets", assetForm("ast-1000", location.ID, map[string]string{"brand": "Grundfos"}))

	created := astStored(t, client, "AST-1000")
	res.AssertRedirect(astPath(created.ID)).
		AssertFlash("toast", locToast("success", "Aset berhasil dibuat."))

	logs := astLogs(t, client, created.ID)
	if len(logs) != 1 || logs[0].Action != "created" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one created log by the admin, got %+v", logs)
	}
	if got := logs[0].Changes.V["asset_code"]; got.New != "AST-1000" || got.Old != nil {
		t.Fatalf("created log must hold the new code, got %+v", got)
	}
}

func TestAssetUpdateSavesWithToastAndLogsOnlyChangedFields(t *testing.T) {
	client, admin := locAdminClient(t)
	location := client.Create(factories.Location)
	asset := astMake(client, func(a *models.Asset) {
		a.AssetCode, a.LocationID, a.Name = "UPD-1", location.ID, "Pompa Utama"
		a.Category, a.Criticality = "utility", models.CriticalityHigh
	})

	client.Put(astPath(asset.ID), assetForm("upd-1", location.ID, map[string]string{"status": "maintenance"})).
		AssertRedirect(astPath(asset.ID)).
		AssertFlash("toast", locToast("success", "Aset berhasil diperbarui."))

	if astStored(t, client, "UPD-1").Status != models.AssetMaintenance {
		t.Fatal("status must be saved")
	}
	logs := astLogs(t, client, asset.ID)
	if len(logs) != 1 || logs[0].Action != "updated" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one updated log by the admin, got %+v", logs)
	}
	changes := logs[0].Changes.V
	if len(changes) != 1 || changes["status"].Old != "operational" || changes["status"].New != "maintenance" {
		t.Fatalf("log must only hold the status change, got %+v", changes)
	}
}

func TestAssetUpdateWithoutChangesLeavesNoLog(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	asset := astMake(client, func(a *models.Asset) {
		a.AssetCode, a.LocationID, a.Name = "SAME-1", location.ID, "Pompa Utama"
		a.Category, a.Criticality = "utility", models.CriticalityHigh
	})

	client.Put(astPath(asset.ID), assetForm("SAME-1", location.ID, nil)).AssertRedirect(astPath(asset.ID))
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestAssetUpdateRejectsInvalidInputAndCodeOfAnotherAsset(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	astIn(client, location.ID, "ONE-1")
	other := astIn(client, location.ID, "TWO-1")

	client.Put(astPath(other.ID), assetForm("one-1", location.ID, nil)).AssertInvalid("asset_code")
	client.Put(astPath(other.ID), assetForm("TWO-1", location.ID, map[string]string{"status": "x"})).AssertInvalid("status")

	if astStored(t, client, "TWO-1").ID != other.ID {
		t.Fatal("asset must not change")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestAssetDestroyDeletesAndLogs(t *testing.T) {
	client, admin := locAdminClient(t)
	asset := astIn(client, client.Create(factories.Location).ID, "DEL-1")

	client.Delete(astPath(asset.ID)).
		AssertRedirect("/assets").
		AssertFlash("toast", locToast("success", "Aset berhasil dihapus."))

	client.AssertDatabaseMissing("assets", db.Values{"asset_code": "DEL-1"})
	logs := astLogs(t, client, asset.ID)
	if len(logs) != 1 || logs[0].Action != "deleted" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one deleted log, got %+v", logs)
	}
	if logs[0].Changes.V["asset_code"].Old != "DEL-1" {
		t.Fatalf("deleted log must keep the old snapshot, got %+v", logs[0].Changes.V)
	}
}

func TestAssetMissingRecordsReturnNotFound(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)

	client.Get("/assets/999999").AssertNotFound()
	client.Get("/assets/999999/edit").AssertNotFound()
	client.Put("/assets/999999", assetForm("X-1", location.ID, nil)).AssertNotFound()
	client.Delete("/assets/999999").AssertNotFound()
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestAssetIndexFiltersByEachFieldAndCombination(t *testing.T) {
	client, _ := locAdminClient(t)
	l1 := client.Create(factories.Location)
	l2 := client.Create(factories.Location)
	mk := func(code string, loc int64, cat string, st models.AssetStatus, cr models.Criticality) {
		astMake(client, func(a *models.Asset) {
			a.AssetCode, a.LocationID, a.Category, a.Status, a.Criticality = code, loc, cat, st, cr
			a.Name = "Plain " + code
		})
	}
	mk("F-1", l1.ID, "hvac", models.AssetOperational, models.CriticalityLow)
	mk("F-2", l1.ID, "hvac", models.AssetDown, models.CriticalityHigh)
	mk("F-3", l2.ID, "utility", models.AssetDown, models.CriticalityHigh)
	mk("F-4", l2.ID, "utility", models.AssetRetired, models.CriticalityCritical)

	cases := []struct {
		query string
		total int
		first string
	}{
		{"", 4, "F-1"},
		{"status=down", 2, "F-2"},
		{"status=retired", 1, "F-4"},
		{"category=hvac", 2, "F-1"},
		{"category=utility", 2, "F-3"},
		{"criticality=high", 2, "F-2"},
		{"criticality=critical", 1, "F-4"},
		{"location_id=" + locationIDString(l2.ID), 2, "F-3"},
		{"status=down&category=utility", 1, "F-3"},
		{"status=down&criticality=high&location_id=" + locationIDString(l1.ID), 1, "F-2"},
		{"status=down&category=utility&q=f-3", 1, "F-3"},
		{"status=down&category=utility&q=f-2", 0, ""},
		{"status=operational&criticality=high", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			res := client.Get("/assets?"+tc.query).AssertProp("assets.total", tc.total)
			if tc.first != "" {
				res.AssertProp("assets.data.0.asset_code", tc.first)
			}
		})
	}
}

func TestAssetIndexLocationFilterIncludesDescendantsAtEveryLevel(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "B-1")
	floor := locMake(client, models.LocationFloor, building.ID, "L-1")
	area := locMake(client, models.LocationArea, floor.ID, "A-1")
	otherBuilding := locMake(client, models.LocationBuilding, 0, "B-2")
	astIn(client, building.ID, "D-B")
	astIn(client, floor.ID, "D-F")
	astIn(client, area.ID, "D-A")
	astIn(client, otherBuilding.ID, "D-O")

	client.Get("/assets?location_id="+locationIDString(building.ID)).
		AssertProp("assets.total", 3).
		AssertProp("assets.data.0.asset_code", "D-A").
		AssertProp("assets.data.1.asset_code", "D-B").
		AssertProp("assets.data.2.asset_code", "D-F")
	client.Get("/assets?location_id="+locationIDString(floor.ID)).
		AssertProp("assets.total", 2).
		AssertProp("assets.data.0.asset_code", "D-A").
		AssertProp("assets.data.1.asset_code", "D-F")
	client.Get("/assets?location_id="+locationIDString(area.ID)).AssertProp("assets.total", 1)
	client.Get("/assets?location_id="+locationIDString(otherBuilding.ID)).
		AssertProp("assets.total", 1).
		AssertProp("assets.data.0.asset_code", "D-O")
}

func TestAssetSearchMatchesEachColumnCaseInsensitively(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	set := func(code string, mutate func(a *models.Asset)) {
		astMake(client, func(a *models.Asset) { a.AssetCode, a.LocationID = code, location.ID; mutate(a) })
	}
	str := func(s string) *string { return &s }
	set("QCODE-1", func(a *models.Asset) {})
	set("S-2", func(a *models.Asset) { a.Name = "Qname Pump" })
	set("S-3", func(a *models.Asset) { a.SerialNumber = str("QSERIAL9") })
	set("S-4", func(a *models.Asset) { a.Brand = str("Qbrand") })
	set("S-5", func(a *models.Asset) { a.Model = str("Qmodel") })
	set("S-6", func(a *models.Asset) {})

	cases := []struct{ q, code string }{
		{"qcode", "QCODE-1"}, {"QCODE-1", "QCODE-1"},
		{"qname", "S-2"}, {"QNAME PUMP", "S-2"},
		{"qserial", "S-3"}, {"QsErIaL9", "S-3"},
		{"qbrand", "S-4"}, {"QBRAND", "S-4"},
		{"qmodel", "S-5"}, {"QMODEL", "S-5"},
	}
	for _, tc := range cases {
		t.Run(tc.q, func(t *testing.T) {
			client.Get("/assets?q="+url.QueryEscape(tc.q)).
				AssertProp("assets.total", 1).
				AssertProp("assets.data.0.asset_code", tc.code)
		})
	}
	client.Get("/assets?q=tidak-ada-sama-sekali").AssertProp("assets.total", 0)
}

func TestAssetSearchTreatsSpecialCharactersAsLiteralText(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	str := func(s string) *string { return &s }
	brands := map[string]string{
		"W-1": "50% off", "W-2": "50X off", "W-3": "a_b", "W-4": "aXb",
		"W-5": `back\slash`, "W-6": "it's", "W-7": `say "hi"`, "W-8": "plain",
	}
	for code, brand := range brands {
		astMake(client, func(a *models.Asset) { a.AssetCode, a.LocationID, a.Brand = code, location.ID, str(brand) })
	}

	cases := []struct{ q, code string }{
		{"50%", "W-1"}, {"%", "W-1"}, {"a_b", "W-3"}, {"_", "W-3"},
		{`\`, "W-5"}, {`k\s`, "W-5"}, {"'", "W-6"}, {"it's", "W-6"}, {`"`, "W-7"}, {`"hi"`, "W-7"},
	}
	for _, tc := range cases {
		t.Run(tc.q, func(t *testing.T) {
			client.Get("/assets?q="+url.QueryEscape(tc.q)).
				AssertProp("assets.total", 1).
				AssertProp("assets.data.0.asset_code", tc.code)
		})
	}
}

func TestAssetIndexPaginatesDeterministically(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	// Created in reverse so insertion order cannot explain the sort.
	for i := 40; i >= 1; i-- {
		astIn(client, location.ID, fmt.Sprintf("PG-%02d", i))
	}

	for page, size := range map[int]int{1: 15, 2: 15, 3: 10} {
		res := client.Get(fmt.Sprintf("/assets?page=%d", page)).
			AssertProp("assets.total", 40).
			AssertProp("assets.per_page", 15).
			AssertProp("assets.current_page", page)
		for i := range size {
			res.AssertProp(fmt.Sprintf("assets.data.%d.asset_code", i), fmt.Sprintf("PG-%02d", (page-1)*15+i+1))
		}
		res.AssertPropMissing(fmt.Sprintf("assets.data.%d", size))
	}
}

func TestAssetIndexIgnoresInvalidFiltersAndClampsPage(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	for i := 1; i <= 20; i++ {
		astIn(client, location.ID, fmt.Sprintf("IG-%02d", i))
	}

	client.Get("/assets?status=foo&category=zzz&criticality=x&location_id=abc&page=abc").
		AssertProp("assets.total", 20).
		AssertProp("assets.current_page", 1)
	client.Get("/assets?q="+strings.Repeat("x", 101)).AssertProp("assets.total", 20)
	client.Get("/assets?q="+strings.Repeat("x", 100)).AssertProp("assets.total", 0)
	client.Get("/assets?page=0").AssertProp("assets.current_page", 1)
	client.Get("/assets?page=-3").AssertProp("assets.current_page", 1)
	client.Get("/assets?page=99").
		AssertProp("assets.current_page", 2).
		AssertProp("assets.data.0.asset_code", "IG-16").
		AssertProp("assets.data.4.asset_code", "IG-20")
}

func TestAssetIndexRowsCarryOnlyAllowedFields(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	str := func(s string) *string { return &s }
	astMake(client, func(a *models.Asset) {
		a.AssetCode, a.LocationID = "ROW-1", location.ID
		a.Brand, a.Model, a.SerialNumber = str("B"), str("M"), str("S")
		a.Notes, a.PhotoPath = str("rahasia"), str("assets/foto.png")
	})

	client.Get("/assets").
		AssertInertia("Assets/Index").
		AssertProp("assets.data.0.asset_code", "ROW-1").
		AssertProp("assets.data.0.has_photo", true).
		AssertProp("assets.data.0.location.code", location.Code).
		AssertPropMissing("assets.data.0.photo_path").
		AssertPropMissing("assets.data.0.brand").
		AssertPropMissing("assets.data.0.model").
		AssertPropMissing("assets.data.0.serial_number").
		AssertPropMissing("assets.data.0.notes").
		AssertPropMissing("assets.data.0.purchase_date").
		AssertPropMissing("assets.data.0.warranty_until")
}

func TestAssetShowReturnsLocationPathFromTopLevel(t *testing.T) {
	client, _ := locAdminClient(t)
	building := locMake(client, models.LocationBuilding, 0, "B-1")
	floor := locMake(client, models.LocationFloor, building.ID, "L-1")
	area := locMake(client, models.LocationArea, floor.ID, "A-1")
	asset := astIn(client, area.ID, "PATH-1")
	rootAsset := astIn(client, building.ID, "PATH-2")

	client.Get(astPath(asset.ID)).
		AssertInertia("Assets/Show").
		AssertProp("location_path.0.code", "B-1").
		AssertProp("location_path.0.type", "building").
		AssertProp("location_path.1.code", "L-1").
		AssertProp("location_path.2.code", "A-1").
		AssertPropMissing("location_path.3").
		AssertPropMissing("asset.photo_path")
	client.Get(astPath(rootAsset.ID)).
		AssertProp("location_path.0.code", "B-1").
		AssertPropMissing("location_path.1")
}

func TestAssetFormPagesRenderTheirComponents(t *testing.T) {
	client, _ := locAdminClient(t)
	location := client.Create(factories.Location)
	asset := astIn(client, location.ID, "FORM-1")

	client.Get("/assets/create").
		AssertInertia("Assets/Create").
		AssertProp("asset", nil).
		AssertProp("has_photo", false).
		AssertProp("locations.0.id", location.ID).
		AssertProp("options.statuses.0", "operational")
	client.Get(astPath(asset.ID)+"/edit").
		AssertInertia("Assets/Edit").
		AssertProp("asset.asset_code", "FORM-1").
		AssertProp("has_photo", false).
		AssertPropMissing("asset.photo_path")
}

func TestAssetShowLoadsActivityNewestFirstWithUserName(t *testing.T) {
	client, admin := locAdminClient(t)
	location := client.Create(factories.Location)

	client.Post("/assets", assetForm("ACT-1", location.ID, nil)).AssertRedirectContains("/assets/")
	asset := astStored(t, client, "ACT-1")
	client.Put(astPath(asset.ID), assetForm("ACT-1", location.ID, map[string]string{"status": "maintenance"})).
		AssertRedirect(astPath(asset.ID))
	client.Put(astPath(asset.ID), assetForm("ACT-1", location.ID, map[string]string{"status": "down"})).
		AssertRedirect(astPath(asset.ID))

	client.Get(astPath(asset.ID)).
		AssertDeferred("activity").
		LoadDeferredProps().
		AssertProp("activity.0.action", "updated").
		AssertProp("activity.0.changes.status.new", "down").
		AssertProp("activity.0.user.name", admin.Name).
		AssertProp("activity.1.changes.status.new", "maintenance").
		AssertProp("activity.2.action", "created").
		AssertPropMissing("activity.3")
}

func TestAssetShowActivityIsLimitedToFiftyNewest(t *testing.T) {
	client, admin := locAdminClient(t)
	asset := astIn(client, client.Create(factories.Location).ID, "LIM-1")
	other := astIn(client, asset.LocationID, "LIM-2")
	for i := 1; i <= 55; i++ {
		entry := models.ActivityLog{
			UserID: &admin.ID, Action: "updated", EntityType: "asset", EntityID: asset.ID,
			Changes: db.JSON[map[string]models.FieldChange]{V: map[string]models.FieldChange{
				"notes": {Old: fmt.Sprint(i - 1), New: fmt.Sprint(i)},
			}},
		}
		if err := model.Create(client.Context(), &entry); err != nil {
			t.Fatal(err)
		}
	}
	noise := models.ActivityLog{UserID: &admin.ID, Action: "updated", EntityType: "asset", EntityID: other.ID}
	if err := model.Create(client.Context(), &noise); err != nil {
		t.Fatal(err)
	}

	client.Get(astPath(asset.ID)).
		LoadDeferredProps().
		AssertProp("activity.0.changes.notes.new", "55").
		AssertProp("activity.49.changes.notes.new", "6").
		AssertPropMissing("activity.50")
}
