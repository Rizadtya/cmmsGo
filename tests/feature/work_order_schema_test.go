package feature_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var woSchemaPathSeq atomic.Int64

func woSchemaRequireFailure(t *testing.T, err error, want db.Failure) {
	t.Helper()
	requireRejected(t, err)
	if got := db.FailureOf(err); got != want {
		t.Errorf("expected failure %v, got %v (%v)", want, got, err)
	}
}

func woSchemaCreate(client *laraveltest.Client, f *factory.Factory[models.WorkOrder], override func(*models.WorkOrder)) error {
	var overrides []func(*models.WorkOrder)
	if override != nil {
		overrides = append(overrides, override)
	}
	return rejected(client, func(ctx context.Context) error {
		_, err := f.Create(ctx, overrides...)
		return err
	})
}

func woSchemaUpdate(client *laraveltest.Client, id int64, set string, args ...any) error {
	return rejected(client, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "UPDATE work_orders SET "+set+" WHERE id = ?", append(args, id)...)
		return err
	})
}

func woSchemaAttachment(workOrderID, uploaderID int64, override db.Values) db.Values {
	values := db.Values{
		"work_order_id": workOrderID,
		"kind":          string(models.AttachmentProblem),
		"path":          fmt.Sprintf("work-orders/%d/%d.jpg", workOrderID, woSchemaPathSeq.Add(1)),
		"original_name": "foto.jpg",
		"mime":          "image/jpeg",
		"size_bytes":    1024,
		"uploaded_by":   uploaderID,
	}
	for k, v := range override {
		values[k] = v
	}
	return values
}

func woSchemaInsertAttachment(client *laraveltest.Client, values db.Values) error {
	return rejected(client, func(ctx context.Context) error {
		return db.Table("work_order_attachments").Insert(ctx, values)
	})
}

func woSchemaInsertCounter(client *laraveltest.Client, period string, lastNumber int) error {
	return rejected(client, func(ctx context.Context) error {
		return db.Table("work_order_counters").Insert(ctx, db.Values{"period": period, "last_number": lastNumber})
	})
}

func TestWorkOrderSchemaFillsDefaults(t *testing.T) {
	client := tests.New(t)
	location := client.Create(factories.Location)
	requester := client.Create(factories.User.State(factories.AsRequester))

	cases := map[string]struct {
		given db.Values
		want  db.Values
	}{
		"all omitted": {
			given: db.Values{},
			want:  db.Values{"priority": "medium", "type": "corrective", "status": "open"},
		},
		"priority omitted": {
			given: db.Values{"type": "inspection", "status": "cancelled", "cancelled_at": time.Now()},
			want:  db.Values{"priority": "medium", "type": "inspection", "status": "cancelled"},
		},
		"type omitted": {
			given: db.Values{"priority": "urgent", "status": "open"},
			want:  db.Values{"priority": "urgent", "type": "corrective", "status": "open"},
		},
		"status omitted": {
			given: db.Values{"priority": "low", "type": "preventive"},
			want:  db.Values{"priority": "low", "type": "preventive", "status": "open"},
		},
	}
	n := 0
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			n++
			ticket := fmt.Sprintf("WO-209902-%04d", n)
			values := db.Values{
				"ticket_number": ticket,
				"title":         "AC bocor",
				"description":   "Air menetes dari unit indoor.",
				"location_id":   location.ID,
				"requester_id":  requester.ID,
				"created_at":    time.Now(),
				"updated_at":    time.Now(),
			}
			for k, v := range tc.given {
				values[k] = v
			}
			if err := db.Table("work_orders").Insert(client.Context(), values); err != nil {
				t.Fatal(err)
			}
			want := db.Values{"ticket_number": ticket}
			for k, v := range tc.want {
				want[k] = v
			}
			client.AssertDatabaseHas("work_orders", want)
		})
	}
}

func TestWorkOrderSchemaRejectsDuplicateTicketNumber(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.WorkOrder)

	err := woSchemaCreate(client, factories.WorkOrder, func(w *models.WorkOrder) { w.TicketNumber = existing.TicketNumber })

	woSchemaRequireFailure(t, err, db.UniqueViolation)
	client.AssertDatabaseCount("work_orders", 1)
}

func TestWorkOrderSchemaRejectsDuplicateCounterPeriod(t *testing.T) {
	client := tests.New(t)
	if err := woSchemaInsertCounter(client, "209903", 1); err != nil {
		t.Fatal(err)
	}

	woSchemaRequireFailure(t, woSchemaInsertCounter(client, "209903", 2), db.UniqueViolation)
	client.AssertDatabaseCount("work_order_counters", 1)
}

