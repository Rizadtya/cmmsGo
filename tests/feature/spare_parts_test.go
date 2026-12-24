package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type partsWorld struct {
	client    *laraveltest.Client
	admin     models.User
	requester models.User
	tech      models.User
	otherTech models.User
	working   models.WorkOrder // in progress, assigned to tech
	assigned  models.WorkOrder // assigned to tech, not started
	done      models.WorkOrder // completed
	part      models.SparePart // stock 10
}

func newPartsWorld(t *testing.T) *partsWorld {
	t.Helper()
	client := tests.New(t)
	w := &partsWorld{client: client}
	w.admin = client.Create(factories.User.State(factories.AsAdmin))
	w.requester = client.Create(factories.User.State(factories.AsRequester))
	w.tech = client.Create(factories.User.State(factories.AsTechnician))
	w.otherTech = client.Create(factories.User.State(factories.AsTechnician))
	ownedBy := func(_ *factory.Faker, wo *models.WorkOrder) { wo.RequesterID = w.requester.ID }
	w.working = client.Create(factories.WorkOrderIn(models.StatusInProgress).State(factories.AssignedTo(w.tech), ownedBy))
	w.assigned = client.Create(factories.WorkOrderIn(models.StatusAssigned).State(factories.AssignedTo(w.tech), ownedBy))
	w.done = client.Create(factories.WorkOrderIn(models.StatusCompleted).State(factories.AssignedTo(w.tech), ownedBy))
	w.part = client.Create(factories.SparePart, func(p *models.SparePart) { p.Stock, p.MinStock = 10, 2 })
	return w
}

func partUsePath(woID int64) string { return fmt.Sprintf("/work-orders/%d/spare-parts", woID) }

func partUseForm(partID int64, quantity int) url.Values {
	return url.Values{"spare_part_id": {strconv.FormatInt(partID, 10)}, "quantity": {strconv.Itoa(quantity)}}
}

func partStock(t *testing.T, client *laraveltest.Client, id int64) int {
	t.Helper()
	p, err := model.Query[models.SparePart]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func partUsages(t *testing.T, client *laraveltest.Client, woID int64) []models.WorkOrderSparePart {
	t.Helper()
	rows, err := model.Query[models.WorkOrderSparePart]().WhereEq("work_order_id", woID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func partLogs(t *testing.T, client *laraveltest.Client, entity string, id int64) []models.ActivityLog {
	t.Helper()
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("entity_type", entity).WhereEq("entity_id", id).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return logs
}

func TestSparePartUsageReducesStockAndLogs(t *testing.T) {
	w := newPartsWorld(t)

	inertiaAs(w.client, &w.tech).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 4)).
		AssertRedirect(woPath(w.working.ID)).
		AssertFlash("toast", locToast("success", "Pemakaian suku cadang dicatat."))

	if got := partStock(t, w.client, w.part.ID); got != 6 {
		t.Fatalf("stock = %d, want 6", got)
	}
	usages := partUsages(t, w.client, w.working.ID)
	if len(usages) != 1 || usages[0].Quantity != 4 || usages[0].UsedBy != w.tech.ID || usages[0].SparePartID != w.part.ID {
		t.Fatalf("usages = %+v", usages)
	}

	woLogs := partLogs(t, w.client, "work_order", w.working.ID)
	if len(woLogs) != 1 || woLogs[0].Action != "part_used" || woLogs[0].UserID == nil || *woLogs[0].UserID != w.tech.ID {
		t.Fatalf("work order logs = %+v", woLogs)
	}
	stockLogs := partLogs(t, w.client, "spare_part", w.part.ID)
	if len(stockLogs) != 1 || stockLogs[0].Action != "stock_adjusted" {
		t.Fatalf("stock logs = %+v", stockLogs)
	}
	change := stockLogs[0].Changes.V["stock"]
	if fmt.Sprint(change.Old) != "10" || fmt.Sprint(change.New) != "6" {
		t.Errorf("stock change = %+v, want 10 -> 6", change)
	}
}

func TestSparePartUsageCannotExceedStock(t *testing.T) {
	w := newPartsWorld(t)
	client := inertiaAs(w.client, &w.tech)

	client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 11)).
		AssertInvalidMessage("quantity", "Stok tidak mencukupi.")
	if got := partStock(t, w.client, w.part.ID); got != 10 {
		t.Fatalf("stock = %d, want 10 after a rejected request", got)
	}
	if len(partUsages(t, w.client, w.working.ID)) != 0 {
		t.Fatal("rejected request stored a usage row")
	}
	if len(partLogs(t, w.client, "work_order", w.working.ID)) != 0 || len(partLogs(t, w.client, "spare_part", w.part.ID)) != 0 {
		t.Fatal("rejected request wrote activity logs")
	}

	// Exactly the remaining stock is allowed, then nothing is left.
	client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 10)).AssertRedirect(woPath(w.working.ID))
	if got := partStock(t, w.client, w.part.ID); got != 0 {
		t.Fatalf("stock = %d, want 0", got)
	}
	client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 1)).AssertInvalidMessage("quantity", "Stok tidak mencukupi.")
	if got := partStock(t, w.client, w.part.ID); got != 0 {
		t.Fatalf("stock = %d, want 0 (never negative)", got)
	}
}

