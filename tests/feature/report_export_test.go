package feature_test

import (
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/reports"
	"app/models"
)

const (
	exportBOM      = "\xEF\xBB\xBF"
	exportTooMany  = "Data terlalu banyak (maksimal 50.000 baris). Persempit rentang tanggal atau filter."
	exportDescribe = "DESKRIPSI-RAHASIA-31"
	exportNotes    = "CATATAN-SELESAI-RAHASIA-32"
)

var exportHeaders = []string{
	"Nomor Tiket", "Judul", "Tipe", "Prioritas", "Status", "Kode Aset", "Nama Aset",
	"Kode Lokasi", "Nama Lokasi", "Pelapor", "Teknisi", "Tenggat", "Dibuat", "Dimulai", "Selesai", "Durasi (jam)",
}

// exportRecords asserts the CSV frame (type, BOM, one column count) and returns the records after the header.
func exportRecords(t *testing.T, body string) [][]string {
	t.Helper()
	if !strings.HasPrefix(body, exportBOM) {
		t.Fatalf("body does not start with a UTF-8 BOM: %.40q", body)
	}
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, exportBOM))).ReadAll()
	if err != nil {
		t.Fatalf("export is not valid CSV with a fixed column count: %v", err)
	}
	if len(records) == 0 || !slices.Equal(records[0], exportHeaders) {
		t.Fatalf("header row = %q, want %q", records[0], exportHeaders)
	}
	for i, rec := range records {
		if len(rec) != len(exportHeaders) {
			t.Fatalf("record %d has %d columns, want %d", i, len(rec), len(exportHeaders))
		}
	}
	return records[1:]
}

func exportTickets(records [][]string) []string {
	tickets := make([]string, len(records))
	for i, rec := range records {
		tickets[i] = rec[0]
	}
	return tickets
}

// Feature: cmms-sprint3-pm-reports, Property 5: Matriks akses
// **Validates: Requirements 11.1, 11.2**
func TestReportExportRejectsNonAdminsWithoutFile(t *testing.T) {
	client, _ := reportClient(t)
	tech := client.Create(factories.User.State(factories.AsTechnician))
	requester := client.Create(factories.User.State(factories.AsRequester))
	secret := reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder, func(_ *factory.Faker, w *models.WorkOrder) {
		w.Title = "JUDUL-RAHASIA-EKSPOR"
	})

	for _, u := range []models.User{tech, requester} {
		res := client.ActingAs(&u).Get("/reports/export?from=2026-06-01&to=2026-06-15").AssertForbidden()
		res.AssertHeaderMissing("Content-Disposition")
		for _, leak := range []string{secret.Title, secret.TicketNumber, "Nomor Tiket", exportBOM} {
			if strings.Contains(res.Body, leak) {
				t.Fatalf("%s response leaked %q", u.Role, leak)
			}
		}
	}
	res := client.Get("/reports/export").AssertRedirect("/login")
	res.AssertHeaderMissing("Content-Disposition")
}

