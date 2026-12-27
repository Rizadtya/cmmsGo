package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// assetWorkOrder creates a work order on asset reported by requester.
func assetWorkOrder(client *laraveltest.Client, asset models.Asset, requester models.User, title string, states ...func(*factory.Faker, *models.WorkOrder)) models.WorkOrder {
	return client.Create(factories.WorkOrder.State(factories.WithAsset(asset), func(_ *factory.Faker, w *models.WorkOrder) {
		w.RequesterID, w.Title = requester.ID, title
	}).State(states...))
}

func TestAssetPageListsOnlyTheWorkOrdersTheUserMayList(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	reporter := client.Create(factories.User.State(factories.AsRequester))
	otherReporter := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	idleTech := client.Create(factories.User.State(factories.AsTechnician))
	asset := client.Create(factories.Asset)
	otherAsset := client.Create(factories.Asset)

	own := assetWorkOrder(client, asset, reporter, "Laporan saya")
	client.Travel(time.Minute)
	others := assetWorkOrder(client, asset, otherReporter, "Laporan orang lain")
	client.Travel(time.Minute)
	assigned := assetWorkOrder(client, asset, otherReporter, "Sedang dikerjakan",
		factories.InStatus(models.StatusInProgress), factories.AssignedTo(tech))
	elsewhere := assetWorkOrder(client, otherAsset, reporter, "Aset lain", factories.AssignedTo(tech))

	// Newest first, so the expected rows are listed from the last one created.
	cases := []struct {
		name string
		user models.User
		sees []models.WorkOrder
	}{
		{"admin", admin, []models.WorkOrder{assigned, others, own}},
		{"requester", reporter, []models.WorkOrder{own}},
		{"other requester", otherReporter, []models.WorkOrder{assigned, others}},
		{"assigned technician", tech, []models.WorkOrder{assigned}},
		{"technician without work", idleTech, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := inertiaVisit(client, &tc.user, astPath(asset.ID)).
				AssertInertia("Assets/Show").
				AssertProp("work_orders.total", len(tc.sees)).
				AssertPropMissing(fmt.Sprintf("work_orders.data.%d", len(tc.sees)))

			visible := map[int64]bool{}
			for i, wo := range tc.sees {
				visible[wo.ID] = true
				row := fmt.Sprintf("work_orders.data.%d.", i)
				res.AssertProp(row+"id", wo.ID).
					AssertProp(row+"ticket_number", wo.TicketNumber).
					AssertProp(row+"title", wo.Title).
					AssertProp(row+"status", string(wo.Status)).
					AssertPropMissing(row + "description").
					AssertPropMissing(row + "requester_id")
			}

			// Hidden work orders must not appear anywhere in the response.
			for _, wo := range []models.WorkOrder{own, others, assigned, elsewhere} {
				if visible[wo.ID] {
					continue
				}
				for _, secret := range []string{wo.TicketNumber, wo.Title} {
					if strings.Contains(res.Body, secret) {
						t.Errorf("response shows %q to %s", secret, tc.name)
					}
				}
			}
		})
	}
}

func TestAssetPageWorkOrdersArePaginatedWithinTheUsersScope(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	reporter := client.Create(factories.User.State(factories.AsRequester))
	otherReporter := client.Create(factories.User.State(factories.AsRequester))
	asset := client.Create(factories.Asset)

	for i := range 5 {
		assetWorkOrder(client, asset, otherReporter, fmt.Sprintf("Milik orang lain %d", i))
	}
	for i := range 12 {
		client.Travel(time.Minute)
		assetWorkOrder(client, asset, reporter, fmt.Sprintf("Laporan %02d", i))
	}

	inertiaVisit(client, &reporter, astPath(asset.ID)).
		AssertProp("work_orders.total", 12).
		AssertProp("work_orders.per_page", 10).
		AssertProp("work_orders.last_page", 2).
		AssertProp("work_orders.data.0.title", "Laporan 11").
		AssertProp("work_orders.data.9.title", "Laporan 02").
		AssertPropMissing("work_orders.data.10")
	inertiaVisit(client, &reporter, astPath(asset.ID)+"?page=2").
		AssertProp("work_orders.current_page", 2).
		AssertProp("work_orders.data.0.title", "Laporan 01").
		AssertProp("work_orders.data.1.title", "Laporan 00").
		AssertPropMissing("work_orders.data.2")
	// A page past the end shows the last one.
	inertiaVisit(client, &reporter, astPath(asset.ID)+"?page=99").
		AssertProp("work_orders.current_page", 2)

	inertiaVisit(client, &admin, astPath(asset.ID)).AssertProp("work_orders.total", 17)
}
