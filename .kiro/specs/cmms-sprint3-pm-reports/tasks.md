# Implementation Plan: CMMS Sprint 3 â€” Preventive Maintenance, Dashboard KPI, dan Laporan

## Overview

Implementasi dalam Go (Laravel Go `go.laravel.com v0.3.0`) dan React + TypeScript (Inertia), mengikuti `design.md` dan `requirements.md` pada spec ini. Bila keduanya berbeda, `design.md` menjadi acuan. Urutannya: migrasi, model, dan aturan kemunculan murni; actions (CRUD jadwal, refaktor penyisipan WO, generator); policy dan permission; command dan scheduler; handler jadwal PM; dashboard KPI; laporan dan ekspor CSV; frontend; seeder.

Aturan umum untuk setiap task:

- **Docs dulu.** Jangan menebak API framework. Baca docs v0.3.0 di `~/go/pkg/mod/go.laravel.com@v0.3.0/docs` (`scheduling.md`, `console.md`, `testing.md`, `queries.md`, `responses.md`, `schema.md`, `migrations.md`, `inertia.md`, `authorization.md`, `factories.md`) dan skill terkait di `.agents/skills/` sebelum menulis kode. Periksa `go.mod` dan kode sibling sebelum menambah import. Verifikasi Asumsi A1â€“A8 di design pada task yang memakainya, dan pakai fallback yang tertulis bila gagal.
- **Konvensi.** Handler tipis, satu paket per resource, paket sub-resource untuk aksi non-CRUD. Setiap aksi tulis melewati policy lalu action di `actions/` yang membungkus `db.Transaction` + `RecordActivity`, dengan `event.Dispatch` di dalam transaksi. Teks UI berbahasa Indonesia, nama kode berbahasa Inggris. Tema visual mengikuti Sprint 1 dan 2 (palet `gray`, sidebar putih, tombol utama `bg-gray-900`).
- **Dependency.** Tidak ada dependency Go maupun npm baru.
- **Test Sprint 1 dan 2** tidak diubah kecuali yang disebut eksplisit (`auth_test.go`, `dashboard_test.go`, `seeder_test.go`, `access_property_test.go`, `rbac_test.go`). Seluruh test Sprint 2 harus tetap lulus setelah refaktor `insertWorkOrder`.
- **Lingkungan.** Perintah Go di WSL non-login butuh `/usr/local/go/bin` di `PATH` (mis. `wsl -d Ubuntu --cd /home/rizkuy/belajar-go -- env PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin go build .`). Perintah npm lewat `wsl -d Ubuntu --cd /home/rizkuy/belajar-go -- env PATH=/home/rizkuy/.nvm/versions/node/v24.18.1/bin:/usr/local/bin:/usr/bin:/bin npm run <script>`. Jangan menjalankan `npm run dev`, `reverb:start`, atau `schedule:work` dari agen.

## Tasks

