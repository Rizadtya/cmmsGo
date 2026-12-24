# Implementation Plan: CMMS Sprint 2 — Work Order, State Machine, Real-time, dan Lampiran

## Overview

Implementasi dalam Go (Laravel Go `go.laravel.com v0.3.0`) dan React + TypeScript (Inertia), mengikuti `design.md` dan `requirements.md` pada spec ini. Bila keduanya berbeda, `design.md` yang menjadi acuan. Keputusan P1–P6 dan D6 sudah disetujui pengguna. Urutannya: migrasi, model, dan state machine murni; Ticket_Numberer; policy dan shared props; events dan actions; channel privat dan konfigurasi real-time; handler dan route; lampiran dan integrasi Sprint 1; frontend; seeder demo.

Aturan umum untuk setiap task:

- **Docs dulu.** Jangan menebak API framework. Cari docs yang cocok dengan versi terpasang lewat skill `writing-laravel-go-apps` (`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`, docs v0.3.0 di `~/go/pkg/mod/go.laravel.com@v0.3.0/docs`), lalu baca halaman yang relevan (`broadcasting.md`, `events.md`, `inertia.md`, `database.md`, `queries.md`, `requests.md`, `validation.md`, `filesystem.md`, `websockets.md`, `authorization.md`, `testing.md`, `factories.md`) dan skill terkait di `.agents/skills/` sebelum menulis kode. Periksa `go.mod` dan kode sibling sebelum menambah import. Verifikasi Asumsi A1–A11 di design pada task yang memakainya, dan pakai fallback yang tertulis bila asumsi gagal.
- **Konvensi.** Handler tipis, satu paket per resource, paket sub-resource untuk aksi non-CRUD, validasi deklaratif lewat struct request. Setiap aksi tulis melewati policy di `policies/` lalu action di `actions/` yang membungkus `db.Transaction` + `RecordActivity`, dengan `event.Dispatch` di dalam transaksi agar broadcast menunggu commit. Teks UI berbahasa Indonesia, nama kode berbahasa Inggris.
- **Dependency.** Tidak ada dependency Go baru. Dependency npm baru hanya `@laravel/echo-react`, `laravel-echo`, dan `pusher-js` (P1 Opsi A).
- **Lingkungan.** Perintah Go di WSL non-login butuh `/usr/local/go/bin` di `PATH` (mis. `wsl -d Ubuntu --cd /home/rizkuy/belajar-go -- env PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin go build .`). Perintah npm dijalankan lewat `wsl -d Ubuntu --cd /home/rizkuy/belajar-go -- env PATH=/home/rizkuy/.nvm/versions/node/v24.18.1/bin:/usr/local/bin:/usr/bin:/bin npm run <script>` (begitu juga `npm install`). Jangan menjalankan `npm run dev` atau `reverb:start` dari agen; keduanya dijalankan pengguna secara manual.
- **Verifikasi per tahap.** Setelah perubahan Go: `gofmt -l .` (hasil di luar `catatan-app/` harus kosong), `go build .`, `go vet ./...`. Setelah migrasi: `go run . migrate`. Setelah perubahan route: `go run . route:list`. Setelah test: `go test ./... -count=1`. Setelah perubahan frontend: `npm run types:check`, `npm run check` untuk `resources/js`, dan `npm run build`.
- **Test Sprint 1.** Test Sprint 1 harus tetap lulus. Penyesuaian hanya untuk dampak desain Sprint 2 dan disebut di task terkait: `seeder_test.go`, `protectedRoutes` di `access_property_test.go`, matriks route di `rbac_test.go`, flag `auth.can` di `auth_test.go`, dan test yang merujuk `example-channel` bila ada.
- Direktori `catatan-app/` adalah proyek terpisah dan tidak disentuh.

## Tasks

- [x] 1. Skema, model, state machine murni, dan factory
  - [x] 1.1 Buat tiga migrasi maju-saja dan daftarkan di `migrations.go`
    - File baru `database/migrations/2026_02_01_000001_create_work_order_counters_table.go`, `..._000002_create_work_orders_table.go`, `..._000003_create_work_order_attachments_table.go`, persis seperti bagian "Migrasi PostgreSQL" di design: kolom, enum + default, FK `RESTRICT`, indeks, dan semua CHECK (format tiket, assignee per status, `started_at`, `completed_at`/`resolution_notes`, `cancelled_at`, urutan waktu, pasangan `asset_status_*`, ukuran lampiran, format `period`)
    - Daftarkan ketiganya setelah migrasi Sprint 1 di `database/migrations/migrations.go`. Jangan ubah file migrasi Sprint 1
    - Jalankan `go run . migrate` pada database berisi data Sprint 1, lalu jalankan sekali lagi untuk memastikan tidak ada yang dijalankan ulang
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 1.11, 1.12, 1.13, 1.14, 1.15, 1.16, 1.18, 1.19, 1.20_

  - [x] 1.2 Buat model `WorkOrder` dan `WorkOrderAttachment`
    - `models/work_order.go`: tipe dan konstanta `WorkOrderStatus`, `Priority`, `WorkOrderType`, slice `WorkOrderStatuses`/`Priorities`/`WorkOrderTypes`, `Terminal()`, struct `WorkOrder` dengan relasi `Asset`, `Location`, `Requester`, `Assignee` (`belongs_to,foreign_key=assigned_to`, Asumsi A10), `AssetStatusBefore`/`AssetStatusApplied` bertag `json:"-"`, `Audit()` tanpa `description` dan dengan `due_date` `YYYY-MM-DD`
    - `models/work_order_attachment.go`: `AttachmentKind`, `AttachmentProblem`, `AttachmentCompletion`, `MaxAttachmentsPerKind = 5`, struct `WorkOrderAttachment` dengan `Path` bertag `json:"-"` dan relasi `Uploader`
    - Pakai ulang helper Sprint 1 (`auditDate`, dll.) bila sudah ada; jalankan `go build .`
    - _Requirements: 1.2, 1.17, 15.10, 26.1, 26.2_

  - [x] 1.3 Implementasi state machine murni di `models/work_order.go`
    - `Actor`, `ActorOf(u *User)`, `Relation` (`RelAdmin`, `RelAssignee`, `RelOwner`), `TransitionRule`, `TransitionRules` (T3–T9), konstanta `RejectReason` (semua kode di design), `TransitionError` dengan `Error()`, `Forbidden()`, dan `Message()` berisi pesan Indonesia persis seperti tabel Error Handling, `TransitionRequest`
    - `CheckTransition` mengikuti algoritma dan urutan alasan di design (terminal → stale → invalid → role → relasi → `missing_resolution_notes`); Admin yang juga Owner dinilai dengan T9
    - `CheckAssignment` (T1/T2: `technician_invalid`, `same_technician`, role, terminal, stale) dan `CheckAssetStatus` (A1: `asset_not_eligible`, `asset_status_unchanged`, `asset_held_by_other`) dengan urutan pemeriksaan tetap
    - Fungsi tanpa efek samping: tidak membaca waktu maupun database
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.10, 7.11, 7.12, 7.13, 7.14, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 12.1, 12.3, 12.4, 12.5, 12.6, 12.12_

  - [x] 1.4 Buat factory `WorkOrder`
    - `database/factories/work_order.go` sesuai bagian "Seeder dan Factory" di design: nomor tiket periode `209901`, `For("location", Location)`, `For("requester", User.State(AsRequester))`
    - State `AssignedTo(tech)`, `InStatus(status)` (mengisi `started_at`, `completed_at`, `cancelled_at`, `resolution_notes` agar lolos CHECK), `Urgent`, `WithAsset(asset)` (menyamakan `location_id`)
    - Verifikasi Asumsi A11 di `factories.md` (`fake.Unique().IntBetween`, `fake.Sentence`, `fake.Paragraph`), fallback `fake.Words`
    - _Requirements: 1.6, 1.8, 1.9, 1.10_

  - [x]* 1.5 Tulis test skema dan integritas `work_orders`
    - `tests/feature/work_order_schema_test.go`: nilai default `priority`/`type`/`status`, keunikan `ticket_number`/`period`/`path`, FK `RESTRICT` untuk keenam rujukan, setiap CHECK menolak baris tidak valid dan menerima batasnya (`completed_at = started_at`, `cancelled` dengan/tanpa teknisi, NULL pada kedua `asset_status_*`), `size_bytes` 0 dan 2097153 ditolak
    - _Requirements: 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 1.11, 1.12, 1.13, 1.14, 1.18_

  - [x]* 1.6 Tulis property test tabel aturan state machine
    - `tests/feature/work_order_state_machine_property_test.go`, murni tanpa DB: enumerasi lengkap `from × to × role × relasi × expected (sama/beda) × notes (kosong/spasi/isi)` terhadap tabel oracle yang ditulis ulang di file test (bukan `TransitionRules`); `CheckAssignment` untuk `from × role × target` (teknisi aktif, nonaktif, admin, requester, nil, sama); `CheckAssetStatus` untuk kombinasi type/priority/status/aset/held/pilihan; kasus yang melanggar beberapa aturan mendapat alasan pertama
    - **Property 1: Transisi status hanya lewat tabel aturan**
    - **Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**

