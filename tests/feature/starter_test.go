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

func TestStarterRootRedirectsGuestToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}