- [x] 1. Migrasi, model, dan aturan kemunculan
  - [x] 1.1 Buat dua migrasi maju-saja dan daftarkan di `migrations.go`
    - `2026_03_01_000001_create_maintenance_schedules_table` dan `2026_03_01_000002_add_schedule_columns_to_work_orders_table` persis seperti design (kolom, CHECK `interval`, indeks, kolom `maintenance_schedule_id` + `scheduled_for`, indeks unik `work_orders_schedule_occurrence_unique`, CHECK pasangan, indeks `completed_at`)
    - Verifikasi Asumsi A3 (`Check` dan `Unique` pada `schema.Alter`); pakai `db.Exec` bila tidak tersedia. Jalankan `go run . migrate` dan periksa skema di PostgreSQL
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [x] 1.2 Buat model `MaintenanceSchedule` dan perluas `WorkOrder`
    - `models/maintenance_schedule.go`: tipe `Frequency`, `Frequencies`, struct dengan relasi `Asset`, `Location`, `Assignee`, `Creator`, `Audit()` (`checklist` hanya boolean)
    - `models/work_order.go`: tambah `MaintenanceScheduleID *int64` dan `ScheduledFor *date.Date` (`json:"-"`); `WorkOrder.Audit()` tidak berubah
    - _Requirements: 1.1, 1.4, 6.10_

  - [x] 1.3 Implementasi aturan kemunculan murni
    - `models/schedule_rules.go`: `Recurrence{Start, Frequency, IntervalDays}` dengan `Occurrence(k)`, `OnOrAfter(d)`, `Plan(stored, today)`; bulan dan tahun dihitung dari `Start` dengan penjepitan hari terakhir bulan (D4). Verifikasi perilaku `date.Date.AddMonths`/`AddYears` (Asumsi A4) dengan test kecil sebelum memakainya
    - Tanpa akses database
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.7_

  - [x] 1.4 Buat factory `MaintenanceSchedule`
    - `database/factories/maintenance_schedule.go`: `For("location", Location)`, `For("creator", User.State(AsAdmin))`; state `Weekly`, `Monthly`, `Custom(n)`, `DueOn(date)`, `ScheduleInactive`, `ScheduleAssignedTo(user)`, `ScheduleWithAsset(asset)` (menyamakan lokasi; awalan `Schedule` karena `Inactive`, `AssignedTo`, dan `WithAsset` sudah dipakai paket `factories`); `start_date` dan `next_due_at` konsisten
    - _Requirements: 1.1_

  - [x] 1.5 Tulis test aturan kemunculan
    - `tests/feature/schedule_rules_test.go`: tabel kasus tetap (31 Jan bulanan â†’ 28 atau 29 Feb â†’ 31 Mar, 29 Feb tahunan, `custom` 14 hari, `Plan` dengan satu dan banyak Occurrence terlewat, `stored == today`) dan generator acak ber-seed (`newRand`) untuk Property 1 (naik ketat, `OnOrAfter` minimal, `ScheduledFor â‰¤ today < Next`, `Skipped`)
    - **Property 1: Kemunculan jadwal benar dan tanpa drift**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 2.5, 2.7**

  - [ ]* 1.6 Tulis test skema jadwal
    - `tests/feature/maintenance_schedule_schema_test.go`: CHECK `interval_days` (custom tanpa interval, non-custom dengan interval, 0 dan 366), CHECK pasangan `maintenance_schedule_id`/`scheduled_for`, indeks unik menolak WO kedua pada `(jadwal, tanggal)` yang sama tetapi menerima WO biasa tanpa jadwal berulang kali, `RestrictOnDelete` pada aset, lokasi, dan pengguna
    - _Requirements: 1.2, 1.4, 1.5_

