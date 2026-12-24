package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const missingID = 987654321

// auditRun runs actions as a logged-in admin and checks the log after each one.
type auditRun struct {
	t      *testing.T
	client *laraveltest.Client
	ctx    context.Context
	actor  models.User
}

func newAuditRun(t *testing.T) *auditRun {
	client := tests.New(t)
	actor := client.Create(factories.User.State(factories.AsAdmin))

	return &auditRun{t: t, client: client, ctx: client.ActingAs(&actor).Context(), actor: actor}
}

func (r *auditRun) allLogs() []models.ActivityLog {
	r.t.Helper()

	logs, err := model.Query[models.ActivityLog]().OrderBy("id").Get(r.ctx)
	if err != nil {
		r.t.Fatal(err)
	}

	return logs
}

func (r *auditRun) logsFor(entityType string, id int64) []models.ActivityLog {
	r.t.Helper()

	var matching []models.ActivityLog
	for _, l := range r.allLogs() {
		if l.EntityType == entityType && l.EntityID == id {
			matching = append(matching, l)
		}
	}

	return matching
}

// expectOneLog asserts that exactly one log was added since `before` logs existed,
// and that it describes the given action on the given entity by the actor.
func (r *auditRun) expectOneLog(before int, entityType string, id int64, action actions.Action) models.ActivityLog {
	r.t.Helper()

	logs := r.allLogs()
	if len(logs) != before+1 {
		r.t.Fatalf("%s %s: expected exactly one new log, got %d", action, entityType, len(logs)-before)
	}

	entry := logs[len(logs)-1]
	if entry.Action != string(action) || entry.EntityType != entityType || entry.EntityID != id {
		r.t.Fatalf("unexpected log %+v, want %s %s #%d", entry, action, entityType, id)
	}
	if entry.UserID == nil || *entry.UserID != r.actor.ID {
		r.t.Fatalf("log user_id = %v, want %d", entry.UserID, r.actor.ID)
	}
	if d := time.Since(entry.CreatedAt); d < -time.Minute || d > 5*time.Minute {
		r.t.Fatalf("log created_at %s is not recent", entry.CreatedAt)
	}

	return entry
}

func (r *auditRun) expectNoNewLog(before int) {
	r.t.Helper()

	if n := len(r.allLogs()); n != before {
		r.t.Fatalf("expected no new log, got %d", n-before)
	}
}

func (r *auditRun) exists(table string, id int64) bool {
	r.t.Helper()

	var ok bool
	var err error
	switch table {
	case "user":
		ok, err = model.Query[models.User]().WhereEq("id", id).Exists(r.ctx)
	case "location":
		ok, err = model.Query[models.Location]().WhereEq("id", id).Exists(r.ctx)
	default:
		ok, err = model.Query[models.Asset]().WhereEq("id", id).Exists(r.ctx)
	}
	if err != nil {
		r.t.Fatal(err)
	}

	return ok
}

func randomWord(stream uint64, n int) string {
	return fmt.Sprintf("w%d-%d", stream, n)
}

// Feature: cmms-sprint1-foundation, Property 4: Kelengkapan audit
// **Validates: Requirements 7.1, 7.2, 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8, 15.10, 15.11, 15.12**
func TestPropertyEveryActionWritesExactlyOneLog(t *testing.T) {
	for i := range 12 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(400 + i))
			r := newAuditRun(t)
			tag := fmt.Sprintf("%d%d", i, rng.IntN(1_000_000))

			r.userLifecycle(tag, rng.IntN(3))
			r.locationAndAssetLifecycle(tag, rng.IntN(2) == 0)
		})
	}
}