// Feature: cmms-sprint3-pm-reports, Property 7: CSV aman (kasus tetap)
// **Validates: Requirements 11.2, 11.3, 11.8**
func TestReportExportFileFormat(t *testing.T) {
	client, admin := reportClient(t)
	tech := client.Create(factories.User.State(factories.AsTechnician), func(u *models.User) { u.Name = "Budi Teknisi" })
	requester := client.Create(factories.User.State(factories.AsRequester), func(u *models.User) { u.Name = "Sari Pelapor" })
	location := client.Create(factories.Location, func(l *models.Location) { l.Code, l.Name = "EXP-LOK", "Gudang Utama" })
	asset := client.Create(factories.Asset, func(a *models.Asset) { a.AssetCode, a.Name, a.LocationID = "EXP-AST", "Pompa Air", location.ID })

	common := func(_ *factory.Faker, w *models.WorkOrder) {
		w.RequesterID = requester.ID
		w.Description = exportDescribe
		w.LocationID = location.ID
	}
	done := reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrderIn(models.StatusCompleted), common,
		factories.WithAsset(asset), factories.AssignedTo(tech), reportDue(2), reportRan(reportAt(3, 9, 15), reportAt(3, 10, 35)),
		func(_ *factory.Faker, w *models.WorkOrder) {
			w.Title, w.Priority, w.ResolutionNotes = "Pompa bocor", models.PriorityHigh, new(exportNotes)
		})
	open := reportWO(t, client, reportAt(4, 23, 30), factories.WorkOrderIn(models.StatusOpen), common,
		reportOfType(models.TypePreventive), func(_ *factory.Faker, w *models.WorkOrder) {
			w.Title, w.Priority = "Servis rutin", models.PriorityUrgent
		})
	hold := reportWO(t, client, reportAt(5, 9, 0), factories.WorkOrderIn(models.StatusOnHold), common,
		factories.AssignedTo(tech), reportOfType(models.TypeInspection), func(_ *factory.Faker, w *models.WorkOrder) {
			w.Priority = models.PriorityLow
		})
	progress := reportWO(t, client, reportAt(6, 9, 0), factories.WorkOrderIn(models.StatusInProgress), common, factories.AssignedTo(tech))
	assigned := reportWO(t, client, reportAt(7, 9, 0), factories.WorkOrderIn(models.StatusAssigned), common, factories.AssignedTo(tech))
	cancelled := reportWO(t, client, reportAt(8, 9, 0), factories.WorkOrderIn(models.StatusCancelled), common)

	res := client.ActingAs(&admin).Get("/reports/export?from=2026-06-12&to=2026-06-01").AssertOK().
		AssertHeaderContains("Content-Type", "text/csv").
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeaderContains("Content-Disposition", `filename="laporan-work-order-2026-06-01-2026-06-12.csv"`)
	records := exportRecords(t, res.Body)

	wantTickets := []string{done.TicketNumber, open.TicketNumber, hold.TicketNumber, progress.TicketNumber, assigned.TicketNumber, cancelled.TicketNumber}
	if got := exportTickets(records); !slices.Equal(got, wantTickets) {
		t.Fatalf("tickets = %v, want %v (ordered by id)", got, wantTickets)
	}

	wantDone := []string{done.TicketNumber, "Pompa bocor", "Perbaikan", "Tinggi", "Selesai", "EXP-AST", "Pompa Air",
		"EXP-LOK", "Gudang Utama", "Sari Pelapor", "Budi Teknisi", "2026-06-02", "2026-06-03 09:00", "2026-06-03 09:15", "2026-06-03 10:35", "1.3"}
	if !slices.Equal(records[0], wantDone) {
		t.Errorf("completed row =\n%q\nwant\n%q", records[0], wantDone)
	}
	// 23:30 WIB on the 4th is already the 4th in UTC+7 and 16:30 UTC; it must not shift a day.
	wantOpen := []string{open.TicketNumber, "Servis rutin", "Preventif", "Darurat", "Terbuka", "", "",
		"EXP-LOK", "Gudang Utama", "Sari Pelapor", "", "", "2026-06-04 23:30", "", "", ""}
	if !slices.Equal(records[1], wantOpen) {
		t.Errorf("open row =\n%q\nwant\n%q", records[1], wantOpen)
	}

	labels := [][3]string{
		{"Preventif", "Darurat", "Terbuka"}, {"Inspeksi", "Rendah", "Ditunda"},
		{"Perbaikan", "Sedang", "Dikerjakan"}, {"Perbaikan", "Sedang", "Ditugaskan"}, {"Perbaikan", "Sedang", "Dibatalkan"},
	}
	for i, want := range labels {
		if got := [3]string{records[i+1][2], records[i+1][3], records[i+1][4]}; got != want {
			t.Errorf("row %d type/priority/status = %v, want %v", i+1, got, want)
		}
	}
	// Started but not finished: no duration.
	if records[2][13] == "" || records[2][14] != "" || records[2][15] != "" {
		t.Errorf("on hold row started/completed/duration = %q %q %q", records[2][13], records[2][14], records[2][15])
	}

	// Description, resolution notes, emails and attachment paths are never exported.
	for _, leak := range []string{exportDescribe, exportNotes, tech.Email, requester.Email, admin.Email, "@example", "attachments/", "Deskripsi", "Catatan", "Email", "Lampiran"} {
		if strings.Contains(res.Body, leak) {
			t.Errorf("export contains %q", leak)
		}
	}
}

