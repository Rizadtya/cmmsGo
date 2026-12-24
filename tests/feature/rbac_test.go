package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// rbacWorld is a small dataset plus a client acting as one role.
type rbacWorld struct {
	client   *laraveltest.Client
	actor    models.User
	target   models.User
	building models.Location
	floor    models.Location
	empty    models.Location
	asset    models.Asset
	// schedule is assigned to the actor when the actor is a technician, so a
	// technician can see it but not manage it, while a requester cannot see it.
	schedule models.MaintenanceSchedule
}

const (
	rbacBrand  = "BrandRahasia9X"
	rbacModel  = "ModelRahasia8Y"
	rbacSerial = "SerialRahasia7Z"
	rbacNotes  = "CatatanRahasia6W"
	rbacBought = "2024-03-01"
	rbacWarr   = "2026-03-01"
)

var rbacRoles = []struct {
	name  string
	state func(*factory.Faker, *models.User)
}{
	{"admin", factories.AsAdmin},
	{"technician", factories.AsTechnician},
	{"requester", factories.AsRequester},
}

func newRBACWorld(t *testing.T, role int) *rbacWorld {
	t.Helper()
	base := tests.New(t, laraveltest.FakeDisk("local"))
	seed := base.Create(factories.User.State(factories.AsAdmin))
	w := &rbacWorld{}
	w.target = base.Create(factories.User)
	w.building = locMake(base, models.LocationBuilding, 0, "RB-GD")
	w.floor = locMake(base, models.LocationFloor, w.building.ID, "RB-LT")
	w.empty = locMake(base, models.LocationBuilding, 0, "RB-KOSONG")

	form := assetForm("RB-1", w.floor.ID, map[string]string{
		"brand": rbacBrand, "model": rbacModel, "serial_number": rbacSerial, "notes": rbacNotes,
		"purchase_date": rbacBought, "warranty_until": rbacWarr,
	})
	base.ActingAs(&seed).Upload("/assets", form, photoFile(t, "png", "a.png", 0)).AssertRedirectContains("/assets/")
	w.asset = astStored(t, base, "RB-1")
	if w.asset.PhotoPath == nil {
		t.Fatal("fixture asset needs a photo")
	}

	w.actor = base.Create(factories.User.State(rbacRoles[role].state))
	if w.actor.Role == models.RoleTechnician {
		w.schedule = base.Create(factories.MaintenanceSchedule.State(factories.ScheduleAssignedTo(w.actor)))
	} else {
		w.schedule = base.Create(factories.MaintenanceSchedule)
	}
	w.client = base.ActingAs(&w.actor)
	return w
}

// rbacFingerprint captures everything a rejected request must leave untouched.
func rbacFingerprint(t *testing.T, w *rbacWorld) string {
	t.Helper()
	ctx := w.client.Context()
	users, err1 := model.Query[models.User]().OrderBy("id").Get(ctx)
	locations, err2 := model.Query[models.Location]().OrderBy("id").Get(ctx)
	assets, err3 := model.Query[models.Asset]().OrderBy("id").Get(ctx)
	logs, err4 := model.Query[models.ActivityLog]().OrderBy("id").Get(ctx)
	orders, err5 := model.Query[models.WorkOrder]().OrderBy("id").Get(ctx)
	attachments, err6 := model.Query[models.WorkOrderAttachment]().OrderBy("id").Get(ctx)
	schedules, err7 := model.Query[models.MaintenanceSchedule]().OrderBy("id").Get(ctx)
	for _, err := range []error{err1, err2, err3, err4, err5, err6, err7} {
		if err != nil {
			t.Fatal(err)
		}
	}
	paths := map[int64]string{}
	for _, a := range assets {
		if a.PhotoPath != nil {
			paths[a.ID] = *a.PhotoPath
		}
	}
	files := diskFiles(t, w.client)
	slices.Sort(files)
	raw, err := json.Marshal([]any{users, locations, assets, logs, orders, attachments, schedules, paths, files})
	if err != nil {
		t.Fatal(err)
	}
	// Re-encode through a generic value so map keys are sorted.
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(generic)
	return fmt.Sprintf("u=%d l=%d a=%d log=%d %s", len(users), len(locations), len(assets), len(logs), out)
}