- [x] 2. Ticket_Numberer
  - [x] 2.1 Implementasi `NextTicketNumber` dan konstanta audit WO
    - `actions/activity.go`: `EntityWorkOrder` dan action baru `assigned`, `status_changed`, `asset_status_changed`, `attachment_added`, `attachment_removed`, `rejected_transition`
    - `actions/work_orders.go` (baru): `ticketZone` (`Asia/Jakarta` lewat `time.LoadLocation`), `NextTicketNumber(ctx, at)` dengan satu pernyataan `INSERT ... ON CONFLICT (period) DO UPDATE ... RETURNING last_number` lewat `db.SelectOne[int64]` (Asumsi A2), format `WO-%s-%04d` tanpa pemotongan di atas 9999
    - Dokumentasikan di komentar bahwa fungsi wajib dipanggil di dalam transaksi pembuatan WO
    - _Requirements: 1.17, 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.8, 2.9_

- [x] 3. Policy, permission, dan shared props
  - [x] 3.1 Buat `policies/work_order.go`
    - `ViewAnyWorkOrder`, `ViewWorkOrder` (`auth.DenyAsNotFound` untuk `rel = none`), `CreateWorkOrder` (Admin + Requester), `ManageWorkOrders`, `UpdateWorkOrder` (Admin, status bukan akhir, pesan "Work order sudah selesai atau dibatalkan."), `AssignWorkOrder`, `TransitionWorkOrder`, `ChangeWorkOrderAssetStatus` lewat `transitionAbility` yang selalu mengembalikan `auth.Deny(rej.Message())`
    - `AddWorkOrderAttachment` dan `DeleteWorkOrderAttachment` sesuai matriks lampiran di design (pesan "Anda tidak dapat menghapus foto ini.")
    - Ability channel `ListenAllWorkOrders`, `ListenOwnWorkOrders(userID)`, `ListenWorkOrder(wo)`; pakai helper `allowRoles`/`adminOnly`/`anyRole` dari `policies/roles.go`
    - _Requirements: 3.3, 4.2, 4.3, 4.4, 4.6, 7.13, 7.17, 10.5, 11.3, 11.4, 12.6, 14.6, 14.7, 14.8, 14.9, 14.10, 18.2, 18.3, 18.4, 18.7_

  - [x] 3.2 Perluas `Permissions` dan shared props
    - `policies/permissions.go`: tambah `view_work_orders` (`ViewAnyWorkOrder`), `create_work_orders` (`CreateWorkOrder`), `manage_work_orders` (`ManageWorkOrders`) lewat `auth.Can`, sehingga `auth.can` berisi tepat tujuh flag
    - Periksa `bootstrap/app.go`: guest dan kegagalan `policies.For` tetap menghasilkan ketujuh flag `false` tanpa error halaman
    - _Requirements: 23.1, 23.2, 23.3, 23.4, 23.5, 23.6, 23.7, 23.12_

  - [x]* 3.3 Perbarui test shared props Sprint 1 untuk tiga flag baru
    - `tests/feature/auth_test.go`: tambah tiga flag ke peta per role (admin true/true/true, technician true/false/false, requester true/true/false) dan ke assertion guest (`false`)
    - _Requirements: 23.2, 23.3, 23.4, 23.5, 23.6_

