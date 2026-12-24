package reports

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/workorders"
	"app/models"
	"app/policies"
	"app/support/csvsafe"
	"app/support/notify"
)

// MaxExportRows caps an export. It is a variable so tests can lower it.
var MaxExportRows = 50_000

const (
	tooManyRows   = "Data terlalu banyak (maksimal 50.000 baris). Persempit rentang tanggal atau filter."
	exportBatch   = 500
	csvBOM        = "\xEF\xBB\xBF"
	csvTimeLayout = "2006-01-02 15:04"
)

var csvHeaders = []string{
	"Nomor Tiket", "Judul", "Tipe", "Prioritas", "Status", "Kode Aset", "Nama Aset",
	"Kode Lokasi", "Nama Lokasi", "Pelapor", "Teknisi", "Tenggat", "Dibuat", "Dimulai", "Selesai", "Durasi (jam)",
}

// The labels match resources/js/lib/labels.ts.
var (
	typeLabels = map[models.WorkOrderType]string{
		models.TypeCorrective: "Perbaikan",
		models.TypePreventive: "Preventif",
		models.TypeInspection: "Inspeksi",
	}
	priorityLabels = map[models.Priority]string{
		models.PriorityLow:    "Rendah",
		models.PriorityMedium: "Sedang",
		models.PriorityHigh:   "Tinggi",
		models.PriorityUrgent: "Darurat",
	}
	statusLabels = map[models.WorkOrderStatus]string{
		models.StatusOpen:       "Terbuka",
		models.StatusAssigned:   "Ditugaskan",
		models.StatusInProgress: "Dikerjakan",
		models.StatusOnHold:     "Ditunda",
		models.StatusCompleted:  "Selesai",
		models.StatusCancelled:  "Dibatalkan",
	}
)

// Export streams the filtered work orders as CSV. Authorization and the row
// count run before the stream starts, because the status cannot change once
// the headers are sent.
func Export(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewReports()); err != nil {
		return web.Fail(err)
	}

	filters, err := ParseFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	query, err := ReportQuery(r, filters)
	if err != nil {
		return web.Fail(err)
	}
	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if total > MaxExportRows {
		notify.Error(r, tooManyRows)
		return web.RedirectRoute("reports.index").WithQuery(filterQuery(filters))
	}

	rows := query.With("asset").With("location").With("requester").With("assignee").LazyByID(r, exportBatch)
	name := fmt.Sprintf("laporan-work-order-%s-%s.csv", filters.From, filters.To)

	return web.StreamDownload(name, func(w io.Writer) error {
		if _, err := io.WriteString(w, csvBOM); err != nil {
			return err
		}
		out := csv.NewWriter(w)
		if err := out.Write(csvHeaders); err != nil {
			return err
		}
		for wo, err := range rows {
			if err != nil {
				slog.ErrorContext(r, "report export failed while reading work orders", "error", err)
				return err
			}
			if err := out.Write(csvRow(wo)); err != nil {
				return err
			}
		}
		out.Flush()
		return out.Error()
	})
}

// filterQuery rebuilds the query string of the filters in effect, without the page.
func filterQuery(f Filters) url.Values {
	q := url.Values{"from": {f.From.String()}, "to": {f.To.String()}}
	if f.LocationID != 0 {
		q.Set("location_id", strconv.FormatInt(f.LocationID, 10))
	}
	if f.Type != "" {
		q.Set("type", string(f.Type))
	}
	return q
}

func csvRow(wo models.WorkOrder) []string {
	row := []string{
		wo.TicketNumber,
		csvsafe.Cell(wo.Title),
		typeLabels[wo.Type],
		priorityLabels[wo.Priority],
		statusLabels[wo.Status],
		"", "",
		"", "",
		"", "",
		"",
		csvTime(&wo.CreatedAt),
		csvTime(wo.StartedAt),
		csvTime(wo.CompletedAt),
		"",
	}
	if a := wo.Asset; a != nil {
		row[5], row[6] = csvsafe.Cell(a.AssetCode), csvsafe.Cell(a.Name)
	}
	if l := wo.Location; l != nil {
		row[7], row[8] = csvsafe.Cell(l.Code), csvsafe.Cell(l.Name)
	}
	if u := wo.Requester; u != nil {
		row[9] = csvsafe.Cell(u.Name)
	}
	if u := wo.Assignee; u != nil {
		row[10] = csvsafe.Cell(u.Name)
	}
	if wo.DueDate != nil {
		row[11] = wo.DueDate.String()
	}
	if wo.StartedAt != nil && wo.CompletedAt != nil {
		row[15] = strconv.FormatFloat(wo.CompletedAt.Sub(*wo.StartedAt).Hours(), 'f', 1, 64)
	}
	return row
}

func csvTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.In(workorders.WIB).Format(csvTimeLayout)
}