type rbacRoute struct {
	name   string
	method string
	path   func(*rbacWorld) string
	form   func(*rbacWorld, uint64) url.Values
	upload bool
	// inertia sends the request as an Inertia client, for pages whose component is not built yet.
	inertia bool
	// allowed lists the roles permitted: A=admin, T=technician, R=requester.
	allowed string
	// notFound lists the roles that cannot see the record and get 404 instead of 403.
	notFound string
}

func (r rbacRoute) write() bool { return r.method != "GET" }

func rbacInvalidate(form url.Values, pick uint64) url.Values {
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) > 0 {
		form.Set(keys[pick%uint64(len(keys))], "")
	}
	return form
}

// rbacRandomized returns a valid or (one in three) broken copy of the form.
func rbacRandomized(form url.Values, n uint64) url.Values {
	if n%3 == 0 {
		return rbacInvalidate(form, n/3)
	}
	return form
}

func rbacPath(format string, id func(*rbacWorld) int64) func(*rbacWorld) string {
	return func(w *rbacWorld) string { return fmt.Sprintf(format, id(w)) }
}

func rbacFixed(p string) func(*rbacWorld) string { return func(*rbacWorld) string { return p } }

var (
	rbacTarget = func(w *rbacWorld) int64 { return w.target.ID }
	rbacFloor  = func(w *rbacWorld) int64 { return w.floor.ID }
	rbacEmpty  = func(w *rbacWorld) int64 { return w.empty.ID }
	rbacAsset  = func(w *rbacWorld) int64 { return w.asset.ID }
	rbacPM     = func(w *rbacWorld) int64 { return w.schedule.ID }
)

func rbacUserForm(w *rbacWorld, n uint64) url.Values {
	role := []string{"admin", "technician", "requester"}[n%3]
	return rbacRandomized(usersForm(fmt.Sprintf("Baru %d", n), fmt.Sprintf("baru%d@example.test", n), role, "rahasia123"), n)
}

func rbacLocationForm(w *rbacWorld, n uint64) url.Values {
	return rbacRandomized(locForm(fmt.Sprintf("Lokasi %d", n), fmt.Sprintf("RB-N%d", n), "floor", w.building.ID), n)
}

func rbacAssetForm(code func(*rbacWorld, uint64) string) func(*rbacWorld, uint64) url.Values {
	return func(w *rbacWorld, n uint64) url.Values {
		extra := map[string]string{"name": fmt.Sprintf("Aset %d", n)}
		return rbacRandomized(assetForm(code(w, n), w.floor.ID, extra), n)
	}
}