- [x] 2. Actions
  - [x] 2.1 Tambah konstanta audit dan ekstrak `insertWorkOrder`
    - `actions/activity.go`: `EntityMaintenanceSchedule Entity = "maintenance_schedule"` dan `ActionGenerated Action = "generated"` (keduanya â‰¤ 30 karakter)
    - `actions/work_orders.go`: ekstrak nomor tiket + `model.Create` menjadi `insertWorkOrder(ctx, in WorkOrderInput, spec insertSpec)`; `CreateWorkOrder` memanggilnya dengan `Requester = actor.ID` dan `Status = open`. Perilaku, log, dan broadcast tidak berubah; jalankan seluruh test Sprint 2
    - _Requirements: 3.2, 15.1_

  - [x] 2.2 Implementasi CRUD jadwal
    - `actions/maintenance_schedules.go`: `ScheduleInput`, `CreateMaintenanceSchedule`, `UpdateMaintenanceSchedule` (hitung ulang `next_due_at` bila `frequency`, `interval_days`, atau `start_date` berubah; tanpa log bila tidak ada perubahan), `SetScheduleActive` (aktivasi menghitung ulang `next_due_at`; tanpa log bila tidak berubah), `DeleteMaintenanceSchedule`; `ErrScheduleHasWorkOrders`, `ErrHasSchedules`
    - Semua dalam `db.Transaction` + `RecordActivity` dengan `Diff(before.Audit(), after.Audit())`; "hari ini" dari `date.TodayIn(ctx, ticketZone)`
    - _Requirements: 2.6, 6.1, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10, 6.11, 15.3, 15.4_

  - [x] 2.3 Implementasi generator PM
    - `actions/maintenance_generation.go`: `GenerationResult`, `GeneratePreventiveWorkOrders(ctx)` dan `generateOne` persis seperti design (ambil â‰¤ 500 id jatuh tempo, satu `db.Transaction` per jadwal, `LockForUpdate` + periksa ulang, cabang aset `retired`, `Plan`, status `assigned` atau `open` dengan `assignee_fallback`, `insertWorkOrder` dengan `requester = created_by`, simpan jadwal, log `created` pada WO dengan `maintenance_schedule_id`, log `generated` pada jadwal, satu dispatch `WorkOrderAssigned` atau `WorkOrderCreated`)
    - Kegagalan satu jadwal dicatat dengan `slog.ErrorContext` (hanya ID), dihitung `Failed`, dan digabung dengan `errors.Join`; span `pm.generate` dengan atribut jumlah saja
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8, 3.9, 3.10, 4.1, 4.2, 4.3, 4.4, 4.5, 15.1, 15.2, 15.5, 15.6_

  - [x] 2.4 Tolak hapus aset, lokasi, dan pengguna yang dirujuk jadwal
    - `actions/assets.go` (`DeleteAsset`) dan `actions/locations.go` (`DeleteLocation`): setelah pemeriksaan work order, `EXISTS maintenance_schedules WHERE asset_id = ?` / `location_id = ?` mengembalikan `ErrHasSchedules` tanpa log `deleted`
    - `actions/users.go` (`DeleteUser`): perluas guard yang menghasilkan `ErrHasActivity` agar juga memeriksa `created_by` dan `assignee_id` pada jadwal; baca implementasi guard yang ada lebih dulu. Test Sprint 1 dan 2 tetap lulus tanpa diubah
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5_

- [x] 3. Policy, permission, dan helper bersama
  - [x] 3.1 Buat policy jadwal dan laporan
    - `policies/maintenance_schedule.go`: `ViewAnyMaintenanceSchedule`, `ViewMaintenanceSchedule(s)` (`auth.DenyAsNotFound` untuk non-Admin yang bukan teknisi jadwal), `ManageMaintenanceSchedules`; `policies/report.go`: `ViewReports`; pakai `allowRoles` dan `adminOnly`
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 10.2, 11.1_

  - [x] 3.2 Perluas `Permissions` dan tipe TypeScript
    - `policies/permissions.go`: tambah `view_schedules`, `manage_schedules`, `view_reports` lewat `auth.Can` (sepuluh flag); guest dan kegagalan `policies.For` tetap semua `false`
    - `resources/js/types/index.ts`: `Permissions` sepuluh flag
    - _Requirements: 12.1, 12.2, 12.4_

  - [x] 3.3 Perbarui `auth_test.go` untuk sepuluh flag
    - `tests/feature/auth_test.go`: peta per role (Admin semua true; Technician `view_schedules` true, `manage_schedules` dan `view_reports` false; Requester ketiganya false), assertion guest, dan `Count("auth.can", 10)` di tiga tempat
    - _Requirements: 12.1, 12.2_

  - [x] 3.4 Ekspor helper bersama dari `handlers/workorders`
    - Ganti nama `visibleTo` menjadi `VisibleTo`, `listChannel` menjadi `ListChannel`, dan ekspor `WIB` (atau helper hari ini WIB); perbarui seluruh pemakaian. Tanpa perubahan perilaku; test Sprint 2 tetap lulus
    - _Requirements: 9.1, 9.8_

