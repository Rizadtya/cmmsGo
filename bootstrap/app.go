package bootstrap

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/workorders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/policies"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/navigationcounts"
	"app/telemetry"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Vercel terminates TLS before forwarding requests to this server.
			// Trust only the forwarded client address and original scheme; the
			// regular Host header remains authoritative for generated URLs.
			m.TrustedProxies = []string{"*"}
			m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(telemetry.UserSpan{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	if port := env.Int("PORT"); port > 0 {
		cfg.Server.Port = port
	}
}

type SharedUser struct {
	ID    int64       `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
	Role  models.Role `json:"role"`
}

func share(r *web.Request) (inertia.Props, error) {
	// A failed permission lookup hides every menu instead of failing the page.
	can, err := policies.For(r)
	if err != nil {
		slog.ErrorContext(r, "permission lookup failed", "error", err)
		can = policies.Permissions{}
	}

	props := inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": nil,
		"auth.can":  can,
	}
	if current := models.CurrentUser(r); current != nil {
		user := *current
		props["auth.user"] = SharedUser{ID: user.ID, Name: user.Name, Email: user.Email, Role: user.Role}
		props["navigation_counts"] = inertia.Defer(func(ctx context.Context) (navigationcounts.Counts, error) {
			today := date.TodayIn(ctx, workorders.WIB)
			return navigationcounts.Load(ctx, &user, can, today)
		}, "navigation").Rescue()
	}

	return props, nil
}
