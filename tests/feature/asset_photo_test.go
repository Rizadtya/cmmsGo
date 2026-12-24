package feature_test

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// multipartPut sends the same multipart PUT a browser sends for an Inertia form.
func multipartPut(client *laraveltest.Client, path string, fields url.Values, file webtest.File) *webtest.Response {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for k, vs := range fields {
		for _, v := range vs {
			_ = form.WriteField(k, v)
		}
	}
	part, _ := form.CreateFormFile(file.Field, file.Name)
	_, _ = part.Write(file.Content)
	_ = form.Close()

	req := httptest.NewRequest(http.MethodPut, path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return client.Do(req)
}

func storedAsset(t *testing.T, client *laraveltest.Client, code string) models.Asset {
	t.Helper()
	asset, err := model.Query[models.Asset]().WhereEq("asset_code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return asset
}

func TestAssetPhotoLifecycle(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := base.Create(factories.User.State(factories.AsAdmin))
	location := base.Create(factories.Location)
	client := base.ActingAs(&admin)

	img := webtest.FakeImage("photo", "a.png", 8, 8)
	client.Upload("/assets", assetForm("PH-1", location.ID, nil), img).AssertRedirectContains("/assets/")
	asset := storedAsset(t, client, "PH-1")
	if asset.PhotoPath == nil {
		t.Fatal("expected photo_path to be set")
	}
	first := *asset.PhotoPath
	client.Disk("local").AssertExists(first)

	client.Get(astPath(asset.ID)+"/photo").AssertOK().AssertHeader("Content-Type", "image/png")

	// A multipart PUT replaces the photo and deletes the old file after commit.
	multipartPut(client, astPath(asset.ID), assetForm("PH-1", location.ID, nil), webtest.FakeImage("photo", "b.png", 9, 9)).
		AssertRedirectContains("/assets/")
	asset = storedAsset(t, client, "PH-1")
	if asset.PhotoPath == nil || *asset.PhotoPath == first {
		t.Fatalf("expected a new photo path, got %v", asset.PhotoPath)
	}
	client.Disk("local").AssertMissing(first).AssertExists(*asset.PhotoPath)

	// A failed update (invalid status) leaves the stored photo and drops the new upload.
	current := *asset.PhotoPath
	multipartPut(client, astPath(asset.ID), assetForm("PH-1", location.ID, map[string]string{"status": "x"}), img).
		AssertInvalid("status")
	client.Disk("local").AssertExists(current)

	client.Delete(astPath(asset.ID) + "/photo").AssertRedirectContains("/assets/")
	client.Disk("local").AssertMissing(current)
	client.Get(astPath(asset.ID) + "/photo").AssertNotFound()

	client.Upload("/assets", assetForm("PH-2", location.ID, nil), img)
	second := storedAsset(t, client, "PH-2")
	path := *second.PhotoPath
	client.Delete(astPath(second.ID)).AssertRedirect("/assets")
	client.Disk("local").AssertMissing(path)
}

func TestAssetPhotoRejectsInvalidAndOtherRoles(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := base.Create(factories.User.State(factories.AsAdmin))
	requester := base.Create(factories.User.State(factories.AsRequester))
	location := base.Create(factories.Location)

	client := base.ActingAs(&admin)
	client.Upload("/assets", assetForm("PH-3", location.ID, nil),
		webtest.FakeFile("photo", "x.png", 10)).AssertInvalid("photo")
	client.Upload("/assets", assetForm("PH-3", location.ID, nil),
		webtest.FakeFile("photo", "big.png", 3000)).AssertInvalid("photo")

	client.Upload("/assets", assetForm("PH-4", location.ID, nil), webtest.FakeImage("photo", "a.png", 4, 4))
	asset := storedAsset(t, client, "PH-4")

	other := base.ActingAs(&requester)
	other.Get(astPath(asset.ID) + "/photo").AssertOK()
	other.Delete(astPath(asset.ID) + "/photo").AssertForbidden()
}

// photoFile builds a real upload of the given format. padKB pads the file with
// trailing zeros up to exactly that many kilobytes (0 keeps the natural size).
func photoFile(t *testing.T, format, name string, padKB int) webtest.File {
	t.Helper()
	var content []byte
	switch format {
	case "png":
		content = webtest.FakeImage("photo", "x.png", 8, 8).Content
	case "jpeg":
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
			t.Fatal(err)
		}
		content = buf.Bytes()
	case "webp":
		content = append([]byte("RIFF\x1a\x00\x00\x00WEBPVP8 "), make([]byte, 32)...)
	default:
		t.Fatalf("unknown format %q", format)
	}
	if padKB > 0 {
		content = append(content, make([]byte, padKB*1024-len(content))...)
	}
	return webtest.File{Field: "photo", Name: name, Content: content}
}

// diskFiles lists every file stored under the asset photo directory.
func diskFiles(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()
	var files []string
	for path, err := range client.Disk("local").AllFiles(client.Context(), "assets") {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	return files
}

func photoActingAs(base *laraveltest.Client, state func(*factory.Faker, *models.User)) *laraveltest.Client {
	user := base.Create(factories.User.State(state))
	return base.ActingAs(&user)
}

func TestAssetPhotoAcceptsAllowedFormatsAndSizeBoundary(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	client := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	cases := []struct {
		name string
		file webtest.File
	}{
		{"png", photoFile(t, "png", "a.png", 0)},
		{"jpg", photoFile(t, "jpeg", "a.jpg", 0)},
		{"jpeg", photoFile(t, "jpeg", "a.jpeg", 0)},
		{"webp", photoFile(t, "webp", "a.webp", 0)},
		{"tepat 2048 KB", photoFile(t, "png", "edge.png", 2048)},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code := fmt.Sprintf("FMT-%d", i)
			client.Upload("/assets", assetForm(code, location.ID, nil), tc.file).AssertRedirectContains("/assets/")
			asset := astStored(t, client, code)
			if asset.PhotoPath == nil {
				t.Fatal("expected photo_path to be stored")
			}
			client.Disk("local").AssertExists(*asset.PhotoPath)
		})
	}

	t.Run("2049 KB ditolak", func(t *testing.T) {
		before := len(diskFiles(t, client))
		client.Upload("/assets", assetForm("FMT-BIG", location.ID, nil), photoFile(t, "png", "big.png", 2049)).
			AssertInvalid("photo")
		if after := len(diskFiles(t, client)); after != before {
			t.Fatalf("rejected upload must not be stored, %d -> %d files", before, after)
		}
	})

	t.Run("gif ditolak", func(t *testing.T) {
		gif := webtest.File{Field: "photo", Name: "a.gif", Content: []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")}
		client.Upload("/assets", assetForm("FMT-GIF", location.ID, nil), gif).AssertInvalid("photo")
	})

	t.Run("bukan gambar berekstensi png ditolak", func(t *testing.T) {
		text := webtest.File{Field: "photo", Name: "a.png", Content: []byte("bukan gambar, hanya teks")}
		client.Upload("/assets", assetForm("FMT-TXT", location.ID, nil), text).AssertInvalid("photo")
		client.AssertDatabaseMissing("assets", db.Values{"asset_code": "FMT-TXT"})
	})
}

func TestAssetPhotoUsesRandomServerGeneratedName(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	client := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	for _, code := range []string{"RND-1", "RND-2"} {
		client.Upload("/assets", assetForm(code, location.ID, nil), photoFile(t, "png", "laporan-rahasia.png", 0))
	}
	one, two := *astStored(t, client, "RND-1").PhotoPath, *astStored(t, client, "RND-2").PhotoPath

	if one == two {
		t.Fatalf("same original name must still get distinct stored names, both %q", one)
	}
	for _, path := range []string{one, two} {
		if strings.Contains(path, "laporan") || strings.Contains(path, "rahasia") {
			t.Fatalf("stored path %q leaks the client file name", path)
		}
		if !strings.HasPrefix(path, "assets/") {
			t.Fatalf("stored path %q must live under assets/", path)
		}
	}
}

func TestAssetUpdateAcceptsMultipartPut(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	client := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	client.Upload("/assets", assetForm("MP-1", location.ID, nil), photoFile(t, "png", "a.png", 0))
	asset := astStored(t, client, "MP-1")
	first := *asset.PhotoPath

	// With a file: text fields and the photo are both replaced.
	multipartPut(client, astPath(asset.ID), assetForm("MP-1", location.ID, map[string]string{"name": "Pompa Baru"}),
		photoFile(t, "jpeg", "b.jpg", 0)).AssertRedirect(astPath(asset.ID))
	asset = astStored(t, client, "MP-1")
	if asset.Name != "Pompa Baru" {
		t.Fatalf("expected the text field to change, got %q", asset.Name)
	}
	if asset.PhotoPath == nil || *asset.PhotoPath == first {
		t.Fatalf("expected a replaced photo, got %v", asset.PhotoPath)
	}
	client.Disk("local").AssertMissing(first).AssertExists(*asset.PhotoPath)
	second := *asset.PhotoPath

	// Without a file: the stored photo is kept.
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for k, vs := range assetForm("MP-1", location.ID, map[string]string{"name": "Pompa Tiga"}) {
		_ = form.WriteField(k, vs[0])
	}
	_ = form.Close()
	req := httptest.NewRequest(http.MethodPut, astPath(asset.ID), &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	client.Do(req).AssertRedirect(astPath(asset.ID))

	asset = astStored(t, client, "MP-1")
	if asset.Name != "Pompa Tiga" {
		t.Fatalf("expected the text field to change, got %q", asset.Name)
	}
	if asset.PhotoPath == nil || *asset.PhotoPath != second {
		t.Fatalf("photo must be kept without a new file, got %v", asset.PhotoPath)
	}
	client.Disk("local").AssertExists(second)
}

func TestAssetPhotoDeleteByRole(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	admin.Upload("/assets", assetForm("DEL-1", location.ID, nil), photoFile(t, "png", "a.png", 0))
	asset := astStored(t, admin, "DEL-1")
	path := *asset.PhotoPath
	logsBefore := len(astLogs(t, admin, asset.ID))

	for name, state := range map[string]func(*factory.Faker, *models.User){
		"technician": factories.AsTechnician, "requester": factories.AsRequester,
	} {
		t.Run(name, func(t *testing.T) {
			photoActingAs(base, state).Delete(astPath(asset.ID) + "/photo").AssertForbidden()

			admin.Disk("local").AssertExists(path)
			if got := astStored(t, admin, "DEL-1"); got.PhotoPath == nil || *got.PhotoPath != path {
				t.Fatalf("photo must stay, got %v", got.PhotoPath)
			}
			if n := len(astLogs(t, admin, asset.ID)); n != logsBefore {
				t.Fatalf("a forbidden request must not log, %d -> %d", logsBefore, n)
			}
		})
	}

	admin.Delete(astPath(asset.ID) + "/photo").AssertRedirectContains("/assets/")
	admin.Disk("local").AssertMissing(path)
	if got := astStored(t, admin, "DEL-1"); got.PhotoPath != nil {
		t.Fatalf("photo_path must be cleared, got %v", *got.PhotoPath)
	}
	logs := astLogs(t, admin, asset.ID)
	if len(logs) != logsBefore+1 || logs[len(logs)-1].Action != "updated" {
		t.Fatalf("expected one extra updated log, got %+v", logs)
	}
	if c, ok := logs[len(logs)-1].Changes.V["photo"]; !ok || c.Old != true || c.New != false {
		t.Fatalf("log must record photo {true,false}, got %+v", logs[len(logs)-1].Changes.V)
	}
	assertLogsOmitPhotoPath(t, admin, asset.ID, path)

	// Removing again finds no photo.
	admin.Delete(astPath(asset.ID) + "/photo").AssertNotFound()
}

func TestAssetPhotoAccessByRoleAndGuest(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	admin.Upload("/assets", assetForm("ACC-1", location.ID, nil), photoFile(t, "png", "a.png", 0))
	withPhoto := astStored(t, admin, "ACC-1")
	noPhoto := astIn(base, location.ID, "ACC-2")
	photoURL := astPath(withPhoto.ID) + "/photo"

	for name, state := range map[string]func(*factory.Faker, *models.User){
		"admin": factories.AsAdmin, "technician": factories.AsTechnician, "requester": factories.AsRequester,
	} {
		t.Run(name, func(t *testing.T) {
			client := photoActingAs(base, state)
			client.Get(photoURL).AssertOK().AssertHeader("Content-Type", "image/png")
			client.Get(astPath(noPhoto.ID) + "/photo").AssertNotFound()
			client.Get("/assets/999999/photo").AssertNotFound()
		})
	}

	t.Run("guest", func(t *testing.T) {
		before := diskFiles(t, base)
		base.Get(photoURL).AssertRedirect("/login")
		base.GetJSON(photoURL).AssertUnauthorized()
		base.Delete(photoURL).AssertRedirect("/login")
		base.DeleteJSON(photoURL).AssertUnauthorized()

		if got := astStored(t, admin, "ACC-1"); got.PhotoPath == nil {
			t.Fatal("a guest must not remove the photo")
		}
		if after := diskFiles(t, base); len(after) != len(before) {
			t.Fatalf("guest requests must not change files, %v -> %v", before, after)
		}
	})
}

func TestAssetPhotoFlagInListAndShowWithoutPath(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	admin.Upload("/assets", assetForm("FLG-1", location.ID, nil), photoFile(t, "png", "a.png", 0))
	withPhoto := astStored(t, admin, "FLG-1")
	noPhoto := astIn(base, location.ID, "FLG-2")

	for name, state := range map[string]func(*factory.Faker, *models.User){
		"admin": factories.AsAdmin, "technician": factories.AsTechnician, "requester": factories.AsRequester,
	} {
		t.Run(name, func(t *testing.T) {
			client := photoActingAs(base, state)

			res := client.Get("/assets?q=FLG-1")
			res.AssertProp("assets.data.0.has_photo", true).AssertPropMissing("assets.data.0.photo_path")
			if strings.Contains(res.Body, "photo_path") || strings.Contains(res.Body, *withPhoto.PhotoPath) {
				t.Fatal("the list must not expose the stored path")
			}
			client.Get("/assets?q=FLG-2").AssertProp("assets.data.0.has_photo", false)

			res = client.Get(astPath(withPhoto.ID))
			res.AssertProp("asset.has_photo", true).AssertPropMissing("asset.photo_path")
			if strings.Contains(res.Body, "photo_path") || strings.Contains(res.Body, *withPhoto.PhotoPath) {
				t.Fatal("the detail page must not expose the stored path")
			}
			client.Get(astPath(noPhoto.ID)).AssertProp("asset.has_photo", false)
		})
	}

	edit := admin.Get(astPath(withPhoto.ID) + "/edit")
	edit.AssertProp("has_photo", true).AssertPropMissing("asset.photo_path")
}

// assertLogsOmitPhotoPath reads the stored changes column directly, so a path
// written to activity_logs fails even if no response would show it.
func assertLogsOmitPhotoPath(t *testing.T, client *laraveltest.Client, assetID int64, paths ...string) {
	t.Helper()
	rows, err := db.Select[string](client.Context(),
		"select coalesce(cast(changes as text), '') from activity_logs where entity_type = ? and entity_id = ?",
		"asset", assetID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("expected activity_logs rows for the asset")
	}
	for _, raw := range rows {
		if strings.Contains(raw, "photo_path") {
			t.Fatalf("activity_logs must not use the photo_path key: %s", raw)
		}
		for _, path := range paths {
			if strings.Contains(raw, path) {
				t.Fatalf("activity_logs must not store the photo path %q: %s", path, raw)
			}
		}
	}
}

// Req 12.13: photo changes are logged as booleans, never as the stored path.
func TestAssetActivityHidesPhotoPath(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	admin := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	admin.Post("/assets", assetForm("HID-1", location.ID, nil)).AssertRedirectContains("/assets/")
	asset := astStored(t, admin, "HID-1")

	multipartPut(admin, astPath(asset.ID), assetForm("HID-1", location.ID, nil), photoFile(t, "png", "a.png", 0)).
		AssertRedirect(astPath(asset.ID))
	first := *astStored(t, admin, "HID-1").PhotoPath
	assertLogsOmitPhotoPath(t, admin, asset.ID, first)

	multipartPut(admin, astPath(asset.ID), assetForm("HID-1", location.ID, nil), photoFile(t, "jpeg", "b.jpg", 0)).
		AssertRedirect(astPath(asset.ID))
	second := *astStored(t, admin, "HID-1").PhotoPath
	assertLogsOmitPhotoPath(t, admin, asset.ID, first, second)

	// An update that keeps the photo logs no photo entry.
	admin.Put(astPath(asset.ID), assetForm("HID-1", location.ID, map[string]string{"status": "down"})).
		AssertRedirect(astPath(asset.ID))
	logs := astLogs(t, admin, asset.ID)
	if _, ok := logs[len(logs)-1].Changes.V["photo"]; ok {
		t.Fatalf("an unchanged photo must not be logged, got %+v", logs[len(logs)-1].Changes.V)
	}

	admin.Delete(astPath(asset.ID) + "/photo").AssertRedirectContains("/assets/")
	assertLogsOmitPhotoPath(t, admin, asset.ID, first, second)

	res := admin.Get(astPath(asset.ID)).LoadDeferredProps().
		AssertProp("activity.0.changes.photo.old", true).
		AssertProp("activity.0.changes.photo.new", false).
		AssertPropMissing("activity.1.changes.photo").
		AssertProp("activity.2.changes.photo.old", true).
		AssertProp("activity.2.changes.photo.new", models.PhotoReplaced).
		AssertProp("activity.3.changes.photo.old", false).
		AssertProp("activity.3.changes.photo.new", true).
		AssertProp("activity.4.action", "created").
		AssertProp("activity.4.changes.photo.new", false)
	for _, marker := range []string{first, second, "photo_path"} {
		if strings.Contains(res.Body, marker) {
			t.Fatalf("activity must not expose %q", marker)
		}
	}
}

func TestAssetPhotoFailedActionRemovesNewUploadAndKeepsOldPhoto(t *testing.T) {
	base := tests.New(t, laraveltest.FakeDisk("local"))
	client := photoActingAs(base, factories.AsAdmin)
	location := base.Create(factories.Location)

	client.Upload("/assets", assetForm("FAIL-1", location.ID, nil), photoFile(t, "png", "a.png", 0))
	asset := astStored(t, client, "FAIL-1")
	old := *asset.PhotoPath
	assetsBefore, _ := model.Query[models.Asset]().Count(client.Context())

	// Validation passes, but the activity log insert aborts and rolls the action back.
	for _, statement := range []string{
		"CREATE FUNCTION fail_log_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'boom'; END $$",
		"CREATE TRIGGER fail_logs BEFORE INSERT ON activity_logs FOR EACH ROW EXECUTE FUNCTION fail_log_insert()",
	} {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	multipartPut(client, astPath(asset.ID), assetForm("FAIL-1", location.ID, map[string]string{"name": "Gagal"}),
		photoFile(t, "jpeg", "b.jpg", 0))
	client.Upload("/assets", assetForm("FAIL-2", location.ID, nil), photoFile(t, "png", "c.png", 0))

	if files := diskFiles(t, client); len(files) != 1 || files[0] != old {
		t.Fatalf("only the old photo may remain, got %v", files)
	}
	got := astStored(t, client, "FAIL-1")
	if got.Name == "Gagal" || got.PhotoPath == nil || *got.PhotoPath != old {
		t.Fatalf("a failed update must keep the old data, got name %q photo %v", got.Name, got.PhotoPath)
	}
	if n, _ := model.Query[models.Asset]().Count(client.Context()); n != assetsBefore {
		t.Fatalf("a failed create must not store an asset, %d -> %d", assetsBefore, n)
	}
}