var rbacRoutes = []rbacRoute{
	{name: "dashboard", method: "GET", path: rbacFixed("/dashboard"), allowed: "ATR"},

	{name: "users index", method: "GET", path: rbacFixed("/users"), allowed: "A"},
	{name: "users create", method: "GET", path: rbacFixed("/users/create"), allowed: "A"},
	{name: "users store", method: "POST", path: rbacFixed("/users"), form: rbacUserForm, allowed: "A"},
	{name: "users edit", method: "GET", path: rbacPath("/users/%d/edit", rbacTarget), allowed: "A"},
	{name: "users update", method: "PUT", path: rbacPath("/users/%d", rbacTarget), allowed: "A",
		form: func(w *rbacWorld, n uint64) url.Values {
			return rbacRandomized(usersForm("Diubah", w.target.Email, []string{"admin", "technician", "requester"}[n%3], ""), n)
		}},
	{name: "users destroy", method: "DELETE", path: rbacPath("/users/%d", rbacTarget), allowed: "A"},
	{name: "users deactivate", method: "DELETE", path: rbacPath("/users/%d/activation", rbacTarget), allowed: "A"},
	{name: "users activate", method: "POST", path: rbacPath("/users/%d/activation", rbacTarget), allowed: "A"},

	{name: "locations index", method: "GET", path: rbacFixed("/locations"), allowed: "ATR"},
	{name: "locations show", method: "GET", path: rbacPath("/locations/%d", rbacFloor), allowed: "ATR"},
	{name: "locations create", method: "GET", path: rbacFixed("/locations/create"), allowed: "A"},
	{name: "locations store", method: "POST", path: rbacFixed("/locations"), form: rbacLocationForm, allowed: "A"},
	{name: "locations edit", method: "GET", path: rbacPath("/locations/%d/edit", rbacFloor), allowed: "A"},
	{name: "locations update", method: "PUT", path: rbacPath("/locations/%d", rbacFloor), allowed: "A",
		form: func(w *rbacWorld, n uint64) url.Values {
			return rbacRandomized(locForm(fmt.Sprintf("Diubah %d", n), "RB-LT", "floor", w.building.ID), n)
		}},
	{name: "locations destroy", method: "DELETE", path: rbacPath("/locations/%d", rbacEmpty), allowed: "A"},

	{name: "assets index", method: "GET", path: rbacFixed("/assets"), allowed: "ATR"},
	{name: "assets show", method: "GET", path: rbacPath("/assets/%d", rbacAsset), allowed: "ATR"},
	{name: "assets create", method: "GET", path: rbacFixed("/assets/create"), allowed: "A"},
	{name: "assets store", method: "POST", path: rbacFixed("/assets"), allowed: "A",
		form: rbacAssetForm(func(_ *rbacWorld, n uint64) string { return fmt.Sprintf("RB-N%d", n) })},
	{name: "assets store with photo", method: "POST", path: rbacFixed("/assets"), upload: true, allowed: "A",
		form: rbacAssetForm(func(_ *rbacWorld, n uint64) string { return fmt.Sprintf("RB-P%d", n) })},
	{name: "assets edit", method: "GET", path: rbacPath("/assets/%d/edit", rbacAsset), allowed: "A"},
	{name: "assets update", method: "PUT", path: rbacPath("/assets/%d", rbacAsset), allowed: "A",
		form: rbacAssetForm(func(*rbacWorld, uint64) string { return "RB-1" })},
	{name: "assets update with photo", method: "PUT", path: rbacPath("/assets/%d", rbacAsset), upload: true, allowed: "A",
		form: rbacAssetForm(func(*rbacWorld, uint64) string { return "RB-1" })},
	{name: "assets destroy", method: "DELETE", path: rbacPath("/assets/%d", rbacAsset), allowed: "A"},
	{name: "assets photo show", method: "GET", path: rbacPath("/assets/%d/photo", rbacAsset), allowed: "ATR"},
	{name: "assets photo destroy", method: "DELETE", path: rbacPath("/assets/%d/photo", rbacAsset), allowed: "A"},

	{name: "reports index", method: "GET", path: rbacFixed("/reports"), allowed: "A", inertia: true},
	{name: "reports export", method: "GET", path: rbacFixed("/reports/export"), allowed: "A"},
	// Work order show, update and the sub-resources answer 404 instead of 403 to
	// people who cannot see the ticket, so their per-role rules live in the
	// work order feature tests.
	{name: "work orders index", method: "GET", path: rbacFixed("/work-orders"), allowed: "ATR", inertia: true},
	{name: "work orders create", method: "GET", path: rbacFixed("/work-orders/create"), allowed: "AR", inertia: true},
	{name: "work orders store", method: "POST", path: rbacFixed("/work-orders"), allowed: "AR", inertia: true,
		form: func(w *rbacWorld, n uint64) url.Values {
			return rbacRandomized(url.Values{
				"title": {fmt.Sprintf("Laporan %d", n)}, "description": {"AC bocor"},
				"priority": {"medium"}, "location_id": {fmt.Sprint(w.floor.ID)},
			}, n)
		}},

	// Schedules with a parameter answer 404 to people who cannot see them (a
	// requester, or a technician who is not assigned). The matrix schedule is
	// assigned to a technician actor, so the technician gets 403 on writes.
	{name: "schedules index", method: "GET", path: rbacFixed("/maintenance-schedules"), allowed: "AT", inertia: true},
	{name: "schedules create", method: "GET", path: rbacFixed("/maintenance-schedules/create"), allowed: "A", inertia: true},
	{name: "schedules store", method: "POST", path: rbacFixed("/maintenance-schedules"), form: rbacScheduleForm, allowed: "A", inertia: true},
	{name: "schedules show", method: "GET", path: rbacPath("/maintenance-schedules/%d", rbacPM), allowed: "AT", notFound: "R", inertia: true},
	{name: "schedules edit", method: "GET", path: rbacPath("/maintenance-schedules/%d/edit", rbacPM), allowed: "A", notFound: "R", inertia: true},
	{name: "schedules update", method: "PUT", path: rbacPath("/maintenance-schedules/%d", rbacPM), form: rbacScheduleForm, allowed: "A", notFound: "R", inertia: true},
	{name: "schedules destroy", method: "DELETE", path: rbacPath("/maintenance-schedules/%d", rbacPM), allowed: "A", notFound: "R", inertia: true},
	{name: "schedules deactivate", method: "DELETE", path: rbacPath("/maintenance-schedules/%d/activation", rbacPM), allowed: "A", notFound: "R", inertia: true},
	{name: "schedules activate", method: "POST", path: rbacPath("/maintenance-schedules/%d/activation", rbacPM), allowed: "A", notFound: "R", inertia: true},
}