- [x] 4. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .` (tanpa `catatan-app/`), `go build .`, `go vet ./...`, `go run . migrate`, `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 5. Events dan actions work order
  - [x] 5.1 Buat event broadcast di `events/work_orders.go`
    - `WorkOrderCreated`, `WorkOrderAssigned`, `WorkOrderStatusUpdated`, `WorkOrderUpdated` dengan `BroadcastOn()` dan helper `adminChannel`, `workOrderChannel`, `userChannel` persis seperti design
    - Payload hanya `work_order_id`, `ticket_number`, `status` (+ `from` untuk status updated); field routing bertag `json:"-"`; nama event = nama tipe; tanpa `BroadcastNow` (lewat queue) dan tanpa listener
    - `events/example.go` dan `listeners/` tidak disentuh
    - _Requirements: 17.1, 17.2, 17.3, 17.4, 17.7, 17.8, 17.9, 17.11, 18.8, 26.8_

  - [x] 5.2 Implementasi `CreateWorkOrder` dan `UpdateWorkOrder`
    - `actions/work_orders.go`: tipe `WorkOrderInput`, `WorkOrderUpdate`, `StoredFile`; `ErrTooManyAttachments` dan `ErrHasWorkOrders`
    - `CreateWorkOrder`: dalam satu `db.Transaction` ambil nomor lewat `NextTicketNumber(ctx, date.Now(ctx))`, simpan WO (`status = open`, `requester_id` pelaku, kolom alur kerja kosong), sisipkan baris lampiran `problem`, log `created` (`Diff(nil, Audit())` + `attachments {0 → n}` bila ada foto), dispatch `WorkOrderCreated` dengan `broadcast.ToOthers(ctx)` (Asumsi A5)
    - `UpdateWorkOrder`: kunci baris, cek `expected_status`, simpan `priority`/`due_date`, log `updated` hanya untuk field yang berubah (tanpa log bila tidak ada perubahan), dispatch `WorkOrderUpdated` hanya bila berubah
    - `ticket_number` tidak pernah diubah setelah dibuat
    - _Requirements: 2.8, 2.10, 2.11, 2.12, 3.4, 3.14, 11.1, 11.2, 11.8, 14.1, 15.1, 15.2, 15.3, 15.8, 15.9, 15.10, 15.12, 17.1, 17.4, 17.5, 17.6, 17.10_

  - [x] 5.3 Implementasi `RecordRejection` dan `AssignWorkOrder`
    - `actions/work_orders.go`: `Operation` (`OpTransition`, `OpAssign`, `OpAssetStatus`), `RejectedError{*TransitionError, Logged}`, `RecordRejection` yang menulis `rejected_transition` dengan `changes` `operation`, `status {from → to}`, `reason`, dan `assigned_to` untuk assign, memakai `ctx` pemanggil setelah transaksi selesai (D4, bukan `db.Outside`)
    - `AssignWorkOrder`: span `workorder.assign` (`work_order.id`), kunci WO dengan `LockForUpdate` (Asumsi A1), muat teknisi di dalam transaksi, `CheckAssignment`, T1 mengubah status ke `assigned` dan T2 mempertahankan status/`started_at`, log `assigned`, dispatch `WorkOrderAssigned` dengan assignee sebelumnya; penolakan di bawah kunci mencatat satu `rejected_transition` dan mengembalikan `RejectedError{Logged: true}`; atribut span `work_order.outcome`/`work_order.reason`
    - _Requirements: 8.4, 8.5, 8.8, 9.1, 9.2, 9.3, 9.4, 9.5, 9.7, 9.8, 10.1, 10.2, 10.10, 15.1, 15.9, 16.2, 16.3, 16.4, 16.5, 16.6, 17.2_

  - [x] 5.4 Implementasi `TransitionWorkOrder` dengan pengembalian status aset (R1)
    - `actions/work_orders.go`: bentuk persis seperti contoh di design (span `workorder.transition` dengan `work_order.id` dan `work_order.to`, kunci WO, `CheckTransition` ulang, `applyTransition` untuk `started_at`/`completed_at`/`cancelled_at`/`resolution_notes`, log `status_changed` dengan `note`/`resolution_notes` bila ada, dispatch `WorkOrderStatusUpdated` dengan `from`)
    - `restoreAssetIfHeld`: kunci aset setelah WO, `restore_asset` nil = true, pulihkan lewat `actions.UpdateAsset` (savepoint + log `updated` aset) atau catat `asset_restore` `skipped_by_user`/`skipped_changed_elsewhere`, lalu kosongkan kedua kolom `asset_status_*`
    - Penolakan di bawah kunci: rollback, `RecordRejection` dengan `ctx` pemanggil, `RejectedError{Logged: true}`, tanpa event
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.18, 8.4, 8.5, 8.6, 9.3, 9.4, 9.5, 9.7, 12.9, 13.1, 13.2, 13.3, 13.4, 13.5, 13.6, 13.8, 13.9, 15.4, 15.7, 15.8, 15.9, 16.1, 16.3, 16.4, 16.5, 16.6, 17.3, 17.5, 17.6_

  - [x] 5.5 Implementasi `ApplyAssetStatus` (A1)
    - `actions/work_orders.go`: span `workorder.asset_status`, kunci WO lalu aset, `EXISTS` WO aktif lain dengan `asset_status_applied` setelah aset dikunci (`heldElsewhere`), `CheckAssetStatus`, simpan `asset_status_before`/`asset_status_applied`, `UpdateAsset(status = pilihan)` di transaksi yang sama, log `asset_status_changed` (`asset_status`, `asset_id`), dispatch `WorkOrderUpdated`
    - Penolakan di bawah kunci mengikuti pola 5.3/5.4
    - _Requirements: 8.6, 8.8, 12.1, 12.5, 12.8, 12.11, 12.13, 15.5, 15.7, 15.8, 16.2, 16.3, 16.4, 16.6, 17.4_

  - [x] 5.6 Implementasi action lampiran
    - `actions/work_order_attachments.go`: `AddAttachments` (kunci WO, hitung lampiran per `kind`, `ErrTooManyAttachments` bila total > 5, sisipkan baris, satu log `attachment_added` per file dengan `changes` `attachment {id, kind}`, dispatch `WorkOrderUpdated`) dan `RemoveAttachment` (hapus baris + log `attachment_removed` dalam satu transaksi, dispatch `WorkOrderUpdated`; berkas dihapus pemanggil setelah commit)
    - _Requirements: 14.4, 14.5, 14.11, 15.1, 15.6, 15.8, 15.9, 17.4_

  - [x] 5.7 Tolak hapus aset/lokasi yang memiliki work order
    - `actions/assets.go` (`DeleteAsset`) dan `actions/locations.go` (`DeleteLocation`): `EXISTS work_orders WHERE asset_id = ?` / `location_id = ?` di awal transaksi, kembalikan `ErrHasWorkOrders` tanpa log `deleted`
    - Test aset/lokasi Sprint 1 harus tetap lulus tanpa diubah
    - _Requirements: 24.1, 24.2, 24.3, 24.4, 24.5, 24.6_

