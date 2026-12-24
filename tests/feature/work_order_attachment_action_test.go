package feature_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func storedPhotos(n int, prefix string) []actions.StoredFile {
	files := make([]actions.StoredFile, n)
	for i := range files {
		name := fmt.Sprintf("%s-%d.jpg", prefix, i)
		files[i] = actions.StoredFile{Path: "work-orders/tmp/" + name, OriginalName: name, Mime: "image/jpeg", SizeBytes: 1024}
	}
	return files
}

func assertAttachmentRef(t *testing.T, ref any, want models.WorkOrderAttachment) {
	t.Helper()
	m, ok := ref.(map[string]any)
	if !ok || len(m) != 2 || m["id"] != float64(want.ID) || m["kind"] != string(want.Kind) {
		t.Errorf("attachment ref = %#v, want {id: %d, kind: %s}", ref, want.ID, want.Kind)
	}
}

func TestAddAttachmentsLogsOneEntryPerFile(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	wo := client.Create(factories.WorkOrderIn(models.StatusInProgress))
	tech, err := model.Find[models.User](client.Context(), *wo.AssignedTo)
	if err != nil {
		t.Fatal(err)
	}
	ctx := client.ActingAs(&tech).Context()

	if err := actions.AddAttachments(ctx, &wo, models.AttachmentCompletion, storedPhotos(2, "done")); err != nil {
		t.Fatal(err)
	}

	atts, err := model.Query[models.WorkOrderAttachment]().WhereEq("work_order_id", wo.ID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(atts) != 2 {
		t.Fatalf("attachments = %d, want 2", len(atts))
	}
	logs := workOrderLogs(t, ctx, wo.ID)
	if len(logs) != 2 {
		t.Fatalf("logs = %d, want 2", len(logs))
	}
	for i, log := range logs {
		if atts[i].Kind != models.AttachmentCompletion || atts[i].UploadedBy != tech.ID {
			t.Errorf("attachment %+v: want completion uploaded by %d", atts[i], tech.ID)
		}
		if log.Action != string(actions.ActionAttachmentAdded) || log.UserID == nil || *log.UserID != tech.ID {
			t.Errorf("log %+v: want attachment_added by %d", log, tech.ID)
		}
		c, ok := log.Changes.V["attachment"]
		if len(log.Changes.V) != 1 || !ok || c.Old != nil {
			t.Errorf("changes = %+v, want only attachment {old: null}", log.Changes.V)
		}
		assertAttachmentRef(t, c.New, atts[i])
	}
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)
}

func TestAddAttachmentsRejectsMoreThanFivePerKind(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	wo := client.Create(factories.WorkOrder)
	ctx := client.ActingAs(&admin).Context()

	if err := actions.AddAttachments(ctx, &wo, models.AttachmentProblem, storedPhotos(4, "p")); err != nil {
		t.Fatal(err)
	}
	before := len(workOrderLogs(t, ctx, wo.ID))

	err := actions.AddAttachments(ctx, &wo, models.AttachmentProblem, storedPhotos(2, "extra"))
	if !errors.Is(err, actions.ErrTooManyAttachments) {
		t.Fatalf("err = %v, want ErrTooManyAttachments", err)
	}
	n, err := model.Query[models.WorkOrderAttachment]().WhereEq("work_order_id", wo.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Errorf("attachments after rejection = %d, want 4", n)
	}
	if after := len(workOrderLogs(t, ctx, wo.ID)); after != before {
		t.Errorf("rejected upload wrote %d logs", after-before)
	}

	// The limit is per kind: completion photos still fit.
	if err := actions.AddAttachments(ctx, &wo, models.AttachmentCompletion, storedPhotos(5, "c")); err != nil {
		t.Fatalf("completion upload: %v", err)
	}
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](2)
}

func TestRemoveAttachmentDeletesRowAndLogs(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	wo := client.Create(factories.WorkOrder)
	ctx := client.ActingAs(&admin).Context()

	if err := actions.AddAttachments(ctx, &wo, models.AttachmentProblem, storedPhotos(1, "p")); err != nil {
		t.Fatal(err)
	}
	att, err := model.Query[models.WorkOrderAttachment]().WhereEq("work_order_id", wo.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	broadcasts := broadcasttest.New(client)
	other := client.Create(factories.WorkOrder)
	if err := actions.RemoveAttachment(ctx, &other, &att); err == nil {
		t.Fatal("removing an attachment through another work order succeeded")
	}
	broadcasts.AssertNothingBroadcasted()

	if err := actions.RemoveAttachment(ctx, &wo, &att); err != nil {
		t.Fatal(err)
	}

	if n, _ := model.Query[models.WorkOrderAttachment]().WhereEq("id", att.ID).Count(ctx); n != 0 {
		t.Errorf("attachment row still present")
	}
	logs := workOrderLogs(t, ctx, wo.ID)
	last := logs[len(logs)-1]
	if last.Action != string(actions.ActionAttachmentRemoved) || last.UserID == nil || *last.UserID != admin.ID {
		t.Fatalf("last log = %+v, want attachment_removed by %d", last, admin.ID)
	}
	c := last.Changes.V["attachment"]
	if len(last.Changes.V) != 1 || c.New != nil {
		t.Errorf("changes = %+v, want only attachment {new: null}", last.Changes.V)
	}
	assertAttachmentRef(t, c.Old, att)
	broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)
}