func (r *auditRun) userLifecycle(tag string, roleIdx int) {
	t := r.t
	roles := []models.Role{models.RoleAdmin, models.RoleTechnician, models.RoleRequester}

	// create
	before := len(r.allLogs())
	user := models.User{Name: "User " + tag, Email: "u" + tag + "@example.test", Role: roles[roleIdx], IsActive: true}
	if err := actions.CreateUser(r.ctx, &user, "password123"); err != nil {
		t.Fatal(err)
	}
	entry := r.expectOneLog(before, "user", user.ID, actions.ActionCreated)
	for _, secret := range []string{"password", "remember_token"} {
		if _, ok := entry.Changes.V[secret]; ok {
			t.Fatalf("created log leaks %s", secret)
		}
	}

	// update with a change
	before = len(r.allLogs())
	changes := actions.UserChanges{Name: "Renamed " + tag, Email: user.Email, Role: user.Role}
	if err := actions.UpdateUser(r.ctx, &user, changes); err != nil {
		t.Fatal(err)
	}
	entry = r.expectOneLog(before, "user", user.ID, actions.ActionUpdated)
	if len(entry.Changes.V) != 1 || entry.Changes.V["name"].New != "Renamed "+tag {
		t.Fatalf("unexpected changes %+v", entry.Changes.V)
	}

	// update without a change writes nothing
	before = len(r.allLogs())
	if err := actions.UpdateUser(r.ctx, &user, changes); err != nil {
		t.Fatal(err)
	}
	r.expectNoNewLog(before)

	// deactivate, repeated deactivate (idempotent), activate
	before = len(r.allLogs())
	if err := actions.SetUserActive(r.ctx, &user, false); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "user", user.ID, actions.ActionDeactivated)

	before = len(r.allLogs())
	if err := actions.SetUserActive(r.ctx, &user, false); err != nil {
		t.Fatal(err)
	}
	r.expectNoNewLog(before)

	if err := actions.SetUserActive(r.ctx, &user, true); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "user", user.ID, actions.ActionActivated)

	// A failed create (duplicate email) leaves no user and no log.
	before = len(r.allLogs())
	dup := models.User{Name: "Dup", Email: user.Email, Role: models.RoleRequester, IsActive: true}
	if err := actions.CreateUser(r.ctx, &dup, "password123"); err == nil {
		t.Fatal("expected duplicate email to fail")
	}
	r.expectNoNewLog(before)

	// The new user has no activity of its own, so it can be deleted.
	before = len(r.allLogs())
	if err := actions.DeleteUser(r.ctx, &user); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "user", user.ID, actions.ActionDeleted)
	if r.exists("user", user.ID) {
		t.Fatal("user should be deleted")
	}
	if n := len(r.logsFor("user", user.ID)); n != 5 {
		t.Fatalf("expected the user's logs to be kept, got %d", n)
	}
}

