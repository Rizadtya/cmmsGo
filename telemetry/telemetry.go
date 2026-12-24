package telemetry

import (
	"go.laravel.com/tracing"
	"go.laravel.com/web"

	"app/models"
)

// UserSpan wraps an authenticated request in a cmms.request span so queries
// and activity.record spans become its children. The span carries only the
// user's ID and role, never email or name.
type UserSpan struct{}

func (UserSpan) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	ctx, span := tracing.Start(r, "cmms.request",
		"user.id", user.ID,
		"user.role", string(user.Role),
	)
	if span == nil {
		return next(r)
	}
	defer span.End()

	return next(r.WithContext(ctx))
}