// Feature: cmms-sprint3-pm-reports, Property 7: CSV aman (kasus tetap)
// **Validates: Requirements 11.4, 11.5, 11.6, 11.7**
func TestReportExportNeutralisesFormulaCells(t *testing.T) {
	client, admin := reportClient(t)
	payloads := []string{"=SUM(1+1)", "+1", "-2", "@cmd", "\tx", "\rx", " =HYPERLINK(1)", "  @x", "\t=x"}

	var orders []models.WorkOrder
	for i, p := range payloads {
		tech := client.Create(factories.User.State(factories.AsTechnician), func(u *models.User) { u.Name = p })
		requester := client.Create(factories.User.State(factories.AsRequester), func(u *models.User) { u.Name = p })
		location := client.Create(factories.Location, func(l *models.Location) { l.Code, l.Name = p+fmt.Sprint(i), p })
		asset := client.Create(factories.Asset, func(a *models.Asset) { a.AssetCode, a.Name, a.LocationID = p+fmt.Sprint(i), p, location.ID })
		orders = append(orders, reportWO(t, client, reportAt(3, 9, i), factories.WorkOrderIn(models.StatusAssigned),
			factories.WithAsset(asset), factories.AssignedTo(tech), func(_ *factory.Faker, w *models.WorkOrder) {
				w.Title, w.RequesterID = p, requester.ID
			}))
	}
	// Commas, quotes and line breaks stay inside their cell.
	awkward := "Pompa, \"utama\"\nbaris kedua, \"kutip\""
	reportWO(t, client, reportAt(4, 9, 0), factories.WorkOrder, func(_ *factory.Faker, w *models.WorkOrder) { w.Title = awkward })

	res := client.ActingAs(&admin).Get("/reports/export").AssertOK()
	records := exportRecords(t, res.Body)
	if len(records) != len(payloads)+1 {
		t.Fatalf("got %d records, want one per work order (%d)", len(records), len(payloads)+1)
	}

	textColumns := []int{1, 5, 6, 7, 8, 9, 10}
	for i, p := range payloads {
		rec := records[i]
		if rec[0] != orders[i].TicketNumber {
			t.Fatalf("record %d ticket = %q, want %q", i, rec[0], orders[i].TicketNumber)
		}
		for _, col := range textColumns {
			cell := rec[col]
			if first := strings.TrimLeft(cell, " "); first != "" && strings.ContainsRune("=+-@\t\r", rune(first[0])) {
				t.Errorf("record %d column %s starts with a formula character: %q", i, exportHeaders[col], cell)
			}
			want := "'" + p
			if col == 5 || col == 7 {
				want += fmt.Sprint(i)
			}
			if cell != want {
				t.Errorf("record %d column %s = %q, want %q", i, exportHeaders[col], cell, want)
			}
		}
	}
	if got := records[len(payloads)][1]; got != awkward {
		t.Errorf("awkward title = %q, want %q", got, awkward)
	}
}

// Feature: cmms-sprint3-pm-reports, Property 6: KPI cocok dengan oracle (kasus tetap)
// **Validates: Requirements 11.1, 11.2**
func TestReportExportMatchesReportRows(t *testing.T) {
	client, admin := reportClient(t)
	building := locMake(client, models.LocationBuilding, 0, "EX-GD")
	floor := locMake(client, models.LocationFloor, building.ID, "EX-LT")
	other := locMake(client, models.LocationBuilding, 0, "EX-LAIN")

	reportWO(t, client, reportAt(1, 0, 0), factories.WorkOrder, reportIn(building))
	reportWO(t, client, reportAt(2, 9, 0), factories.WorkOrder, reportIn(floor), reportOfType(models.TypePreventive))
	reportWO(t, client, reportAt(3, 9, 0), factories.WorkOrder, reportIn(other), reportOfType(models.TypeInspection))
	reportWO(t, client, time.Date(2026, 6, 10, 23, 59, 59, 0, reportZone), factories.WorkOrder, reportIn(floor))
	reportWO(t, client, reportAt(11, 0, 0), factories.WorkOrder, reportIn(building))
	reportWO(t, client, reportAt(12, 9, 0), factories.WorkOrderIn(models.StatusCancelled), reportIn(other))
	reportWO(t, client, time.Date(2026, 5, 31, 23, 59, 59, 0, reportZone), factories.WorkOrder, reportIn(building))

	tickets := map[int64]string{}
	all, err := model.Query[models.WorkOrder]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, wo := range all {
		tickets[wo.ID] = wo.TicketNumber
	}

	queries := []string{
		"",
		"from=2026-06-01&to=2026-06-10",
		"from=2026-06-10&to=2026-06-01",
		"from=2026-06-02&to=2026-06-11",
		"type=preventive",
		"type=corrective&from=2026-06-01&to=2026-06-15",
		fmt.Sprintf("location_id=%d", building.ID),
		fmt.Sprintf("location_id=%d", floor.ID),
		fmt.Sprintf("location_id=%d&type=inspection", other.ID),
		fmt.Sprintf("location_id=%d&from=2026-06-05&to=2026-06-12", other.ID),
		"from=2020-01-01&to=2020-01-02",
		"from=bogus&type=bogus&location_id=abc&page=9",
	}
	for _, q := range queries {
		ids := reportRowIDs(client, &admin, "/reports?"+q)
		slices.Sort(ids)
		var want []string
		for _, id := range ids {
			want = append(want, tickets[id])
		}
		got := exportTickets(exportRecords(t, client.ActingAs(&admin).Get("/reports/export?"+q).AssertOK().Body))
		if !slices.Equal(got, want) {
			t.Errorf("query %q: export = %v, report = %v", q, got, want)
		}
	}
}