func TestWorkOrderSchemaRejectsDuplicateAttachmentPath(t *testing.T) {
	client := tests.New(t)
	wo := client.Create(factories.WorkOrder)
	first := woSchemaAttachment(wo.ID, wo.RequesterID, nil)
	if err := woSchemaInsertAttachment(client, first); err != nil {
		t.Fatal(err)
	}

	err := woSchemaInsertAttachment(client, woSchemaAttachment(wo.ID, wo.RequesterID, db.Values{"path": first["path"]}))

	woSchemaRequireFailure(t, err, db.UniqueViolation)
	client.AssertDatabaseCount("work_order_attachments", 1)
}

func TestWorkOrderSchemaRestrictsDeletingReferencedRows(t *testing.T) {
	client := tests.New(t)
	asset := client.Create(factories.Asset)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	wo := client.Create(factories.WorkOrderIn(models.StatusAssigned).State(factories.WithAsset(asset)).State(factories.AssignedTo(tech)))

	withAttachment := client.Create(factories.WorkOrder)
	uploader := client.Create(factories.User.State(factories.AsAdmin))
	if err := woSchemaInsertAttachment(client, woSchemaAttachment(withAttachment.ID, uploader.ID, nil)); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		table string
		id    int64
		child string
		ref   db.Values
	}{
		{"work_orders.asset_id", "assets", asset.ID, "work_orders", db.Values{"id": wo.ID, "asset_id": asset.ID}},
		{"work_orders.location_id", "locations", wo.LocationID, "work_orders", db.Values{"id": wo.ID, "location_id": wo.LocationID}},
		{"work_orders.requester_id", "users", wo.RequesterID, "work_orders", db.Values{"id": wo.ID, "requester_id": wo.RequesterID}},
		{"work_orders.assigned_to", "users", tech.ID, "work_orders", db.Values{"id": wo.ID, "assigned_to": tech.ID}},
		{"work_order_attachments.work_order_id", "work_orders", withAttachment.ID, "work_order_attachments", db.Values{"work_order_id": withAttachment.ID}},
		{"work_order_attachments.uploaded_by", "users", uploader.ID, "work_order_attachments", db.Values{"uploaded_by": uploader.ID}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := rejected(client, func(ctx context.Context) error {
				_, err := db.Exec(ctx, "DELETE FROM "+tc.table+" WHERE id = ?", tc.id)
				return err
			})
			woSchemaRequireFailure(t, err, db.ForeignKeyViolation)
			client.AssertDatabaseHas(tc.table, db.Values{"id": tc.id})
			client.AssertDatabaseHas(tc.child, tc.ref)
		})
	}
}

func TestWorkOrderSchemaChecksTicketFormat(t *testing.T) {
	client := tests.New(t)

	for _, ticket := range []string{"", "WO-2099-0001", "WO-209901-001", "wo-209901-0001", "XWO-209901-0001", "WO-209901-0001x", "WO-20990A-0001", "WO209901-0001"} {
		t.Run("rejects "+ticket, func(t *testing.T) {
			err := woSchemaCreate(client, factories.WorkOrder, func(w *models.WorkOrder) { w.TicketNumber = ticket })
			woSchemaRequireFailure(t, err, db.CheckViolation)
		})
	}
	t.Run("rejects null", func(t *testing.T) {
		wo := client.Create(factories.WorkOrder)
		requireRejected(t, woSchemaUpdate(client, wo.ID, "ticket_number = NULL"))
	})
	for _, ticket := range []string{"WO-209904-0001", "WO-209904-9999", "WO-209904-10000", "WO-209904-123456"} {
		t.Run("accepts "+ticket, func(t *testing.T) {
			client.Create(factories.WorkOrder, func(w *models.WorkOrder) { w.TicketNumber = ticket })
			client.AssertDatabaseHas("work_orders", db.Values{"ticket_number": ticket})
		})
	}
}

func TestWorkOrderSchemaChecksAssignee(t *testing.T) {
	client := tests.New(t)
	tech := client.Create(factories.User.State(factories.AsTechnician))

	t.Run("rejects open with a technician", func(t *testing.T) {
		err := woSchemaCreate(client, factories.WorkOrder, func(w *models.WorkOrder) { w.AssignedTo = &tech.ID })
		woSchemaRequireFailure(t, err, db.CheckViolation)
	})
	for _, status := range []models.WorkOrderStatus{models.StatusAssigned, models.StatusInProgress, models.StatusOnHold, models.StatusCompleted} {
		t.Run("rejects "+string(status)+" without a technician", func(t *testing.T) {
			err := woSchemaCreate(client, factories.WorkOrder.State(factories.InStatus(status)), nil)
			woSchemaRequireFailure(t, err, db.CheckViolation)
		})
		t.Run("accepts "+string(status)+" with a technician", func(t *testing.T) {
			wo := client.Create(factories.WorkOrderIn(status))
			client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "status": string(status)})
		})
	}
	t.Run("accepts cancelled without a technician", func(t *testing.T) {
		wo := client.Create(factories.WorkOrderIn(models.StatusCancelled))
		client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "status": "cancelled", "assigned_to": nil})
	})
	t.Run("accepts cancelled with a technician", func(t *testing.T) {
		wo := client.Create(factories.WorkOrderIn(models.StatusCancelled).State(factories.AssignedTo(tech)))
		client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "status": "cancelled", "assigned_to": tech.ID})
	})
}

