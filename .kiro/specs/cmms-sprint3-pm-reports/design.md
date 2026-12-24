# Design Document: CMMS Sprint 3 â€” Preventive Maintenance, Dashboard KPI, dan Laporan

## Overview

Sprint 3 menambah tiga hal di atas Sprint 1 (`.kiro/specs/cmms-sprint1-foundation/`) dan Sprint 2 (`.kiro/specs/cmms-sprint2-work-orders/`):

1. **Preventive Maintenance (PM).** Admin membuat jadwal berulang (`maintenance_schedules`). Generator yang idempoten membuat Work Order (WO) bertipe `preventive` dari jadwal yang jatuh tempo, lalu memajukan `next_due_at`. Generator berjalan dari command `pm:generate` dan scheduler tiap jam, memakai `db.Transaction`, `RecordActivity`, dan broadcast Reverb yang sudah ada.
2. **Dashboard KPI dan laporan.** `/dashboard` menampilkan metrik WO nyata per role. `/reports` (Admin) menampilkan ringkasan dengan filter tanggal, lokasi, dan jenis WO, dan `/reports/export` mengunduh CSV yang aman dari formula injection.
3. **RBAC dan UI.** Tiga flag `auth.can` baru, menu sidebar baru, halaman `PreventiveMaintenance/{Index,Create,Edit,Show}` dan `Reports/Index`, dengan tema Sprint 1 dan 2 (palet `gray`, sidebar putih, tombol utama `bg-gray-900`).

Bila `requirements.md` dan dokumen ini berbeda, `design.md` menjadi acuan.

### Keputusan desain

| # | Keputusan | Alasan | Alternatif yang ditolak |
|---|---|---|---|
| D1 | Idempotensi dijamin dua lapis: baris jadwal dikunci `FOR UPDATE` lalu dicek ulang di dalam transaksi, dan `work_orders` punya indeks unik `(maintenance_schedule_id, scheduled_for)`. | Dua runner paralel atau command manual yang bersamaan tidak boleh membuat dua WO untuk satu kemunculan. Kunci baris menyerialkan, indeks unik menjadi pengaman terakhir. | Hanya `OnOneRunner` (lock cache tidak ikut transaksi, `cache.md:112`). |
| D2 | Satu transaksi per jadwal, bukan satu transaksi untuk seluruh batch. | Jadwal yang gagal tidak menggagalkan jadwal lain, dan transaksi pendek mengurangi waktu kunci. | Satu transaksi besar. |
| D3 | Catch-up tanpa banjir: bila scheduler mati beberapa periode, generator membuat **satu** WO untuk kemunculan terakhir yang sudah lewat (`scheduled_for`), mencatat jumlah yang dilewati, lalu memajukan `next_due_at` ke kemunculan pertama setelah hari ini. | Seratus WO sekaligus tidak berguna bagi teknisi. | Membuat WO untuk setiap kemunculan terlewat. |
| D4 | Kemunculan dihitung dari `start_date` dengan indeks `k` (`start + k Ã— langkah`), bukan dengan menambah dari `next_due_at`. Bulan dan tahun dijepit ke hari terakhir bulan. | Menghindari drift: 31 Jan â†’ 28 Feb â†’ 31 Mar, bukan 28 Mar. | Menambah bulan secara berantai. |
| D5 | WO otomatis memakai `requester_id = maintenance_schedules.created_by` dan tidak punya pelaku (`CurrentUser` nil). `activity_logs.user_id` kosong, UI menampilkan "Sistem". | `work_orders.requester_id` NOT NULL, dan `RecordActivity` sudah mengizinkan `user_id` kosong. | Membuat akun sistem (menambah akun yang harus dijaga). |
| D6 | Jadwal dengan `assignee_id` aktif ber-role Technician menghasilkan WO berstatus `assigned`. Selain itu WO berstatus `open` tanpa teknisi. | CHECK `work_orders_assignee_check` mewajibkan `assigned_to` untuk `assigned` dan melarangnya untuk `open`. Teknisi yang sudah nonaktif tidak boleh menerima tugas baru. | Menolak membuat WO bila teknisi nonaktif. |
| D7 | Aset berstatus `retired` menghentikan generator untuk jadwal itu: jadwal dinonaktifkan dan dicatat, tanpa WO. | WO untuk aset yang sudah tidak digunakan tidak bisa dibuat lewat form (Sprint 2). | Tetap membuat WO. |
| D8 | KPI memakai `visibleTo` Sprint 2 (diekspor sebagai `workorders.VisibleTo`) sehingga Technician hanya menghitung WO miliknya dan Requester hanya tiketnya. | Satu tempat scoping per role (Property 4 Sprint 2). | Query terpisah per role. |
| D9 | MTTR = rata-rata `completed_at âˆ’ started_at` untuk WO `corrective` berstatus `completed`, dalam jam dengan satu desimal. Tanpa data hasilnya `null` dan UI menampilkan "â€”". | Definisi baku MTTR untuk perbaikan kerusakan. | Rata-rata `created_at â†’ completed_at` (memasukkan waktu antre). |
| D10 | Batas bulan dan hari dihitung di Go dalam WIB (`Asia/Jakarta`) dan dikirim sebagai argumen query. | Sama dengan konvensi Sprint 2 (`wib`, `ticketZone`). Tidak ada ekspresi zona waktu di SQL. | `AT TIME ZONE` di SQL. |
| D11 | Laporan hanya untuk Admin. Technician dan Requester melihat statistik kerja lewat dashboard saja. | Sesuai cakupan: Admin melihat semua laporan. | Laporan terbatas untuk Technician. |
| D12 | Ekspor CSV mengalir lewat `web.StreamDownload` dengan `LazyByID`, dibatasi 50.000 baris, dan setiap sel teks melewati `csvsafe.Cell`. | Memori tetap kecil dan sel yang diawali `=`, `+`, `-`, `@`, tab, atau CR tidak dieksekusi spreadsheet. | Buffer seluruh CSV di memori. |
| D13 | Jadwal yang sudah menghasilkan WO tidak bisa dihapus, hanya dinonaktifkan. | Riwayat PM tetap utuh, sama dengan aturan aset dan lokasi di Sprint 2. | `ON DELETE SET NULL` pada WO. |
| D14 | Technician melihat jadwal yang `assignee_id`-nya dirinya. Jadwal tanpa teknisi hanya terlihat oleh Admin. | Mengikuti aturan P2 Sprint 2 (teknisi hanya melihat miliknya). | Kolam jadwal terbuka untuk semua teknisi. |