- [x] 6. Channel privat dan konfigurasi real-time
  - [x] 6.1 Ganti `routes/channels.go` dengan channel work order
    - Tiga channel privat `work-orders`, `users.{user}.work-orders`, `work-orders.{work_order}` yang memanggil ability di `policies/` seperti contoh di design; ID non-numerik dan WO tidak ada ditolak
    - Hapus `example-channel`. Cari referensi `example-channel` di `tests/` dan `resources/js/`, lalu sesuaikan test Sprint 1 yang terdampak bila ada
    - _Requirements: 18.1, 18.2, 18.3, 18.4, 18.5, 18.6, 18.7, 18.9, 18.10, 24.5_

  - [x] 6.2 Lengkapi `.env.example` dan meta CSRF
    - `.env.example`: `BROADCAST_CONNECTION=log` sebagai bawaan, `reverb` sebagai komentar, contoh nilai lokal `REVERB_APP_ID/KEY/SECRET/HOST/PORT/SCHEME`, komentar `REVERB_SERVER_HOST`, `REVERB_SERVER_PORT`, `BROADCAST_QUEUE`, serta `VITE_BROADCAST_CONNECTION` dan `VITE_REVERB_*` yang merujuk nilai server. Jangan menimpa nilai lain yang sudah ada
    - `resources/views/app.html`: tambah `<meta name="csrf-token" content="{{csrfToken}}">` sesuai `csrf.md` (Asumsi A8)
    - _Requirements: 19.8, 19.9, 26.7_

- [x] 7. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .` (tanpa `catatan-app/`), `go build .`, `go vet ./...`, `go run . route:list`, `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 8. Handler resource work order
  - [x] 8.1 Pindahkan escape LIKE ke `support/likes`
    - `support/likes/likes.go`: `Escape` (isi `escapeLike` dari `handlers/assets/assets.go`); ganti pemakaian di `handlers/assets` dan hapus fungsi lama. Test aset Sprint 1 harus tetap lulus
    - _Requirements: 5.10_

  - [x] 8.2 Implementasi `workorders.Index`, `Create`, dan `Store`
    - `handlers/workorders`: tipe `WorkOrderRow`, `AssetRef`, `LocationRef`, `UserRef`, `Options`, `Filters`, `IndexPage`, `CreatePage`
    - `Index`: `visibleTo` sebagai satu-satunya tempat scoping per role, filter `status`/`priority`/`type` (nilai tidak valid diabaikan), `assigned_to` hanya bila `ManageWorkOrders`, rentang tanggal WIB dengan penukaran bila terbalik, `q` lewat `likes.Escape` dan subquery aset (Asumsi A9), eager load aset/lokasi/teknisi, urut `created_at desc, id desc`, 15 per halaman, `WithQueryString()`, klem halaman; `work_orders` sebagai `inertia.Lazy(...).LiveOn(listChannel(user), ...).Throttle(2 * time.Second)` (Asumsi A3), `status_counts` sebagai `inertia.Defer(...).Rescue()` dari satu query `GROUP BY` (enam status, 0 bila kosong), `technicians` aktif untuk Admin; `is_overdue` berdasarkan tanggal WIB
    - `Create`: aset non-`retired`, lokasi, opsi, `can_choose_type`
    - `Store`: `auth.Authorize(CreateWorkOrder)`, `Input` dengan aturan di design (`rule.Each` untuk foto), aturan data (pilih aset/lokasi, aset `retired`, lokasi beda, lokasi diturunkan dari aset, Requester dipaksa `corrective` + tanpa tenggat, tipe default, tenggat lampau WIB), simpan foto sebelum transaksi lalu hapus semuanya bila action gagal, redirect ke `work-orders.show` dengan toast "Laporan {nomor} berhasil dibuat."
    - Daftarkan `route.Resource("work-orders", ...)` dengan `Index`, `Create`, `Store` di grup `auth.Authenticate` pada `routes/web.go`; cek nama route dan parameter `{work_order}` lewat `go run . route:list` (Asumsi A6)
    - _Requirements: 2.10, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8, 3.9, 3.10, 3.11, 3.12, 3.13, 3.14, 3.16, 3.17, 3.18, 3.19, 3.20, 3.21, 4.1, 4.5, 4.9, 4.10, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8, 5.9, 5.10, 5.11, 5.12, 5.13, 5.14, 5.15, 5.16, 5.17, 5.18, 14.1, 14.2, 14.3, 14.15, 15.13, 19.4_

  - [x] 8.3 Implementasi `workorders.Show` dan `Update`
    - `Show`: `model.FromRoute` + `ViewWorkOrder` (404); `work_order` sebagai `Lazy` + `LiveOn(work-orders.{id})` yang membaca ulang WO dan mengulang `ViewWorkOrder` di dalam closure; `WorkOrderDetail` lengkap (`location_path`, `asset_hold` hanya bila Asset_Hold, `asset_status`, `attachments` dengan `url` dari route `work-orders.attachments.show` dan `can_delete`, `assignee_active` hanya Admin); `WorkOrderAbilities` dihitung dengan `auth.Can` terhadap ability yang sama dengan handler tujuan dan `ExpectedStatus = wo.Status` (`Complete` dengan notes dummy, `Assign` dengan teknisi dummy aktif)
    - `timeline` sebagai `Defer` + `LiveOn(work-orders.{id})`: 100 entri terbaru `entity_type = work_order` dengan nama pelaku, tanpa `rejected_transition` untuk non-Admin; `technicians` hanya untuk Admin
    - `Update`: `UpdateWorkOrder` (403 untuk non-Admin dan status akhir), `UpdateInput{Priority, DueDate, ExpectedStatus}`, tenggat lampau WIB ditolak, `actions.UpdateWorkOrder`, toast sukses
    - Tambah `Show` dan `Update` ke `route.Resource("work-orders", ...)` di `routes/web.go`
    - _Requirements: 4.5, 4.7, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 10.8, 11.1, 11.3, 11.4, 11.5, 11.6, 11.7, 15.13, 19.4, 26.2, 26.3, 26.4_

  - [x] 8.3a Izinkan tenggat lampau yang tidak berubah pada Update
    - `actions/work_orders.go`: tambah `ErrPastDueDate`; di `UpdateWorkOrder`, di bawah kunci baris (setelah pemeriksaan status akhir/basi, sebelum `Diff`), kembalikan `ErrPastDueDate` bila `in.DueDate` terisi, lebih awal dari hari ini WIB (`date.TodayIn(ctx, ticketZone)`), dan tidak sama dengan `current.DueDate` (helper `sameDate`); tenggat kosong selalu diterima
    - `handlers/workorders/update.go`: hapus pemeriksaan tenggat lampau sebelum action; petakan `errors.Is(err, actions.ErrPastDueDate)` ke `web.Invalid("due_date", "Tenggat tidak boleh di masa lalu.")`. `Store` tidak berubah (Req 3.19)
    - Perbarui `tests/feature/work_order_show_test.go` (`TestWorkOrderUpdatePlanning`) dan `tests/feature/work_order_actions_test.go`: tenggat lampau baru ditolak tanpa log; WO dengan `due_date` kemarin, ubah prioritas saja → sukses dan log `updated` hanya memuat `priority`; tenggat lampau tersimpan lalu diubah ke tanggal lampau lain → ditolak tanpa log; kosongkan tenggat → diterima
    - _Requirements: 11.5, 11.6_

  - [ ]* 8.4 Tulis test handler work order
    - `tests/feature/work_order_handler_test.go`: validasi form create (setiap aturan data dan pesan di design, error banyak field dalam satu respons, `ticket_number` dari browser diabaikan), Technician 403 tanpa baris dan tanpa kenaikan counter, update prioritas/tenggat (tanpa log bila tidak berubah, `due_date` dikosongkan, status akhir 403), flag `work_order.can` per role/status sama dengan ability, `can.change_asset_status` mengikuti prioritas baru, prop `liveProps` ada (Asumsi A3), `technicians`/`assignee_active` hanya Admin, `is_overdue` untuk tenggat hari ini = false, pemuatan Show tidak menulis log
    - _Requirements: 2.10, 3.2, 3.3, 3.5, 3.11, 3.12, 3.13, 3.14, 3.16, 3.17, 3.18, 3.19, 3.20, 3.21, 5.3, 6.2, 6.7, 6.8, 6.9, 11.1, 11.2, 11.3, 11.4, 11.6, 11.7, 11.8, 19.4_

  - [ ]* 8.5 Tulis property test penomoran tiket
    - `tests/feature/work_order_ticket_test.go`: `TestTicketNumbersAreSequentialPerMonth` (HTTP + `client.TravelTo`, reset di bulan baru), `TestTicketPeriodUsesJakartaTime` (28 Feb 17.30 UTC → `WO-202603-…`), `TestRolledBackCreationDoesNotConsumeNumber`, `TestConcurrentTicketNumbersAreUnique` (periode `209912`, 20 goroutine dengan `db.Transaction(db.Outside(client.Context()), ...)`, `t.Cleanup` menghapus periode lewat `db.Outside`, skip bila bukan PostgreSQL), serta nomor > 9999 tanpa pemotongan
    - **Property 6: Nomor tiket unik, berurutan, dan berformat**
    - **Validates: Requirements 1.3, 1.5, 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.8, 2.9, 2.12, 3.20, 25.5**