func rbacScheduleForm(w *rbacWorld, n uint64) url.Values {
	return rbacRandomized(url.Values{
		"title": {fmt.Sprintf("PM %d", n)}, "priority": {"medium"}, "frequency": {"weekly"},
		"start_date": {"2026-01-05"}, "asset_id": {fmt.Sprint(w.asset.ID)},
	}, n)
}

func rbacSend(t *testing.T, w *rbacWorld, route rbacRoute, n uint64) *webtest.Response {
	t.Helper()
	path := route.path(w)
	var form url.Values
	if route.form != nil {
		form = route.form(w, n)
	}
	client := w.client
	if route.inertia {
		version := rbacInertiaVersion(t, client.Get("/dashboard"))
		client = client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
	}
	switch {
	case route.upload && route.method == "PUT":
		return multipartPut(client, path, form, photoFile(t, "png", "n.png", 0))
	case route.upload:
		return client.Upload(path, form, photoFile(t, "jpeg", "n.jpg", 0))
	case route.method == "GET":
		return client.Get(path)
	case route.method == "POST":
		return client.Post(path, form)
	case route.method == "PUT":
		return client.Put(path, form)
	default:
		return client.Delete(path)
	}
}

// Feature: cmms-sprint1-foundation, Property 2: Matriks role
// **Validates: Requirements 4.2-4.14**
func TestPropertyRoleMatrix(t *testing.T) {
	type pair struct{ role, route int }
	var pairs []pair
	for r := range rbacRoles {
		for i := range rbacRoutes {
			pairs = append(pairs, pair{r, i})
		}
	}
	rng := newRand(2)
	rng.Shuffle(len(pairs), func(i, j int) { pairs[i], pairs[j] = pairs[j], pairs[i] })
	// Extra random pairs with their own payloads on top of the full matrix.
	for range 30 {
		pairs = append(pairs, pair{rng.IntN(len(rbacRoles)), rng.IntN(len(rbacRoutes))})
	}

	// Every case gets its own database: the test harness holds one transaction per test.
	for i, p := range pairs {
		route, role := rbacRoutes[p.route], rbacRoles[p.role]
		allowed := strings.Contains(route.allowed, strings.ToUpper(role.name[:1]))
		seed := rng.Uint64()

		t.Run(fmt.Sprintf("%03d %s %s", i, role.name, route.name), func(t *testing.T) {
			w := newRBACWorld(t, p.role)
			before := rbacFingerprint(t, w)
			res := rbacSend(t, w, route, seed)

			if !allowed {
				if strings.Contains(route.notFound, strings.ToUpper(role.name[:1])) {
					res.AssertNotFound()
				} else {
					res.AssertForbidden()
				}
				if after := rbacFingerprint(t, w); after != before {
					t.Fatalf("a rejected request changed data\nbefore: %s\nafter:  %s", before, after)
				}
				return
			}
			if res.Status == 401 || res.Status == 403 || res.Status >= 400 {
				t.Fatalf("allowed request got status %d: %s", res.Status, res.Body)
			}
		})
	}
}

