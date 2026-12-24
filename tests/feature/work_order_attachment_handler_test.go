package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

type attachmentWorld struct {
	client     *laraveltest.Client
	broadcasts *broadcasttest.Fake
	admin      models.User
	requester  models.User
	tech       models.User
	otherTech  models.User
	open       models.WorkOrder // owned by requester, not assigned
	working    models.WorkOrder // in progress, assigned to tech
	done       models.WorkOrder // completed
}

func newAttachmentWorld(t *testing.T) *attachmentWorld {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk("local"))
	w := &attachmentWorld{client: client, broadcasts: broadcasttest.New(client)}
	w.admin = client.Create(factories.User.State(factories.AsAdmin))
	w.requester = client.Create(factories.User.State(factories.AsRequester))
	w.tech = client.Create(factories.User.State(factories.AsTechnician))
	w.otherTech = client.Create(factories.User.State(factories.AsTechnician))
	ownedBy := func(_ *factory.Faker, wo *models.WorkOrder) { wo.RequesterID = w.requester.ID }
	w.open = client.Create(factories.WorkOrder.State(ownedBy))
	w.working = client.Create(factories.WorkOrderIn(models.StatusInProgress).State(factories.AssignedTo(w.tech), ownedBy))
	w.done = client.Create(factories.WorkOrderIn(models.StatusCompleted).State(factories.AssignedTo(w.tech), ownedBy))
	return w
}

func attPath(woID int64, suffix string) string {
	return fmt.Sprintf("/work-orders/%d/attachments%s", woID, suffix)
}

func attPhotos(t *testing.T, n int) []webtest.File {
	t.Helper()
	files := make([]webtest.File, n)
	for i := range files {
		files[i] = photoFile(t, "png", fmt.Sprintf("foto-%d.png", i), 0)
		files[i].Field = "photos"
	}
	return files
}

func attKind(kind string) url.Values { return url.Values{"kind": {kind}} }

