package feature_test

import (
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

const (
	wrongCredentials = "Email atau kata sandi salah."
	inactiveAccount  = "Akun Anda dinonaktifkan. Hubungi administrator."
	tooManyAttempts  = "Terlalu banyak percobaan. Coba lagi beberapa saat."
)

func loginForm(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func failLogins(client *laraveltest.Client, email string, n int) {
	for range n {
		client.Post("/login", loginForm(email, "salah")).AssertInvalidMessage("email", wrongCredentials)
	}
}

func TestUsersCanLogInWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsAdmin))

	client.Post("/login", loginForm(user.Email, "password")).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestLoginFailsWithWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", loginForm(user.Email, "salah")).
		AssertInvalidMessage("email", wrongCredentials).
		AssertGuest()
}

func TestLoginFailsWithUnknownEmailUsingTheSameMessage(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", loginForm("tidakada@example.test", "password")).
		AssertInvalidMessage("email", wrongCredentials).
		AssertGuest()
}

func TestLoginNormalizesEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", loginForm("  "+strings.ToUpper(user.Email)+"  ", "password")).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactive))

	client.Post("/login", loginForm(user.Email, "password")).
		AssertInvalidMessage("email", inactiveAccount).
		AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestDeactivatedUsersLoseTheirSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()

	if err := model.Update(client.Context(), &user, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.Get("/dashboard").AssertRedirect("/login").AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	failLogins(client, user.Email, 5)

	client.Post("/login", loginForm(user.Email, "password")).
		AssertInvalidMessage("email", tooManyAttempts).
		AssertGuest()
}

func TestSuccessfulLoginResetsTheFailureCount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	failLogins(client, user.Email, 4)
	client.Post("/login", loginForm(user.Email, "password")).AssertAuthenticatedAs(&user)
	client.Post("/logout", nil).AssertRedirect("/login")

	// Without the reset, these would be failures 5 to 8 and lock the account.
	failLogins(client, user.Email, 4)
	client.Post("/login", loginForm(user.Email, "password")).AssertAuthenticatedAs(&user)
}

func TestInvalidLoginFormsDoNotCountAsFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 6 {
		client.Post("/login", loginForm(user.Email, "")).AssertInvalid("password")
		client.Post("/login", loginForm("", "password")).AssertInvalid("email")
	}

	client.Post("/login", loginForm(user.Email, "password")).AssertAuthenticatedAs(&user)
}

func TestGuestsAreRedirectedToLoginFromProtectedPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAuthenticatedUsersAreRedirectedAwayFromLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestLogoutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}

func TestGuestsPostingLogoutAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestSharedPropsExposeUserAndPermissions(t *testing.T) {
	tests_ := []struct {
		name  string
		state func(*factory.Faker, *models.User)
		role  string
		can   map[string]bool
	}{
		{"admin", factories.AsAdmin, "admin", map[string]bool{
			"manage_users": true, "manage_locations": true, "manage_assets": true, "view_asset_details": true,
			"view_work_orders": true, "create_work_orders": true, "manage_work_orders": true,
			"view_schedules": true, "manage_schedules": true, "view_reports": true,
			"view_spare_parts": true, "manage_spare_parts": true,
		}},
		{"technician", factories.AsTechnician, "technician", map[string]bool{
			"manage_users": false, "manage_locations": false, "manage_assets": false, "view_asset_details": true,
			"view_work_orders": true, "create_work_orders": false, "manage_work_orders": false,
			"view_schedules": true, "manage_schedules": false, "view_reports": false,
			"view_spare_parts": true, "manage_spare_parts": false,
		}},
		{"requester", factories.AsRequester, "requester", map[string]bool{
			"manage_users": false, "manage_locations": false, "manage_assets": false, "view_asset_details": false,
			"view_work_orders": true, "create_work_orders": true, "manage_work_orders": false,
			"view_schedules": false, "manage_schedules": false, "view_reports": false,
			"view_spare_parts": false, "manage_spare_parts": false,
		}},
	}

	for _, tc := range tests_ {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User.State(tc.state))

			res := client.ActingAs(&user).Get("/dashboard").
				AssertInertia("Dashboard").
				AssertProp("auth.user.id", user.ID).
				AssertProp("auth.user.email", user.Email).
				AssertProp("auth.user.role", tc.role).
				AssertPropMissing("auth.user.password").
				AssertPropMissing("auth.user.remember_token")
			for key, want := range tc.can {
				res.AssertProp("auth.can."+key, want)
			}
			res.AssertInertiaMatches(func(props *webtest.JSON) {
				props.Count("auth.can", len(tc.can))
			})
		})
	}
}

func TestSharedPropsForGuestsHaveNoUserAndNoPermissions(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertInertia("Auth/Login").
		AssertProp("auth.user", nil).
		AssertProp("auth.can.manage_users", false).
		AssertProp("auth.can.manage_locations", false).
		AssertProp("auth.can.manage_assets", false).
		AssertProp("auth.can.view_asset_details", false).
		AssertProp("auth.can.view_work_orders", false).
		AssertProp("auth.can.create_work_orders", false).
		AssertProp("auth.can.manage_work_orders", false).
		AssertProp("auth.can.view_schedules", false).
		AssertProp("auth.can.manage_schedules", false).
		AssertProp("auth.can.view_reports", false).
		AssertProp("auth.can.view_spare_parts", false).
		AssertProp("auth.can.manage_spare_parts", false).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("auth.can", 12)
		})
}