- [x] 9. Handler alur kerja: transisi, penugasan, dan status aset
  - [x] 9.1 Implementasi `workordertransitions.Store` dan helper penolakan bersama
    - Helper penolakan ditulis sekali (mis. diekspor dari `handlers/workorders`) dan dipakai ketiga paket alur kerja: `Forbidden()` → 403 dengan pesan alasan, alasan lain → `web.Invalid("status" | "resolution_notes" | "assigned_to" | "asset_status", pesan)`, `RecordRejection` hanya bila penolakan berasal dari tahap policy (`Logged = false`), error lain → `web.Fail(err)`
    - `handlers/workordertransitions`: urutan `ViewWorkOrder` (404, tanpa log) → `r.Validate[Input]` (422, tanpa log) → `auth.Can(TransitionWorkOrder)` → `actions.TransitionWorkOrder`; toast sukses per status tujuan (mis. "Work order diselesaikan.") dan redirect ke `work-orders.show`
    - _Requirements: 7.10, 7.11, 7.13, 7.14, 7.15, 7.16, 8.1, 8.2, 8.3, 9.1, 9.6, 9.7, 9.9, 9.10, 13.9_

  - [x] 9.2 Implementasi `workorderassignments.Store`
    - Input `{assigned_to, expected_status}` dengan validasi wajib; alur identik dengan 9.1 memakai `AssignWorkOrder` dan `OpAssign` (teknisi target dimuat untuk tahap policy); toast sukses dan redirect
    - _Requirements: 8.1, 8.2, 10.3, 10.4, 10.5, 10.6, 10.7, 10.9_

  - [x] 9.3 Implementasi `workorderassetstatuses.Store`
    - Input `{asset_status (maintenance|down), expected_status}`; alur identik dengan 9.1 memakai `ChangeWorkOrderAssetStatus` dan `OpAssetStatus`; toast "Status aset diubah menjadi Dalam perawatan/Rusak."
    - _Requirements: 8.1, 8.2, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7_

  - [x] 9.4 Daftarkan route alur kerja
    - `routes/web.go`: `work-orders.assignment.store`, `work-orders.transitions.store`, `work-orders.asset-status.store` di grup `auth.Authenticate`; jalankan `go run . route:list` dan cocokkan dengan tabel route di design
    - _Requirements: 4.6, 4.8, 4.11_

  - [ ]* 9.5 Tulis test integrasi alur kerja acak terhadap oracle
    - `tests/feature/work_order_transition_property_test.go`: `TestPropertyRandomWorkflowMatchesOracle` (seed tetap, WO + admin + dua teknisi + dua requester, 20–40 operasi acak `transitions`/`assignment`/`asset-status` dengan `expected_status` kadang basi; setelah tiap langkah status DB = oracle, tidak ada 500, kode respons 2xx/403/404/422 sesuai) dan `TestTerminalWorkOrdersRejectEverything`. Ini akibat HTTP dari Property 1
    - _Requirements: 7.9, 7.11, 7.12, 7.17, 8.3, 8.4, 8.5, 9.10, 10.9_

  - [ ]* 9.6 Tulis property test penolakan tidak mengubah data tetapi tercatat
    - `tests/feature/work_order_audit_property_test.go`: `TestPropertyRejectedAttemptChangesNothingButIsLogged` (snapshot `work_orders`, `assets`, `work_order_attachments`, `work_order_counters` sebelum/sesudah, tahap policy dan stale di bawah kunci, tepat satu `rejected_transition` dengan `changes` dan `reason` benar, 403 untuk Forbidden_Reason dan 422 lainnya, tanpa broadcast) dan `TestInvisibleOrInvalidAttemptsAreNotLogged` (404 dan 422 validasi tidak menulis log)
    - **Property 2: Transisi ditolak tidak mengubah data tetapi selalu tercatat**
    - **Validates: Requirements 4.6, 7.12, 7.13, 7.14, 7.15, 8.2, 8.3, 8.4, 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.10**

  - [ ]* 9.7 Tulis property test `resolution_notes` wajib saat `completed`
    - Tambahkan ke `tests/feature/work_order_transition_property_test.go`: `TestCompletedRequiresResolutionNotes` (T6/T7 dengan notes kosong/spasi → `missing_resolution_notes` 422 pada `resolution_notes`), dan setelah setiap langkah urutan acak semua WO memenuhi invarian `completed`/`cancelled`/`open` serta `completed_at ≥ started_at`
    - **Property 3: `resolution_notes` wajib saat `completed`**
    - **Validates: Requirements 1.6, 1.7, 1.8, 1.9, 1.10, 7.4, 7.5, 7.10, 25.4**

  - [ ]* 9.8 Tulis property test audit lengkap untuk setiap perubahan sukses
    - Tambahkan ke `tests/feature/work_order_audit_property_test.go`: `TestPropertyEverySuccessfulChangeWritesOneLog` (operasi sukses acak; selisih log per `(entity_type, action)`, penambahan n file ⇒ n log `attachment_added`, `user_id`, `created_at`, `changes` hanya field yang berubah, satu log `updated` aset untuk A1/R1) dan `TestFailedActionRollsBackLogs` (paksa error di dalam action, tidak ada perubahan, log, maupun event). Test audit Sprint 1 tetap lulus tanpa diubah
    - **Property 5: Audit lengkap untuk setiap perubahan sukses**
    - **Validates: Requirements 3.4, 10.1, 10.2, 10.10, 11.1, 11.2, 12.11, 12.13, 13.5, 13.6, 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8, 15.9, 15.11, 15.12, 15.13**

  - [ ]* 9.9 Tulis property test pengembalian status aset
    - `tests/feature/work_order_asset_status_test.go`: A1 sukses dengan log WO + log aset; penolakan tiap alasan `asset_*`; R1 untuk `restore_asset` true/false/tidak dikirim dan aset yang sudah diubah pihak lain; kolom `asset_status_*` kosong setelah transisi akhir; T3–T5 tidak mengubah aset; dua WO darurat pada aset yang sama → `asset_held_by_other`
    - **Property 10: Status aset dikembalikan setelah WO selesai atau batal**
    - **Validates: Requirements 1.11, 12.5, 12.8, 12.9, 13.1, 13.2, 13.3, 13.4, 13.8**

  - [ ]* 9.10 Tulis property test broadcast setelah commit dan otorisasi channel
    - `tests/feature/work_order_broadcast_test.go` (`broadcasttest.New(client)`): tepat satu event per operasi sukses dengan channel sesuai `BroadcastOn` (termasuk assignee sebelumnya saat reassign), `AssertNothingBroadcasted` untuk penolakan dan rollback
    - `tests/feature/work_order_channels_test.go`: `TestPropertyChannelAuthorizationMatchesPolicy` (pengguna × WO acak terhadap oracle visibilitas) dan `TestBroadcastingAuthEndpoint` dengan `laraveltest.Env` `BROADCAST_CONNECTION=reverb` + kredensial test (Asumsi A4; bila gagal, kurangi menjadi guest → 403)
    - **Property 7: Event hanya terkirim setelah commit dan hanya ke channel yang berhak**
    - **Validates: Requirements 9.5, 17.1, 17.2, 17.3, 17.4, 17.5, 17.6, 18.2, 18.3, 18.4, 18.5, 18.6, 18.7, 18.8, 18.10**

  - [ ]* 9.11 Tulis test telemetri aksi work order
    - `tests/feature/work_order_telemetry_test.go`: span `workorder.transition`/`workorder.assign`/`workorder.asset_status` memuat `work_order.id` (dan `work_order.to` untuk transisi), `work_order.outcome`/`work_order.reason` saat ditolak, menjadi turunan `cmms.request`, dan tidak memuat judul, deskripsi, catatan, nama, atau email (pakai in-memory exporter bila tersedia, seperti `telemetry_test.go` Sprint 1)
    - _Requirements: 16.1, 16.2, 16.3, 16.4, 16.5, 16.6_