### Kode Sprint 1 dan 2 yang dipakai ulang

| Yang ada | Dipakai untuk |
|---|---|
| `actions.CreateWorkOrder` (`actions/work_orders.go`) mensyaratkan `models.CurrentUser(ctx)` dan mengembalikan `errNoActor` tanpa user. | Penyisipan WO diekstrak menjadi `insertWorkOrder` yang menerima `requesterID`, sehingga generator memakainya tanpa user. `CreateWorkOrder` tetap berperilaku sama. |
| `actions.NextTicketNumber(ctx, at)` | Nomor tiket WO otomatis, di dalam transaksi per jadwal. |
| `actions.RecordActivity` mengisi `user_id` hanya bila ada user. Kolom `activity_logs.user_id` nullable. `action` dan `entity_type` maksimal 30 karakter. | Log WO otomatis dan log jadwal tanpa pelaku. |
| `events.WorkOrderCreated`, `events.WorkOrderAssigned` dan `event.Dispatch(broadcast.ToOthers(ctx), â€¦)`. `ToOthers` hanya mengisi nilai context (diverifikasi di Sprint 2, Asumsi A5). | Broadcast dari command tanpa request. |
| `handlers/workorders.visibleTo`, `listChannel`, `wib`, `statusCounts` | Scoping KPI, channel live dashboard, zona waktu, pola query `GROUP BY`. |
| `handlers/assets.LocationPath`, `ActivityRow`, `ActivityUser`, `locationSubtree` bila ada | Jalur lokasi, timeline jadwal, filter lokasi laporan. |
| `policies/roles.go` (`allowRoles`, `adminOnly`, `anyRole`) dan `auth.DenyAsNotFound()` | Policy baru. |
| `commands/commands.go` (`All`) dan `commands/schedule.go` (`Schedule`) terdaftar di `bootstrap/app.go` baris 55â€“56. | Command `pm:generate` dan entri jadwal tiap jam. |
| `support/notify`, `support/likes`, komponen UI Sprint 1 dan 2 (`Pagination`, `TableWrapper`, `ConfirmDialog`, `Badge`, `FormField`) | Halaman baru. |
| `web.StreamDownload`, `model.Builder.LazyByID`, `LockForUpdate`, `inertia.Defer`, `LiveOn` | Ekspor CSV, penguncian jadwal, KPI deferred dan live. |

## Architecture

```mermaid
flowchart LR
    Cron["cron: schedule:run (tiap menit)"] --> Sch["commands.Schedule: pm:generate tiap jam<br/>WithoutOverlapping + OnOneRunner"]
    CLI["laravel pm:generate"] --> Gen
    Sch --> Gen["actions.GeneratePreventiveWorkOrders"]
    Gen -->|"per jadwal: db.Transaction"| Tx["kunci jadwal â†’ Plan â†’ insertWorkOrder<br/>â†’ simpan jadwal â†’ RecordActivity â†’ event.Dispatch"]
    Tx --> DB[(PostgreSQL)]
    Tx -->|setelah commit| Rev["Reverb: WorkOrderCreated / WorkOrderAssigned"]
    UI["Inertia pages"] --> H["handlers: maintenanceschedules, reports, dashboard"]
    H --> P["policies"]
    H --> A["actions: CRUD jadwal"]
    H --> Q["query KPI dan laporan (GROUP BY)"]
    H -->|"web.StreamDownload"| CSV["CSV via csvsafe.Cell"]
```

## Data Models

### Migrasi (maju saja, daftarkan di `migrations.go`)

```
2026_03_01_000001_create_maintenance_schedules_table
2026_03_01_000002_add_schedule_columns_to_work_orders_table
```

```go
func createMaintenanceSchedulesTable(ctx context.Context) error {
	return schema.Create(ctx, "maintenance_schedules", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(140)
		table.Text("checklist").Nullable()                       // satu butir per baris, maks 2000 karakter
		table.ForeignID("asset_id").Nullable().References("assets").RestrictOnDelete()
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users").RestrictOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.Enum("priority", "low", "medium", "high", "urgent").Default("medium")
		table.Enum("frequency", "daily", "weekly", "monthly", "yearly", "custom")
		table.SmallInteger("interval_days").Nullable()           // hanya untuk frequency = custom
		table.Date("start_date")
		table.Date("next_due_at")                                // tanggal kalender WIB
		table.Timestamp("last_generated_at").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("is_active", "next_due_at")
		table.Index("assignee_id")
		table.Index("asset_id")
		table.Index("location_id")
		table.Index("created_by")

		table.Check("maintenance_schedules_title_check", "btrim(title) <> ''")
		table.Check("maintenance_schedules_interval_check",
			"(frequency = 'custom') = (interval_days IS NOT NULL) AND "+
				"(interval_days IS NULL OR interval_days BETWEEN 1 AND 365)")
	})
}

func addScheduleColumnsToWorkOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "work_orders", func(table *schema.Blueprint) {
		table.ForeignID("maintenance_schedule_id").Nullable().References("maintenance_schedules").RestrictOnDelete()
		table.Date("scheduled_for").Nullable()
		table.Unique("maintenance_schedule_id", "scheduled_for").Name("work_orders_schedule_occurrence_unique")
		table.Index("completed_at")
		table.Check("work_orders_schedule_pair_check", "(maintenance_schedule_id IS NULL) = (scheduled_for IS NULL)")
	})
}
```

`next_due_at` adalah tanggal kalender WIB (kolom `date`), bukan timestamp. Nama kolom mengikuti permintaan produk. `last_generated_at` adalah waktu nyata pembuatan WO terakhir. NULL pada kolom unik dianggap berbeda oleh PostgreSQL, jadi WO tanpa jadwal tidak bentrok. Bila `Check` atau `Unique` tidak tersedia pada `Alter`, pakai `db.Exec` dengan SQL yang setara (Asumsi A3).

### Model