// attFiles lists every file stored under the work order photo directory.
func attFiles(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()
	var files []string
	for path, err := range client.Disk("local").AllFiles(client.Context(), "work-orders") {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	return files
}

func attRows(t *testing.T, client *laraveltest.Client, woID int64) []models.WorkOrderAttachment {
	t.Helper()
	rows, err := model.Query[models.WorkOrderAttachment]().WhereEq("work_order_id", woID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// attSeed stores an attachment row together with its file on the fake disk.
func attSeed(t *testing.T, w *attachmentWorld, wo models.WorkOrder, kind models.AttachmentKind, uploader models.User) models.WorkOrderAttachment {
	t.Helper()
	path := fmt.Sprintf("work-orders/%d/seed-%d.png", wo.ID, len(attFiles(t, w.client))+1)
	if err := w.client.Disk("local").Put(w.client.Context(), path, photoFile(t, "png", "s.png", 0).Content); err != nil {
		t.Fatal(err)
	}
	att := models.WorkOrderAttachment{
		WorkOrderID: wo.ID, Kind: kind, Path: path, OriginalName: "seed.png",
		Mime: "image/png", SizeBytes: 100, UploadedBy: uploader.ID,
	}
	if err := model.Create(w.client.Context(), &att); err != nil {
		t.Fatal(err)
	}
	return att
}

func assertNoWrites(t *testing.T, w *attachmentWorld, wo models.WorkOrder, logsBefore, rowsBefore, filesBefore int) {
	t.Helper()
	if got := len(workOrderLogs(t, w.client.Context(), wo.ID)); got != logsBefore {
		t.Errorf("logs = %d, want %d", got, logsBefore)
	}
	if got := len(attRows(t, w.client, wo.ID)); got != rowsBefore {
		t.Errorf("attachment rows = %d, want %d", got, rowsBefore)
	}
	if got := len(attFiles(t, w.client)); got != filesBefore {
		t.Errorf("files on disk = %d, want %d", got, filesBefore)
	}
}

func TestWorkOrderAttachmentStore(t *testing.T) {
	t.Run("owner adds problem photos", func(t *testing.T) {
		w := newAttachmentWorld(t)
		inertiaAs(w.client, &w.requester).Upload(attPath(w.open.ID, ""), attKind("problem"), attPhotos(t, 2)...).
			AssertRedirect(woPath(w.open.ID)).
			AssertFlash("toast", locToast("success", "Foto ditambahkan."))

		rows := attRows(t, w.client, w.open.ID)
		if len(rows) != 2 {
			t.Fatalf("rows = %+v, want 2", rows)
		}
		files := attFiles(t, w.client)
		if len(files) != 2 {
			t.Fatalf("files = %v, want 2", files)
		}
		for _, row := range rows {
			if row.Kind != models.AttachmentProblem || row.UploadedBy != w.requester.ID || row.Mime != "image/png" {
				t.Errorf("row = %+v", row)
			}
			if !strings.HasPrefix(row.Path, fmt.Sprintf("work-orders/%d/", w.open.ID)) || strings.Contains(row.Path, "foto-") {
				t.Errorf("path = %q, want a random name under work-orders/%d/", row.Path, w.open.ID)
			}
			w.client.Disk("local").AssertExists(row.Path)
			w.client.ActingAs(&w.requester).Get(attPath(w.open.ID, fmt.Sprintf("/%d", row.ID))).
				AssertOK().AssertHeader("Content-Type", "image/png")
		}

		logs := workOrderLogs(t, w.client.Context(), w.open.ID)
		if len(logs) != 2 {
			t.Fatalf("logs = %+v, want one per file", logs)
		}
		for i, entry := range logs {
			if entry.Action != "attachment_added" || entry.UserID == nil || *entry.UserID != w.requester.ID {
				t.Errorf("entry = %+v", entry)
			}
			assertAttachmentRef(t, entry.Changes.V["attachment"].New, rows[i])
		}
		w.broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)
	})

	t.Run("assignee adds completion photo", func(t *testing.T) {
		w := newAttachmentWorld(t)
		inertiaAs(w.client, &w.tech).Upload(attPath(w.working.ID, ""), attKind("completion"), attPhotos(t, 1)...).
			AssertRedirect(woPath(w.working.ID)).
			AssertFlash("toast", locToast("success", "Foto ditambahkan."))
		rows := attRows(t, w.client, w.working.ID)
		if len(rows) != 1 || rows[0].Kind != models.AttachmentCompletion || rows[0].UploadedBy != w.tech.ID {
			t.Fatalf("rows = %+v", rows)
		}
		if got := workOrderLogs(t, w.client.Context(), w.working.ID); len(got) != 1 || got[0].Action != "attachment_added" {
			t.Fatalf("logs = %+v", got)
		}
	})

	t.Run("original name is cut to 255", func(t *testing.T) {
		w := newAttachmentWorld(t)
		file := attPhotos(t, 1)[0]
		file.Name = strings.Repeat("a", 300) + ".png"
		inertiaAs(w.client, &w.admin).Upload(attPath(w.open.ID, ""), attKind("problem"), file).AssertRedirect(woPath(w.open.ID))
		rows := attRows(t, w.client, w.open.ID)
		if len(rows) != 1 || len([]rune(rows[0].OriginalName)) != 255 {
			t.Fatalf("rows = %+v", rows)
		}
	})

	t.Run("validation", func(t *testing.T) {
		w := newAttachmentWorld(t)
		client := inertiaAs(w.client, &w.requester)
		seeded := attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
		_ = seeded
		logs, rows, files := len(workOrderLogs(t, w.client.Context(), w.open.ID)), 1, len(attFiles(t, w.client))
		tooBig := webtest.FakeFile("photos", "besar.png", 3000)
		notImage := webtest.FakeFile("photos", "x.png", 10)

		cases := []struct {
			name  string
			form  url.Values
			files []webtest.File
			field string
			msg   string
		}{
			{"no files", attKind("problem"), nil, "photos", ""},
			{"empty kind", attKind(""), attPhotos(t, 1), "kind", ""},
			{"unknown kind", attKind("bogus"), attPhotos(t, 1), "kind", ""},
			{"not an image", attKind("problem"), []webtest.File{notImage}, "photos.0", "Foto harus berformat JPG, PNG, atau WEBP."},
			{"too big", attKind("problem"), append(attPhotos(t, 1), tooBig), "photos.1", "Ukuran foto maksimal 2 MB."},
			{"more than five", attKind("problem"), attPhotos(t, 6), "photos", "Maksimal 5 foto per jenis."},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				res := client.Upload(attPath(w.open.ID, ""), tc.form, tc.files...).AssertInvalid(tc.field)
				if tc.msg != "" {
					res.AssertInvalidMessage(tc.field, tc.msg)
				}
				assertNoWrites(t, w, w.open, logs, rows, files)
			})
		}
		w.broadcasts.AssertNothingBroadcasted()
	})

	t.Run("limit counts stored photos and removes new files", func(t *testing.T) {
		w := newAttachmentWorld(t)
		for range 3 {
			attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
		}
		logs, files := len(workOrderLogs(t, w.client.Context(), w.open.ID)), len(attFiles(t, w.client))
		inertiaAs(w.client, &w.requester).Upload(attPath(w.open.ID, ""), attKind("problem"), attPhotos(t, 3)...).
			AssertInvalidMessage("photos", "Maksimal 5 foto per jenis.")
		assertNoWrites(t, w, w.open, logs, 3, files)
		w.broadcasts.AssertNothingBroadcasted()
	})

	t.Run("forbidden", func(t *testing.T) {
		w := newAttachmentWorld(t)
		cases := []struct {
			name string
			user models.User
			wo   models.WorkOrder
			kind string
		}{
			{"requester adds completion", w.requester, w.working, "completion"},
			{"requester adds problem while in progress", w.requester, w.working, "problem"},
			{"assignee adds problem", w.tech, w.working, "problem"},
			{"admin on terminal work order", w.admin, w.done, "problem"},
			{"owner on terminal work order", w.requester, w.done, "problem"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				logs, rows, files := len(workOrderLogs(t, w.client.Context(), tc.wo.ID)), len(attRows(t, w.client, tc.wo.ID)), len(attFiles(t, w.client))
				inertiaAs(w.client, &tc.user).Upload(attPath(tc.wo.ID, ""), attKind(tc.kind), attPhotos(t, 1)...).AssertForbidden()
				assertNoWrites(t, w, tc.wo, logs, rows, files)
			})
		}
		w.broadcasts.AssertNothingBroadcasted()
	})

	t.Run("invisible work order", func(t *testing.T) {
		w := newAttachmentWorld(t)
		logs, files := len(workOrderLogs(t, w.client.Context(), w.working.ID)), len(attFiles(t, w.client))
		inertiaAs(w.client, &w.otherTech).Upload(attPath(w.working.ID, ""), attKind("completion"), attPhotos(t, 1)...).AssertNotFound()
		// A missing work order is also answered before validation runs.
		inertiaAs(w.client, &w.admin).Upload(attPath(999999, ""), attKind(""), nil...).AssertNotFound()
		assertNoWrites(t, w, w.working, logs, 0, files)
	})

	t.Run("guest", func(t *testing.T) {
		w := newAttachmentWorld(t)
		w.client.Upload(attPath(w.open.ID, ""), attKind("problem"), attPhotos(t, 1)...).AssertRedirect("/login")
		if len(attFiles(t, w.client)) != 0 {
			t.Fatal("guest upload left files behind")
		}
	})
}