- [x] 4. Command dan scheduler
  - [x] 4.1 Buat command `pm:generate` dan daftarkan jadwalnya
    - `commands/pm_generate.go`: `PMGenerate` (`Name`, `Description`, `Run`) dan fungsi bernama `GeneratePreventive(ctx) error`; cetak "Dibuat: n, Dinonaktifkan: n, Gagal: n"; error bila `Failed > 0`
    - `commands/commands.go`: tambahkan ke `All`. `commands/schedule.go`: `s.Call("pm:generate", GeneratePreventive).Hourly().WithoutOverlapping().OnOneRunner()` (Asumsi A1; fallback tanpa `OnOneRunner`). Verifikasi dengan `go run . schedule:list` dan `go run . list`
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [x] 4.2 Tulis test generator PM
    - `tests/feature/maintenance_generation_test.go` dengan `broadcasttest.New(client)` dan `client.TravelTo`: WO dibuat sesuai Requirement 3.2â€“3.4 (tipe, requester, due_date, status `assigned` atau `open`, nomor tiket, checklist di deskripsi); fallback teknisi nonaktif dan role salah; jadwal nonaktif dan masa depan tidak disentuh; catch-up satu WO dengan `skipped_occurrences`; aset `retired` menonaktifkan jadwal; run kedua tidak membuat apa pun (WO, counter, log, broadcast); 20 goroutine paralel menghasilkan satu WO (periksa dukungan koneksi seperti test nomor tiket Sprint 2, skip bila bukan PostgreSQL); kegagalan satu jadwal (trigger plpgsql) tidak mengganggu jadwal lain dan melaporkan `Failed`; log WO dan jadwal tanpa `user_id`; `client.Command("pm:generate")` sukses dan gagal (Asumsi A2); nomor tiket tidak naik untuk jadwal yang dibatalkan
    - **Property 2, 3, dan 4**
    - **Validates: Requirements 3.1â€“3.10, 4.1â€“4.5, 5.1, 5.3, 5.4, 15.1, 15.2, 15.5**

- [x] 5. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .` (tanpa `catatan-app/`), `go build .`, `go vet ./...`, `go run . migrate`, `go run . schedule:list`, `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 6. Handler jadwal PM
  - [x] 6.1 Implementasi `maintenanceschedules` (Index, Create, Store, Show, Edit, Update, Destroy)
    - `handlers/maintenanceschedules`: tipe `ScheduleRow`, `IndexPage`, `ShowPage`, `FormPage`, `Input` dengan aturan di design, `Filters` (q lewat `likes.Escape`, status, frekuensi, `assigned_to` hanya Admin), `visibleSchedules` sebagai satu-satunya tempat scoping, `is_due` berdasarkan hari ini WIB, 15 per halaman dengan klem halaman; `resolveInput` untuk aturan data (aset atau lokasi, aset `retired`, lokasi berbeda, teknisi aktif)
    - `Show`: `ViewMaintenanceSchedule` (404), `checklist_items`, 10 WO terbaru dibatasi `workorders.VisibleTo`, `timeline` sebagai `Defer` (50 entri, pelaku kosong), flag `can`
    - `Destroy`: `ErrScheduleHasWorkOrders` menjadi toast error dan redirect ke `show`; toast sukses untuk create, update, delete
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.8, 6.9, 6.11, 7.1, 7.2, 7.3, 7.4, 7.5, 8.2, 8.3, 8.4_

  - [x] 6.2 Implementasi `maintenancescheduleactivations`
    - `Store` (aktifkan) dan `Destroy` (nonaktifkan): `ViewMaintenanceSchedule` (404) â†’ `ManageMaintenanceSchedules` (403) â†’ `actions.SetScheduleActive`; toast sukses dan redirect ke `show`
    - _Requirements: 6.7, 7.3_

  - [x] 6.3 Daftarkan route dan sesuaikan test route Sprint 1 dan 2
    - `routes/web.go` di grup `auth.Authenticate`: `route.Resource("maintenance-schedules", â€¦)` dan `maintenance-schedules.activation.store/destroy`; jalankan `go run . route:list` dan cocokkan dengan tabel route di design
    - Tambahkan semua route baru ke `protectedRoutes` di `tests/feature/access_property_test.go` dan ke matriks role Ã— route di `tests/feature/rbac_test.go` (guest â†’ `/login`; Technician 403 pada create, store, edit, update, destroy, activation; Requester 403 pada index dan 404 pada show)
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.6, 7.7_

  - [x] 6.4 Tampilkan toast untuk `ErrHasSchedules`
    - `handlers/assets` dan `handlers/locations` (`Destroy`): setelah penanganan `ErrHasWorkOrders`, redirect ke index dengan `notify.Error` "Aset memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu." / "Lokasi memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu."; `handlers/users` memakai penanganan `ErrHasActivity` yang sudah ada. Perilaku Sprint 1 dan 2 lainnya tidak berubah
    - _Requirements: 13.1, 13.2, 13.3, 13.5_

  - [x] 6.5 Tulis test handler jadwal PM
    - `tests/feature/maintenance_schedule_handler_test.go`: validasi form dan semua pesan (aset atau lokasi, `retired`, lokasi berbeda, teknisi nonaktif, `interval_days`), `next_due_at` saat create dan saat ubah frekuensi, update tanpa perubahan tanpa log, aktivasi menghitung ulang `next_due_at`, hapus ditolak setelah ada WO dan berhasil sebelumnya, log `created`/`updated`/`activated`/`deactivated`/`deleted` dengan `user_id` dan tanpa isi `checklist`, penolakan hapus aset, lokasi, dan pengguna yang dirujuk jadwal (toast tepat, tanpa log `deleted`); RBAC: Technician hanya melihat jadwalnya (daftar dan 404 pada jadwal lain), 403 pada route kelola, Requester 403 daftar dan 404 detail, guest ke `/login`, Admin semua
    - **Property 5 dan 8 (kasus tetap)**
    - **Validates: Requirements 6.1â€“6.11, 7.1â€“7.6, 13.1â€“13.5, 15.3, 15.4**

  - [x] 6.6 Tampilkan tautan jadwal asal pada detail WO
    - `handlers/workorders/show.go`: tambahkan `schedule` (`id`, `title`) ke `WorkOrderDetail` hanya bila WO punya `maintenance_schedule_id` dan `ViewMaintenanceSchedule` lolos untuk pengguna; kolom mentah tidak dikirim. Perbarui test Show hanya dengan menambah assertion baru
    - _Requirements: 12.5_