```go
// models/maintenance_schedule.go
type Frequency string
const (
	FreqDaily Frequency = "daily"; FreqWeekly Frequency = "weekly"; FreqMonthly Frequency = "monthly"
	FreqYearly Frequency = "yearly"; FreqCustom Frequency = "custom"
)
var Frequencies = []Frequency{FreqDaily, FreqWeekly, FreqMonthly, FreqYearly, FreqCustom}

type MaintenanceSchedule struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Checklist       *string    `json:"checklist"`
	AssetID         *int64     `json:"asset_id"`
	LocationID      int64      `json:"location_id"`
	AssigneeID      *int64     `json:"assignee_id"`
	CreatedBy       int64      `json:"created_by"`
	Priority        Priority   `json:"priority"`
	Frequency       Frequency  `json:"frequency"`
	IntervalDays    *int       `json:"interval_days"`
	StartDate       date.Date  `json:"start_date"`
	NextDueAt       date.Date  `json:"next_due_at"`
	LastGeneratedAt *time.Time `json:"last_generated_at"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Asset    *Asset    `json:"asset,omitzero" model:"belongs_to"`
	Location *Location `json:"location,omitzero" model:"belongs_to"`
	Assignee *User     `json:"assignee,omitzero" model:"belongs_to,foreign_key=assignee_id"`
	Creator  *User     `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}
```

`Audit()` memuat `title`, `asset_id`, `location_id`, `assignee_id`, `priority`, `frequency`, `interval_days`, `start_date`, `next_due_at`, `is_active`, dan `checklist` sebagai boolean `checklist` (ada atau tidak), mengikuti pola `photo` pada aset agar isi teks panjang tidak masuk log.

`models.WorkOrder` mendapat dua field baru: `MaintenanceScheduleID *int64` dan `ScheduledFor *date.Date`, keduanya `json:"-"`. `WorkOrder.Audit()` **tidak** berubah, sehingga log Sprint 2 tetap sama. Generator menambahkan `maintenance_schedule_id` ke `changes` log `created` secara eksplisit.

### Aturan kemunculan (fungsi murni, `models/schedule_rules.go`)

```go
type Recurrence struct {
	Start        date.Date
	Frequency    Frequency
	IntervalDays int // hanya untuk FreqCustom
}

// Occurrence returns the k-th due date (k â‰¥ 0), counted from Start.
func (r Recurrence) Occurrence(k int) date.Date
// OnOrAfter returns the first occurrence on or after d.
func (r Recurrence) OnOrAfter(d date.Date) date.Date

type Plan struct {
	ScheduledFor date.Date // kemunculan terakhir â‰¤ today: tanggal tenggat WO
	Next         date.Date // kemunculan pertama > today
	Skipped      int       // kemunculan antara stored dan ScheduledFor yang tidak dibuatkan WO
}
// Plan assumes stored â‰¤ today and stored is an occurrence.
func (r Recurrence) Plan(stored, today date.Date) Plan
```

Langkah per frekuensi: `daily` = +1 hari, `weekly` = +7 hari, `custom` = +`IntervalDays` hari, `monthly` = +k bulan, `yearly` = +k tahun. Untuk `monthly` dan `yearly`, hasil `Occurrence(k)` adalah `Start` ditambah k bulan (atau kÃ—12), dengan hari dijepit ke hari terakhir bulan tujuan (31 Jan + 1 bulan = 28 atau 29 Feb, + 2 bulan = 31 Mar; 29 Feb + 1 tahun = 28 Feb). `date.Date.AddMonths` dan `AddYears` tidak boleh dipakai langsung bila hasilnya menggeser bulan (Asumsi A4); `Occurrence` memeriksa dan menjepit sendiri. `OnOrAfter` dan `Plan` mencari `k` secara aritmetika untuk langkah hari dan dengan perulangan terbatas untuk bulan dan tahun.

Properti: `Occurrence` naik ketat; `OnOrAfter(d) â‰¥ d` dan tidak ada kemunculan di antara `d` dan hasilnya; `Plan.ScheduledFor â‰¤ today < Plan.Next`; `Plan.Next` adalah kemunculan; `Plan.Skipped â‰¥ 0`.

## Generator PM

### Action `actions/maintenance_generation.go`

```go
type GenerationResult struct {
	Generated   int // WO dibuat
	Deactivated int // jadwal dinonaktifkan karena aset retired
	Failed      int
}

const maxSchedulesPerRun = 500

// GeneratePreventiveWorkOrders creates one preventive work order per due schedule.
// It is safe to run repeatedly and concurrently: each schedule is locked and re-checked.
func GeneratePreventiveWorkOrders(ctx context.Context) (GenerationResult, error)
```

Algoritma:

1. `today := date.TodayIn(ctx, ticketZone)`. Span `pm.generate` (atribut jumlah saja).
2. Ambil paling banyak 500 id jadwal `is_active = true AND next_due_at <= today` urut `next_due_at, id` tanpa kunci. Sisanya diproses pada run berikutnya.
3. Untuk setiap id, `generateOne` di dalam `db.Transaction`:
   - `LockForUpdate` baris jadwal. Bila `!is_active` atau `next_due_at > today`, selesai tanpa efek (sudah diproses proses lain).
   - Muat aset (bila ada) dan teknisi (bila `assignee_id` terisi). Bila aset `retired`: set `is_active = false`, log `deactivated` dengan `changes` `is_active {true â†’ false}` dan `reason {null â†’ "asset_retired"}`, hitung `Deactivated`, selesai.
   - `plan := recurrence.Plan(s.NextDueAt, today)`.
   - Status WO: `assigned` dengan `assigned_to = assignee_id` bila teknisi ada, `is_active`, dan role Technician (D6). Selain itu `open` tanpa teknisi dan catat `assignee_fallback` pada log jadwal bila `assignee_id` terisi.
   - `insertWorkOrder(ctx, requesterID = s.CreatedBy, input, extra{Status, AssignedTo, ScheduleID, ScheduledFor = plan.ScheduledFor})` dengan `Type = preventive`, `Priority = s.Priority`, `DueDate = plan.ScheduledFor`, `Title = "PM: " + s.Title`, `Description` berisi baris "Jadwal pemeliharaan preventif." dan, bila ada, daftar checklist.
   - Simpan jadwal: `next_due_at = plan.Next`, `last_generated_at = date.Now(ctx)`.
   - Log WO `created` (`Diff(nil, wo.Audit())` ditambah `maintenance_schedule_id {null â†’ id}`), tanpa pelaku.
   - Log jadwal `generated` (`Entity = maintenance_schedule`) dengan `next_due_at {lama â†’ baru}`, `work_order_id {null â†’ id}`, `skipped_occurrences {null â†’ n}` bila `n > 0`, dan `assignee_fallback {null â†’ true}` bila berlaku.
   - Dispatch dalam transaksi: `WorkOrderAssigned` bila `assigned` (channel admin, WO, pelapor, teknisi), selain itu `WorkOrderCreated`. Satu broadcast per WO.
