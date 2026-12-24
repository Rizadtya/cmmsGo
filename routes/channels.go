package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Callback errors with status 401, 403, or 404 (a non-numeric ID or a missing
// work order) are answered with 403 by the framework, so a missing work order
// looks the same as one the user cannot see.
func Channels(channel *routing.Channels) {
	channel.Private("work-orders", func(r *web.Request, _ *models.User) (bool, error) {
		return auth.Can(r, policies.ListenAllWorkOrders())
	})
	channel.Private("users.{user}.work-orders", func(r *web.Request, _ *models.User) (bool, error) {
		id, err := r.PathInt("user")
		if err != nil {
			return false, nil
		}
		return auth.Can(r, policies.ListenOwnWorkOrders(id))
	})
	channel.Private("work-orders.{work_order}", func(r *web.Request, _ *models.User) (bool, error) {
		wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
		if err != nil {
			return false, err
		}
		return auth.Can(r, policies.ListenWorkOrder(&wo))
	})
}