// Feature: cmms-sprint3-pm-reports, Property 7: CSV aman (kasus tetap)
// **Validates: Requirements 11.2, 11.3**
func TestReportExportFileNameFollowsFilter(t *testing.T) {
	client, admin := reportClient(t)
	for query, name := range map[string]string{
		"":                                 "laporan-work-order-2026-06-01-2026-06-15.csv",
		"from=2026-03-02&to=2026-03-09":    "laporan-work-order-2026-03-02-2026-03-09.csv",
		"from=2026-03-09&to=2026-03-02":    "laporan-work-order-2026-03-02-2026-03-09.csv",
		"from=2026-06-13":                  "laporan-work-order-2026-06-13-2026-06-15.csv",
		"to=2026-06-09&type=bogus&page=-3": "laporan-work-order-2026-06-01-2026-06-09.csv",
	} {
		res := client.ActingAs(&admin).Get("/reports/export?"+query).AssertOK().
			AssertHeaderContains("Content-Type", "text/csv").
			AssertHeaderContains("Content-Disposition", `filename="`+name+`"`)
		if rows := exportRecords(t, res.Body); len(rows) != 0 {
			t.Errorf("%q: empty database should export only the header, got %d rows", query, len(rows))
		}
	}
}

// Feature: cmms-sprint3-pm-reports, Property 7: CSV aman (kasus tetap)
// **Validates: Requirements 11.8**
func TestReportExportRowLimitRedirectsWithFilters(t *testing.T) {
	client, admin := reportClient(t)
	location := client.Create(factories.Location)
	for i := range 3 {
		reportWO(t, client, reportAt(3, 9, i), factories.WorkOrder, reportIn(location), reportOfType(models.TypeInspection))
	}
	for i := range 2 {
		reportWO(t, client, reportAt(4, 9, i), factories.WorkOrder, reportIn(location))
	}
	previous := reports.MaxExportRows
	reports.MaxExportRows = 2
	t.Cleanup(func() { reports.MaxExportRows = previous })

	base := fmt.Sprintf("/reports/export?from=2026-06-01&to=2026-06-10&type=inspection&location_id=%d", location.ID)
	wantURL := fmt.Sprintf("/reports?from=2026-06-01&location_id=%d&to=2026-06-10&type=inspection", location.ID)
	res := client.ActingAs(&admin).WithoutRedirects().Get(base + "&page=4").AssertFound().AssertRedirect(wantURL)
	res.AssertHeaderMissing("Content-Disposition")
	if strings.Contains(res.Body, exportBOM) || strings.Contains(res.Body, "Nomor Tiket") {
		t.Fatalf("a rejected export must not send a file: %q", res.Body)
	}

	visit := client.ActingAs(&admin).WithHeader("X-Inertia", "true")
	visit = visit.WithHeader("X-Inertia-Version", visit.Get("/reports").Header.Get("X-Inertia-Version"))
	visit.Get(base+"&page=4").
		AssertRedirect(wantURL).
		AssertInertia("Reports/Index").
		AssertProp("filters.type", "inspection").
		AssertProp("filters.location_id", location.ID).
		AssertProp("filters.to", "2026-06-10").
		AssertProp("work_orders.total", 3).
		AssertFlash("toast", usersToast("error", exportTooMany))

	// Default filters travel along as well.
	visit.Get("/reports/export").
		AssertRedirect("/reports?from=2026-06-01&to=2026-06-15").
		AssertFlash("toast", usersToast("error", exportTooMany))

	// Exactly at the limit still downloads, and so does a narrower filter.
	atLimit := client.ActingAs(&admin).Get("/reports/export?type=corrective").AssertOK()
	if rows := exportRecords(t, atLimit.Body); len(rows) != 2 {
		t.Fatalf("expected 2 rows at the limit, got %d", len(rows))
	}
	narrow := client.ActingAs(&admin).Get("/reports/export?from=2026-06-04&to=2026-06-04").AssertOK()
	if rows := exportRecords(t, narrow.Body); len(rows) != 2 {
		t.Fatalf("expected 2 rows for the narrower range, got %d", len(rows))
	}
}