func TestWorkOrderSchemaRequiresStartedAt(t *testing.T) {
	client := tests.New(t)

	for _, status := range []models.WorkOrderStatus{models.StatusInProgress, models.StatusOnHold, models.StatusCompleted} {
		t.Run(string(status), func(t *testing.T) {
			err := woSchemaCreate(client, factories.WorkOrderIn(status), func(w *models.WorkOrder) { w.StartedAt = nil })
			woSchemaRequireFailure(t, err, db.CheckViolation)
		})
	}
	t.Run("accepts assigned without started_at", func(t *testing.T) {
		wo := client.Create(factories.WorkOrderIn(models.StatusAssigned))
		client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "started_at": nil})
	})
}

func TestWorkOrderSchemaChecksCompletionAndCancellation(t *testing.T) {
	client := tests.New(t)
	now := time.Now()
	blank, spaces := "", "   "

	cases := []struct {
		name     string
		status   models.WorkOrderStatus
		override func(*models.WorkOrder)
	}{
		{"completed without completed_at", models.StatusCompleted, func(w *models.WorkOrder) { w.CompletedAt = nil }},
		{"in_progress with completed_at", models.StatusInProgress, func(w *models.WorkOrder) { w.CompletedAt = &now }},
		{"completed without resolution notes", models.StatusCompleted, func(w *models.WorkOrder) { w.ResolutionNotes = nil }},
		{"completed with empty resolution notes", models.StatusCompleted, func(w *models.WorkOrder) { w.ResolutionNotes = &blank }},
		{"completed with blank resolution notes", models.StatusCompleted, func(w *models.WorkOrder) { w.ResolutionNotes = &spaces }},
		{"cancelled without cancelled_at", models.StatusCancelled, func(w *models.WorkOrder) { w.CancelledAt = nil }},
		{"open with cancelled_at", models.StatusOpen, func(w *models.WorkOrder) { w.CancelledAt = &now }},
		{"completed with cancelled_at", models.StatusCompleted, func(w *models.WorkOrder) { w.CancelledAt = &now }},
	}
	for _, tc := range cases {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			woSchemaRequireFailure(t, woSchemaCreate(client, factories.WorkOrderIn(tc.status), tc.override), db.CheckViolation)
		})
	}
}

func TestWorkOrderSchemaChecksTimeOrder(t *testing.T) {
	client := tests.New(t)

	t.Run("rejects completed_at before started_at", func(t *testing.T) {
		err := woSchemaCreate(client, factories.WorkOrderIn(models.StatusCompleted), func(w *models.WorkOrder) {
			w.CompletedAt = new(w.StartedAt.Add(-time.Second))
		})
		woSchemaRequireFailure(t, err, db.CheckViolation)
	})
	t.Run("accepts completed_at equal to started_at", func(t *testing.T) {
		wo := client.Create(factories.WorkOrderIn(models.StatusCompleted), func(w *models.WorkOrder) {
			w.CompletedAt = new(*w.StartedAt)
		})
		count, err := db.SelectOne[int64](client.Context(),
			"SELECT count(*) FROM work_orders WHERE id = ? AND completed_at = started_at", wo.ID)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("expected completed_at to equal started_at, got %d matching rows", count)
		}
	})
}

