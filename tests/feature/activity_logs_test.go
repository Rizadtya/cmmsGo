package feature_test

import (
	"reflect"
	"testing"

	"app/actions"
	"app/models"
)

func TestDiffOfNilBeforeIsCreated(t *testing.T) {
	got := models.Diff(nil, map[string]any{"name": "Pompa", "brand": nil})

	want := map[string]models.FieldChange{
		"name":  {Old: nil, New: "Pompa"},
		"brand": {Old: nil, New: nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDiffOfNilAfterIsDeleted(t *testing.T) {
	got := models.Diff(map[string]any{"name": "Pompa"}, nil)

	want := map[string]models.FieldChange{"name": {Old: "Pompa", New: nil}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDiffOfUpdateKeepsOnlyChangedFields(t *testing.T) {
	before := map[string]any{"name": "A", "status": "operational", "brand": nil}
	after := map[string]any{"name": "B", "status": "operational", "brand": "Grundfos"}

	got := models.Diff(before, after)

	want := map[string]models.FieldChange{
		"name":  {Old: "A", New: "B"},
		"brand": {Old: nil, New: "Grundfos"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDiffOfEqualSnapshotsIsEmpty(t *testing.T) {
	snapshot := map[string]any{"name": "A", "count": int64(3)}

	if got := models.Diff(snapshot, map[string]any{"name": "A", "count": int64(3)}); len(got) != 0 {
		t.Errorf("expected no changes, got %+v", got)
	}
}

func TestAssetAuditFormatsDatesAsYearMonthDay(t *testing.T) {
	audit := models.Asset{PurchaseDate: mustDate(t, "2025-06-05")}.Audit()

	if audit["purchase_date"] != "2025-06-05" {
		t.Errorf("purchase_date = %v", audit["purchase_date"])
	}
	if audit["warranty_until"] != nil {
		t.Errorf("warranty_until = %v, want nil", audit["warranty_until"])
	}
}

func TestUserAuditExcludesCredentials(t *testing.T) {
	rt := "token"
	audit := models.User{Name: "A", Password: "hash", RememberToken: &rt}.Audit()

	for _, key := range []string{"password", "remember_token", "created_at", "updated_at"} {
		if _, ok := audit[key]; ok {
			t.Errorf("audit contains %q", key)
		}
	}
}

func TestUpdatingAUserPasswordIsLoggedAsRedacted(t *testing.T) {
	r := newAuditRun(t)
	user := models.User{Name: "Pw", Email: "pw@example.test", Role: models.RoleRequester, IsActive: true}
	if err := actions.CreateUser(r.ctx, &user, "password123"); err != nil {
		t.Fatal(err)
	}

	before := len(r.allLogs())
	newPassword := "another-password"
	err := actions.UpdateUser(r.ctx, &user, actions.UserChanges{
		Name: user.Name, Email: user.Email, Role: user.Role, Password: &newPassword,
	})
	if err != nil {
		t.Fatal(err)
	}

	entry := r.expectOneLog(before, "user", user.ID, actions.ActionUpdated)
	got := entry.Changes.V["password"]
	if got.Old != "[redacted]" || got.New != "[redacted]" {
		t.Errorf("password change = %+v", got)
	}
}