func (r *auditRun) locationAndAssetLifecycle(tag string, withPhotoAndDates bool) {
	t := r.t

	// location create
	before := len(r.allLogs())
	var building models.Location
	in := actions.LocationInput{Name: "Gedung " + tag, Code: "B-" + tag, Type: models.LocationBuilding}
	if err := actions.CreateLocation(r.ctx, &building, in); err != nil {
		t.Fatal(err)
	}
	entry := r.expectOneLog(before, "location", building.ID, actions.ActionCreated)
	if entry.Changes.V["code"].New != "B-"+tag {
		t.Fatalf("unexpected changes %+v", entry.Changes.V)
	}

	// failed location create (missing parent): no row, no log
	before = len(r.allLogs())
	var ghost models.Location
	missing := missingID
	bad := actions.LocationInput{Name: "x", Code: "F-" + tag, Type: models.LocationFloor, ParentID: ptr(int64(missing))}
	if err := actions.CreateLocation(r.ctx, &ghost, bad); err == nil {
		t.Fatal("expected a missing parent to fail")
	}
	r.expectNoNewLog(before)
	if ok, _ := model.Query[models.Location]().WhereEq("code", "F-"+tag).Exists(r.ctx); ok {
		t.Fatal("failed create left a location behind")
	}

	// location update, then no-op update
	before = len(r.allLogs())
	in.Name = "Gedung Baru " + tag
	if err := actions.UpdateLocation(r.ctx, &building, in); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "location", building.ID, actions.ActionUpdated)

	before = len(r.allLogs())
	if err := actions.UpdateLocation(r.ctx, &building, in); err != nil {
		t.Fatal(err)
	}
	r.expectNoNewLog(before)

	// asset create with dates
	ai := actions.AssetInput{
		AssetCode: "AST-" + tag, Name: "Pompa " + tag, Category: "utility", LocationID: building.ID,
		Status: models.AssetOperational, Criticality: models.CriticalityMedium,
	}
	if withPhotoAndDates {
		ai.PurchaseDate = mustDate(t, "2025-06-15")
		ai.WarrantyUntil = mustDate(t, "2027-01-02")
	}

	before = len(r.allLogs())
	var asset models.Asset
	if err := actions.CreateAsset(r.ctx, &asset, ai); err != nil {
		t.Fatal(err)
	}
	entry = r.expectOneLog(before, "asset", asset.ID, actions.ActionCreated)
	if withPhotoAndDates {
		if entry.Changes.V["purchase_date"].New != "2025-06-15" || entry.Changes.V["warranty_until"].New != "2027-01-02" {
			t.Fatalf("dates must be YYYY-MM-DD, got %+v", entry.Changes.V)
		}
	}

	// failed asset create (missing location): no row, no log
	before = len(r.allLogs())
	failing := ai
	failing.AssetCode, failing.LocationID = "AST-FAIL-"+tag, missingID
	var none models.Asset
	if err := actions.CreateAsset(r.ctx, &none, failing); err == nil {
		t.Fatal("expected a missing location to fail")
	}
	r.expectNoNewLog(before)
	if ok, _ := model.Query[models.Asset]().WhereEq("asset_code", failing.AssetCode).Exists(r.ctx); ok {
		t.Fatal("failed create left an asset behind")
	}

	// failed asset update (missing location): data unchanged, no log
	before = len(r.allLogs())
	failing = ai
	failing.Name, failing.LocationID = "Changed", missingID
	if _, err := actions.UpdateAsset(r.ctx, &asset, failing); err == nil {
		t.Fatal("expected a missing location to fail")
	}
	r.expectNoNewLog(before)
	stored, err := model.Query[models.Asset]().WhereEq("id", asset.ID).First(r.ctx)
	if err != nil || stored.Name != ai.Name || stored.LocationID != building.ID {
		t.Fatalf("failed update changed the asset: %+v err=%v", stored, err)
	}

	// asset update, then no-op update
	before = len(r.allLogs())
	ai.Status = models.AssetDown
	if _, err := actions.UpdateAsset(r.ctx, &asset, ai); err != nil {
		t.Fatal(err)
	}
	entry = r.expectOneLog(before, "asset", asset.ID, actions.ActionUpdated)
	if len(entry.Changes.V) != 1 || entry.Changes.V["status"].New != "down" || entry.Changes.V["status"].Old != "operational" {
		t.Fatalf("unexpected changes %+v", entry.Changes.V)
	}

	before = len(r.allLogs())
	if _, err := actions.UpdateAsset(r.ctx, &asset, ai); err != nil {
		t.Fatal(err)
	}
	r.expectNoNewLog(before)

	// asset delete keeps its logs; the location then can be deleted too
	before = len(r.allLogs())
	if _, err := actions.DeleteAsset(r.ctx, &asset); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "asset", asset.ID, actions.ActionDeleted)
	if r.exists("asset", asset.ID) {
		t.Fatal("asset should be deleted")
	}
	if n := len(r.logsFor("asset", asset.ID)); n != 3 {
		t.Fatalf("expected the asset's logs to survive deletion, got %d", n)
	}

	before = len(r.allLogs())
	if err := actions.DeleteLocation(r.ctx, &building); err != nil {
		t.Fatal(err)
	}
	r.expectOneLog(before, "location", building.ID, actions.ActionDeleted)
	if r.exists("location", building.ID) {
		t.Fatal("location should be deleted")
	}
}

func ptr[T any](v T) *T { return &v }