func TestWorkOrderSchemaChecksAssetStatusColumns(t *testing.T) {
	client := tests.New(t)
	asset := client.Create(factories.Asset)
	withAsset := factories.WorkOrderIn(models.StatusAssigned).State(factories.WithAsset(asset))
	before, applied := models.AssetOperational, models.AssetDown

	t.Run("rejects before without applied", func(t *testing.T) {
		err := woSchemaCreate(client, withAsset, func(w *models.WorkOrder) { w.AssetStatusBefore = &before })
		woSchemaRequireFailure(t, err, db.CheckViolation)
	})
	t.Run("rejects applied without before", func(t *testing.T) {
		err := woSchemaCreate(client, withAsset, func(w *models.WorkOrder) { w.AssetStatusApplied = &applied })
		woSchemaRequireFailure(t, err, db.CheckViolation)
	})
	t.Run("rejects applied without an asset", func(t *testing.T) {
		err := woSchemaCreate(client, factories.WorkOrderIn(models.StatusAssigned), func(w *models.WorkOrder) {
			w.AssetStatusBefore, w.AssetStatusApplied = &before, &applied
		})
		woSchemaRequireFailure(t, err, db.CheckViolation)
	})
	t.Run("accepts both null", func(t *testing.T) {
		wo := client.Create(withAsset)
		client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "asset_status_before": nil, "asset_status_applied": nil})
	})

	wo := client.Create(withAsset)
	for _, b := range []string{"operational", "maintenance", "down"} {
		for _, a := range []string{"maintenance", "down"} {
			t.Run("accepts "+b+" → "+a, func(t *testing.T) {
				if err := woSchemaUpdate(client, wo.ID, "asset_status_before = ?, asset_status_applied = ?", b, a); err != nil {
					t.Fatal(err)
				}
				client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "asset_status_before": b, "asset_status_applied": a})
			})
		}
	}
	for _, tc := range []struct{ before, applied string }{
		{"retired", "down"},
		{"broken", "down"},
		{"operational", "operational"},
		{"operational", "retired"},
		{"operational", "broken"},
	} {
		t.Run("rejects "+tc.before+" → "+tc.applied, func(t *testing.T) {
			requireRejected(t, woSchemaUpdate(client, wo.ID, "asset_status_before = ?, asset_status_applied = ?", tc.before, tc.applied))
		})
	}
}

func TestWorkOrderSchemaRejectsValuesOutsideEnums(t *testing.T) {
	client := tests.New(t)
	wo := client.Create(factories.WorkOrder)

	for _, column := range []string{"priority", "type", "status"} {
		t.Run(column+" outside list", func(t *testing.T) {
			requireRejected(t, woSchemaUpdate(client, wo.ID, column+" = ?", "critical"))
		})
		t.Run(column+" null", func(t *testing.T) {
			requireRejected(t, woSchemaUpdate(client, wo.ID, column+" = NULL"))
		})
	}
	for _, p := range models.Priorities {
		t.Run("accepts priority "+string(p), func(t *testing.T) {
			if err := woSchemaUpdate(client, wo.ID, "priority = ?", string(p)); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, ty := range models.WorkOrderTypes {
		t.Run("accepts type "+string(ty), func(t *testing.T) {
			if err := woSchemaUpdate(client, wo.ID, "type = ?", string(ty)); err != nil {
				t.Fatal(err)
			}
		})
	}
	client.AssertDatabaseHas("work_orders", db.Values{"id": wo.ID, "status": "open"})
}

func TestWorkOrderSchemaChecksCounters(t *testing.T) {
	client := tests.New(t)

	for _, period := range []string{"20991", "2099010", "20990A", "2099-1", ""} {
		t.Run("rejects period "+period, func(t *testing.T) {
			requireRejected(t, woSchemaInsertCounter(client, period, 0))
		})
	}
	t.Run("rejects negative last_number", func(t *testing.T) {
		woSchemaRequireFailure(t, woSchemaInsertCounter(client, "209905", -1), db.CheckViolation)
	})
	t.Run("accepts six digits and zero", func(t *testing.T) {
		if err := woSchemaInsertCounter(client, "209905", 0); err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseHas("work_order_counters", db.Values{"period": "209905", "last_number": 0})
	})
	client.AssertDatabaseCount("work_order_counters", 1)
}

func TestWorkOrderSchemaChecksAttachments(t *testing.T) {
	client := tests.New(t)
	wo := client.Create(factories.WorkOrder)

	for _, size := range []int{0, -1, 2097153} {
		t.Run(fmt.Sprintf("rejects size %d", size), func(t *testing.T) {
			err := woSchemaInsertAttachment(client, woSchemaAttachment(wo.ID, wo.RequesterID, db.Values{"size_bytes": size}))
			woSchemaRequireFailure(t, err, db.CheckViolation)
		})
	}
	for _, kind := range []string{"other", "", "Problem"} {
		t.Run("rejects kind "+kind, func(t *testing.T) {
			requireRejected(t, woSchemaInsertAttachment(client, woSchemaAttachment(wo.ID, wo.RequesterID, db.Values{"kind": kind})))
		})
	}
	client.AssertDatabaseCount("work_order_attachments", 0)

	for _, tc := range []struct {
		size int
		kind models.AttachmentKind
	}{{1, models.AttachmentProblem}, {2097152, models.AttachmentCompletion}} {
		t.Run(fmt.Sprintf("accepts size %d", tc.size), func(t *testing.T) {
			values := woSchemaAttachment(wo.ID, wo.RequesterID, db.Values{"size_bytes": tc.size, "kind": string(tc.kind)})
			if err := woSchemaInsertAttachment(client, values); err != nil {
				t.Fatal(err)
			}
			client.AssertDatabaseHas("work_order_attachments", db.Values{"path": values["path"], "size_bytes": tc.size})
		})
	}
}