4. Kegagalan satu jadwal dicatat (`slog.ErrorContext` dengan `maintenance_schedule.id`, tanpa judul), menaikkan `Failed`, dan tidak menghentikan jadwal lain. Fungsi mengembalikan `errors.Join` dari kegagalan sehingga command berstatus gagal.

Karena `RecordActivity` tidak menemukan user, `user_id` log kosong. Karena kunci baris dan pemeriksaan ulang berjalan sebelum penyisipan, run kedua pada hari yang sama tidak menemukan jadwal jatuh tempo.

### Command dan scheduler

```go
// commands/pm_generate.go
type PMGenerate struct{}
func (PMGenerate) Name() string        { return "pm:generate" }
func (PMGenerate) Description() string { return "Buat work order preventive dari jadwal PM yang jatuh tempo" }
func (PMGenerate) Run(ctx context.Context, c *console.Console) error // cetak "Dibuat: n, Dinonaktifkan: n, Gagal: n"; error bila Failed > 0

// commands/schedule.go
s.Call("pm:generate", GeneratePreventive).Hourly().WithoutOverlapping().OnOneRunner()
```

`GeneratePreventive(ctx)` adalah fungsi bernama yang memanggil action dan dipakai juga oleh `Run`, sehingga test memanggilnya langsung (`docs/scheduling.md:430-490`). Jalankan per jam agar run yang terlewat karena server mati terkejar pada jam berikutnya. `OnOneRunner` memerlukan cache bersama (`CACHE_STORE=database` di `.env`). Cron server harus memanggil `laravel schedule:run` tiap menit.

## Components and Interfaces

### Actions (`actions/maintenance_schedules.go`)

| Fungsi | Perilaku |
|---|---|
| `CreateMaintenanceSchedule(ctx, *models.MaintenanceSchedule, ScheduleInput)` | Pelaku = `created_by`. `next_due_at = recurrence.OnOrAfter(today WIB)`. Log `created`. |
| `UpdateMaintenanceSchedule(ctx, *models.MaintenanceSchedule, ScheduleInput)` | Kunci baris. Bila `frequency`, `interval_days`, atau `start_date` berubah, `next_due_at = OnOrAfter(today)`. Log `updated` hanya untuk field yang berubah, tanpa log bila tidak ada perubahan. |
| `SetScheduleActive(ctx, *models.MaintenanceSchedule, active bool)` | Kunci baris. Mengaktifkan menghitung ulang `next_due_at = OnOrAfter(today)` agar jadwal lama tidak langsung menghasilkan WO basi. Log `activated` atau `deactivated`. Tanpa perubahan, tanpa log. |
| `DeleteMaintenanceSchedule(ctx, *models.MaintenanceSchedule)` | Mengembalikan `ErrScheduleHasWorkOrders` bila `EXISTS work_orders WHERE maintenance_schedule_id = ?`. Selain itu hapus dan log `deleted`. |

`ScheduleInput` memuat field form. Aturan data (aset menentukan lokasi, teknisi aktif) divalidasi di handler seperti `resolveInput` Sprint 2. Action tidak mengulangnya di bawah kunci karena jadwal bukan alur kerja, dan generator memeriksa ulang teknisi dan aset saat membuat WO. Error domain: `ErrScheduleHasWorkOrders`, `ErrHasSchedules` (dipakai `DeleteAsset`, `DeleteLocation`, `DeleteUser`).

Konstanta baru di `actions/activity.go`: `EntityMaintenanceSchedule Entity = "maintenance_schedule"` dan `ActionGenerated Action = "generated"`.

Refaktor `actions/work_orders.go`: ekstrak penyisipan (nomor tiket + `model.Create`) menjadi

```go
type insertSpec struct {
	Requester int64; Status models.WorkOrderStatus; AssignedTo *int64
	ScheduleID *int64; ScheduledFor *date.Date
}
func insertWorkOrder(ctx context.Context, in WorkOrderInput, spec insertSpec) (models.WorkOrder, error)
```

`CreateWorkOrder` memanggilnya dengan `Requester = actor.ID`, `Status = open`. Perilaku, log, dan broadcast `CreateWorkOrder` tidak berubah, dan seluruh test Sprint 2 harus tetap lulus.

### Policies (`policies/maintenance_schedule.go`, `policies/report.go`)

| Ability | Aturan |
|---|---|
| `ViewAnyMaintenanceSchedule()` | Admin dan Technician; Requester ditolak (403). |
| `ViewMaintenanceSchedule(s)` | Admin; Technician bila `s.AssigneeID == user.ID`; selain itu `auth.DenyAsNotFound()` (404). |
| `ManageMaintenanceSchedules()` | Admin saja. Dipakai create, store, edit, update, destroy, dan activation. |
| `ViewReports()` | Admin saja. |

`policies.Permissions` mendapat tiga flag: `view_schedules` (`ViewAnyMaintenanceSchedule`), `manage_schedules` (`ManageMaintenanceSchedules`), `view_reports` (`ViewReports`). Totalnya sepuluh flag. Guest dan kegagalan `policies.For` tetap mengembalikan semua flag `false`.

### Handlers dan route

| Method | Path | Nama route | Handler | Otorisasi |
|---|---|---|---|---|
| GET | `/maintenance-schedules` | `maintenance-schedules.index` | `maintenanceschedules.Index` | `ViewAnyMaintenanceSchedule`; baris dibatasi `visibleSchedules` |
| GET | `/maintenance-schedules/create` | `.create` | `Create` | `ManageMaintenanceSchedules` |
| POST | `/maintenance-schedules` | `.store` | `Store` | `ManageMaintenanceSchedules` |
| GET | `/maintenance-schedules/{maintenance_schedule}` | `.show` | `Show` | `ViewMaintenanceSchedule` |
| GET | `/maintenance-schedules/{maintenance_schedule}/edit` | `.edit` | `Edit` | `ManageMaintenanceSchedules` |
| PUT/PATCH | `/maintenance-schedules/{maintenance_schedule}` | `.update` | `Update` | `ManageMaintenanceSchedules` |
| DELETE | `/maintenance-schedules/{maintenance_schedule}` | `.destroy` | `Destroy` | `ManageMaintenanceSchedules` |
| POST | `/maintenance-schedules/{maintenance_schedule}/activation` | `maintenance-schedules.activation.store` | `maintenancescheduleactivations.Store` | `ManageMaintenanceSchedules` |
| DELETE | `/maintenance-schedules/{maintenance_schedule}/activation` | `maintenance-schedules.activation.destroy` | `maintenancescheduleactivations.Destroy` | `ManageMaintenanceSchedules` |
| GET | `/reports` | `reports.index` | `reports.Index` | `ViewReports` |
| GET | `/reports/export` | `reports.export` | `reports.Export` | `ViewReports` |