func rbacKeyPresent(body, key string) bool {
	for _, quoted := range []string{`"` + key + `"`, `&quot;` + key + `&quot;`, `\"` + key + `\"`} {
		if strings.Contains(body, quoted) {
			return true
		}
	}
	return false
}

func rbacAssertNoDetails(t *testing.T, where string, res *webtest.Response, w *rbacWorld) {
	t.Helper()
	for _, key := range []string{"brand", "model", "serial_number", "purchase_date", "warranty_until", "notes", "activity", "photo_path"} {
		if rbacKeyPresent(res.Body, key) {
			t.Fatalf("%s: response contains key %q", where, key)
		}
	}
	for _, value := range []string{rbacBrand, rbacModel, rbacSerial, rbacNotes, rbacBought, rbacWarr, *w.asset.PhotoPath} {
		if strings.Contains(res.Body, value) {
			t.Fatalf("%s: response contains %q", where, value)
		}
	}
}

var rbacPageScript = regexp.MustCompile(`(?is)<script\s(?:[^>]*\s)?data-page(?:[\s=][^>]*)?>(.*?)</script>`)

// rbacInertiaVersion reads the asset version from a full visit, as the Inertia
// client does, so hand-built X-Inertia requests pass the version check whether
// or not public/build exists.
func rbacInertiaVersion(t *testing.T, res *webtest.Response) string {
	t.Helper()
	match := rbacPageScript.FindStringSubmatch(res.Body)
	if match == nil {
		t.Fatalf("expected an Inertia page, got %.300s", res.Body)
	}
	var page struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(match[1]), &page); err != nil {
		t.Fatal(err)
	}
	return page.Version
}

// Feature: cmms-sprint1-foundation, Property 12: Minimisasi data Requester
// **Validates: Requirements 4.7, 4.9, 12.13, 14.7, 16.4**
func TestPropertyRequesterReceivesOnlyBasicAssetData(t *testing.T) {
	w := newRBACWorld(t, 2)
	rng := newRand(12)
	assetURL := astPath(w.asset.ID)
	version := rbacInertiaVersion(t, w.client.Get(assetURL))

	// Random order and extra query noise, still no sensitive field anywhere.
	queries := []string{"", "?page=1", "?q=RB-1", "?q=rb", "?status=operational", "?criticality=high"}
	targets := []string{assetURL, "/assets"}
	for i := range 24 {
		target := targets[rng.IntN(len(targets))]
		if target == "/assets" {
			target += queries[rng.IntN(len(queries))]
		}
		xhr := rng.IntN(2) == 0
		partial := rng.IntN(2) == 0

		t.Run(fmt.Sprintf("%02d %s xhr=%t partial=%t", i, target, xhr, partial), func(t *testing.T) {
			client := w.client
			if xhr {
				client = client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
			}
			if partial {
				client = client.WithHeader("X-Inertia-Partial-Component", "Assets/Show").
					WithHeader("X-Inertia-Partial-Data", "asset,activity")
			}
			res := client.Get(target)
			if res.Status != 200 || !strings.Contains(res.Body, "RB-1") {
				t.Fatalf("expected the asset to be rendered, got status %d: %.300s", res.Status, res.Body)
			}
			rbacAssertNoDetails(t, target, res, w)
		})
	}

	show := w.client.Get(assetURL).
		AssertProp("asset.asset_code", "RB-1").
		AssertProp("asset.has_photo", true).
		AssertPropMissing("asset.brand").
		AssertPropMissing("asset.model").
		AssertPropMissing("asset.serial_number").
		AssertPropMissing("asset.purchase_date").
		AssertPropMissing("asset.warranty_until").
		AssertPropMissing("asset.notes").
		AssertPropMissing("asset.photo_path").
		AssertPropMissing("activity")
	rbacAssertNoDetails(t, "show", show, w)

	list := w.client.Get("/assets?q=RB-1").AssertProp("assets.data.0.asset_code", "RB-1").
		AssertPropMissing("assets.data.0.brand").AssertPropMissing("assets.data.0.notes").
		AssertPropMissing("assets.data.0.photo_path")
	rbacAssertNoDetails(t, "list", list, w)

	// The edit form is an admin page and must not leak details either.
	w.client.Get(assetURL + "/edit").AssertForbidden()
	w.client.Get("/assets/create").AssertForbidden()
}

