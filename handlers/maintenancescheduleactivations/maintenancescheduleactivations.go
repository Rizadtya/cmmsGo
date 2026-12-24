package maintenancescheduleactivations

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

func Store(r *web.Request) *web.Response {
	return change(r, true, "Jadwal PM diaktifkan.")
}

func Destroy(r *web.Request) *web.Response {
	return change(r, false, "Jadwal PM dinonaktifkan.")
}

func change(r *web.Request, active bool, success string) *web.Response {
	schedule, err := model.FromRoute[models.MaintenanceSchedule](r, "maintenance_schedule")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewMaintenanceSchedule(&schedule)); err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageMaintenanceSchedules()); err != nil {
		return web.Fail(err)
	}

	if err := actions.SetScheduleActive(r, &schedule, active); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, success)
	return web.RedirectRoute("maintenance-schedules.show", "maintenance_schedule", &schedule)
}
