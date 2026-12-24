package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkOrderScheduleLink(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	scheduleTech := client.Create(factories.User.State(factories.AsTechnician))

	schedule := client.Create(factories.MaintenanceSchedule.State(factories.ScheduleAssignedTo(scheduleTech)))
	fromSchedule := func(_ *factory.Faker, w *models.WorkOrder) {
		w.RequesterID = requester.ID
		w.MaintenanceScheduleID = &schedule.ID
		w.ScheduledFor = &date.Date{Year: 2026, Month: 1, Day: 5}
	}

	// The technician on the work order is not the schedule's technician.
	wo := client.Create(factories.WorkOrderIn(models.StatusAssigned).State(factories.AssignedTo(tech), fromSchedule))
	// The schedule's technician is also the work order's technician.
	own := client.Create(factories.WorkOrderIn(models.StatusAssigned).State(
		factories.AssignedTo(scheduleTech),
		func(_ *factory.Faker, w *models.WorkOrder) {
			fromSchedule(nil, w)
			w.ScheduledFor = &date.Date{Year: 2026, Month: 1, Day: 12}
		},
	))
	plain := client.Create(factories.WorkOrder)

	res := inertiaVisit(client, &admin, woPath(wo.ID)).
		AssertProp("work_order.schedule.id", schedule.ID).
		AssertProp("work_order.schedule.title", schedule.Title)
	if strings.Contains(res.Body, "maintenance_schedule_id") || strings.Contains(res.Body, "scheduled_for") {
		t.Fatalf("detail leaks raw schedule columns: %s", res.Body)
	}

	inertiaVisit(client, &scheduleTech, woPath(own.ID)).
		AssertProp("work_order.schedule.id", schedule.ID).
		AssertProp("work_order.schedule.title", schedule.Title)

	for name, user := range map[string]models.User{"technician": tech, "requester": requester} {
		res := inertiaVisit(client, &user, woPath(wo.ID))
		if got := res.Prop[any]("work_order.schedule"); got != nil {
			t.Fatalf("%s sees schedule %v, want null", name, got)
		}
		if strings.Contains(res.Body, schedule.Title) || strings.Contains(res.Body, "maintenance_schedule_id") || strings.Contains(res.Body, "scheduled_for") {
			t.Fatalf("%s response leaks schedule data: %s", name, res.Body)
		}
	}

	if got := inertiaVisit(client, &admin, woPath(plain.ID)).Prop[any]("work_order.schedule"); got != nil {
		t.Fatalf("work order without schedule has schedule %v, want null", got)
	}
}
