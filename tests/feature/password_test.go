package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	newPassword          = "kata-sandi-baru"
	wrongCurrentPassword = "Kata sandi saat ini salah."
	shortPassword        = "Kata sandi baru minimal 8 karakter."
	mismatchedPassword   = "Konfirmasi kata sandi tidak sama."
)

func passwordForm(current, next, confirmation string) url.Values {
	return url.Values{"current_password": {current}, "password": {next}, "password_confirmation": {confirmation}}
}

// storedPassword returns the hash saved for user.
func storedPassword(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()
	stored, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return stored.Password
}

func TestEveryRoleCanOpenThePasswordPage(t *testing.T) {
	client := tests.New(t)
	for _, state := range []func(*factory.Faker, *models.User){factories.AsAdmin, factories.AsTechnician, factories.AsRequester} {
		user := client.Create(factories.User.State(state))
		inertiaVisit(client, &user, "/password").AssertOK().AssertInertia("Password/Edit")
	}
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsRequester))
	other := client.Create(factories.User)
	otherHash := storedPassword(t, client, other)
	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")

	// Fields such as an id are ignored: only the signed-in user's password changes.
	form := passwordForm("password", newPassword, newPassword)
	form.Set("id", "999")
	form.Set("user_id", "999")
	client.Put("/password", form).AssertRedirect("/password")

	client.Get("/dashboard").AssertOK()
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", loginForm(user.Email, "password")).AssertInvalidMessage("email", wrongCredentials)
	client.Post("/login", loginForm(user.Email, newPassword)).AssertAuthenticatedAs(&user)
	if storedPassword(t, client, other) != otherHash {
		t.Error("another user's password changed")
	}

	logs, err := model.Query[models.ActivityLog]().WhereEq("entity_type", "user").WhereEq("entity_id", user.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Action != "updated" || logs[0].UserID == nil || *logs[0].UserID != user.ID {
		t.Fatalf("activity logs = %+v, want one update by the user", logs)
	}
	changes := logs[0].Changes.V
	if len(changes) != 1 || changes["password"].Old != "[redacted]" || changes["password"].New != "[redacted]" {
		t.Errorf("changes = %+v, want only a redacted password", changes)
	}
}

func TestPasswordChangeRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	before := storedPassword(t, client, user)
	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")

	client.Put("/password", passwordForm("salah", newPassword, newPassword)).
		AssertInvalidMessage("current_password", wrongCurrentPassword)
	client.Put("/password", passwordForm("password", "pendek", "pendek")).
		AssertInvalidMessage("password", shortPassword)
	client.Put("/password", passwordForm("password", newPassword, newPassword+"x")).
		AssertInvalidMessage("password", mismatchedPassword)
	client.Put("/password", passwordForm("", "", "")).AssertInvalid("current_password", "password")
	long := strings.Repeat("a", 100)
	client.Put("/password", passwordForm("password", long, long)).AssertInvalid("password")

	if storedPassword(t, client, user) != before {
		t.Error("the password changed despite invalid input")
	}
}

func TestWrongCurrentPasswordIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	before := storedPassword(t, client, user)
	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")

	for range 5 {
		client.Put("/password", passwordForm("salah", newPassword, newPassword)).
			AssertInvalidMessage("current_password", wrongCurrentPassword)
	}
	client.Put("/password", passwordForm("password", newPassword, newPassword)).
		AssertInvalidMessage("current_password", tooManyAttempts)

	if storedPassword(t, client, user) != before {
		t.Error("a throttled request changed the password")
	}
}

func TestRightCurrentPasswordDoesNotCountAgainstTheLimit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")

	for range 6 {
		client.Put("/password", passwordForm("password", "pendek", "pendek")).
			AssertInvalidMessage("password", shortPassword)
	}
	client.Put("/password", passwordForm("password", newPassword, newPassword)).AssertRedirect("/password")
}

func TestPasswordChangeSignsOutOtherDevices(t *testing.T) {
	for _, driver := range []string{"memory", "database"} {
		t.Run(driver, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": driver}))
			user := client.Create(factories.User)
			elsewhere := client.NewBrowser()
			client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")
			elsewhere.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")

			client.Put("/password", passwordForm("password", newPassword, newPassword)).AssertRedirect("/password")

			client.Get("/dashboard").AssertOK()
			elsewhere.Get("/dashboard").AssertRedirect("/login").AssertGuest()
		})
	}
}
