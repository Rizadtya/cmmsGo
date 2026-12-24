package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func workOrderLogs(t *testing.T, ctx context.Context, id int64) []models.ActivityLog {
	t.Helper()

	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", string(actions.EntityWorkOrder)).WhereEq("entity_id", id).
		OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func TestCreateWorkOrderStoresOpenTicketWithProblemPhotos(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	requester := client.Create(factories.User.State(factories.AsRequester))
	location := client.Create(factories.Location)
	ctx := client.ActingAs(&requester).Context()

	var wo models.WorkOrder
	err := actions.CreateWorkOrder(ctx, &wo, actions.WorkOrderInput{
		Title: "Pompa bocor", Description: "Air menetes dari seal.",
		LocationID: location.ID, Priority: models.PriorityHigh, Type: models.TypeCorrective,
	}, []actions.StoredFile{
		{Path: "work-orders/tmp/a.jpg", OriginalName: "a.jpg", Mime: "image/jpeg", SizeBytes: 1024},
		{Path: "work-orders/tmp/b.png", OriginalName: "b.png", Mime: "image/png", SizeBytes: 2048},
	})
	if err != nil {
		t.Fatal(err)
	}

	jakarta, _ := time.LoadLocation("Asia/Jakarta")
	want := fmt.Sprintf("WO-%s-0001", time.Now().In(jakarta).Format("200601"))
	if wo.TicketNumber != want {
		t.Errorf("ticket_number = %q, want %q", wo.TicketNumber, want)
	}
	if wo.Status != models.StatusOpen || wo.RequesterID != requester.ID || wo.AssignedTo != nil ||
		wo.StartedAt != nil || wo.CompletedAt != nil || wo.CancelledAt != nil || wo.ResolutionNotes != nil {
		t.Errorf("unexpected workflow columns on new work order: %+v", wo)
	}

	attachments, err := model.Query[models.WorkOrderAttachment]().WhereEq("work_order_id", wo.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(attachments) != 2 {
		t.Fatalf("attachments = %d, want 2", len(attachments))
	}
	for _, a := range attachments {
		if a.Kind != models.AttachmentProblem || a.UploadedBy != requester.ID {
			t.Errorf("attachment %+v: want kind problem uploaded by %d", a, requester.ID)
		}
	}

	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionCreated) {
		t.Fatalf("logs = %+v, want one created", logs)
	}
	changes := logs[0].Changes.V
	if c := changes["attachments"]; c.Old != float64(0) || c.New != float64(2) {
		t.Errorf("attachments change = %+v, want {0 2}", c)
	}
	if c := changes["ticket_number"]; c.Old != nil || c.New != want {
		t.Errorf("ticket_number change = %+v", c)
	}
	if _, ok := changes["description"]; ok {
		t.Error("created log contains description")
	}
	if logs[0].UserID == nil || *logs[0].UserID != requester.ID {
		t.Errorf("log user_id = %v, want %d", logs[0].UserID, requester.ID)
	}

	broadcasts.AssertBroadcastedTimes[events.WorkOrderCreated](1)
}

func TestCreateWorkOrderWithoutPhotosHasNoAttachmentsChange(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	location := client.Create(factories.Location)
	ctx := client.ActingAs(&admin).Context()

	var first, second models.WorkOrder
	in := actions.WorkOrderInput{
		Title: "Lampu mati", Description: "Lorong lantai 2.",
		LocationID: location.ID, Priority: models.PriorityLow, Type: models.TypeInspection,
	}
	if err := actions.CreateWorkOrder(ctx, &first, in, nil); err != nil {
		t.Fatal(err)
	}
	if err := actions.CreateWorkOrder(ctx, &second, in, nil); err != nil {
		t.Fatal(err)
	}

	if second.TicketNumber[len(second.TicketNumber)-4:] != "0002" {
		t.Errorf("second ticket = %q, want sequence 0002", second.TicketNumber)
	}
	logs := workOrderLogs(t, ctx, first.ID)
	if len(logs) != 1 {
		t.Fatalf("logs = %d, want 1", len(logs))
	}
	if _, ok := logs[0].Changes.V["attachments"]; ok {
		t.Error("created log without photos contains attachments")
	}
}

func TestUpdateWorkOrderLogsOnlyChangedPlanningFields(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	wo := client.Create(factories.WorkOrder)
	ctx := client.ActingAs(&admin).Context()
	ticket := wo.TicketNumber

	unchanged := actions.WorkOrderUpdate{Priority: wo.Priority, DueDate: wo.DueDate, ExpectedStatus: wo.Status}
	if err := actions.UpdateWorkOrder(ctx, &wo, unchanged); err != nil {
		t.Fatal(err)
	}
	if n := len(workOrderLogs(t, ctx, wo.ID)); n != 0 {
		t.Fatalf("unchanged update wrote %d logs", n)
	}
	broadcasts.AssertNothingBroadcasted()

	due := mustDate(t, "2099-12-31")
	if err := actions.UpdateWorkOrder(ctx, &wo, actions.WorkOrderUpdate{
		Priority: models.PriorityUrgent, DueDate: due, ExpectedStatus: models.StatusOpen,
	}); err != nil {
		t.Fatal(err)
	}
	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionUpdated) {
		t.Fatalf("logs = %+v, want one updated", logs)
	}
	changes := logs[0].Changes.V
	if len(changes) != 2 || changes["priority"].New != "urgent" || changes["due_date"].New != "2099-12-31" {
		t.Errorf("changes = %+v, want only priority and due_date", changes)
	}
	if wo.TicketNumber != ticket || wo.Priority != models.PriorityUrgent {
		t.Errorf("work order after update = %+v", wo)
	}
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)

	if err := actions.UpdateWorkOrder(ctx, &wo, actions.WorkOrderUpdate{
		Priority: models.PriorityUrgent, ExpectedStatus: models.StatusOpen,
	}); err != nil {
		t.Fatal(err)
	}
	logs = workOrderLogs(t, ctx, wo.ID)
	if c := logs[len(logs)-1].Changes.V["due_date"]; c.Old != "2099-12-31" || c.New != nil {
		t.Errorf("clearing due_date logged %+v", c)
	}
}

