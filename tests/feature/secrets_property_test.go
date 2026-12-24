package feature_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var bcryptHash = regexp.MustCompile(`\$2[abxy]\$\d{2}\$`)

// secretKeys are never allowed as JSON keys. The only exception is a
// `password` entry in activity log changes, which must be the redaction marker (Req 15.9).
var secretKeys = []string{"password", "remember_token"}

// secretsWalk fails the test when a forbidden key or a bcrypt hash appears anywhere in v.
// allowRedactedPassword permits `password: {old,new}` entries equal to "[redacted]".
func secretsWalk(t *testing.T, where string, v any, forbiddenKeys []string, allowRedactedPassword bool) {
	t.Helper()

	switch x := v.(type) {
	case map[string]any:
		for key, val := range x {
			for _, forbidden := range forbiddenKeys {
				if key != forbidden {
					continue
				}
				if allowRedactedPassword && key == "password" && isRedacted(val) {
					continue
				}
				t.Fatalf("%s: forbidden key %q present", where, key)
			}
			secretsWalk(t, where+"."+key, val, forbiddenKeys, allowRedactedPassword)
		}
	case []any:
		for i, val := range x {
			secretsWalk(t, fmt.Sprintf("%s[%d]", where, i), val, forbiddenKeys, allowRedactedPassword)
		}
	case string:
		if bcryptHash.MatchString(x) {
			t.Fatalf("%s: bcrypt hash present", where)
		}
	}
}

func isRedacted(v any) bool {
	m, ok := v.(map[string]any)

	return ok && m["old"] == "[redacted]" && m["new"] == "[redacted]"
}

// secretsMarshal serializes v and checks the JSON for forbidden keys, bcrypt hashes
// and the literal secret values.
func secretsMarshal(t *testing.T, where string, v any, forbiddenKeys []string, allowRedactedPassword bool, secrets ...string) {
	t.Helper()

	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}

	secretsWalk(t, where, decoded, forbiddenKeys, allowRedactedPassword)
	secretsContainNone(t, where, string(raw), secrets...)
}

func secretsContainNone(t *testing.T, where, body string, secrets ...string) {
	t.Helper()

	if bcryptHash.MatchString(body) {
		t.Fatalf("%s: bcrypt hash present", where)
	}
	for _, s := range secrets {
		if s != "" && strings.Contains(body, s) {
			t.Fatalf("%s: secret value %q present", where, s)
		}
	}
}