Semua route berada di grup `auth.Authenticate`. `POST` activation mengaktifkan dan `DELETE` menonaktifkan, mengikuti `users.activation.*`. Urutan di handler yang menerima parameter: `model.FromRoute` â†’ `ViewMaintenanceSchedule` (404) â†’ ability kelola (403) â†’ validasi (422). Request ke `/broadcasting/auth` tetap 403 untuk channel yang tidak berhak (tidak berubah).

#### Form jadwal

```go
type Input struct {
	Title        string          `json:"title"`
	Checklist    string          `json:"checklist"`
	AssetID      *int64          `json:"asset_id"`
	LocationID   *int64          `json:"location_id"`
	AssigneeID   *int64          `json:"assignee_id"`
	Priority     models.Priority `json:"priority"`
	Frequency    models.Frequency `json:"frequency"`
	IntervalDays *int            `json:"interval_days"`
	StartDate    *date.Date      `json:"start_date"`
}
```

Aturan deklaratif: `title` wajib dan maks 140; `checklist` maks 2000; `priority` dan `frequency` wajib dan `In(...)`; `start_date` wajib dan tanggal valid; `interval_days` wajib bila `frequency = custom` (1â€“365) dan harus kosong selain itu; `asset_id`, `location_id`, `assignee_id` memakai `model.Exists`. Aturan data di handler: pilih aset atau lokasi ("Pilih aset atau lokasi."), aset `retired` ditolak ("Aset sudah tidak digunakan."), lokasi harus sama dengan lokasi aset ("Lokasi harus sama dengan lokasi aset."), lokasi diturunkan dari aset, `assignee_id` harus teknisi aktif ("Pilih teknisi yang aktif.").

#### Props

```go
type ScheduleRow struct {
	ID int64; Title string; Frequency models.Frequency; IntervalDays *int
	NextDueAt date.Date; IsActive bool; IsDue bool // IsDue: next_due_at â‰¤ hari ini WIB dan aktif
	Priority models.Priority
	Asset *AssetRef; Location *LocationRef; Assignee *UserRef
}
type IndexPage struct {
	Schedules   *pagination.Paginator[ScheduleRow] `json:"schedules"`
	Filters     Filters   `json:"filters"`   // q, status (active|inactive), frequency, assigned_to (Admin), page
	Options     Options   `json:"options"`
	Technicians []UserRef `json:"technicians,omitzero"` // hanya Admin
}
type ShowPage struct {
	Schedule    ScheduleDetail  `json:"schedule"`      // + checklist_items []string, creator, last_generated_at, can{update, delete, toggle}
	WorkOrders  []WorkOrderRow  `json:"work_orders"`   // 10 WO terbaru dari jadwal ini, dibatasi VisibleTo
	Timeline    *inertia.Prop   `json:"timeline"`      // Defer, 50 entri, tanpa user untuk "Sistem"
}
```

`FormPage` untuk `Create` dan `Edit` memuat aset non-`retired`, lokasi, teknisi aktif, dan opsi. `checklist_items` memecah `checklist` per baris, membuang baris kosong, dan dikirim sebagai teks biasa. Halaman React menampilkannya sebagai daftar tanpa `dangerouslySetInnerHTML`.

#### Dashboard

`handlers/dashboard` menambah dua prop deferred tanpa mengubah `stats` (hitungan aset per status yang sudah ada dan hanya untuk `view_asset_details`):

```go
type Kpi struct {
	ActiveWorkOrders    int      `json:"active_work_orders"`
	OverdueWorkOrders   int      `json:"overdue_work_orders"`
	CompletedThisMonth  int      `json:"completed_this_month"`
	MttrHours           *float64 `json:"mttr_hours"`
	PMDueSoon           *int     `json:"pm_due_soon,omitzero"` // hanya bila view_schedules: jadwal aktif jatuh tempo â‰¤ 7 hari
}
type TopAsset struct {
	ID int64; AssetCode string; Name string; Location *LocationRef; Failures int
}
Page{ UserName, Stats, Kpi *inertia.Prop `json:"kpi"`, TopAssets *inertia.Prop `json:"top_assets,omitzero"` }
```

`kpi` memakai `inertia.Defer(...).LiveOn(listChannel(user), WorkOrderCreated, WorkOrderAssigned, WorkOrderStatusUpdated, WorkOrderUpdated).Throttle(5 * time.Second)`. `top_assets` hanya dikirim bila `view_asset_details` (Admin dan Technician).

Definisi, dihitung di atas `VisibleTo(user, q)` (D8) dengan batas WIB dari Go:

| Metrik | Definisi |
|---|---|
| `active_work_orders` | `status NOT IN ('completed','cancelled')` |
| `overdue_work_orders` | aktif dan `due_date < hari ini (WIB)` |
| `completed_this_month` | `status = 'completed'` dan `completed_at` pada `[awal bulan WIB, awal bulan berikut WIB)` |
| `mttr_hours` | `avg(completed_at âˆ’ started_at)` dalam jam, WO `corrective` `completed` dengan `completed_at` bulan ini dan `started_at` tidak null; dibulatkan satu desimal; Requester selalu `null` dan UI menyembunyikannya |
| `top_assets` | 5 aset dengan jumlah WO `corrective` terbanyak yang `created_at`-nya dalam 90 hari terakhir, `asset_id` tidak null; urut `failures desc, asset_code asc` |
| `pm_due_soon` | jadwal aktif (dibatasi `visibleSchedules`) dengan `next_due_at â‰¤ hari ini + 7` |