- [x] 7. Dashboard KPI
  - [x] 7.1 Implementasi KPI di `handlers/dashboard`
    - Tipe `Kpi` dan `TopAsset`; `Page` mendapat `Kpi` (`inertia.Defer(...).LiveOn(ListChannel(user), empat event WO).Throttle(5 * time.Second)`, Asumsi A8) dan `TopAssets` (hanya bila `view_asset_details`); prop `stats` tidak berubah
    - Satu query agregat dengan `FILTER` untuk tiga hitungan (di atas `workorders.VisibleTo`), query MTTR, query `top_assets` (90 hari, urut `failures desc, asset_code asc`, batas 5), dan `pm_due_soon` (dibatasi `visibleSchedules`); batas bulan dan hari dari Go dengan WIB. Requester menerima MTTR `null` dan tanpa `top_assets`
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8_

  - [x] 7.2 Perbarui test dashboard
    - `tests/feature/dashboard_test.go`: tambah test KPI per role (Admin semua WO, Technician miliknya, Requester miliknya tanpa MTTR dan tanpa `top_assets`), batas bulan WIB (WO selesai 31 hari lalu di bulan lain, `completed_at` tepat pukul 00.00 WIB), `due_date` hari ini tidak terlambat, MTTR `null` tanpa data dan satu desimal dengan data, `top_assets` urutan dan jendela 90 hari, `pm_due_soon`, dan `liveProps` pada `kpi`. Test Sprint 1 yang ada tetap lulus
    - **Property 6 (kasus tetap)**
    - **Validates: Requirements 9.1â€“9.8**

