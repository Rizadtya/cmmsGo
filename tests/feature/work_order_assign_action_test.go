package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestAssignWorkOrderMovesOpenTicketToAssigned(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	wo := client.Create(factories.WorkOrder)
	ctx := client.ActingAs(&admin).Context()

	if err := actions.AssignWorkOrder(ctx, &wo, tech.ID, models.StatusOpen); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[models.WorkOrder](ctx, wo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != models.StatusAssigned || stored.AssignedTo == nil || *stored.AssignedTo != tech.ID {
		t.Errorf("stored = status %s assigned_to %v, want assigned to %d", stored.Status, stored.AssignedTo, tech.ID)
	}

	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionAssigned) {
		t.Fatalf("logs = %+v, want one assigned", logs)
	}
	changes := logs[0].Changes.V
	if len(changes) != 2 ||
		changes["assigned_to"].Old != nil || changes["assigned_to"].New != float64(tech.ID) ||
		changes["status"].Old != "open" || changes["status"].New != "assigned" {
		t.Errorf("changes = %+v, want assigned_to {nil %d} and status {open assigned}", changes, tech.ID)
	}
	if logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Errorf("log user_id = %v, want %d", logs[0].UserID, admin.ID)
	}

	broadcasts.AssertBroadcastedTimes[events.WorkOrderAssigned](1)
	broadcasts.AssertBroadcasted(func(e events.WorkOrderAssigned, _ broadcasttest.Broadcast) bool {
		return e.AssigneeID == tech.ID && e.PreviousAssigneeID == nil && e.Status == models.StatusAssigned
	})
}

func TestReassignWorkOrderKeepsStatusAndStartedAt(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	first := client.Create(factories.User.State(factories.AsTechnician))
	second := client.Create(factories.User.State(factories.AsTechnician))
	wo := client.Create(factories.WorkOrder.State(factories.InStatus(models.StatusInProgress), factories.AssignedTo(first)))
	ctx := client.ActingAs(&admin).Context()
	startedAt := *wo.StartedAt

	if err := actions.AssignWorkOrder(ctx, &wo, second.ID, models.StatusInProgress); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[models.WorkOrder](ctx, wo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != models.StatusInProgress || *stored.AssignedTo != second.ID ||
		stored.StartedAt == nil || !stored.StartedAt.Equal(startedAt) {
		t.Errorf("stored = %+v, want in_progress, assigned to %d, started_at %v", stored, second.ID, startedAt)
	}

	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 1 {
		t.Fatalf("logs = %d, want 1", len(logs))
	}
	changes := logs[0].Changes.V
	if len(changes) != 1 || changes["assigned_to"].Old != float64(first.ID) || changes["assigned_to"].New != float64(second.ID) {
		t.Errorf("changes = %+v, want only assigned_to {%d %d}", changes, first.ID, second.ID)
	}

	broadcasts.AssertBroadcasted(func(e events.WorkOrderAssigned, _ broadcasttest.Broadcast) bool {
		return e.AssigneeID == second.ID && e.PreviousAssigneeID != nil && *e.PreviousAssigneeID == first.ID
	})
}

func TestAssignWorkOrderRejectionUnderLockLogsOnceAndChangesNothing(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	tech := client.Create(factories.User.State(factories.AsTechnician))
	inactive := client.Create(factories.User.State(factories.AsTechnician, factories.Inactive))
	open := client.Create(factories.WorkOrder)
	assigned := client.Create(factories.WorkOrder.State(factories.AssignedTo(tech)))
	done := client.Create(factories.WorkOrderIn(models.StatusCompleted))

	cases := []struct {
		name     string
		actor    models.User
		wo       models.WorkOrder
		target   int64
		expected models.WorkOrderStatus
		reason   models.RejectReason
		to       models.WorkOrderStatus
	}{
		{"terminal", admin, done, tech.ID, models.StatusCompleted, models.ReasonTerminalStatus, models.StatusCompleted},
		{"stale", admin, open, tech.ID, models.StatusAssigned, models.ReasonStaleStatus, models.StatusAssigned},
		{"role", requester, open, tech.ID, models.StatusOpen, models.ReasonRoleNotAllowed, models.StatusAssigned},
		{"inactive", admin, open, inactive.ID, models.StatusOpen, models.ReasonTechnicianInvalid, models.StatusAssigned},
		{"missing", admin, open, 999_999_999, models.StatusOpen, models.ReasonTechnicianInvalid, models.StatusAssigned},
		{"not technician", admin, open, requester.ID, models.StatusOpen, models.ReasonTechnicianInvalid, models.StatusAssigned},
		{"same", admin, assigned, tech.ID, models.StatusAssigned, models.ReasonSameTechnician, models.StatusAssigned},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := client.ActingAs(&c.actor).Context()
			before := len(workOrderLogs(t, ctx, c.wo.ID))
			wo := c.wo

			err := actions.AssignWorkOrder(ctx, &wo, c.target, c.expected)
			var rej *actions.RejectedError
			if !errors.As(err, &rej) || !rej.Logged || rej.Reason != c.reason {
				t.Fatalf("err = %v, want logged RejectedError %s", err, c.reason)
			}

			stored, err := model.Find[models.WorkOrder](ctx, c.wo.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != c.wo.Status || !sameAssignee(stored.AssignedTo, c.wo.AssignedTo) {
				t.Errorf("stored = status %s assigned_to %v, want unchanged", stored.Status, stored.AssignedTo)
			}

			logs := workOrderLogs(t, ctx, c.wo.ID)
			if len(logs) != before+1 {
				t.Fatalf("logs = %d, want %d", len(logs), before+1)
			}
			entry := logs[len(logs)-1]
			if entry.Action != string(actions.ActionRejectedTransition) || entry.UserID == nil || *entry.UserID != c.actor.ID {
				t.Errorf("entry = %+v, want rejected_transition by %d", entry, c.actor.ID)
			}
			ch := entry.Changes.V
			if ch["operation"].New != "assign" || ch["reason"].New != string(c.reason) ||
				ch["status"].Old != string(c.wo.Status) || ch["status"].New != string(c.to) ||
				ch["assigned_to"].New != float64(c.target) {
				t.Errorf("changes = %+v", ch)
			}
		})
	}
	broadcasts.AssertNothingBroadcasted()
}

func sameAssignee(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
