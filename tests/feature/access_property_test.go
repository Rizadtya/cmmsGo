package feature_test

import (
	"fmt"
	"math/rand/v2"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Generators use a fixed seed so every run exercises the same cases.
func newRand(stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(20260101, stream))
}

type protectedRoute struct {
	method, path string
}

// protectedRoutes lists every route behind auth.Authenticate in routes/web.go.
// Add new protected routes here as they are registered.
var protectedRoutes = []protectedRoute{
	{"GET", "/"},
	{"GET", "/dashboard"},
	{"POST", "/logout"},
	{"GET", "/password"},
	{"PUT", "/password"},
	{"GET", "/users"},
	{"GET", "/users/create"},
	{"POST", "/users"},
	{"GET", "/users/1/edit"},
	{"POST", "/users/1/activation"},
	{"GET", "/locations"},
	{"GET", "/locations/create"},
	{"POST", "/locations"},
	{"GET", "/locations/1"},
	{"GET", "/locations/1/edit"},
	{"GET", "/assets"},
	{"GET", "/assets/create"},
	{"POST", "/assets"},
	{"GET", "/assets/1"},
	{"GET", "/assets/1/edit"},
	{"GET", "/assets/1/photo"},
	{"DELETE", "/assets/1/photo"},
	{"GET", "/work-orders"},
	{"GET", "/work-orders/create"},
	{"POST", "/work-orders"},
	{"GET", "/work-orders/1"},
	{"PUT", "/work-orders/1"},
	{"POST", "/work-orders/1/assignment"},
	{"POST", "/work-orders/1/transitions"},
	{"POST", "/work-orders/1/asset-status"},
	{"POST", "/work-orders/1/attachments"},
	{"GET", "/work-orders/1/attachments/1"},
	{"DELETE", "/work-orders/1/attachments/1"},
	{"GET", "/maintenance-schedules"},
	{"GET", "/maintenance-schedules/create"},
	{"POST", "/maintenance-schedules"},
	{"GET", "/maintenance-schedules/1"},
	{"GET", "/maintenance-schedules/1/edit"},
	{"PUT", "/maintenance-schedules/1"},
	{"DELETE", "/maintenance-schedules/1"},
	{"POST", "/maintenance-schedules/1/activation"},
	{"DELETE", "/maintenance-schedules/1/activation"},
	{"GET", "/reports"},
	{"GET", "/reports/export"},
}

func send(client *laraveltest.Client, route protectedRoute, path string, asJSON bool) *webtest.Response {
	switch {
	case route.method == "GET" && asJSON:
		return client.GetJSON(path)
	case route.method == "GET":
		return client.Get(path)
	case route.method == "DELETE" && asJSON:
		return client.DeleteJSON(path)
	case route.method == "DELETE":
		return client.Delete(path)
	case route.method == "PUT" && asJSON:
		return client.PutJSON(path, map[string]any{})
	case route.method == "PUT":
		return client.Put(path, url.Values{})
	case asJSON:
		return client.PostJSON(path, map[string]any{})
	default:
		return client.Post(path, url.Values{})
	}
}

// Feature: cmms-sprint1-foundation, Property 1: Isolasi guest
// **Validates: Requirements 3.1, 3.2, 3.3, 12.7**
func TestPropertyGuestsNeverReachProtectedRoutes(t *testing.T) {
	rng := newRand(1)
	client := tests.New(t)

	user := client.Create(factories.User.State(factories.AsAdmin))
	if err := model.Update(client.Context(), &user, db.Values{"name": "Rahasia-Pengguna-Terdaftar"}); err != nil {
		t.Fatal(err)
	}

	queries := []string{"", "?page=2", "?q=%25", "?status=foo", "?ref=" + url.QueryEscape(user.Email)}

	for i := range 2*len(protectedRoutes) + 16 {
		// The first cases cover every route in both modes, the rest are random.
		route := protectedRoutes[i%len(protectedRoutes)]
		asJSON := i/len(protectedRoutes)%2 == 1
		if i >= 2*len(protectedRoutes) {
			route = protectedRoutes[rng.IntN(len(protectedRoutes))]
			asJSON = rng.IntN(2) == 0
		}
		path := route.path + queries[rng.IntN(len(queries))]

		t.Run(fmt.Sprintf("%02d %s %s json=%t", i, route.method, path, asJSON), func(t *testing.T) {
			res := send(client, route, path, asJSON).AssertGuest()

			if asJSON {
				res.AssertUnauthorized()
			} else {
				res.AssertRedirect("/login")
			}

			// A handler that ran would render the name or email of a stored user.
			for _, leak := range []string{user.Name, user.Email, "Dashboard"} {
				if strings.Contains(res.Body, leak) {
					t.Fatalf("response body leaked %q: %s", leak, res.Body)
				}
			}
		})
	}
}

// Feature: cmms-sprint1-foundation, Property 3: Akun nonaktif
// **Validates: Requirements 1.5, 1.12, 7.7, 7.8**
func TestPropertyInactiveAccountsNeverHaveASession(t *testing.T) {
	rng := newRand(3)

	for i := range 10 {
		// The first two cases guarantee both kinds of user are covered.
		active := rng.IntN(2) == 0
		if i < 2 {
			active = i == 0
		}

		t.Run(fmt.Sprintf("%02d active=%t", i, active), func(t *testing.T) {
			client := tests.New(t)
			factory := factories.User
			if !active {
				factory = factories.User.State(factories.Inactive)
			}
			user := client.Create(factory)

			if !active {
				client.Post("/login", loginForm(user.Email, "password")).
					AssertInvalidMessage("email", inactiveAccount).
					AssertGuest()
				client.Get("/dashboard").AssertRedirect("/login").AssertGuest()
				return
			}

			client.Post("/login", loginForm(user.Email, "password")).AssertAuthenticatedAs(&user)
			client.Get("/dashboard").AssertOK()

			if err := model.Update(client.Context(), &user, db.Values{"is_active": false}); err != nil {
				t.Fatal(err)
			}

			// The old session becomes a guest on the next request.
			client.GetJSON("/dashboard").AssertUnauthorized().AssertGuest()
			client.Get("/dashboard").AssertRedirect("/login").AssertGuest()

			// And no new session can be created for the deactivated account.
			client.Post("/login", loginForm(user.Email, "password")).
				AssertInvalidMessage("email", inactiveAccount).
				AssertGuest()

			var stored models.User
			stored, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
			if err != nil || stored.IsActive {
				t.Fatalf("expected the user to stay inactive, got err=%v active=%t", err, stored.IsActive)
			}
		})
	}
}