- [x] 8. Laporan dan ekspor CSV
  - [x] 8.1 Implementasi `reports.Index` dan route
    - `handlers/reports`: `Filters` (nilai tidak valid diabaikan, bawaan bulan berjalan WIB, penukaran bila terbalik), lokasi beserta turunannya (pakai helper pohon lokasi Sprint 1 bila ada), `Summary` (`Defer`: total, completed, cancelled, active, overdue, by_status enam status, by_type, `mttr_hours`), `top_assets` (`Defer`, 10 aset), `work_orders` 15 per halaman dengan `WithQueryString()` dan klem halaman
    - `routes/web.go`: `reports.index`; `ViewReports` (403 bukan Admin)
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7_

  - [x] 8.2 Implementasi `support/csvsafe`
    - `support/csvsafe/csvsafe.go`: `Cell(s string) string` (awali `'` bila karakter pertama setelah spasi di depan dibuang adalah `=`, `+`, `-`, `@`, tab, atau CR) dengan unit test tabel dan fuzz kecil
    - _Requirements: 11.4, 11.5_

  - [x] 8.3 Implementasi `reports.Export` dan route
    - `GET /reports/export` (`reports.export`): `ViewReports`, filter sama dengan Index, `Count` dan batas 50.000 (redirect ke `reports.index` dengan filter + toast error), `web.StreamDownload` dengan BOM, judul Indonesia, `LazyByID(ctx, 500)` dan eager load, kolom dan format sesuai design, setiap sel teks melewati `csvsafe.Cell`, label Indonesia untuk tipe, prioritas, status. Verifikasi Asumsi A5
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

  - [x] 8.4 Tulis test laporan dan ekspor CSV
    - `tests/feature/report_test.go`: filter tanggal (batas hari WIB), lokasi beserta turunan, tipe, penukaran rentang, ringkasan (hitungan, enam status, MTTR `null` untuk `type=preventive`), `top_assets`, paginasi dan `WithQueryString`, 403 untuk Technician dan Requester, guest ke `/login`
    - `tests/feature/report_export_test.go`: 403 non-Admin, `Content-Type` dan `Content-Disposition` (nama berkas), BOM, baris judul, jumlah dan urutan baris sesuai filter, kolom yang tidak boleh ada (deskripsi, catatan, email), sel dengan awalan `=`, `+`, `-`, `@`, tab, CR, dan spasi di depan pada judul, nama aset, dan nama pengguna terbaca balik dengan `encoding/csv` tanpa mengawali karakter formula dan dengan jumlah kolom tetap, koma, kutip, dan baris baru di dalam sel, durasi hanya untuk WO yang selesai, batas 50.000 (turunkan batas lewat variabel paket yang dapat diubah test atau buat data besar secukupnya) dan toast
    - **Property 7 (kasus tetap)**
    - **Validates: Requirements 10.1â€“10.7, 11.1â€“11.8**