- [x] 10. Lampiran dan integrasi Sprint 1
  - [x] 10.1 Implementasi `handlers/workorderattachments`
    - `Store`: input `{kind, photos[]}` (wajib, `rule.Each` gambar ≤ 2 MB, maks 5), `ViewWorkOrder` (404) → `AddWorkOrderAttachment` (403) → simpan ke disk `local` di `work-orders/{id}` dengan nama acak → `actions.AddAttachments`; hapus berkas baru bila action gagal; `original_name` dipotong 255
    - `Show`: `ViewWorkOrder` → lampiran harus milik WO di URL (404) → `web.DiskFile(storage.Use("local"), att.Path)`; berkas hilang → 404 + `Warn` dengan `attachment.id`
    - `Destroy`: `DeleteWorkOrderAttachment` (403) → `actions.RemoveAttachment` → hapus berkas setelah commit (gagal hanya `Warn`) → toast "Foto dihapus."
    - _Requirements: 14.4, 14.5, 14.8, 14.10, 14.11, 14.12, 14.13, 14.14, 14.15, 14.16, 14.18, 14.19, 15.13, 26.4, 26.5, 26.9, 26.10_

  - [x] 10.2 Daftarkan route lampiran dan sesuaikan test route Sprint 1
    - `routes/web.go`: `work-orders.attachments.store` dengan `Limits(web.Limits{Uploads: 12 << 20})`, `work-orders.attachments.show`, `work-orders.attachments.destroy`; jalankan `go run . route:list` dan cocokkan seluruh route WO dengan tabel route di design
    - Tambahkan semua route WO baru ke `protectedRoutes` di `tests/feature/access_property_test.go` dan ke matriks role × route di `tests/feature/rbac_test.go` (guest → `/login`, Technician 403 pada create/store), lalu jalankan test Sprint 1 tersebut
    - _Requirements: 4.6, 4.8, 4.11, 14.17, 24.5_

  - [x] 10.3 Tampilkan toast untuk `ErrHasWorkOrders` pada hapus aset/lokasi
    - `handlers/assets` dan `handlers/locations` (`Destroy`): redirect ke halaman index (pola Sprint 1) dengan `notify.Error` "Aset memiliki work order. Ubah status menjadi Tidak digunakan sebagai gantinya." / "Lokasi memiliki work order. Hapus atau pindahkan work order terkait terlebih dahulu."; perilaku Sprint 1 lainnya tidak berubah
    - _Requirements: 24.1, 24.2, 24.3, 24.4, 24.7_

  - [ ]* 10.4 Tulis property test konsistensi lampiran dengan disk
    - `tests/feature/work_order_attachment_property_test.go` (`laraveltest.FakeDisk("local")`, `webtest.FakeImage`): urutan acak buat WO dengan foto, tambah, hapus, dan penolakan (format salah, > 2 MB, 6 foto, batas 5 dari unggahan kedua, policy menolak, action gagal); setelah tiap langkah setiap baris punya berkas, tidak ada berkas yatim di `work-orders/`, jumlah per `(work_order_id, kind)` ≤ 5, dan `path` tidak memuat `original_name`
    - **Property 9: Lampiran konsisten dengan disk**
    - **Validates: Requirements 3.20, 14.2, 14.3, 14.4, 14.5, 14.8, 14.10, 14.11, 14.12, 14.15, 14.16, 26.5**

  - [ ]* 10.5 Tulis test handler lampiran
    - `tests/feature/work_order_attachment_test.go`: matriks tambah/hapus per role dan status (Owner `open`/`assigned`, Assignee `in_progress`, Admin bukan akhir), `kind` dan `photos` wajib, lihat lampiran 200 dengan tipe konten gambar, lampiran WO lain 404, WO tidak terlihat 404, log `attachment_added`/`attachment_removed`
    - _Requirements: 14.5, 14.6, 14.7, 14.8, 14.9, 14.10, 14.11, 14.13, 14.14, 14.18, 14.19, 15.6_

  - [ ]* 10.6 Tulis test integrasi hapus aset/lokasi
    - `tests/feature/work_order_delete_guard_test.go`: aset/lokasi dengan WO (status apa pun) tidak terhapus, toast tampil, tanpa log `deleted`; tanpa WO tetap terhapus; role lain ditolak seperti Sprint 1
    - _Requirements: 24.1, 24.2, 24.3, 24.4, 24.7_

  - [ ]* 10.7 Tulis property test isolasi akses
    - `tests/feature/work_order_access_property_test.go`: `TestPropertyListShowsOnlyVisibleWorkOrders` (populasi acak, kombinasi filter acak termasuk `assigned_to` untuk non-Admin, bandingkan dengan oracle `visibleTo`), `TestStatusCountsMatchVisibleRows`, `TestPropertyHiddenWorkOrderRoutesAre404` (semua route `/work-orders/{w}/*` untuk `rel = none` → 404 identik dengan WO tidak ada, tanpa log), `TestReassignRevokesPreviousTechnician`, `TestTimelineHidesRejectionsFromNonAdmins`
    - **Property 4: Isolasi akses Requester dan Technician**
    - **Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.9, 4.10, 5.6, 5.11, 5.14, 6.5, 6.6**

  - [ ]* 10.8 Tulis property test tanpa kebocoran data sensitif
    - `tests/feature/work_order_secrets_property_test.go`: JSON `WorkOrderAttachment` dan `WorkOrder` tanpa `path`/`asset_status_*`; respons Inertia Index/Show (termasuk partial reload dan deferred), timeline, flash, error validasi, `changes` log, dan payload broadcast (`broadcasttest`) tidak memuat nilai `path`, string `work-orders/`, `password`, `remember_token`, atau `REVERB_APP_SECRET`; payload hanya kunci yang diizinkan
    - **Property 8: Tanpa kebocoran data sensitif atau path lampiran**
    - **Validates: Requirements 6.3, 14.14, 17.7, 26.1, 26.2, 26.3, 26.4, 26.8, 26.9**