func TestUpdateWorkOrderPastDueDate(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := client.ActingAs(&admin).Context()
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	yesterday := date.TodayIn(ctx, jakarta).AddDays(-1)
	fresh := client.Create(factories.WorkOrder)
	overdue := client.Create(factories.WorkOrder.State(func(_ *factory.Faker, w *models.WorkOrder) {
		w.Priority, w.DueDate = models.PriorityMedium, new(yesterday)
	}))

	// A new past deadline is rejected.
	err = actions.UpdateWorkOrder(ctx, &fresh, actions.WorkOrderUpdate{
		Priority: fresh.Priority, DueDate: new(yesterday), ExpectedStatus: fresh.Status,
	})
	if !errors.Is(err, actions.ErrPastDueDate) {
		t.Fatalf("new past due date: err = %v, want ErrPastDueDate", err)
	}
	if n := len(workOrderLogs(t, ctx, fresh.ID)); n != 0 {
		t.Fatalf("rejected update wrote %d logs", n)
	}

	// The stored overdue deadline stays acceptable for a priority change.
	if err := actions.UpdateWorkOrder(ctx, &overdue, actions.WorkOrderUpdate{
		Priority: models.PriorityHigh, DueDate: new(yesterday), ExpectedStatus: overdue.Status,
	}); err != nil {
		t.Fatal(err)
	}
	logs := workOrderLogs(t, ctx, overdue.ID)
	if len(logs) != 1 || logs[0].Action != string(actions.ActionUpdated) {
		t.Fatalf("logs = %+v, want one updated", logs)
	}
	if changes := logs[0].Changes.V; len(changes) != 1 || changes["priority"].New != "high" {
		t.Errorf("changes = %+v, want only priority", changes)
	}
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)

	// Moving it to another past date is rejected.
	err = actions.UpdateWorkOrder(ctx, &overdue, actions.WorkOrderUpdate{
		Priority: models.PriorityHigh, DueDate: new(yesterday.AddDays(-1)), ExpectedStatus: overdue.Status,
	})
	if !errors.Is(err, actions.ErrPastDueDate) {
		t.Fatalf("other past due date: err = %v, want ErrPastDueDate", err)
	}
	if n := len(workOrderLogs(t, ctx, overdue.ID)); n != 1 {
		t.Fatalf("rejected update left %d logs, want 1", n)
	}
	stored, err := model.Find[models.WorkOrder](ctx, overdue.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.DueDate == nil || *stored.DueDate != yesterday {
		t.Errorf("stored due_date = %v, want %s", stored.DueDate, yesterday)
	}

	// Clearing the deadline is always accepted.
	if err := actions.UpdateWorkOrder(ctx, &overdue, actions.WorkOrderUpdate{
		Priority: models.PriorityHigh, ExpectedStatus: overdue.Status,
	}); err != nil {
		t.Fatal(err)
	}
	if overdue.DueDate != nil {
		t.Errorf("due_date = %v, want cleared", overdue.DueDate)
	}
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](2)
}

func TestUpdateWorkOrderRejectsStaleAndTerminalStatus(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	open := client.Create(factories.WorkOrder)
	done := client.Create(factories.WorkOrderIn(models.StatusCompleted))
	ctx := client.ActingAs(&admin).Context()

	cases := []struct {
		wo     models.WorkOrder
		expect models.WorkOrderStatus
		reason models.RejectReason
	}{
		{open, models.StatusAssigned, models.ReasonStaleStatus},
		{done, models.StatusCompleted, models.ReasonTerminalStatus},
	}
	for _, c := range cases {
		err := actions.UpdateWorkOrder(ctx, &c.wo, actions.WorkOrderUpdate{
			Priority: models.PriorityUrgent, ExpectedStatus: c.expect,
		})
		var rej *models.TransitionError
		if !errors.As(err, &rej) || rej.Reason != c.reason {
			t.Errorf("wo %d: err = %v, want %s", c.wo.ID, err, c.reason)
		}
		if n := len(workOrderLogs(t, ctx, c.wo.ID)); n != 0 {
			t.Errorf("wo %d: rejected update wrote %d logs", c.wo.ID, n)
		}
		stored, err := model.Find[models.WorkOrder](ctx, c.wo.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Priority == models.PriorityUrgent {
			t.Errorf("wo %d: rejected update changed priority", c.wo.ID)
		}
	}
	broadcasts.AssertNothingBroadcasted()
}