func TestWorkOrderAttachmentShow(t *testing.T) {
	w := newAttachmentWorld(t)
	own := attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
	other := attSeed(t, w, w.working, models.AttachmentCompletion, w.tech)
	show := func(woID, attID int64) string { return attPath(woID, fmt.Sprintf("/%d", attID)) }

	t.Run("owner gets the image", func(t *testing.T) {
		w.client.ActingAs(&w.requester).Get(show(w.open.ID, own.ID)).AssertOK().AssertHeader("Content-Type", "image/png")
	})
	t.Run("assignee and admin get the image", func(t *testing.T) {
		w.client.ActingAs(&w.tech).Get(show(w.working.ID, other.ID)).AssertOK().AssertHeader("Content-Type", "image/png")
		w.client.ActingAs(&w.admin).Get(show(w.open.ID, own.ID)).AssertOK()
	})
	t.Run("attachment of another work order", func(t *testing.T) {
		w.client.ActingAs(&w.admin).Get(show(w.open.ID, other.ID)).AssertNotFound()
	})
	t.Run("unknown attachment", func(t *testing.T) {
		w.client.ActingAs(&w.admin).Get(show(w.open.ID, 999999)).AssertNotFound()
	})
	t.Run("file missing from disk", func(t *testing.T) {
		gone := attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
		if err := w.client.Disk("local").Delete(w.client.Context(), gone.Path); err != nil {
			t.Fatal(err)
		}
		res := w.client.ActingAs(&w.requester).Get(show(w.open.ID, gone.ID)).AssertNotFound()
		if strings.Contains(res.Body, gone.Path) {
			t.Fatal("404 body exposes the disk path")
		}
	})
	t.Run("invisible work order", func(t *testing.T) {
		w.client.ActingAs(&w.otherTech).Get(show(w.working.ID, other.ID)).AssertNotFound()
	})
	t.Run("guest", func(t *testing.T) {
		w.client.Get(show(w.open.ID, own.ID)).AssertRedirect("/login")
	})
	t.Run("page props carry a route URL and no disk path", func(t *testing.T) {
		res := inertiaAs(w.client, &w.requester).Get(woPath(w.open.ID)).AssertOK()
		if !strings.Contains(res.Body, show(w.open.ID, own.ID)) {
			t.Fatalf("page does not link %s: %.400s", show(w.open.ID, own.ID), res.Body)
		}
		if strings.Contains(res.Body, own.Path) || strings.Contains(res.Body, "/seed-") {
			t.Fatal("page body contains the disk path")
		}
	})
}

