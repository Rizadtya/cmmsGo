package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	passwordRequired  = "Kata sandi wajib diisi."
	usersHasHistory   = "Pengguna memiliki riwayat aktivitas. Nonaktifkan akun sebagai gantinya."
	usersOwnRole      = "Anda tidak dapat mengubah peran akun sendiri."
	usersLastAdmin    = "Minimal satu Admin aktif harus tetap ada."
	usersSelfDelete   = "Anda tidak dapat menghapus akun sendiri."
	usersSelfDeactive = "Anda tidak dapat menonaktifkan akun sendiri."
)

func usersForm(name, email, role, password string) url.Values {
	form := url.Values{"name": {name}, "email": {email}, "role": {role}}
	if password != "" {
		form.Set("password", password)
		form.Set("password_confirmation", password)
	}
	return form
}

func usersAdminClient(t *testing.T) (*laraveltest.Client, models.User) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	return client.ActingAs(&admin), admin
}

func usersStored(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func usersLogs(t *testing.T, client *laraveltest.Client, id int64) []models.ActivityLog {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", "user").WhereEq("entity_id", id).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func usersToast(kind, message string) map[string]string {
	return map[string]string{"type": kind, "message": message}
}

func TestUsersStoreHashesPasswordAndLogsIn(t *testing.T) {
	client, admin := usersAdminClient(t)

	client.Post("/users", usersForm("Budi", "Budi@Example.test", "technician", "rahasia123")).
		AssertRedirect("/users").
		AssertFlash("toast", usersToast("success", "Pengguna berhasil dibuat."))

	budi, err := model.Query[models.User]().WhereEq("email", "budi@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !budi.IsActive || budi.Role != models.RoleTechnician {
		t.Fatalf("unexpected stored user: %+v", budi)
	}
	if budi.Password == "rahasia123" || !strings.HasPrefix(budi.Password, "$2") {
		t.Fatalf("password is not a bcrypt hash: %q", budi.Password)
	}

	logs := usersLogs(t, client, budi.ID)
	if len(logs) != 1 || logs[0].Action != "created" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one created log by the admin, got %+v", logs)
	}

	client.NewBrowser().Post("/login", loginForm("budi@example.test", "rahasia123")).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&budi)
}

