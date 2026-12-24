package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

const (
	assetHasWorkOrders    = "Aset memiliki work order. Ubah status menjadi Tidak digunakan sebagai gantinya."
	locationHasWorkOrders = "Lokasi memiliki work order. Hapus atau pindahkan work order terkait terlebih dahulu."
)

func TestDeleteGuardHTTPAssetWithWorkOrderShowsToast(t *testing.T) {
	for _, status := range []models.WorkOrderStatus{models.StatusOpen, models.StatusCompleted, models.StatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			client, _ := locAdminClient(t)
			asset := client.Create(factories.Asset)
			wo := client.Create(factories.WorkOrderIn(status).State(factories.WithAsset(asset)))

			client.Delete(astPath(asset.ID)).AssertRedirect("/assets").
				AssertFlash("toast", locToast("error", assetHasWorkOrders))

			client.AssertDatabaseHas("assets", db.Values{"id": asset.ID})
			client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID})
			client.AssertDatabaseMissing("activity_logs", db.Values{"entity_type": "asset", "action": "deleted"})
		})
	}
}

func TestDeleteGuardHTTPLocationWithWorkOrderShowsToast(t *testing.T) {
	for _, status := range []models.WorkOrderStatus{models.StatusOpen, models.StatusCompleted, models.StatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			client, _ := locAdminClient(t)
			wo := client.Create(factories.WorkOrderIn(status))

			client.Delete(locPath(wo.LocationID)).AssertRedirect("/locations").
				AssertFlash("toast", locToast("error", locationHasWorkOrders))

			client.AssertDatabaseHas("locations", db.Values{"id": wo.LocationID})
			client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID})
			client.AssertDatabaseMissing("activity_logs", db.Values{"entity_type": "location", "action": "deleted"})
		})
	}
}

func TestDeleteGuardHTTPAssetAndLocationWithoutWorkOrdersAreDeleted(t *testing.T) {
	client, _ := locAdminClient(t)
	asset := client.Create(factories.Asset)
	client.Create(factories.WorkOrder)

	client.Delete(astPath(asset.ID)).AssertRedirect("/assets").
		AssertFlash("toast", locToast("success", "Aset berhasil dihapus."))
	client.AssertDatabaseMissing("assets", db.Values{"id": asset.ID})

	client.Delete(locPath(asset.LocationID)).AssertRedirect("/locations").
		AssertFlash("toast", locToast("success", "Lokasi berhasil dihapus."))
	client.AssertDatabaseMissing("locations", db.Values{"id": asset.LocationID})
}