Satu query agregat dengan `count(*) FILTER (WHERE â€¦)` menghitung tiga hitungan pertama. `top_assets` tidak dibatasi `VisibleTo` untuk Technician karena aset terlihat oleh semua staf (Sprint 1); statistik WO miliknya tetap lewat `VisibleTo`.

#### Laporan

```go
type Filters struct {
	From *date.Date `json:"from"`; To *date.Date `json:"to"`
	LocationID int64 `json:"location_id"`; Type models.WorkOrderType `json:"type"`; Page int `json:"page"`
}
```

Bawaan: `from` = tanggal 1 bulan ini WIB, `to` = hari ini WIB. Nilai tidak valid diabaikan (`r.QueryInto`). Bila `to < from`, keduanya ditukar. `location_id` mencakup lokasi itu dan seluruh turunannya. Filter tanggal berlaku pada `created_at âˆˆ [from 00:00 WIB, to+1 00:00 WIB)`, sama dengan Index WO.

```go
type Summary struct {
	Total, Completed, Cancelled, Active, Overdue int
	MttrHours *float64
	ByStatus  map[models.WorkOrderStatus]int // enam status, 0 bila kosong
	ByType    map[models.WorkOrderType]int
}
type ReportPage struct {
	Filters    Filters
	Options    Options                              // tipe, pohon lokasi
	Summary    *inertia.Prop `json:"summary"`        // Defer
	TopAssets  *inertia.Prop `json:"top_assets"`     // Defer, 10 aset, WO corrective dalam filter
	WorkOrders *pagination.Paginator[WorkOrderRow]  // 15 per halaman, urut created_at desc, id desc
}
```

`MttrHours` dihitung hanya dari WO `corrective` `completed` dalam filter, sehingga filter `type = preventive` menghasilkan `null`.

#### Ekspor CSV

`GET /reports/export` memakai filter yang sama. Urutan: `ViewReports` (403 bukan Admin; guest diarahkan ke login) â†’ baca filter â†’ `Count`. Bila lebih dari 50.000 baris, redirect ke `reports.index` dengan filter yang sama dan toast error "Data terlalu banyak (maksimal 50.000 baris). Persempit rentang tanggal atau filter." Selain itu:

```go
return web.StreamDownload(name, func(w io.Writer) error {
	w.Write(bom)                                  // "\xEF\xBB\xBF" agar Excel membaca UTF-8
	out := csv.NewWriter(w)
	out.Write(headers)
	for wo, err := range q.With("asset").With("location").With("requester").With("assignee").LazyByID(ctx, 500) { â€¦ out.Write(row) }
	out.Flush(); return out.Error()
})
```

Nama berkas `laporan-work-order-{from}-{to}.csv`. Kolom (judul Indonesia): Nomor Tiket, Judul, Tipe, Prioritas, Status, Kode Aset, Nama Aset, Kode Lokasi, Nama Lokasi, Pelapor, Teknisi, Tenggat, Dibuat, Dimulai, Selesai, Durasi (jam). Deskripsi, catatan penyelesaian, email, dan path lampiran tidak diekspor. Tipe, prioritas, dan status memakai label Indonesia dari peta di `handlers/reports`. Waktu ditulis `2006-01-02 15:04` dalam WIB. `Durasi (jam)` angka satu desimal untuk WO yang punya `started_at` dan `completed_at`, selain itu kosong.

**Penjaga formula injection** (`support/csvsafe`):

```go
// Cell neutralises a text cell a spreadsheet could execute as a formula.
func Cell(s string) string {
	t := strings.TrimLeft(s, " ")
	if t != "" && strings.ContainsRune("=+-@\t\r", rune(t[0])) { return "'" + s }
	return s
}
```

Semua sel bertipe teks (judul, kode dan nama aset, kode dan nama lokasi, nama pelapor dan teknisi) melewati `csvsafe.Cell`. Sel yang diisi kode (tanggal, durasi, label enum) dibuat server dan tidak diawali karakter berbahaya. Penulisan kutip, koma, dan baris baru ditangani `encoding/csv`. Otorisasi dan hitungan dicek sebelum `StreamDownload` karena setelah header terkirim status tidak bisa diubah.

## Struktur Halaman Frontend

Gaya mengikuti Sprint 1 dan 2: palet `gray`, sidebar putih, tombol utama `bg-gray-900`, tombol bahaya `bg-red-600`, kode memakai `font-mono tabular-nums`, teks Indonesia, visibilitas hanya dari `auth.can` dan flag `can` pada props (tanpa perbandingan string role).

| Berkas | Isi |
|---|---|
| `resources/js/pages/PreventiveMaintenance/Index.tsx`, `components/maintenance/ScheduleFilters.tsx` | Tabel (â‰¥ `md`) dan kartu (< `md`): judul, aset atau lokasi, frekuensi ("Setiap hari", "Setiap 14 hari"), jatuh tempo berikutnya (merah "Jatuh tempo" bila `is_due`), teknisi, badge Aktif atau Nonaktif. Filter: pencarian (debounce 300 ms), status, frekuensi, teknisi (hanya `manage_schedules`). Tombol "Tambah jadwal" dari `manage_schedules`. |
| `PreventiveMaintenance/Create.tsx`, `Edit.tsx`, `components/maintenance/ScheduleForm.tsx` | Form satu kolom: judul, aset (pencarian, mengunci lokasi), lokasi, frekuensi (select, `interval_days` muncul untuk "Interval hari"), tanggal mulai, prioritas, teknisi, checklist (textarea dengan penghitung 2000). Pratinjau "Jatuh tempo berikutnya" dihitung di server setelah simpan, bukan di klien. |
| `PreventiveMaintenance/Show.tsx` | Ringkasan, daftar checklist, daftar WO terbaru (kode tiket menaut), `<Deferred data="timeline">` (pelaku kosong tampil "Sistem"), tombol Ubah, Nonaktifkan atau Aktifkan (`ConfirmDialog`), Hapus (`ConfirmDialog`), sesuai flag `can`. |
| `pages/Dashboard.tsx` | Tambah bagian "Ringkasan work order" (kartu aktif, terlambat, selesai bulan ini, MTTR, dan jadwal PM â‰¤ 7 hari bila ada) dengan `<Deferred data="kpi">` dan skeleton, serta tabel "Aset paling sering rusak" dengan `<Deferred data="top_assets">`. Bagian "Ringkasan aset per status" tidak berubah. |
| `pages/Reports/Index.tsx`, `components/reports/ReportFilters.tsx` | Filter dari/sampai, lokasi, tipe; kartu ringkasan, rincian status dan tipe, tabel aset paling sering rusak, tabel WO dengan `Pagination`; tombol "Unduh CSV" berupa tautan `<a href="/reports/export?â€¦">` dengan filter aktif. |
| `components/Sidebar.tsx` | Menu "Preventive Maintenance" (`/maintenance-schedules`, bila `view_schedules`) setelah Work Order, dan "Laporan" (`/reports`, bila `view_reports`) setelah Lokasi. |
| `types/index.ts`, `lib/labels.ts` | `Permissions` sepuluh flag, tipe jadwal, KPI, laporan, label frekuensi dan aksi log baru (`generated`, entitas `maintenance_schedule`). |

