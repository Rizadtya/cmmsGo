package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	CronSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{CronSecret: env.String("CRON_SECRET", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