func TestUsersStoreRequiresPassword(t *testing.T) {
	client, _ := usersAdminClient(t)

	client.Post("/users", usersForm("Budi", "budi@example.test", "requester", "")).
		AssertInvalidMessage("password", passwordRequired)

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestUsersStoreValidatesFields(t *testing.T) {
	client, admin := usersAdminClient(t)
	valid := func() url.Values { return usersForm("Budi", "budi@example.test", "requester", "rahasia123") }

	tests_ := []struct {
		name   string
		field  string
		mutate func(url.Values)
	}{
		{"name kosong", "name", func(f url.Values) { f.Set("name", "") }},
		{"name 151 karakter", "name", func(f url.Values) { f.Set("name", strings.Repeat("a", 151)) }},
		{"email kosong", "email", func(f url.Values) { f.Set("email", "") }},
		{"email bukan format email", "email", func(f url.Values) { f.Set("email", "bukan-email") }},
		{"email 256 karakter", "email", func(f url.Values) { f.Set("email", strings.Repeat("a", 247)+"@test.com") }},
		{"email sudah dipakai", "email", func(f url.Values) { f.Set("email", strings.ToUpper(admin.Email)) }},
		{"role kosong", "role", func(f url.Values) { f.Set("role", "") }},
		{"role tidak valid", "role", func(f url.Values) { f.Set("role", "superuser") }},
		{"password 7 karakter", "password", func(f url.Values) {
			f.Set("password", "1234567")
			f.Set("password_confirmation", "1234567")
		}},
		{"password 73 karakter", "password", func(f url.Values) {
			long := strings.Repeat("a", 73)
			f.Set("password", long)
			f.Set("password_confirmation", long)
		}},
		{"konfirmasi tidak cocok", "password", func(f url.Values) { f.Set("password_confirmation", "berbeda123") }},
		{"konfirmasi hilang", "password", func(f url.Values) { f.Del("password_confirmation") }},
	}

	for _, tc := range tests_ {
		t.Run(tc.name, func(t *testing.T) {
			form := valid()
			tc.mutate(form)
			client.Post("/users", form).AssertInvalid(tc.field)
		})
	}

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestUsersPasswordBoundaryLengthsAreAccepted(t *testing.T) {
	client, _ := usersAdminClient(t)

	client.Post("/users", usersForm("Min", "min@example.test", "requester", strings.Repeat("a", 8))).AssertRedirect("/users")
	client.Post("/users", usersForm("Max", "max@example.test", "requester", strings.Repeat("a", 72))).AssertRedirect("/users")
	client.AssertDatabaseCount("users", 3)
}

func TestUsersUpdateAllowsKeepingOwnEmail(t *testing.T) {
	client, _ := usersAdminClient(t)
	target := client.Create(factories.User)

	client.Put(fmt.Sprintf("/users/%d", target.ID), usersForm("Nama Baru", target.Email, "technician", "")).
		AssertRedirect("/users").
		AssertFlash("toast", usersToast("success", "Pengguna berhasil diperbarui."))

	stored := usersStored(t, client, target.ID)
	if stored.Name != "Nama Baru" || stored.Role != models.RoleTechnician {
		t.Fatalf("update not saved: %+v", stored)
	}
	if !stored.IsActive {
		t.Fatal("is_active must stay unchanged")
	}
	logs := usersLogs(t, client, target.ID)
	if len(logs) != 1 || logs[0].Action != "updated" {
		t.Fatalf("expected one updated log, got %+v", logs)
	}
}

func TestUsersUpdateRejectsEmailOfAnotherUser(t *testing.T) {
	client, admin := usersAdminClient(t)
	target := client.Create(factories.User)

	client.Put(fmt.Sprintf("/users/%d", target.ID), usersForm(target.Name, admin.Email, "requester", "")).
		AssertInvalid("email")

	if usersStored(t, client, target.ID).Email != target.Email {
		t.Fatal("email must not change")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestUsersUpdateWithBlankPasswordKeepsHash(t *testing.T) {
	client, _ := usersAdminClient(t)
	target := client.Create(factories.User)
	before := usersStored(t, client, target.ID).Password

	client.Put(fmt.Sprintf("/users/%d", target.ID), usersForm("Nama Baru", target.Email, "requester", "")).
		AssertRedirect("/users")
	if usersStored(t, client, target.ID).Password != before {
		t.Fatal("blank password must keep the stored hash")
	}

	form := usersForm("Nama Baru", target.Email, "requester", "")
	form.Set("password", "")
	form.Set("password_confirmation", "")
	client.Put(fmt.Sprintf("/users/%d", target.ID), form).AssertRedirect("/users")
	if usersStored(t, client, target.ID).Password != before {
		t.Fatal("empty password field must keep the stored hash")
	}
}

func TestUsersUpdateWithPasswordChangesHashAndRedactsLog(t *testing.T) {
	client, _ := usersAdminClient(t)
	target := client.Create(factories.User)

	client.Put(fmt.Sprintf("/users/%d", target.ID), usersForm(target.Name, target.Email, "requester", "sandibaru123")).
		AssertRedirect("/users")

	stored := usersStored(t, client, target.ID)
	if !hash.Check("sandibaru123", stored.Password) {
		t.Fatal("new password does not match the stored hash")
	}

	logs := usersLogs(t, client, target.ID)
	if len(logs) != 1 {
		t.Fatalf("expected one log, got %d", len(logs))
	}
	change, ok := logs[0].Changes.V["password"]
	if !ok || change.Old != "[redacted]" || change.New != "[redacted]" {
		t.Fatalf("password change must be redacted, got %+v", logs[0].Changes.V)
	}
	if strings.Contains(fmt.Sprint(logs[0].Changes.V), stored.Password) {
		t.Fatal("hash leaked into the activity log")
	}
}

func TestUsersUpdateRejectsInvalidRole(t *testing.T) {
	client, _ := usersAdminClient(t)
	target := client.Create(factories.User)

	for _, role := range []string{"", "superuser"} {
		client.Put(fmt.Sprintf("/users/%d", target.ID), usersForm(target.Name, target.Email, role, "")).
			AssertInvalid("role")
	}
	if usersStored(t, client, target.ID).Role != models.RoleRequester {
		t.Fatal("role must not change")
	}
}

func TestUsersAdminCannotChangeOwnRole(t *testing.T) {
	client, admin := usersAdminClient(t)
	client.Create(factories.User.State(factories.AsAdmin))

	client.Put(fmt.Sprintf("/users/%d", admin.ID), usersForm("Nama Baru", admin.Email, "technician", "")).
		AssertInvalidMessage("role", usersOwnRole)

	stored := usersStored(t, client, admin.ID)
	if stored.Role != models.RoleAdmin || stored.Name != admin.Name {
		t.Fatalf("nothing may change on a rejected form, got %+v", stored)
	}
	client.AssertDatabaseCount("activity_logs", 0)

	// Keeping the same role is allowed.
	client.Put(fmt.Sprintf("/users/%d", admin.ID), usersForm("Nama Baru", admin.Email, "admin", "")).
		AssertRedirect("/users")
}

func TestUsersSoleAdminCannotChangeOwnRole(t *testing.T) {
	client, admin := usersAdminClient(t)

	client.Put(fmt.Sprintf("/users/%d", admin.ID), usersForm(admin.Name, admin.Email, "requester", "")).
		AssertInvalidMessage("role", usersLastAdmin)

	if usersStored(t, client, admin.ID).Role != models.RoleAdmin {
		t.Fatal("role must not change")
	}
}

func TestUsersAdminCanDemoteAnotherAdminWhenAnotherRemains(t *testing.T) {
	client, _ := usersAdminClient(t)
	other := client.Create(factories.User.State(factories.AsAdmin))

	client.Put(fmt.Sprintf("/users/%d", other.ID), usersForm(other.Name, other.Email, "technician", "")).
		AssertRedirect("/users")

	if usersStored(t, client, other.ID).Role != models.RoleTechnician {
		t.Fatal("role should have changed")
	}
}

func TestUsersActivationTogglesAndLogs(t *testing.T) {
	client, admin := usersAdminClient(t)
	target := client.Create(factories.User)
	path := fmt.Sprintf("/users/%d/activation", target.ID)

	client.Delete(path).AssertRedirect("/users").
		AssertFlash("toast", usersToast("success", "Akun pengguna berhasil dinonaktifkan."))
	if usersStored(t, client, target.ID).IsActive {
		t.Fatal("user should be inactive")
	}

	client.Post(path, nil).AssertRedirect("/users")
	if !usersStored(t, client, target.ID).IsActive {
		t.Fatal("user should be active again")
	}

	logs := usersLogs(t, client, target.ID)
	if len(logs) != 2 || logs[0].Action != "deactivated" || logs[1].Action != "activated" {
		t.Fatalf("expected deactivated then activated, got %+v", logs)
	}
	for _, l := range logs {
		if l.UserID == nil || *l.UserID != admin.ID {
			t.Fatalf("log must carry the acting admin: %+v", l)
		}
	}

	// The reactivated account can log in again.
	client.NewBrowser().Post("/login", loginForm(target.Email, "password")).AssertRedirect("/dashboard")
}

func TestUsersActivationIsIdempotent(t *testing.T) {
	client, _ := usersAdminClient(t)
	active := client.Create(factories.User)
	inactive := client.Create(factories.User.State(factories.Inactive))

	client.Post(fmt.Sprintf("/users/%d/activation", active.ID), nil).AssertRedirect("/users")
	client.Delete(fmt.Sprintf("/users/%d/activation", inactive.ID)).AssertRedirect("/users")

	if !usersStored(t, client, active.ID).IsActive || usersStored(t, client, inactive.ID).IsActive {
		t.Fatal("state must be unchanged")
	}
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestUsersActivationReturnsNotFoundForUnknownUser(t *testing.T) {
	client, _ := usersAdminClient(t)

	client.Post("/users/999999/activation", nil).AssertNotFound()
	client.Delete("/users/999999/activation").AssertNotFound()
	client.AssertDatabaseCount("activity_logs", 0)
}

func TestUsersAdminCannotDeactivateOrDeleteSelf(t *testing.T) {
	client, admin := usersAdminClient(t)
	client.Create(factories.User.State(factories.AsAdmin))

	client.Delete(fmt.Sprintf("/users/%d/activation", admin.ID)).AssertRedirect("/users").
		AssertFlash("toast", usersToast("error", usersSelfDeactive))

	client.Delete(fmt.Sprintf("/users/%d", admin.ID)).AssertRedirect("/users").
		AssertFlash("toast", usersToast("error", usersSelfDelete))

	if !usersStored(t, client, admin.ID).IsActive {
		t.Fatal("admin must stay active")
	}
	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseCount("activity_logs", 0)
}

// The HTTP layer always has a second active admin (the actor), so the last-admin
// guard is exercised on the actions directly, without an acting user.
func TestUsersLastAdminIsProtectedByActions(t *testing.T) {
	client := tests.New(t)
	sole := client.Create(factories.User.State(factories.AsAdmin))
	actor := client.Create(factories.User.State(factories.AsTechnician))
	ctx := auth.WithUser(client.Context(), &actor)

	target := sole
	err := actions.UpdateUser(ctx, &target, actions.UserChanges{Name: sole.Name, Email: sole.Email, Role: models.RoleTechnician})
	if err != actions.ErrLastAdmin {
		t.Fatalf("role change: got %v, want ErrLastAdmin", err)
	}

	target = sole
	if err := actions.SetUserActive(ctx, &target, false); err != actions.ErrLastAdmin {
		t.Fatalf("deactivate: got %v, want ErrLastAdmin", err)
	}

	target = sole
	if err := actions.DeleteUser(ctx, &target); err != actions.ErrLastAdmin {
		t.Fatalf("delete: got %v, want ErrLastAdmin", err)
	}

	stored := usersStored(t, client, sole.ID)
	if stored.Role != models.RoleAdmin || !stored.IsActive {
		t.Fatalf("sole admin must be untouched: %+v", stored)
	}
	client.AssertDatabaseCount("activity_logs", 0)

	// With a second active admin the same operations succeed.
	second := client.Create(factories.User.State(factories.AsAdmin))
	target = second
	if err := actions.SetUserActive(ctx, &target, false); err != nil {
		t.Fatalf("deactivating a non-last admin: %v", err)
	}
	target = second
	if err := actions.SetUserActive(ctx, &target, true); err != nil {
		t.Fatal(err)
	}
	target = second
	if err := actions.UpdateUser(ctx, &target, actions.UserChanges{Name: second.Name, Email: second.Email, Role: models.RoleRequester}); err != nil {
		t.Fatalf("demoting a non-last admin: %v", err)
	}
}

func TestUsersInactiveAdminDoesNotCountAsActiveAdmin(t *testing.T) {
	client := tests.New(t)
	sole := client.Create(factories.User.State(factories.AsAdmin))
	client.Create(factories.User.State(factories.AsAdmin, factories.Inactive))
	actor := client.Create(factories.User.State(factories.AsTechnician))
	ctx := auth.WithUser(client.Context(), &actor)

	target := sole
	if err := actions.SetUserActive(ctx, &target, false); err != actions.ErrLastAdmin {
		t.Fatalf("got %v, want ErrLastAdmin", err)
	}
}

func TestUsersDeleteIsRejectedWhenUserHasHistory(t *testing.T) {
	client, admin := usersAdminClient(t)
	other := client.Create(factories.User.State(factories.AsAdmin))

	// The other admin creates a user, which gives them an activity entry.
	client.NewBrowser().ActingAs(&other).
		Post("/users", usersForm("Budi", "budi@example.test", "requester", "rahasia123")).
		AssertRedirect("/users")

	client.Delete(fmt.Sprintf("/users/%d", other.ID)).AssertRedirect("/users").
		AssertFlash("toast", usersToast("error", usersHasHistory))

	usersStored(t, client, other.ID)
	client.AssertDatabaseMissing("activity_logs", db.Values{"action": "deleted", "user_id": admin.ID})
}

func TestUsersDeleteWithoutHistoryRemovesUserAndLogs(t *testing.T) {
	client, admin := usersAdminClient(t)
	target := client.Create(factories.User)

	client.Delete(fmt.Sprintf("/users/%d", target.ID)).AssertRedirect("/users").
		AssertFlash("toast", usersToast("success", "Pengguna berhasil dihapus."))

	client.AssertDatabaseMissing("users", db.Values{"id": target.ID})
	logs := usersLogs(t, client, target.ID)
	if len(logs) != 1 || logs[0].Action != "deleted" || logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected one deleted log by the admin, got %+v", logs)
	}
	if logs[0].CreatedAt.IsZero() {
		t.Fatal("log must have a timestamp")
	}
}

func TestUsersIndexIsOrderedByNameThenIDWith15PerPage(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin, func(_ *factory.Faker, u *models.User) { u.Name = "A Admin" }))
	client = client.ActingAs(&admin)

	// Created out of order so insertion order cannot explain the result.
	for i := 20; i >= 1; i-- {
		name := fmt.Sprintf("Pengguna %02d", i)
		client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = name }))
	}
	first := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = "Zzz Kembar" }))
	second := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = "Zzz Kembar" }))

	client.Get("/users").
		AssertInertia("Users/Index").
		AssertProp("users.total", 23).
		AssertProp("users.per_page", 15).
		AssertProp("users.current_page", 1).
		AssertProp("users.data.0.name", "A Admin").
		AssertProp("users.data.1.name", "Pengguna 01").
		AssertProp("users.data.14.name", "Pengguna 14").
		AssertPropMissing("users.data.15").
		AssertPropMissing("users.data.0.password").
		AssertPropMissing("users.data.0.remember_token")

	client.Get("/users?page=2").
		AssertProp("users.current_page", 2).
		AssertProp("users.data.0.name", "Pengguna 15").
		AssertProp("users.data.5.name", "Pengguna 20").
		AssertProp("users.data.6.id", first.ID).
		AssertProp("users.data.7.id", second.ID).
		AssertPropMissing("users.data.8")

	client.Get("/users/create").AssertInertia("Users/Create").AssertProp("user", nil)
	client.Get(fmt.Sprintf("/users/%d/edit", first.ID)).
		AssertInertia("Users/Edit").
		AssertProp("user.id", first.ID).
		AssertPropMissing("user.password")
}