func TestWorkOrderAttachmentDestroy(t *testing.T) {
	remove := func(woID, attID int64) string { return attPath(woID, fmt.Sprintf("/%d", attID)) }

	t.Run("uploader removes own photo", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
		inertiaAs(w.client, &w.requester).Delete(remove(w.open.ID, att.ID)).
			AssertRedirect(woPath(w.open.ID)).
			AssertFlash("toast", locToast("success", "Foto dihapus."))
		if rows := attRows(t, w.client, w.open.ID); len(rows) != 0 {
			t.Fatalf("rows = %+v", rows)
		}
		w.client.Disk("local").AssertMissing(att.Path)
		logs := workOrderLogs(t, w.client.Context(), w.open.ID)
		if len(logs) != 1 || logs[0].Action != "attachment_removed" {
			t.Fatalf("logs = %+v, want one attachment_removed", logs)
		}
		assertAttachmentRef(t, logs[0].Changes.V["attachment"].Old, att)
		w.broadcasts.AssertBroadcastedTimes[events.WorkOrderUpdated](1)
	})

	t.Run("admin removes any photo", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.working, models.AttachmentCompletion, w.tech)
		inertiaAs(w.client, &w.admin).Delete(remove(w.working.ID, att.ID)).
			AssertRedirect(woPath(w.working.ID)).
			AssertFlash("toast", locToast("success", "Foto dihapus."))
		w.client.Disk("local").AssertMissing(att.Path)
	})

	t.Run("not the uploader", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.working, models.AttachmentProblem, w.requester)
		logs := len(workOrderLogs(t, w.client.Context(), w.working.ID))
		// The assignee did not upload it, and a requester may only remove photos while open.
		inertiaAs(w.client, &w.tech).Delete(remove(w.working.ID, att.ID)).AssertForbidden()
		inertiaAs(w.client, &w.requester).Delete(remove(w.working.ID, att.ID)).AssertForbidden()
		assertNoWrites(t, w, w.working, logs, 1, 1)
		w.client.Disk("local").AssertExists(att.Path)
		w.broadcasts.AssertNothingBroadcasted()
	})

	t.Run("forbidden message", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.working, models.AttachmentProblem, w.requester)
		res := inertiaAs(w.client, &w.tech).Delete(remove(w.working.ID, att.ID)).AssertForbidden()
		if !strings.Contains(res.Body, "Anda tidak dapat menghapus foto ini.") {
			t.Fatalf("403 body lacks the message: %.400s", res.Body)
		}
	})

	t.Run("terminal work order", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.done, models.AttachmentCompletion, w.tech)
		logs := len(workOrderLogs(t, w.client.Context(), w.done.ID))
		inertiaAs(w.client, &w.admin).Delete(remove(w.done.ID, att.ID)).AssertForbidden()
		inertiaAs(w.client, &w.tech).Delete(remove(w.done.ID, att.ID)).AssertForbidden()
		assertNoWrites(t, w, w.done, logs, 1, 1)
	})

	t.Run("attachment of another work order", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.working, models.AttachmentCompletion, w.tech)
		inertiaAs(w.client, &w.admin).Delete(remove(w.open.ID, att.ID)).AssertNotFound()
		inertiaAs(w.client, &w.admin).Delete(remove(w.open.ID, 999999)).AssertNotFound()
		w.client.Disk("local").AssertExists(att.Path)
		if len(attRows(t, w.client, w.working.ID)) != 1 {
			t.Fatal("row of another work order was removed")
		}
	})

	t.Run("invisible work order and guest", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.working, models.AttachmentCompletion, w.tech)
		inertiaAs(w.client, &w.otherTech).Delete(remove(w.working.ID, att.ID)).AssertNotFound()
		w.client.Delete(remove(w.working.ID, att.ID)).AssertRedirect("/login")
		if len(attRows(t, w.client, w.working.ID)) != 1 {
			t.Fatal("row was removed")
		}
	})

	t.Run("already missing file still succeeds", func(t *testing.T) {
		w := newAttachmentWorld(t)
		att := attSeed(t, w, w.open, models.AttachmentProblem, w.requester)
		if err := w.client.Disk("local").Delete(w.client.Context(), att.Path); err != nil {
			t.Fatal(err)
		}
		inertiaAs(w.client, &w.requester).Delete(remove(w.open.ID, att.ID)).
			AssertFlash("toast", locToast("success", "Foto dihapus."))
		if len(attRows(t, w.client, w.open.ID)) != 0 {
			t.Fatal("row should be removed")
		}
	})
}
