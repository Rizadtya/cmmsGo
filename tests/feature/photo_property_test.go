package feature_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// photoState snapshots every asset's photo_path (by code) and the files on disk.
func photoState(t *testing.T, client *laraveltest.Client) (map[string]string, []string) {
	t.Helper()
	assets, err := model.Query[models.Asset]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{}
	for _, a := range assets {
		if a.PhotoPath != nil {
			paths[a.AssetCode] = *a.PhotoPath
		}
	}
	files := diskFiles(t, client)
	slices.Sort(files)
	return paths, files
}

// assertPhotoConsistency checks photo_path is set exactly when its file exists,
// and that no file under assets/ is unreferenced or shared by two assets.
func assertPhotoConsistency(t *testing.T, client *laraveltest.Client, step string) {
	t.Helper()
	paths, files := photoState(t, client)
	referenced := slices.Sorted(maps.Values(paths))
	if !slices.Equal(referenced, files) {
		t.Fatalf("%s: photo_path values %v differ from files on disk %v", step, referenced, files)
	}
	if len(slices.Compact(slices.Clone(referenced))) != len(referenced) {
		t.Fatalf("%s: a file is referenced by more than one asset: %v", step, referenced)
	}
}

func setFailingLogTrigger(t *testing.T, client *laraveltest.Client, on bool) {
	t.Helper()
	statements := []string{
		"DROP TRIGGER IF EXISTS fail_logs ON activity_logs",
		"DROP FUNCTION IF EXISTS fail_log_insert()",
	}
	if on {
		statements = []string{
			"CREATE FUNCTION fail_log_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'boom'; END $$",
			"CREATE TRIGGER fail_logs BEFORE INSERT ON activity_logs FOR EACH ROW EXECUTE FUNCTION fail_log_insert()",
		}
	}
	for _, statement := range statements {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
}

// Feature: cmms-sprint1-foundation, Property 11: Konsistensi foto
//
// **Validates: Requirements 12.1, 12.8, 12.9, 12.10, 12.12**
func TestPropertyPhotoConsistency(t *testing.T) {
	for run := range 4 {
		t.Run(fmt.Sprintf("seed-%d", run), func(t *testing.T) {
			rnd := newRand(uint64(1100 + run))
			base := tests.New(t, laraveltest.FakeDisk("local"))
			client := photoActingAs(base, factories.AsAdmin)
			location := base.Create(factories.Location)

			var codes []string
			next := 0
			pick := func() string { return codes[rnd.IntN(len(codes))] }
			formats := []string{"png", "jpeg", "webp"}
			anyPhoto := func() webtest.File {
				return photoFile(t, formats[rnd.IntN(len(formats))], "p.png", 0)
			}

			for step := range 40 {
				fail := rnd.IntN(4) == 0
				op := rnd.IntN(5)
				if len(codes) == 0 {
					op = 0
				}
				name := fmt.Sprintf("step %d op %d fail=%t", step, op, fail)
				beforePaths, beforeFiles := photoState(t, client)

				if fail {
					setFailingLogTrigger(t, client, true)
				}
				switch op {
				case 0: // create, with or without photo
					code := fmt.Sprintf("PP-%d-%d", run, next)
					next++
					if rnd.IntN(3) == 0 {
						client.Post("/assets", assetForm(code, location.ID, nil))
					} else if rnd.IntN(5) == 0 && !fail {
						// invalid photo content is rejected
						bad := photoFile(t, "png", "bad.png", 0)
						bad.Content = []byte("bukan gambar")
						client.Upload("/assets", assetForm(code, location.ID, nil), bad)
					} else {
						client.Upload("/assets", assetForm(code, location.ID, nil), anyPhoto())
					}
					if _, err := model.Query[models.Asset]().WhereEq("asset_code", code).First(client.Context()); err == nil {
						codes = append(codes, code)
					}
				case 1: // update with a new photo
					code := pick()
					asset := astStored(t, client, code)
					extra := map[string]string{"name": fmt.Sprintf("N%d", step)}
					if !fail && rnd.IntN(4) == 0 {
						extra["status"] = "x" // invalid input
					}
					multipartPut(client, astPath(asset.ID), assetForm(code, location.ID, extra), anyPhoto())
				case 2: // update without a photo
					code := pick()
					asset := astStored(t, client, code)
					client.Put(astPath(asset.ID), assetForm(code, location.ID, map[string]string{"name": fmt.Sprintf("M%d", step)}))
				case 3: // remove the photo
					client.Delete(astPath(astStored(t, client, pick()).ID) + "/photo")
				case 4: // delete the asset
					code := pick()
					client.Delete(astPath(astStored(t, client, code).ID))
					if _, err := model.Query[models.Asset]().WhereEq("asset_code", code).First(client.Context()); err != nil {
						codes = slices.DeleteFunc(codes, func(c string) bool { return c == code })
					}
				}
				if fail {
					setFailingLogTrigger(t, client, false)
				}

				assertPhotoConsistency(t, client, name)

				// A failed action changes neither photo_path values nor files.
				if fail {
					afterPaths, afterFiles := photoState(t, client)
					if !maps.Equal(beforePaths, afterPaths) || !slices.Equal(beforeFiles, afterFiles) {
						t.Fatalf("%s: failed action altered state: %v/%v -> %v/%v",
							name, beforePaths, beforeFiles, afterPaths, afterFiles)
					}
				}
			}
		})
	}
}
