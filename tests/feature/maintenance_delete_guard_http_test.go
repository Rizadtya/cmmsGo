package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

const (
	assetHasSchedules    = "Aset memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu."
	locationHasSchedules = "Lokasi memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu."
)

func TestMaintenanceDeleteGuardHTTPAssetWithScheduleShowsToast(t *testing.T) {
	client, _ := locAdminClient(t)
	asset := client.Create(factories.Asset)
	schedule := client.Create(factories.MaintenanceSchedule.State(factories.ScheduleWithAsset(asset)))

	client.Delete(astPath(asset.ID)).AssertRedirect("/assets").
		AssertFlash("toast", locToast("error", assetHasSchedules))

	client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
	client.AssertDatabaseHas("maintenance_schedules", db.Values{"id": schedule.ID})
	client.AssertDatabaseMissing("activity_logs", db.Values{"entity_type": "asset", "action": "deleted"})
}

func TestMaintenanceDeleteGuardHTTPLocationWithScheduleShowsToast(t *testing.T) {
	client, _ := locAdminClient(t)
	schedule := client.Create(factories.MaintenanceSchedule)

	client.Delete(locPath(schedule.LocationID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("error", locationHasSchedules))

	client.AssertDatabaseHas("locations", db.Values{"id": schedule.LocationID})
	client.AssertDatabaseHas("maintenance_schedules", db.Values{"id": schedule.ID})
	client.AssertDatabaseMissing("activity_logs", db.Values{"entity_type": "location", "action": "deleted"})
}

func TestMaintenanceDeleteGuardHTTPUserReferencedBySchedulesShowsActivityToast(t *testing.T) {
	assigned := func(user models.User) func(*factory.Faker, *models.MaintenanceSchedule) {
		return factories.ScheduleAssignedTo(user)
	}
	createdBy := func(user models.User) func(*factory.Faker, *models.MaintenanceSchedule) {
		return func(_ *factory.Faker, s *models.MaintenanceSchedule) { s.CreatedBy = user.ID }
	}
	cases := map[string]func(models.User) func(*factory.Faker, *models.MaintenanceSchedule){
		"assignee":   assigned,
		"created_by": createdBy,
	}
	for name, state := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := locAdminClient(t)
			target := client.Create(factories.User)
			client.Create(factories.MaintenanceSchedule.State(state(target)))

			client.Delete(fmt.Sprintf("/users/%d", target.ID)).AssertRedirect("/users").
				AssertFlash("toast", usersToast("error", usersHasHistory))

			client.AssertDatabaseHas("users", db.Values{"id": target.ID})
		})
	}
}

func TestUserDeleteGuardHTTPWorkOrderReferencesShowActivityToast(t *testing.T) {
	cases := map[string]func(*factory.Faker, *models.WorkOrder, models.User){
		"requester": func(_ *factory.Faker, wo *models.WorkOrder, user models.User) { wo.RequesterID = user.ID },
		"assignee": func(_ *factory.Faker, wo *models.WorkOrder, user models.User) {
			wo.AssignedTo = &user.ID
			wo.Status = models.StatusAssigned
		},
	}
	for name, reference := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := locAdminClient(t)
			target := client.Create(factories.User.State(factories.AsTechnician))
			client.Create(factories.WorkOrder.State(func(fake *factory.Faker, wo *models.WorkOrder) {
				reference(fake, wo, target)
			}))

			client.Delete(fmt.Sprintf("/users/%d", target.ID)).AssertRedirect("/users").
				AssertFlash("toast", usersToast("error", usersHasHistory))
			client.AssertDatabaseHas("users", db.Values{"id": target.ID})
		})
	}
}

func TestMaintenanceDeleteGuardHTTPWorkOrderToastComesBeforeSchedule(t *testing.T) {
	client, _ := locAdminClient(t)
	asset := client.Create(factories.Asset)
	client.Create(factories.MaintenanceSchedule.State(factories.ScheduleWithAsset(asset)))
	client.Create(factories.WorkOrder.State(factories.WithAsset(asset)))

	client.Delete(astPath(asset.ID)).AssertRedirect("/assets").
		AssertFlash("toast", locToast("error", assetHasWorkOrders))
	client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
}

func TestMaintenanceDeleteGuardHTTPUnreferencedAssetAndLocationAreDeleted(t *testing.T) {
	client, _ := locAdminClient(t)
	asset := client.Create(factories.Asset)
	client.Create(factories.MaintenanceSchedule)

	client.Delete(astPath(asset.ID)).AssertRedirect("/assets").
		AssertFlash("toast", locToast("success", "Aset berhasil dihapus."))
	client.AssertDatabaseMissing("assets", db.Values{"id": asset.ID})

	client.Delete(locPath(asset.LocationID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("success", "Lokasi berhasil dihapus."))
	client.AssertDatabaseMissing("locations", db.Values{"id": asset.LocationID})
}
