package feature_test

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// passwordGate holds every password check open until want of them are in
// flight, or a short wait passes, the way a slow hash lets a burst overlap.
type passwordGate struct {
	arrived atomic.Int64
	want    int64
	full    chan struct{}
}

func (g *passwordGate) wait() {
	if g.arrived.Add(1) == g.want {
		close(g.full)
	}
	select {
	case <-g.full:
	case <-time.After(2 * time.Second):
	}
}

type gatedUsers struct {
	models.Users
	gate *passwordGate
}

func (u gatedUsers) FindForLogin(ctx context.Context, login string) (*models.User, error) {
	u.gate.wait()

	return u.Users.FindForLogin(ctx, login)
}

// The limiter keeps its count in the cache, so it has to hold on the memory
// store the tests use by default and on the database store production uses.
func TestLoginThrottleHoldsAgainstParallelAttempts(t *testing.T) {
	const attempts, limit = 20, 5

	for _, store := range []string{"memory", "database"} {
		t.Run(store, func(t *testing.T) {
			gate := &passwordGate{want: attempts, full: make(chan struct{})}
			client := tests.New(t,
				laraveltest.Env(map[string]string{"CACHE_STORE": store}),
				laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
					options.Users = []laravel.UserProvider{laravel.Users[models.User](gatedUsers{gate: gate})}
				}),
			)
			user := client.Create(factories.User)

			var wg sync.WaitGroup
			statuses := make([]int, attempts)
			for i := range attempts {
				browser := client.NewBrowser().WithoutRedirects().WithContext(db.Concurrent)
				wg.Go(func() {
					statuses[i] = browser.Post("/login", loginForm(user.Email, "salah")).Status
				})
			}
			wg.Wait()

			if checked := gate.arrived.Load(); checked != limit {
				t.Errorf("%d of %d parallel attempts reached the password check, want %d", checked, attempts, limit)
			}
			for i, status := range statuses {
				if status >= http.StatusInternalServerError {
					t.Errorf("attempt %d answered %d", i, status)
				}
			}
		})
	}
}