- [x] 11. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .` (tanpa `catatan-app/`), `go build .`, `go vet ./...`, `go run . migrate`, `go run . route:list`, `go test ./... -count=1`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 12. Frontend
  - [x] 12.1 Pasang transport real-time dengan fallback
    - `npm install @laravel/echo-react laravel-echo pusher-js` lewat perintah WSL di Overview (mengubah `package.json` dan `package-lock.json`)
    - `resources/js/lib/realtime.ts`: `realtimeEnabled` (`VITE_BROADCAST_CONNECTION === 'reverb'` dan `VITE_REVERB_APP_KEY` terisi); tambah tipe `import.meta.env` bila belum ada
    - `resources/js/app.tsx`: `configureEcho({ broadcaster: 'reverb', namespace: false })` dan `live: echo()` dari `@inertiajs/react/echo` hanya bila `realtimeEnabled`, selain itu `live` tidak dipasang (Asumsi A7); layout Sprint 1 tidak berubah
    - Baca skill `inertia-frontend` dan bagian live props di `inertia.md` serta `broadcasting.md` sebelum menulis
    - _Requirements: 19.1, 19.2, 19.3, 19.5, 19.6, 19.7, 19.10, 26.7_

  - [x] 12.2 Tipe, label, dan badge
    - `resources/js/types/index.ts`: `WorkOrderStatus`, `Priority`, `WorkOrderType`, `AttachmentKind`, `ActivityAction` baru, `Permissions` tujuh flag, `WorkOrderAbilities`, `WorkOrderRow`, `WorkOrderDetail`, `AttachmentRow`, props halaman
    - `resources/js/lib/labels.ts`: label status, prioritas, tipe, jenis lampiran, aksi log, alasan penolakan, dan field WO sesuai tabel di design
    - `resources/js/components/Badge.tsx`: `WorkOrderStatusBadge`, `PriorityBadge`, `WorkOrderTypeBadge` dengan warna di design
    - _Requirements: 22.1, 22.20, 23.2_

  - [x] 12.3 Menu Work Order di sidebar
    - `resources/js/components/Sidebar.tsx`: menu "Work Order" ke `/work-orders` di antara Dashboard dan Aset, hanya dari `auth.can.view_work_orders`
    - _Requirements: 23.8, 23.9, 23.10, 23.11_

  - [x] 12.4 Halaman `WorkOrders/Index`
    - `resources/js/pages/WorkOrders/Index.tsx` dan `components/workorders/WorkOrderFilters.tsx`: judul, tombol "Buat laporan" dari `auth.can.create_work_orders`, chip `status_counts` dengan skeleton dan klik menyetel filter, filter Status/Prioritas/Tipe/Teknisi (hanya `manage_work_orders`)/Dibuat dari/sampai, pencarian debounce 300 ms satu request, `router.get` dengan `preserveState` + `replace`, nilai awal dari `filters`, tabel ≥ `md` dan kartu < `md`, "Terlambat" merah, dua teks kosong, `Pagination` Sprint 1
    - _Requirements: 20.1, 20.2, 20.3, 20.4, 20.5, 20.6, 20.7, 20.8, 20.9, 20.10, 20.11, 20.12, 20.13, 20.14, 20.15, 20.16, 20.17, 20.18_

  - [x] 12.5 Halaman `WorkOrders/Create` ramah mobile
    - `resources/js/pages/WorkOrders/Create.tsx` dan `components/workorders/WorkOrderForm.tsx`: satu kolom, label di atas, target sentuh ≥ 44 px, tombol "Kirim laporan" `sticky bottom-0` di bawah `md`, urutan field di design, pencarian aset di client (`asset_code — name`) yang mengisi dan mengunci Lokasi, penghitung 5000 karakter, radio prioritas, Tipe/Tenggat hanya bila `can_choose_type`, input foto (`accept`, `capture="environment"`, `multiple`, pratinjau, maks 5), `<Form>` dengan `forceFormData`, error per field termasuk `photos.N`, nilai tetap saat validasi gagal, pesan "Ukuran unggahan terlalu besar." untuk 413
    - _Requirements: 3.21, 14.17, 21.1, 21.2, 21.3, 21.4, 21.5, 21.6, 21.7, 21.8, 21.9, 21.10, 21.11, 21.12_

  - [x] 12.6 Komponen panel detail work order
    - `resources/js/components/workorders/`: `StatusActions.tsx` (tombol dari `work_order.can`, `ConfirmDialog` per aksi, catatan opsional untuk Tunda/Batalkan, `resolution_notes` wajib untuk Selesaikan, teks dan checkbox `restore_asset` hanya bila `asset_hold`), `AssignmentPanel.tsx` (Tugaskan/Ganti teknisi), `PlanningPanel.tsx` (Prioritas, Tenggat, Simpan), `AssetStatusPanel.tsx` (peringatan, status aset, dialog Dalam perawatan/Rusak), `AttachmentGallery.tsx` (dua bagian, `<img loading="lazy">`, hapus bila `can_delete`, unggah sesuai flag, `original_name` sebagai teks), `Timeline.tsx` (terbaru di atas, rincian perubahan, entri `rejected_transition` berlatar merah muda dengan label alasan)
    - Setiap form mengirim `expected_status = work_order.status`; error `status` basi menampilkan "Status work order sudah berubah. Halaman dimuat ulang." lalu `router.reload({ only: ['work_order', 'timeline'] })`; tidak ada perbandingan string role
    - _Requirements: 8.7, 11.9, 12.10, 13.7, 13.8, 14.17, 22.4, 22.5, 22.6, 22.7, 22.8, 22.9, 22.10, 22.11, 22.12, 22.13, 22.14, 22.16, 22.17, 22.18, 22.19, 26.6_

  - [x] 12.7 Halaman `WorkOrders/Show`
    - `resources/js/pages/WorkOrders/Show.tsx`: header (tiket, judul, badge, "Terlambat"), ringkasan (pelapor, teknisi dengan badge "Nonaktif" bila `assignee_active = false`, tautan aset, jalur lokasi, tenggat, waktu), deskripsi dan `resolution_notes`, lalu panel dari 12.6 sesuai flag dan `<Deferred data="timeline">` dengan skeleton
    - Jalankan `npm run types:check`, `npm run check` untuk `resources/js`, dan `npm run build`
    - _Requirements: 10.8, 22.1, 22.2, 22.3, 22.15, 22.19_

- [x] 13. Seeder demo work order
  - [x] 13.1 Perluas seeder `cmms`
    - `database/seeders/seeders.go`: akun `technician2@cmms.test` dan `requester2@cmms.test` (`FirstOrCreate` berdasarkan email, hash `password`), delapan WO demo sesuai tabel di design dicari lewat `title` + `requester_id` dan dibuat hanya bila belum ada, nomor dari `actions.NextTicketNumber(ctx, date.Now(ctx))` hanya untuk baris baru, kolom waktu/`resolution_notes`/`asset_status_*` memenuhi CHECK, tenggat relatif hari ini
    - Tetap menolak `production` sebelum menulis apa pun, satu transaksi, langsung lewat model tanpa `activity_logs`
    - _Requirements: 25.1, 25.2, 25.3, 25.4, 25.5, 25.6, 25.7, 25.8, 25.9_

  - [x] 13.2 Sesuaikan `seeder_test.go` Sprint 1 dengan akun demo baru
    - `tests/feature/seeder_test.go`: jumlah `users` menjadi 5 pada test dasar dan idempoten, peta email/role mencakup dua akun baru; `activity_logs` tetap 0 dan test production tetap tanpa baris tertulis
    - _Requirements: 24.5, 25.1, 25.7, 25.8_

  - [ ]* 13.3 Tulis test seeder work order demo
    - Tambahkan ke `tests/feature/seeder_test.go`: `TestSeederCoversDemoWorkOrders` (enam status, empat prioritas, satu tanpa aset, satu terlambat, setiap `completed` punya `resolution_notes`, nomor berformat dan unik, Asset_Hold pada "AC ruang server mati total") dan perluasan `TestSeederIsIdempotent` (tidak menambah WO dan tidak menaikkan counter pada seeding kedua)
    - _Requirements: 25.2, 25.3, 25.4, 25.5, 25.6, 25.9_

- [x] 14. Final checkpoint - Ensure all tests pass
  - Jalankan berurutan: `gofmt -l .` (hasil di luar `catatan-app/` harus kosong), `go build .`, `go vet ./...`, `go run . migrate`, `go run . route:list` (cocokkan dengan tabel route di design), `go test ./... -count=1`, `npm run types:check`, `npm run check` untuk `resources/js`, `npm run build`. Tanyakan ke pengguna bila ada pertanyaan.

## Notes

- Tugas bertanda `*` bersifat opsional (test) dan dapat dilewati untuk MVP lebih cepat. Tugas implementasi tidak pernah opsional. Task 3.3 dan 13.2 menyesuaikan test Sprint 1; 13.2 wajib karena jumlah akun demo berubah.
- Design tidak memakai library property-based. Setiap property test ditulis sebagai test tabel dengan generator `math/rand/v2` ber-seed tetap lewat helper `newRand(stream)` di `access_property_test.go`, dan pesan gagal mencetak seed serta urutan operasi.
- Test berjalan dengan `BROADCAST_CONNECTION=discard` dan `QUEUE_CONNECTION=sync` dari `tests/tests.go`; test broadcast memakai `broadcasttest.New(client)`, test lampiran memakai `laraveltest.FakeDisk("local")`.
- Pengecekan real-time manual (dua browser dengan `BROADCAST_CONNECTION=reverb`, `npm run dev`, dan `laravel reverb:start`) dilakukan pengguna, bukan agen.
- Setiap task merujuk granular ke acceptance criteria di `requirements.md`.
- Workflow ini hanya menghasilkan rencana. Implementasi dimulai dengan membuka `tasks.md` lalu menekan "Start task".

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["1.3", "1.4"] },
    { "id": 3, "tasks": ["1.5", "1.6", "2.1", "3.1", "5.1", "8.1"] },
    { "id": 4, "tasks": ["3.2", "5.2", "6.1", "6.2"] },
    { "id": 5, "tasks": ["3.3", "5.3", "5.6", "5.7", "13.1"] },
    { "id": 6, "tasks": ["5.4", "13.2"] },
    { "id": 7, "tasks": ["5.5", "8.2", "13.3"] },
    { "id": 8, "tasks": ["8.3"] },
    { "id": 9, "tasks": ["8.3a", "8.5", "9.1", "10.1"] },
    { "id": 10, "tasks": ["9.2", "9.3", "10.3"] },
    { "id": 11, "tasks": ["9.4"] },
    { "id": 12, "tasks": ["10.2", "12.1", "12.2"] },
    { "id": 13, "tasks": ["8.4", "9.5", "9.6", "9.9", "9.10", "9.11", "10.4", "10.5", "10.6", "10.7", "10.8", "12.3", "12.4", "12.5", "12.6"] },
    { "id": 14, "tasks": ["9.7", "9.8", "12.7"] }
  ]
}
```
