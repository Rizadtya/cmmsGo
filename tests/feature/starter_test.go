package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestStarterHaloRouteIsGone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsAdmin))

	client.ActingAs(&user).Get("/halo").AssertNotFound()
}

func TestStarterRootRedirectsSignedInUserToDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsRequester))

	client.ActingAs(&user).Get("/").AssertRedirect("/dashboard")
}

func TestStarterRootShowsLandingPageToGuest(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertViewIs("landing").
		AssertSee("Perawatan aset yang tercatat dan terpantau.").
		AssertSee(`href="/login"`)
}

// "/" and the dashboard must not send a visitor back and forth.
func TestStarterRootAfterSignInAndSignOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsRequester))

	client.Post("/login", loginForm(user.Email, "password")).AssertRedirect("/dashboard")
	client.Get("/").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/login").AssertOK()
	client.Get("/").AssertOK().AssertViewIs("landing")
}
