package feature_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// demoteActor turns the logged-in user into a technician so the admins under
// test are exactly the ones the test creates.
func (r *auditRun) demoteActor() {
	r.t.Helper()

	if err := model.Update(r.ctx, &r.actor, db.Values{"role": string(models.RoleTechnician)}); err != nil {
		r.t.Fatal(err)
	}
}

func (r *auditRun) activeAdmins() []models.User {
	r.t.Helper()

	admins, err := model.Query[models.User]().
		WhereEq("role", string(models.RoleAdmin)).
		WhereEq("is_active", true).
		OrderBy("id").
		Get(r.ctx)
	if err != nil {
		r.t.Fatal(err)
	}

	return admins
}

func (r *auditRun) reload(id int64) models.User {
	r.t.Helper()

	user, err := model.Query[models.User]().WhereEq("id", id).First(r.ctx)
	if err != nil {
		r.t.Fatal(err)
	}

	return user
}

// Feature: cmms-sprint1-foundation, Property 7: Admin aktif tidak pernah nol
// **Validates: Requirements 6.10, 8.1, 8.2, 8.3, 8.4**
func TestPropertyActiveAdminCountNeverReachesZero(t *testing.T) {
	roles := []models.Role{models.RoleAdmin, models.RoleTechnician, models.RoleRequester}

	for i := range 12 {
		t.Run(fmt.Sprintf("seed %02d", i), func(t *testing.T) {
			rng := newRand(uint64(700 + i))
			r := newAuditRun(t)
			r.demoteActor()

			// Start with at least one active admin and a few other accounts.
			ids := []int64{r.client.Create(factories.User.State(factories.AsAdmin)).ID}
			for range 1 + rng.IntN(4) {
				user := models.User{
					Name:     fmt.Sprintf("Pool %d-%d", i, len(ids)),
					Email:    fmt.Sprintf("pool-%d-%d@example.test", i, len(ids)),
					Role:     roles[rng.IntN(len(roles))],
					IsActive: rng.IntN(4) != 0,
				}
				if err := actions.CreateUser(r.ctx, &user, "password123"); err != nil {
					t.Fatal(err)
				}
				ids = append(ids, user.ID)
			}

			deleted := map[int64]bool{}
			for step := range 40 {
				id := ids[rng.IntN(len(ids))]
				if deleted[id] {
					continue
				}

				before := r.activeAdmins()
				target := r.reload(id)
				soleAdmin := target.IsActive && target.Role == models.RoleAdmin && len(before) == 1

				var op string
				var err error
				removes := false
				switch rng.IntN(4) {
				case 0:
					op = "demote"
					newRole := roles[1+rng.IntN(2)]
					removes = soleAdmin
					err = actions.UpdateUser(r.ctx, &target, actions.UserChanges{Name: target.Name, Email: target.Email, Role: newRole})
				case 1:
					op = "deactivate"
					removes = soleAdmin
					err = actions.SetUserActive(r.ctx, &target, false)
				case 2:
					op = "activate"
					err = actions.SetUserActive(r.ctx, &target, true)
				default:
					op = "delete"
					removes = soleAdmin
					err = actions.DeleteUser(r.ctx, &target)
					if err == nil {
						deleted[id] = true
					}
				}

				switch {
				case removes && !errors.Is(err, actions.ErrLastAdmin):
					t.Fatalf("step %d %s of the last admin: err = %v, want ErrLastAdmin", step, op, err)
				case !removes && err != nil:
					t.Fatalf("step %d %s: unexpected error %v", step, op, err)
				}

				if n := len(r.activeAdmins()); n < 1 {
					t.Fatalf("step %d %s: no active admin left", step, op)
				}
			}
		})
	}
}

// Two operations that would each remove the last remaining admin run in
// goroutines. The loser must see the winner's change and fail with ErrLastAdmin.
//
// Limitation: tests run inside one never-committed transaction on one
// connection (see testing.md, "Refreshing the database"), so the goroutines'
// queries take turns and each action, running as a savepoint, holds the
// connection until it ends. This verifies the check-then-write logic under
// concurrent callers, but not PostgreSQL row-lock contention between separate
// connections; FOR UPDATE in lockActiveAdmins is what covers that in production.
func TestConcurrentOperationsKeepOneActiveAdmin(t *testing.T) {
	type op struct {
		name string
		run  func(r *auditRun, ctx context.Context, target models.User) error
	}

	demote := op{"demote", func(r *auditRun, ctx context.Context, u models.User) error {
		return actions.UpdateUser(ctx, &u, actions.UserChanges{Name: u.Name, Email: u.Email, Role: models.RoleTechnician})
	}}
	deactivate := op{"deactivate", func(r *auditRun, ctx context.Context, u models.User) error {
		return actions.SetUserActive(ctx, &u, false)
	}}
	remove := op{"delete", func(r *auditRun, ctx context.Context, u models.User) error {
		return actions.DeleteUser(ctx, &u)
	}}

	ops := []op{demote, deactivate, remove}
	for _, a := range ops {
		for _, b := range ops {
			t.Run(a.name+" vs "+b.name, func(t *testing.T) {
				r := newAuditRun(t)
				r.demoteActor()

				first := r.client.Create(factories.User.State(factories.AsAdmin))
				second := r.client.Create(factories.User.State(factories.AsAdmin))

				var wg sync.WaitGroup
				errs := make([]error, 2)
				wg.Go(func() { errs[0] = a.run(r, db.Concurrent(r.ctx), first) })
				wg.Go(func() { errs[1] = b.run(r, db.Concurrent(r.ctx), second) })
				wg.Wait()

				succeeded := 0
				for _, err := range errs {
					switch {
					case err == nil:
						succeeded++
					case !errors.Is(err, actions.ErrLastAdmin):
						t.Fatalf("unexpected error %v", err)
					}
				}
				if succeeded != 1 {
					t.Fatalf("expected exactly one success, got %d (errors: %v)", succeeded, errs)
				}
				if n := len(r.activeAdmins()); n != 1 {
					t.Fatalf("active admins = %d, want 1", n)
				}
			})
		}
	}
}
