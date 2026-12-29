package maintenancegeneration

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

// Run is the authenticated Vercel Cron entry point for due PM schedules.
func Run(r *web.Request) *web.Response {
	secret := services.From(r).CronSecret
	if secret == "" {
		return web.Abort(http.StatusServiceUnavailable)
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	result, err := actions.GeneratePreventiveWorkOrders(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{
		"generated":   result.Generated,
		"deactivated": result.Deactivated,
		"failed":      result.Failed,
	})
}