- [x] 9. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .` (tanpa `catatan-app/`), `go build .`, `go vet ./...`, `go run . migrate`, `go run . route:list` (cocokkan dengan tabel route di design), `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 10. Frontend
  - [x] 10.1 Tipe, label, dan menu sidebar
    - `resources/js/types/index.ts`: tipe jadwal (`Frequency`, `ScheduleRow`, `ScheduleDetail`, props Index, Show, Form), `Kpi`, `TopAsset`, `ReportSummary`, props laporan, `ActivityAction` baru (`generated`), dan `schedule` pada `WorkOrderDetail`
    - `resources/js/lib/labels.ts`: label frekuensi (fungsi untuk "Setiap hari", "Setiap 14 hari"), status jadwal, aksi log `generated`, nama field jadwal untuk rincian perubahan
    - `resources/js/components/Sidebar.tsx`: menu "Preventive Maintenance" (bila `view_schedules`) setelah Work Order dan "Laporan" (bila `view_reports`) setelah Lokasi
    - _Requirements: 12.3, 12.4_

  - [x] 10.2 Halaman `PreventiveMaintenance/Index`
    - `resources/js/pages/PreventiveMaintenance/Index.tsx` dan `components/maintenance/ScheduleFilters.tsx`: judul, tombol "Tambah jadwal" dari `manage_schedules`, tabel â‰¥ `md` dan kartu < `md`, penanda "Jatuh tempo", filter dengan debounce 300 ms, `router.get` dengan `preserveState` + `replace`, dua teks kosong, `Pagination`; ikuti gaya `Assets/Index.tsx` dan `WorkOrders/Index.tsx`
    - _Requirements: 8.1, 8.2, 8.3, 8.6_

  - [x] 10.3 Halaman `PreventiveMaintenance/Create` dan `Edit`
    - `Create.tsx`, `Edit.tsx`, dan `components/maintenance/ScheduleForm.tsx` (`useForm` seperti `AssetForm`): satu kolom, pencarian aset yang mengunci lokasi, `interval_days` hanya untuk "Interval hari", tanggal mulai, prioritas, teknisi aktif, checklist dengan penghitung 2000, error per field, nilai tetap saat validasi gagal
    - _Requirements: 8.1, 8.6_

  - [x] 10.4 Halaman `PreventiveMaintenance/Show`
    - `Show.tsx`: ringkasan, checklist sebagai daftar teks biasa, WO terbaru dengan kode tiket menaut, `<Deferred data="timeline">` dengan skeleton dan "Sistem" untuk pelaku kosong, tombol ubah, aktifkan atau nonaktifkan, dan hapus dengan `ConfirmDialog` sesuai flag `can`
    - _Requirements: 8.1, 8.4, 8.5, 8.6_

  - [x] 10.5 Perbarui halaman Dashboard
    - `resources/js/pages/Dashboard.tsx`: bagian "Ringkasan work order" dengan `<Deferred data="kpi">` dan skeleton (kartu aktif, terlambat, selesai bulan ini, MTTR dengan "â€”" tanpa data dan disembunyikan untuk Requester, jadwal PM â‰¤ 7 hari bila ada), tabel "Aset paling sering rusak" bila `top_assets` ada; bagian ringkasan aset Sprint 1 tidak berubah
    - _Requirements: 9.9_

  - [x] 10.6 Halaman `Reports/Index`
    - `resources/js/pages/Reports/Index.tsx` dan `components/reports/ReportFilters.tsx`: filter dari/sampai, lokasi (pohon), tipe; kartu ringkasan dan rincian dengan `<Deferred>` dan skeleton, tabel aset paling sering rusak, tabel WO dengan `Pagination`, tombol "Unduh CSV" berupa `<a href="/reports/export?â€¦">` dengan filter aktif. Jalankan `npm run types:check`, `npx vp check resources/js`, dan `npm run build`
    - _Requirements: 10.8, 12.4_

- [x] 11. Seeder demo jadwal PM
  - [x] 11.1 Perluas seeder `cmms`
    - `database/seeders/seeders.go`: lima jadwal demo sesuai tabel di design, dicari lewat `title` + `created_by` dan dibuat hanya bila belum ada, `next_due_at` relatif terhadap hari ini WIB, langsung lewat model tanpa `activity_logs`; tetap menolak `production` sebelum menulis apa pun dan berjalan dalam satu transaksi
    - _Requirements: 14.1, 14.2, 14.3, 14.4_

  - [x] 11.2 Sesuaikan `seeder_test.go`
    - `tests/feature/seeder_test.go`: tegaskan lima jadwal (empat aktif, satu nonaktif, satu tanpa aset, dua tanpa teknisi), idempotensi (dua kali seeding tidak menambah baris), `activity_logs` tetap 0, tidak ada WO PM, jumlah akun, lokasi, aset, dan WO lama tidak berubah, dan test production dan rollback menegaskan `maintenance_schedules` kosong. Setelah seeding, `GeneratePreventive` membuat WO untuk jadwal yang jatuh tempo
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5_

