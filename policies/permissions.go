package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// Permissions only hides menus and buttons in the frontend; policies enforce access on the server.
type Permissions struct {
	ManageUsers      bool `json:"manage_users"`
	ManageLocations  bool `json:"manage_locations"`
	ManageAssets     bool `json:"manage_assets"`
	ViewAssetDetails bool `json:"view_asset_details"`
	ViewWorkOrders   bool `json:"view_work_orders"`
	CreateWorkOrders bool `json:"create_work_orders"`
	ManageWorkOrders bool `json:"manage_work_orders"`
	ViewSchedules    bool `json:"view_schedules"`
	ManageSchedules  bool `json:"manage_schedules"`
	ViewReports      bool `json:"view_reports"`
	ViewSpareParts   bool `json:"view_spare_parts"`
	ManageSpareParts bool `json:"manage_spare_parts"`
}

// For returns all-false permissions for guests.
func For(ctx context.Context) (Permissions, error) {
	var p Permissions

	checks := []struct {
		dst     *bool
		ability auth.Ability[models.User]
	}{
		{&p.ManageUsers, ViewAnyUser()},
		{&p.ManageLocations, CreateLocation()},
		{&p.ManageAssets, CreateAsset()},
		{&p.ViewAssetDetails, ViewAssetDetails(nil)},
		{&p.ViewWorkOrders, ViewAnyWorkOrder()},
		{&p.CreateWorkOrders, CreateWorkOrder()},
		{&p.ManageWorkOrders, ManageWorkOrders()},
		{&p.ViewSchedules, ViewAnyMaintenanceSchedule()},
		{&p.ManageSchedules, ManageMaintenanceSchedules()},
		{&p.ViewReports, ViewReports()},
		{&p.ViewSpareParts, ViewAnySparePart()},
		{&p.ManageSpareParts, CreateSparePart()},
	}

	for _, c := range checks {
		ok, err := auth.Can(ctx, c.ability)
		if err != nil {
			return Permissions{}, err
		}
		*c.dst = ok
	}

	return p, nil
}