Pada halaman WO `Show`, jadwal asal ditampilkan sebagai tautan "Dibuat dari jadwal PM" hanya bila `ViewMaintenanceSchedule` lolos untuk pengguna itu. Kolom mentah `maintenance_schedule_id` tidak dikirim.

## Seeder dan Factory

Seeder `cmms` diperluas (idempoten, menolak `production`, satu transaksi, langsung lewat model, tanpa `activity_logs`). Lima jadwal demo, dicari lewat `title` + `created_by`:

| Judul | Aset atau lokasi | Frekuensi | Teknisi | Status | `next_due_at` |
|---|---|---|---|---|---|
| Inspeksi genset mingguan | AST-0004 | weekly | `technician2@cmms.test` | aktif | hari ini |
| Servis kompresor bulanan | AST-0003 | monthly | `technician@cmms.test` | aktif | hari ini âˆ’ 2 |
| Pembersihan filter AC kantor | AST-0006 | custom 14 hari | tanpa teknisi | aktif | hari ini + 5 |
| Pengecekan APAR gedung produksi | lokasi `GP` | custom 30 hari | `technician@cmms.test` | aktif | hari ini + 20 |
| Kalibrasi CNC tahunan | AST-0001 | yearly | tanpa teknisi | nonaktif | hari ini + 90 |

`created_by` adalah `admin@cmms.test`. Seeder tidak membuat WO PM; operator mencobanya dengan `laravel pm:generate`. Jumlah akun (5), lokasi (10), aset (12), dan WO (8) tidak berubah. Factory `database/factories/maintenance_schedule.go` menyediakan `MaintenanceSchedule` dengan state `Weekly`, `Monthly`, `Custom(n)`, `DueOn(date)`, `ScheduleInactive`, `ScheduleAssignedTo(user)`, dan `ScheduleWithAsset(asset)`.

## Correctness Properties

**Property 1: Kemunculan jadwal benar dan tanpa drift.** Untuk setiap `Recurrence` acak dan tanggal acak: `Occurrence` naik ketat; hari `monthly` dan `yearly` dijepit ke hari terakhir bulan tanpa drift (31 Jan â†’ 28/29 Feb â†’ 31 Mar); `OnOrAfter(d) â‰¥ d` tanpa kemunculan di antaranya; `Plan.ScheduledFor â‰¤ today < Plan.Next`, keduanya kemunculan, dan `Skipped` sama dengan banyaknya kemunculan antara `stored` dan `ScheduledFor`.
**Validates: Requirements 2.1â€“2.7**

**Property 2: Generator idempoten.** Menjalankan `GeneratePreventiveWorkOrders` berulang kali, dan secara bersamaan dari beberapa goroutine, pada hari yang sama menghasilkan tepat satu WO per jadwal jatuh tempo dan per `scheduled_for`; `work_order_counters` naik sekali per WO; `next_due_at` maju sekali; run berikutnya tidak mengubah apa pun, tidak menulis log, dan tidak mengirim broadcast.
**Validates: Requirements 3.8, 4.1â€“4.4**

**Property 3: WO otomatis memenuhi invarian.** Setiap WO hasil generator bertipe `preventive`, `requester_id = created_by`, `due_date = scheduled_for`, berstatus `assigned` dengan teknisi aktif atau `open` tanpa teknisi, lolos seluruh CHECK tabel `work_orders`, dan punya tepat satu log `created` tanpa `user_id`, tepat satu log `generated` pada jadwal, dan tepat satu broadcast.
**Validates: Requirements 3.1â€“3.7, 15.1, 15.2**

**Property 4: Kegagalan terisolasi dan atomik.** Bila satu jadwal gagal di tengah (dipicu trigger database), tidak ada WO, kenaikan counter, log, atau perubahan jadwal untuk jadwal itu, sedangkan jadwal lain tetap diproses dan hasilnya melaporkan `Failed`.
**Validates: Requirements 3.9, 4.5**

**Property 5: Isolasi akses per role.** Untuk setiap pasangan pengguna Ã— jadwal Ã— route acak: Admin melihat semua; Technician hanya jadwal yang `assignee_id`-nya dirinya (selain itu 404) dan 403 pada route kelola; Requester 403 pada daftar PM dan laporan serta 404 pada detail jadwal; guest diarahkan ke login. Data yang dikembalikan tidak memuat jadwal milik pihak lain.
**Validates: Requirements 7.1â€“7.7, 10.2, 11.1**

**Property 6: KPI cocok dengan oracle.** Untuk data WO acak lintas role, bulan, dan zona waktu, setiap metrik dashboard dan laporan sama dengan nilai yang dihitung ulang di Go dari baris yang terlihat, termasuk batas bulan WIB, `due_date` hari ini yang tidak terlambat, dan MTTR `null` tanpa data.
**Validates: Requirements 9.1â€“9.8, 10.3â€“10.6**

**Property 7: CSV aman.** Untuk string acak yang memuat awalan `=`, `+`, `-`, `@`, tab, CR, spasi di depan, kutip, koma, dan baris baru pada judul, nama aset, dan nama pengguna, hasil `encoding/csv` membaca balik tepat satu catatan per WO dengan jumlah kolom tetap, dan tidak ada sel teks yang diawali karakter formula.
**Validates: Requirements 11.4â€“11.7**

**Property 8: Perubahan jadwal tercatat dan jejak tidak bocor.** Setiap create, update bermakna, aktivasi, penonaktifan, dan hapus jadwal menulis tepat satu log dengan `user_id` pelaku dan `changes` hanya field yang berubah; isi `checklist` tidak pernah masuk log; update tanpa perubahan tidak menulis log.
**Validates: Requirements 6.4â€“6.9, 15.3, 15.4**