func TestSparePartUsageValidation(t *testing.T) {
	w := newPartsWorld(t)
	client := inertiaAs(w.client, &w.tech)

	client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 0)).AssertInvalid("quantity")
	client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, -3)).AssertInvalid("quantity")
	client.Post(partUsePath(w.working.ID), partUseForm(999999, 1)).AssertInvalid("spare_part_id")
	client.Post(partUsePath(w.working.ID), url.Values{}).AssertInvalid("spare_part_id")

	if got := partStock(t, w.client, w.part.ID); got != 10 {
		t.Fatalf("stock = %d, want 10", got)
	}
	if len(partUsages(t, w.client, w.working.ID)) != 0 {
		t.Fatal("invalid requests stored usage rows")
	}
}

func TestSparePartUsageAccess(t *testing.T) {
	w := newPartsWorld(t)

	cases := []struct {
		name   string
		user   *models.User
		wo     models.WorkOrder
		status int
	}{
		{"requester owner", &w.requester, w.working, 403},
		{"other technician", &w.otherTech, w.working, 404},
		{"technician before start", &w.tech, w.assigned, 403},
		{"technician after completion", &w.tech, w.done, 403},
		{"admin after completion", &w.admin, w.done, 403},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := inertiaAs(w.client, tc.user).Post(partUsePath(tc.wo.ID), partUseForm(w.part.ID, 1))
			if tc.status == 404 {
				res.AssertNotFound()
			} else {
				res.AssertForbidden()
			}
			if got := partStock(t, w.client, w.part.ID); got != 10 {
				t.Errorf("stock = %d, want 10", got)
			}
			if len(partUsages(t, w.client, tc.wo.ID)) != 0 {
				t.Error("usage row was stored")
			}
		})
	}

	t.Run("admin can record on any in-progress work order", func(t *testing.T) {
		inertiaAs(w.client, &w.admin).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 2)).
			AssertRedirect(woPath(w.working.ID))
		if got := partStock(t, w.client, w.part.ID); got != 8 {
			t.Errorf("stock = %d, want 8", got)
		}
	})

	t.Run("guest", func(t *testing.T) {
		w.client.Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 1)).AssertRedirect("/login")
	})
}

func TestSparePartReturnRestoresStock(t *testing.T) {
	w := newPartsWorld(t)
	inertiaAs(w.client, &w.tech).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 3)).AssertRedirect(woPath(w.working.ID))
	usage := partUsages(t, w.client, w.working.ID)[0]
	del := fmt.Sprintf("%s/%d", partUsePath(w.working.ID), usage.ID)

	t.Run("other technician cannot see the work order", func(t *testing.T) {
		inertiaAs(w.client, &w.otherTech).Delete(del).AssertNotFound()
	})
	t.Run("requester cannot remove", func(t *testing.T) {
		inertiaAs(w.client, &w.requester).Delete(del).AssertForbidden()
	})
	t.Run("usage of another work order is not found", func(t *testing.T) {
		inertiaAs(w.client, &w.admin).Delete(fmt.Sprintf("%s/%d", partUsePath(w.assigned.ID), usage.ID)).AssertNotFound()
	})
	if got := partStock(t, w.client, w.part.ID); got != 7 {
		t.Fatalf("stock = %d, want 7 after rejected removals", got)
	}

	inertiaAs(w.client, &w.tech).Delete(del).
		AssertRedirect(woPath(w.working.ID)).
		AssertFlash("toast", locToast("success", "Pemakaian dibatalkan dan stok dikembalikan."))
	if got := partStock(t, w.client, w.part.ID); got != 10 {
		t.Fatalf("stock = %d, want 10 after return", got)
	}
	if len(partUsages(t, w.client, w.working.ID)) != 0 {
		t.Fatal("usage row still exists")
	}
	logs := partLogs(t, w.client, "work_order", w.working.ID)
	if len(logs) != 2 || logs[1].Action != "part_returned" {
		t.Fatalf("logs = %+v, want part_used then part_returned", logs)
	}
}