func TestTechnicianReceivesAssetDetailsAndDeferredActivity(t *testing.T) {
	w := newRBACWorld(t, 1)

	res := w.client.Get(astPath(w.asset.ID)).
		AssertProp("asset.brand", rbacBrand).
		AssertProp("asset.model", rbacModel).
		AssertProp("asset.serial_number", rbacSerial).
		AssertProp("asset.notes", rbacNotes).
		AssertPropMissing("asset.photo_path").
		AssertDeferred("activity")
	for _, date := range []string{rbacBought, rbacWarr} {
		if !strings.Contains(res.Body, date) {
			t.Fatalf("technician must receive date %s", date)
		}
	}
	res.LoadDeferredProps().
		AssertProp("activity.0.action", "created").
		AssertProp("activity.0.changes.asset_code.new", "RB-1")
}

// Req 4.12, 4.13: an admin never deletes or deactivates their own account.
func TestPropertyAdminCannotDeleteOrDeactivateSelf(t *testing.T) {
	rng := newRand(13)
	for i := range 6 {
		t.Run(fmt.Sprintf("%02d", i), func(t *testing.T) {
			client, admin := usersAdminClient(t)
			for range rng.IntN(3) {
				client.Create(factories.User.State(factories.AsAdmin))
			}
			client.Create(factories.User)
			self := fmt.Sprintf("/users/%d", admin.ID)
			before := []int{rbacCount(t, client, "users"), rbacCount(t, client, "activity_logs")}

			steps := []func(){
				func() {
					client.Delete(self).AssertRedirect("/users").AssertFlash("toast", usersToast("error", usersSelfDelete))
				},
				func() {
					client.Delete(self+"/activation").AssertRedirect("/users").
						AssertFlash("toast", usersToast("error", usersSelfDeactive))
				},
			}
			rng.Shuffle(len(steps), func(a, b int) { steps[a], steps[b] = steps[b], steps[a] })
			for _, step := range steps {
				step()
			}

			if !usersStored(t, client, admin.ID).IsActive {
				t.Fatal("admin must stay active")
			}
			if got := []int{rbacCount(t, client, "users"), rbacCount(t, client, "activity_logs")}; !slices.Equal(got, before) {
				t.Fatalf("rows changed: %v -> %v", before, got)
			}
		})
	}
}

func rbacCount(t *testing.T, client *laraveltest.Client, table string) int {
	t.Helper()
	var n int
	switch table {
	case "users":
		c, err := model.Query[models.User]().Count(client.Context())
		n = int(c)
		if err != nil {
			t.Fatal(err)
		}
	case "activity_logs":
		c, err := model.Query[models.ActivityLog]().Count(client.Context())
		n = int(c)
		if err != nil {
			t.Fatal(err)
		}
	}
	return n
}