func TestUsersRoutesAreForbiddenForTechniciansAndRequesters(t *testing.T) {
	roles := map[string]func(*factory.Faker, *models.User){
		"technician": factories.AsTechnician,
		"requester":  factories.AsRequester,
	}

	for name, state := range roles {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			actor := client.Create(factories.User.State(state))
			target := client.Create(factories.User)
			client = client.ActingAs(&actor)
			id := fmt.Sprintf("/users/%d", target.ID)

			client.Get("/users").AssertForbidden()
			client.Get("/users/create").AssertForbidden()
			client.Post("/users", usersForm("Budi", "budi@example.test", "admin", "rahasia123")).AssertForbidden()
			client.Get(id + "/edit").AssertForbidden()
			client.Put(id, usersForm("Diubah", target.Email, "admin", "")).AssertForbidden()
			client.Delete(id).AssertForbidden()
			client.Post(id+"/activation", nil).AssertForbidden()
			client.Delete(id + "/activation").AssertForbidden()

			stored := usersStored(t, client, target.ID)
			if stored.Name != target.Name || stored.Role != models.RoleRequester || !stored.IsActive {
				t.Fatalf("target must be untouched: %+v", stored)
			}
			client.AssertDatabaseCount("users", 2)
			client.AssertDatabaseCount("activity_logs", 0)
			client.AssertDatabaseMissing("users", db.Values{"email": "budi@example.test"})
		})
	}
}