func TestSparePartTechnicianCannotRemoveAnotherUsersEntry(t *testing.T) {
	w := newPartsWorld(t)
	inertiaAs(w.client, &w.admin).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 2)).AssertRedirect(woPath(w.working.ID))
	usage := partUsages(t, w.client, w.working.ID)[0]

	inertiaAs(w.client, &w.tech).Delete(fmt.Sprintf("%s/%d", partUsePath(w.working.ID), usage.ID)).AssertForbidden()
	if got := partStock(t, w.client, w.part.ID); got != 8 {
		t.Fatalf("stock = %d, want 8", got)
	}
	if len(partUsages(t, w.client, w.working.ID)) != 1 {
		t.Fatal("technician removed an admin's entry")
	}
}

func TestSparePartUsageLockedAfterWorkOrderEnds(t *testing.T) {
	w := newPartsWorld(t)
	inertiaAs(w.client, &w.tech).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 2)).AssertRedirect(woPath(w.working.ID))
	usage := partUsages(t, w.client, w.working.ID)[0]

	// The work order finishes after the usage was recorded.
	if _, err := db.Table("work_orders").Where("id", "=", w.working.ID).Update(w.client.Context(), db.Values{
		"status": "completed", "completed_at": usage.CreatedAt, "resolution_notes": "selesai",
	}); err != nil {
		t.Fatal(err)
	}

	inertiaAs(w.client, &w.admin).Delete(fmt.Sprintf("%s/%d", partUsePath(w.working.ID), usage.ID)).AssertForbidden()
	if got := partStock(t, w.client, w.part.ID); got != 8 {
		t.Fatalf("stock = %d, want 8", got)
	}
}

func TestSparePartConcurrentUsageNeverOversells(t *testing.T) {
	w := newPartsWorld(t)
	second := w.client.Create(factories.WorkOrderIn(models.StatusInProgress).State(factories.AssignedTo(w.tech)))
	orders := []models.WorkOrder{w.working, second}

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inertiaAs(w.client, &w.tech).Post(partUsePath(orders[i%2].ID), partUseForm(w.part.ID, 3))
		}()
	}
	wg.Wait()

	stock := partStock(t, w.client, w.part.ID)
	if stock < 0 {
		t.Fatalf("stock = %d, must never be negative", stock)
	}
	used := 0
	for _, wo := range orders {
		for _, u := range partUsages(t, w.client, wo.ID) {
			used += u.Quantity
		}
	}
	if used+stock != 10 {
		t.Fatalf("used %d + stock %d != 10, stock and usage rows disagree", used, stock)
	}
}

