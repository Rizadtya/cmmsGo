package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/assetphotos"
	"app/handlers/assets"
	"app/handlers/dashboard"
	"app/handlers/locations"
	"app/handlers/maintenancescheduleactivations"
	"app/handlers/maintenanceschedules"
	"app/handlers/passwords"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/spareparts"
	"app/handlers/sparepartstocks"
	"app/handlers/useractivations"
	"app/handlers/users"
	"app/handlers/workorderassetstatuses"
	"app/handlers/workorderassignments"
	"app/handlers/workorderattachments"
	"app/handlers/workorders"
	"app/handlers/workorderspareparts"
	"app/handlers/workordertransitions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		// Guests get the landing page; signed-in users go to the dashboard.
		route.View("/", "landing", nil).Name("home")
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/password", passwords.Edit).Name("password.edit")
		route.Put("/password", passwords.Update).Name("password.update")

		route.Resource("users", routing.Resource{
			Index: users.Index, Create: users.Create, Store: users.Store,
			Edit: users.Edit, Update: users.Update, Destroy: users.Destroy,
		})
		route.Resource("locations", routing.Resource{
			Index: locations.Index, Create: locations.Create, Store: locations.Store, Show: locations.Show,
			Edit: locations.Edit, Update: locations.Update, Destroy: locations.Destroy,
		})
		route.Resource("assets", routing.Resource{
			Index: assets.Index, Create: assets.Create, Store: assets.Store, Show: assets.Show,
			Edit: assets.Edit, Update: assets.Update, Destroy: assets.Destroy,
		})
		route.Get("/assets/{asset}/photo", assetphotos.Show).Name("assets.photo.show")
		route.Delete("/assets/{asset}/photo", assetphotos.Destroy).Name("assets.photo.destroy")
		route.Resource("work-orders", routing.Resource{
			Index: workorders.Index, Create: workorders.Create, Store: workorders.Store,
			Show: workorders.Show, Update: workorders.Update,
		})
		route.Post("/work-orders/{work_order}/assignment", workorderassignments.Store).Name("work-orders.assignment.store")
		route.Post("/work-orders/{work_order}/transitions", workordertransitions.Store).Name("work-orders.transitions.store")
		route.Post("/work-orders/{work_order}/asset-status", workorderassetstatuses.Store).Name("work-orders.asset-status.store")
		route.Post("/work-orders/{work_order}/attachments", workorderattachments.Store).
			Name("work-orders.attachments.store").Limits(web.Limits{Uploads: 12 << 20})
		route.Get("/work-orders/{work_order}/attachments/{attachment}", workorderattachments.Show).Name("work-orders.attachments.show")
		route.Delete("/work-orders/{work_order}/attachments/{attachment}", workorderattachments.Destroy).Name("work-orders.attachments.destroy")
		route.Resource("spare-parts", routing.Resource{
			Index: spareparts.Index, Create: spareparts.Create, Store: spareparts.Store,
			Edit: spareparts.Edit, Update: spareparts.Update, Destroy: spareparts.Destroy,
		})
		route.Post("/spare-parts/{spare_part}/stock", sparepartstocks.Store).Name("spare-parts.stock.store")
		route.Post("/work-orders/{work_order}/spare-parts", workorderspareparts.Store).Name("work-orders.spare-parts.store")
		route.Delete("/work-orders/{work_order}/spare-parts/{usage}", workorderspareparts.Destroy).Name("work-orders.spare-parts.destroy")
		route.Resource("maintenance-schedules", routing.Resource{
			Index: maintenanceschedules.Index, Create: maintenanceschedules.Create, Store: maintenanceschedules.Store,
			Show: maintenanceschedules.Show, Edit: maintenanceschedules.Edit,
			Update: maintenanceschedules.Update, Destroy: maintenanceschedules.Destroy,
		})
		route.Post("/maintenance-schedules/{maintenance_schedule}/activation", maintenancescheduleactivations.Store).Name("maintenance-schedules.activation.store")
		route.Delete("/maintenance-schedules/{maintenance_schedule}/activation", maintenancescheduleactivations.Destroy).Name("maintenance-schedules.activation.destroy")
		route.Get("/reports", reports.Index).Name("reports.index")
		route.Get("/reports/export", reports.Export).Name("reports.export")
		route.Post("/users/{user}/activation", useractivations.Store).Name("users.activation.store")
		route.Delete("/users/{user}/activation", useractivations.Destroy).Name("users.activation.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