## Error Handling

| Kondisi | Respons | Pesan | Efek |
|---|---|---|---|
| Form jadwal tidak valid | 422 per field | pesan validasi | tidak ada perubahan |
| Aset `retired` / lokasi beda dari aset / teknisi nonaktif | 422 `asset_id` / `location_id` / `assignee_id` | "Aset sudah tidak digunakan." / "Lokasi harus sama dengan lokasi aset." / "Pilih teknisi yang aktif." | tidak ada |
| Technician atau Requester membuka route kelola atau laporan | 403 | halaman 403 | tidak ada |
| Jadwal bukan milik Technician, atau Requester membuka detail | 404 | halaman 404 | tidak ada |
| Hapus jadwal yang sudah menghasilkan WO | redirect ke `maintenance-schedules.show` + toast error | "Jadwal sudah menghasilkan work order. Nonaktifkan jadwal sebagai gantinya." | tidak ada |
| Hapus aset / lokasi / pengguna yang dirujuk jadwal | redirect ke index + toast error | "Aset memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu." / "Lokasi memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu." / pesan pengguna sesuai `ErrHasActivity` | tidak ada |
| Generator: aset `retired` | jadwal dinonaktifkan | log `deactivated` dengan `reason = asset_retired` | tanpa WO |
| Generator: teknisi nonaktif | WO `open` tanpa teknisi | log jadwal memuat `assignee_fallback` | WO tetap dibuat |
| Generator: error database pada satu jadwal | rollback jadwal itu, `slog.Error` dengan `maintenance_schedule.id`, command berstatus gagal | tanpa judul atau nama di log | jadwal lain tetap diproses |
| Ekspor lebih dari 50.000 baris | redirect ke `reports.index` + toast error | "Data terlalu banyak (maksimal 50.000 baris). Persempit rentang tanggal atau filter." | tidak ada berkas |
| Ekspor oleh non-Admin | 403 | halaman 403 | tidak ada berkas |
| Error saat streaming CSV | koneksi terputus, `slog.Error` | â€” | status sudah terkirim |

## Testing Strategy

- Property test ditulis sebagai test tabel dengan generator `math/rand/v2` ber-seed tetap lewat `newRand(stream)` (`access_property_test.go`). Pesan gagal mencetak seed dan data.
- **Generator PM (wajib):** `tests/feature/maintenance_generation_test.go` memanggil `commands.GeneratePreventive(client.Context())` dan `client.Command("pm:generate")` dengan `client.TravelTo` untuk mengatur hari. Mencakup Property 2, 3, dan 4 (idempoten, serial dan paralel; nilai bawaan; fallback teknisi nonaktif; aset `retired`; catch-up; jadwal nonaktif dan jadwal masa depan tidak disentuh; log tanpa pelaku; satu broadcast dengan `broadcasttest.New`).
- **Aturan kemunculan (wajib, tabel + acak):** `tests/feature/schedule_rules_test.go` (Property 1).
- **CRUD, RBAC, dan audit (wajib):** `maintenance_schedule_handler_test.go` (validasi, aturan data, recompute `next_due_at`, aktivasi, hapus, log) dan penambahan semua route baru ke `protectedRoutes` (`access_property_test.go`) serta matriks `rbac_test.go` (Property 5, 8).
- **Dashboard dan laporan (wajib):** `dashboard_test.go` diperluas, `report_test.go` (Property 6).
- **CSV (wajib):** `report_export_test.go` dan `support/csvsafe` (Property 7), termasuk 403 non-Admin, batas baris, header `Content-Disposition`, BOM, dan filter.
- **Seeder (wajib):** `seeder_test.go` menegaskan lima jadwal, idempotensi, dan hitungan lama tidak berubah.
- Test Sprint 1 dan 2 tidak diubah kecuali `auth_test.go` (sepuluh flag, tiga tempat), `dashboard_test.go`, dan `seeder_test.go` yang memang terdampak.
- Real-time dan tampilan di browser diperiksa manual oleh pengguna (`npm run dev`, `laravel reverb:start`, `laravel schedule:work` untuk scheduler).

## Asumsi yang diverifikasi saat implementasi

| # | Asumsi | Verifikasi | Fallback |
|---|---|---|---|
| A1 | `s.Call(name, fn).Hourly().WithoutOverlapping().OnOneRunner()` tersedia (`scheduling.md:163-271`). | Baca docs dan `schedule:list`. | Hilangkan `OnOneRunner`; idempotensi tetap dijamin D1. |
| A2 | API flag dan output command: `console.Console` (`Line`, `Info`, `Error`) dan `client.Command("pm:generate")`. | `docs/console.md`, contoh `commands/inspire.go`. | Uji lewat fungsi bernama saja. |
| A3 | `schema.Alter` mendukung `ForeignID`, `Date`, `Unique(colsâ€¦).Name`, `Index`, dan `Check`. | `schema.md`, `migrations.md`. | `db.Exec` dengan SQL setara di migrasi. |
| A4 | `date.Date` punya `AddDays`, `AddMonths`, `AddYears`, `Before`, `After`, `DaysUntil`, `In`; perbandingan kesamaan dengan `==`. Perilaku `AddMonths` di akhir bulan belum pasti. | Test kecil sebelum dipakai. | Hitung bulan sendiri dari `time.Date`. |
| A5 | `web.StreamDownload` dan `LazyByID` dengan eager load `With` (`responses.md:593-630`, `queries.md:160-204`). | Docs dan test ekspor. | `ChunkByID`. |
| A6 | `SelectRaw` dengan `count(*) FILTER (WHERE â€¦)` dan argumen berurutan, hasil ke struct lewat `Get[T]`. | Pola `statusCounts` Sprint 2. | Beberapa query `Count`. |
| A7 | `event.Dispatch(broadcast.ToOthers(ctx), â€¦)` aman tanpa request (Sprint 2 A5). | Test generator dengan `broadcasttest`. | `event.Dispatch(ctx, â€¦)`. |
| A8 | `Defer(...).LiveOn(...)` dapat dipasang pada `kpi` seperti `timeline` di Sprint 2. | Test Show Sprint 2 sebagai contoh. | Hapus `LiveOn`; KPI dimuat ulang saat navigasi. |