func TestSparePartCatalogAccess(t *testing.T) {
	w := newPartsWorld(t)
	form := url.Values{"part_number": {"sp-new-1"}, "name": {"Baut M8"}, "unit": {"pcs"}, "stock": {"5"}, "min_stock": {"1"}}

	t.Run("admin creates with uppercase number and an audit entry", func(t *testing.T) {
		inertiaAs(w.client, &w.admin).Post("/spare-parts", form).
			AssertRedirect("/spare-parts").
			AssertFlash("toast", locToast("success", "Suku cadang berhasil dibuat."))
		w.client.AssertDatabaseHas("spare_parts", db.Values{"part_number": "SP-NEW-1", "stock": 5})
		created, err := model.Query[models.SparePart]().WhereEq("part_number", "SP-NEW-1").First(w.client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if logs := partLogs(t, w.client, "spare_part", created.ID); len(logs) != 1 || logs[0].Action != "created" {
			t.Fatalf("logs = %+v", logs)
		}
	})

	t.Run("duplicate part number is rejected", func(t *testing.T) {
		inertiaAs(w.client, &w.admin).Post("/spare-parts", form).AssertInvalid("part_number")
	})

	t.Run("negative stock is rejected", func(t *testing.T) {
		bad := url.Values{"part_number": {"SP-NEG"}, "name": {"x"}, "unit": {"pcs"}, "stock": {"-1"}, "min_stock": {"0"}}
		inertiaAs(w.client, &w.admin).Post("/spare-parts", bad).AssertInvalid("stock")
	})

	t.Run("technician can list but not manage", func(t *testing.T) {
		client := inertiaAs(w.client, &w.tech)
		client.Get("/spare-parts").AssertOK()
		client.Get("/spare-parts/create").AssertForbidden()
		client.Post("/spare-parts", url.Values{"part_number": {"SP-T"}, "name": {"x"}, "unit": {"pcs"}}).AssertForbidden()
		client.Get(fmt.Sprintf("/spare-parts/%d/edit", w.part.ID)).AssertForbidden()
		client.Delete(fmt.Sprintf("/spare-parts/%d", w.part.ID)).AssertForbidden()
		client.Post(fmt.Sprintf("/spare-parts/%d/stock", w.part.ID), url.Values{"change": {"5"}}).AssertForbidden()
	})

	t.Run("requester has no access", func(t *testing.T) {
		client := inertiaAs(w.client, &w.requester)
		client.Get("/spare-parts").AssertForbidden()
		client.Post(fmt.Sprintf("/spare-parts/%d/stock", w.part.ID), url.Values{"change": {"5"}}).AssertForbidden()
	})

	if got := partStock(t, w.client, w.part.ID); got != 10 {
		t.Fatalf("stock = %d, want 10 after forbidden requests", got)
	}
}

func TestSparePartStockAdjustment(t *testing.T) {
	w := newPartsWorld(t)
	path := fmt.Sprintf("/spare-parts/%d/stock", w.part.ID)
	client := inertiaAs(w.client, &w.admin)

	client.Post(path, url.Values{"change": {"5"}}).AssertRedirect(fmt.Sprintf("/spare-parts/%d/edit", w.part.ID))
	if got := partStock(t, w.client, w.part.ID); got != 15 {
		t.Fatalf("stock = %d, want 15", got)
	}
	client.Post(path, url.Values{"change": {"-15"}}).AssertRedirect(fmt.Sprintf("/spare-parts/%d/edit", w.part.ID))
	if got := partStock(t, w.client, w.part.ID); got != 0 {
		t.Fatalf("stock = %d, want 0", got)
	}

	client.Post(path, url.Values{"change": {"-1"}}).AssertInvalidMessage("change", "Stok tidak boleh kurang dari nol.")
	client.Post(path, url.Values{"change": {"0"}}).AssertInvalidMessage("change", "Perubahan stok tidak boleh nol.")
	if got := partStock(t, w.client, w.part.ID); got != 0 {
		t.Fatalf("stock = %d, want 0", got)
	}

	logs := partLogs(t, w.client, "spare_part", w.part.ID)
	if len(logs) != 2 {
		t.Fatalf("logs = %d, want one per applied adjustment", len(logs))
	}
	for _, l := range logs {
		if l.Action != "stock_adjusted" || l.UserID == nil || *l.UserID != w.admin.ID {
			t.Errorf("log = %+v", l)
		}
	}
}

func TestSparePartUpdateKeepsStockAndDeleteGuard(t *testing.T) {
	w := newPartsWorld(t)
	client := inertiaAs(w.client, &w.admin)

	update := url.Values{
		"part_number": {w.part.PartNumber}, "name": {"Nama Baru"}, "unit": {"pcs"},
		"stock": {"999"}, "min_stock": {"4"},
	}
	client.Put(fmt.Sprintf("/spare-parts/%d", w.part.ID), update).AssertRedirect("/spare-parts")
	stored, err := model.Query[models.SparePart]().WhereEq("id", w.part.ID).First(w.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Nama Baru" || stored.MinStock != 4 || stored.Stock != 10 {
		t.Fatalf("stored = %+v, want name/min updated and stock untouched at 10", stored)
	}

	inertiaAs(w.client, &w.tech).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 1)).AssertRedirect(woPath(w.working.ID))
	client.Delete(fmt.Sprintf("/spare-parts/%d", w.part.ID)).
		AssertRedirect("/spare-parts").
		AssertFlash("toast", locToast("error", "Suku cadang sudah dipakai pada work order dan tidak dapat dihapus."))
	w.client.AssertDatabaseHas("spare_parts", db.Values{"id": w.part.ID})

	unused := w.client.Create(factories.SparePart)
	client.Delete(fmt.Sprintf("/spare-parts/%d", unused.ID)).
		AssertRedirect("/spare-parts").
		AssertFlash("toast", locToast("success", "Suku cadang berhasil dihapus."))
	w.client.AssertDatabaseMissing("spare_parts", db.Values{"id": unused.ID})
}

func TestWorkOrderShowSparePartsVisibleOnlyToStaff(t *testing.T) {
	w := newPartsWorld(t)
	inertiaAs(w.client, &w.tech).Post(partUsePath(w.working.ID), partUseForm(w.part.ID, 1)).AssertRedirect(woPath(w.working.ID))

	body := func(user *models.User) string {
		res := inertiaAs(w.client, user).Get(woPath(w.working.ID))
		res.AssertOK()
		return res.Body
	}
	if got := body(&w.requester); strings.Contains(got, `"spare_parts"`) || strings.Contains(got, `"part_options"`) {
		t.Error("requester received spare part data")
	}
	if got := body(&w.tech); !strings.Contains(got, `"spare_parts"`) {
		t.Error("assigned technician did not receive spare part data")
	}
}