// Feature: cmms-sprint1-foundation, Property 5: Tanpa kebocoran rahasia
// **Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**
func TestPropertyUserJSONHasNoSecrets(t *testing.T) {
	for i := range 12 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(500 + i))
			password := fmt.Sprintf("pw-%x", rng.Uint64())
			token := fmt.Sprintf("tok-%x", rng.Uint64())

			// Cases alternate between empty and filled secrets (Req 16.1).
			user := models.User{ID: int64(i + 1), Name: "N", Email: "n@example.test", Role: models.RoleRequester, IsActive: true}
			if i%2 == 0 {
				user.Password = "$2y$10$" + strings.Repeat("a", 53)
				user.RememberToken = &token
			}

			secretsMarshal(t, "user", user, secretKeys, false, user.Password, token)
			secretsMarshal(t, "user pointer", &user, secretKeys, false, user.Password, token)

			// Nested user inside a log entry (Req 16.3).
			entry := models.ActivityLog{ID: 1, Action: "created", EntityType: "user", User: &user}
			secretsMarshal(t, "log.user", entry, secretKeys, true, user.Password, token, password)
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 5: Tanpa kebocoran rahasia
// **Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**
func TestPropertyAssetJSONHasNoPhotoPath(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(520 + i))
			path := fmt.Sprintf("assets/photos/%x.png", rng.Uint64())

			asset := models.Asset{ID: int64(i + 1), AssetCode: fmt.Sprintf("AST-%d", i), Name: "Pompa"}
			if i%2 == 0 {
				asset.PhotoPath = &path
			}

			secretsMarshal(t, "asset", asset, []string{"photo_path"}, false, path)
			secretsMarshal(t, "asset pointer", &asset, []string{"photo_path"}, false, path)
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 5: Tanpa kebocoran rahasia
// **Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**
func TestPropertyActivityLogChangesHaveNoSecrets(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(540 + i))
			r := newAuditRun(t)

			password := fmt.Sprintf("Pw-%x", rng.Uint64())
			newPassword := fmt.Sprintf("Pw2-%x", rng.Uint64())
			tag := fmt.Sprintf("s%d-%d", i, rng.IntN(1_000_000))

			user := models.User{Name: "U " + tag, Email: tag + "@example.test", Role: models.RoleTechnician, IsActive: true}
			if err := actions.CreateUser(r.ctx, &user, password); err != nil {
				t.Fatal(err)
			}
			hashed := user.Password

			token := "tok-" + tag
			if err := model.Update(r.ctx, &user, db.Values{"remember_token": token}); err != nil {
				t.Fatal(err)
			}

			changes := actions.UserChanges{Name: user.Name + " baru", Email: user.Email, Role: user.Role, Password: &newPassword}
			if err := actions.UpdateUser(r.ctx, &user, changes); err != nil {
				t.Fatal(err)
			}
			newHashed := user.Password

			if err := actions.SetUserActive(r.ctx, &user, false); err != nil {
				t.Fatal(err)
			}
			if err := actions.DeleteUser(r.ctx, &user); err != nil {
				t.Fatal(err)
			}

			logs, err := model.Query[models.ActivityLog]().With("user").OrderBy("id").Get(r.ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(logs) < 4 {
				t.Fatalf("expected at least 4 logs, got %d", len(logs))
			}

			sawRedacted := false
			for _, entry := range logs {
				where := fmt.Sprintf("log #%d (%s)", entry.ID, entry.Action)
				secretsMarshal(t, where, entry, secretKeys, true, hashed, newHashed, password, newPassword, token)

				// Only password changes carry the key, and only as the marker; no other field is dropped.
				if change, ok := entry.Changes.V["password"]; ok {
					sawRedacted = true
					if change.Old != "[redacted]" || change.New != "[redacted]" {
						t.Fatalf("%s: password change = %+v", where, change)
					}
				}
				if _, ok := entry.Changes.V["remember_token"]; ok {
					t.Fatalf("%s: remember_token recorded", where)
				}
			}
			if !sawRedacted {
				t.Fatal("expected the password change to be recorded as [redacted]")
			}

			// Other fields stay recorded alongside the redacted password (Req 16.2).
			var updated *models.ActivityLog
			for i := range logs {
				if logs[i].Action == string(actions.ActionUpdated) && logs[i].EntityType == "user" {
					updated = &logs[i]
				}
			}
			if updated == nil || updated.Changes.V["name"].New != changes.Name {
				t.Fatalf("expected the name change to be logged next to the password marker: %+v", updated)
			}
		})
	}
}

// TODO(task 7): tambahkan pemeriksaan halaman Users/Index, Users/Edit, Assets/Show
// (termasuk prop `activity` dengan pengguna bersarang) dan respons JSON-nya setelah
// handler users/assets dibuat. Sementara ini prop Inertia diuji lewat halaman yang ada.
//
// Feature: cmms-sprint1-foundation, Property 5: Tanpa kebocoran rahasia
// **Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**
func TestPropertyInertiaPropsHaveNoSecrets(t *testing.T) {
	states := []struct {
		name  string
		state func(*factory.Faker, *models.User)
	}{
		{"admin", factories.AsAdmin},
		{"technician", factories.AsTechnician},
		{"requester", factories.AsRequester},
	}

	for i := range 9 {
		tc := states[i%len(states)]

		t.Run(fmt.Sprintf("%02d %s", i, tc.name), func(t *testing.T) {
			rng := newRand(uint64(560 + i))
			client := tests.New(t)
			user := client.Create(factories.User.State(tc.state))

			token := fmt.Sprintf("tok-%x", rng.Uint64())
			if err := model.Update(client.Context(), &user, db.Values{"remember_token": token}); err != nil {
				t.Fatal(err)
			}

			stored, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
			if err != nil || !bcryptHash.MatchString(stored.Password) {
				t.Fatalf("expected a stored bcrypt hash, got %q err=%v", stored.Password, err)
			}

			res := client.ActingAs(&user).Get("/dashboard").
				AssertInertia("Dashboard").
				AssertPropMissing("auth.user.password").
				AssertPropMissing("auth.user.remember_token").
				AssertPropMissing("auth.user.photo_path")

			for _, marker := range []string{"password", "remember_token", "photo_path"} {
				for _, quoted := range []string{`"` + marker + `"`, `&quot;` + marker + `&quot;`, `\"` + marker + `\"`} {
					if strings.Contains(res.Body, quoted) {
						t.Fatalf("response contains key %s", quoted)
					}
				}
			}
			secretsContainNone(t, "dashboard", res.Body, stored.Password, token, "password123")

			// The user in the database is untouched by the request (Req 16.5).
			after, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
			if err != nil || after.Password != stored.Password || after.AuthRememberToken() != token {
				t.Fatalf("user changed after the request: err=%v", err)
			}
		})
	}
}