- [ ] 12. Test properti tambahan
  - [ ]* 12.1 Tulis property test isolasi akses acak
    - `tests/feature/maintenance_access_property_test.go`: pasangan pengguna Ã— jadwal Ã— route acak ber-seed terhadap oracle visibilitas (Property 5), termasuk `/reports` dan `/reports/export`
    - **Property 5: Isolasi akses per role**
    - **Validates: Requirements 7.1â€“7.7, 10.2, 11.1**

  - [ ]* 12.2 Tulis property test KPI terhadap oracle
    - `tests/feature/kpi_property_test.go`: data WO acak lintas role, bulan, dan zona waktu; setiap metrik dashboard dan laporan dibandingkan dengan perhitungan ulang di Go
    - **Property 6: KPI cocok dengan oracle**
    - **Validates: Requirements 9.1â€“9.8, 10.3â€“10.6**

  - [ ]* 12.3 Tulis property test CSV
    - `tests/feature/csv_property_test.go`: string acak berisi awalan formula, kutip, koma, dan baris baru pada judul, nama aset, dan nama pengguna; hasil `encoding/csv` terbaca balik satu catatan per WO dan tidak ada sel teks yang diawali karakter formula
    - **Property 7: CSV aman**
    - **Validates: Requirements 11.4â€“11.7**

  - [ ]* 12.4 Tulis property test audit jadwal
    - `tests/feature/maintenance_audit_property_test.go`: urutan operasi acak (create, update, aktivasi, hapus) menulis tepat satu log per perubahan bermakna dengan `user_id` dan field yang berubah saja, tidak pernah memuat isi `checklist`; operasi yang tidak mengubah apa pun tidak menulis log
    - **Property 8: Perubahan jadwal tercatat dan jejak tidak bocor**
    - **Validates: Requirements 6.4â€“6.10, 15.3, 15.4**

- [x] 13. Final checkpoint - Ensure all tests pass
  - Jalankan berurutan: `gofmt -l .` (hasil di luar `catatan-app/` dan `node_modules/` harus kosong), `go build .`, `go vet ./...`, `go run . migrate`, `go run . route:list` (cocokkan dengan tabel route di design), `go run . schedule:list`, `npm run types:check`, `npx vp check resources/js`, `npm run build`, lalu `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

## Notes

- Tugas bertanda `*` bersifat opsional (test) dan dapat dilewati untuk MVP lebih cepat. Test generator PM (4.2), handler dan RBAC jadwal (6.5), dashboard (7.2), laporan dan ekspor CSV (8.4), dan seeder (11.2) wajib. Task 3.3 dan 11.2 menyesuaikan test Sprint 1 yang terdampak.
- Design tidak memakai library property-based. Setiap property test ditulis sebagai test tabel dengan generator `math/rand/v2` ber-seed tetap lewat helper `newRand(stream)` di `access_property_test.go`, dan pesan gagal mencetak seed serta data.
- Test berjalan dengan `BROADCAST_CONNECTION=discard`, `QUEUE_CONNECTION=sync`, dan `CACHE_STORE=memory` dari `tests/tests.go`; test broadcast memakai `broadcasttest.New(client)`. Hari diatur dengan `client.TravelTo` dan kode aplikasi membaca waktu lewat `date.Now(ctx)`.
- Scheduler produksi memerlukan cron server yang memanggil `laravel schedule:run` tiap menit dan cache bersama (`CACHE_STORE=database`) untuk `OnOneRunner`. Pengecekan manual (`laravel pm:generate`, `schedule:work`, dua browser dengan Reverb) dilakukan pengguna.
- Setiap task merujuk granular ke acceptance criteria di `requirements.md`.
- Workflow ini hanya menghasilkan rencana. Implementasi dimulai dengan membuka `tasks.md` lalu menekan "Start task".

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "3.4", "8.2"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["1.3", "1.4", "2.1", "2.4", "3.1"] },
    { "id": 3, "tasks": ["1.5", "1.6", "2.2", "3.2", "6.4", "11.1"] },
    { "id": 4, "tasks": ["2.3", "3.3", "6.1", "6.2", "7.1", "8.1"] },
    { "id": 5, "tasks": ["4.1", "6.3", "7.2", "8.3", "10.1", "11.2"] },
    { "id": 6, "tasks": ["4.2", "6.5", "6.6", "8.4", "10.2", "10.3", "10.4", "10.5", "10.6"] },
    { "id": 7, "tasks": ["12.1", "12.2", "12.3", "12.4"] }
  ]
}
```
