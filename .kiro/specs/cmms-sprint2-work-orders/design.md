# Design Document: CMMS Sprint 2 — Work Order, State Machine, Real-time, dan Lampiran

## Overview

Sprint 2 menambahkan modul work order (WO) di atas fondasi Sprint 1. Requester melaporkan kerusakan, Admin menugaskan teknisi dan mengatur prioritas, Technician mengerjakan WO yang ditugaskan kepadanya sampai selesai. Setiap perubahan status melewati satu state machine yang sama di backend, tercatat di `activity_logs`, dan disiarkan ke browser yang berhak lewat Reverb setelah transaksi commit.

Desain ini memakai ulang pola Sprint 1 tanpa pengecualian: action di `actions/` membungkus `db.Transaction` + `RecordActivity`, policy `auth.Ability[models.User]` di `policies/`, handler tipis satu paket per resource dengan paket sub-resource untuk aksi non-CRUD, halaman Inertia bertipe lewat `inertia.RenderPage`, `inertia.Defer` untuk kueri berat, flag `auth.can` di shared props, dan test properti ber-seed `math/rand/v2`.

Dokumen ditulis dengan **Go** (backend) dan **TypeScript/React** (frontend) sebagai notasi kode. Nama tabel, kolom, route, dan kode memakai bahasa Inggris. Teks UI memakai Bahasa Indonesia.

### Hasil pemeriksaan workspace

| Temuan | Konsekuensi untuk desain |
| --- | --- |
| `go.mod`: module `app`, `go.laravel.com v0.3.0`. Docs terpasang di `~/go/pkg/mod/go.laravel.com@v0.3.0/docs`. | Semua API di bawah dirujuk ke docs v0.3.0 (`broadcasting.md`, `events.md`, `inertia.md`, `database.md`, `queries.md`, `requests.md`, `filesystem.md`, `websockets.md`). |
| `actions/activity.go`: `RecordActivity(ctx, action, entity, id, changes)` menulis log memakai `ctx` pemanggil. Entity yang ada: `user`, `location`, `asset`. | Tambah `EntityWorkOrder` dan action baru. Pencatatan penolakan memanggil fungsi yang sama dengan `ctx` di luar transaksi perubahan. |
| `actions/assets.go`: `UpdateAsset(ctx, target, AssetInput)` membuka `db.Transaction` sendiri dan membaca ulang aset. | Perubahan status aset dari WO memanggil `UpdateAsset` di dalam transaksi WO. Docs `database.md#transactions`: transaksi bersarang menjadi **savepoint**, jadi log aset ikut commit/rollback bersama WO. |
| `handlers/assets` menyimpan foto di disk `local` (privat) lewat `upload.Store(r, storage.Use(PhotoDisk), dir)`, membersihkan file bila action gagal, dan menyajikan via `web.DiskFile` setelah cek policy. | Lampiran WO memakai pola yang sama persis (disk `local`, direktori `work-orders/{id}`). |
| `policies/roles.go` punya `allowRoles`, `adminOnly`, `anyRole`, `staffOnly`. `policies/permissions.go` mengisi `Permissions` dengan `auth.Can`. | `policies/work_order.go` memakai helper yang sama. `Permissions` diperluas tiga flag. |
| `routes/channels.go` hanya berisi `example-channel` yang mengizinkan semua pengguna masuk. | Diganti dengan empat channel privat WO. Callback memanggil policy, bukan logika sendiri. |
| `events/example.go` + `listeners/listeners.go` (`HandleExample`) adalah sisa starter. | Tidak disentuh. Event WO ditambahkan di `events/work_orders.go`. |
| `tests/tests.go` menyetel `BROADCAST_CONNECTION=discard`, `QUEUE_CONNECTION=sync`, `RefreshDatabase`. Helper `newRand(stream)` ada di `access_property_test.go`; `ptr`, `mustDate` ada di test lain. | Test broadcast memakai `broadcasttest.New(client)`. Test otorisasi channel lewat HTTP perlu menimpa env ke `reverb` (lihat Asumsi A4). |
| `.env.example` sudah memuat `BROADCAST_CONNECTION=log`, `REVERB_*` (kosong), dan `VITE_REVERB_*`. | Hanya perlu nilai contoh, `VITE_BROADCAST_CONNECTION`, dan `REVERB_SERVER_*` opsional. |
| `package.json`: `@inertiajs/react ^3.8.0`, terpasang **3.11.0** di `node_modules`. Tidak ada `laravel-echo`, `@laravel/echo-react`, atau `pusher-js`. | Live props butuh client ≥ 3.11 (terpenuhi) dan transport Echo (belum terpasang). Lihat Keputusan D7 dan P1 di bagian "Keputusan yang disetujui pengguna". |
| `node_modules/@inertiajs/core/dist/index.js`: kelas `Live.sync()` langsung `return` bila tidak ada transport. `echo()` melempar error bila Echo belum dikonfigurasi. | Fallback aman: jangan pasang opsi `live` dan jangan panggil `configureEcho` saat realtime nonaktif. Live props di server tetap dikirim tetapi diabaikan client. |
| `resources/views/app.html` tidak memiliki `<meta name="csrf-token">`. | Ditambahkan agar request `POST /broadcasting/auth` dari Echo membawa token di HTTP lokal (docs `csrf.md`: browser tidak mengirim `Sec-Fetch-Site` di HTTP biasa). |
| Docs `time.md`: framework tidak punya zona waktu aplikasi; `date.Now(ctx)` mengikuti jam aplikasi. Paket `date` mengimpor `time/tzdata`. | Periode nomor tiket dihitung di zona `Asia/Jakarta` lewat `time.LoadLocation` (tzdata sudah ter-embed). |
| Sprint 1 `DeleteAsset`/`DeleteLocation` hanya memeriksa sub-lokasi dan aset. | Dengan FK `RESTRICT` dari `work_orders`, keduanya perlu pemeriksaan tambahan agar pengguna mendapat toast, bukan error 500. |

### Temuan docs v0.3.0 yang menentukan desain

1. **`inertia.Live` ada di v0.3.0.** `inertia/props.go` mendefinisikan `inertia.Live(value, events...)`, `(*Prop).Live(events...)`, `(*Prop).LiveOn(channel, events...)`, dan `(*Prop).Throttle(d)`. Client membuat partial reload untuk prop tersebut saat event tiba (`inertia.md#live-props`). Jadi `router.reload({ only })` manual tidak diperlukan.
2. **Broadcast menunggu commit.** `broadcasting.md#delivery-and-transactions` dan `events.md#database-transactions`: event yang di-dispatch dengan `ctx` transaksi ditahan sampai transaksi terluar commit, dan dibuang saat rollback. Jadi "event dikirim setelah commit" cukup dengan memanggil `event.Dispatch(ctx, ...)` di dalam closure `db.Transaction`.
3. **Broadcast lewat queue.** Secara default broadcast didorong ke queue (`QUEUE_CONNECTION=database`). Saat dev, `npm run dev` sudah menjalankan `queue:work` (`dev:queue`), dan `laravel reverb:start` dijalankan di terminal terpisah.
4. **`log`/`discard` menolak semua subscription privat dengan 403** meskipun callback mengizinkan (`broadcasting.md#configuration`). Ini alasan fallback frontend tidak boleh mencoba subscribe saat `BROADCAST_CONNECTION=log`.
5. **`db.Outside(ctx)`** tersedia untuk menulis sesuatu yang harus selamat dari rollback (`database.md#transactions`). Desain ini **tidak** memakainya untuk log penolakan (alasan di D4).
6. **`broadcasttest.New(client)`** merekam broadcast di memori dengan `AssertBroadcasted`, `AssertBroadcastedTimes`, `AssertNotBroadcasted`, `AssertNothingBroadcasted` (`broadcasting.md#testing`).
7. **Parameter route resource** untuk `work-orders` adalah `{work_order}` (`routing.md`: tanda hubung ditulis sebagai garis bawah).
8. **Upload banyak file:** field `[]*web.Upload` dengan `rule.Max(n)` untuk jumlah file dan `rule.Each(...)` untuk tiap file (`validation.md`). Batas default form 16 MiB dan 20 file (`requests.md`).

### Keputusan desain utama

| # | Keputusan | Alasan | Alternatif yang ditolak |
| --- | --- | --- | --- |
| D1 | Nomor tiket `WO-YYYYMM-XXXX` dari tabel `work_order_counters` (satu baris per periode) yang dinaikkan dengan `INSERT ... ON CONFLICT (period) DO UPDATE SET last_number = last_number + 1 RETURNING last_number` di dalam transaksi pembuatan WO. | Satu pernyataan atomik. Baris counter terkunci sampai transaksi commit, jadi dua request bersamaan mendapat nomor berbeda. Rollback ikut membatalkan kenaikan, sehingga nomor yang ter-commit berurutan tanpa celah. Tidak butuh DDL per bulan. | `MAX(ticket_number)+1` (race, dua request membaca nilai sama). `SEQUENCE` PostgreSQL per bulan (butuh DDL tiap bulan, nilai tidak ikut rollback sehingga bercelah). `pg_advisory_xact_lock` + `MAX` (benar, tetapi dua langkah dan lebih sulit diuji). Memakai `id` (tidak reset per bulan). |
| D2 | State machine adalah tabel aturan murni di `models/work_order.go` (`models.CheckTransition`, `models.CheckAssignment`). Policy dan action memanggil fungsi yang sama. | Satu sumber kebenaran untuk handler, flag UI, otorisasi channel, dan test properti. Fungsi murni mudah diuji untuk semua pasangan from/to × role. | Aturan tersebar di handler. Library FSM pihak ketiga (dependency baru). |
| D3 | Transisi dicek dua kali: policy pada snapshot (cepat, sebelum transaksi) dan `CheckTransition` ulang pada baris yang dikunci `LockForUpdate` di dalam transaksi. Form membawa `expected_status` (status yang dilihat pengguna). | Mencegah dua pengguna mengubah WO yang sama berdasarkan status basi. Perubahan yang kalah balapan ditolak dengan alasan `stale_status`. | Hanya cek di policy (race antar request). Optimistic locking dengan kolom versi (lebih banyak perubahan skema untuk manfaat yang sama). |
| D4 | Percobaan yang ditolak dicatat sebagai `rejected_transition` dengan `ctx` **pemanggil**, setelah `db.Transaction` perubahan selesai (rollback). | Di produksi, `ctx` handler tidak berada di transaksi, sehingga insert log berjalan autocommit dan selamat. Di test, `RefreshDatabase` membungkus test dalam transaksi; transaksi perubahan menjadi savepoint yang di-rollback, lalu log penolakan masuk ke transaksi test dan bisa di-assert. | `db.Outside(ctx)` di dalam transaksi: di test, insert berjalan di koneksi lain yang tidak melihat baris `users` milik test yang belum commit, sehingga FK `user_id` gagal atau menunggu kunci. Mencatat di dalam transaksi perubahan: ikut ter-rollback. |
| D5 | Lokasi WO: bila `asset_id` diisi, `location_id` = `assets.location_id` saat WO dibuat (diturunkan server bila kosong, ditolak bila berbeda). Bila tanpa aset, `location_id` wajib. Lokasi WO tidak ikut berubah bila aset dipindah kemudian. | WO mencatat tempat masalah terjadi. Pelapor tanpa aset spesifik (mis. pintu rusak) tetap bisa melapor. | `asset_id` wajib (menolak laporan non-aset). Lokasi selalu mengikuti aset terkini (riwayat berubah diam-diam). |
| D6 | **Disetujui pengguna.** Perubahan status aset hanya lewat aksi terkonfirmasi terpisah `POST /work-orders/{work_order}/asset-status` (pilihan `maintenance` atau `down`) untuk WO `corrective` + `urgent` + `in_progress`. Status sebelumnya disimpan di `asset_status_before`. Saat WO selesai/dibatalkan, dialog konfirmasi menampilkan "Status aset akan dikembalikan ke …" dengan opsi `restore_asset` (default ya). | Transisi tidak pernah mengubah aset diam-diam. Aksi terpisah juga melayani kasus prioritas dinaikkan ke `urgent` setelah pekerjaan dimulai. | Mengubah aset otomatis saat `start` (diam-diam). Field `asset_status` di request transisi (menggabungkan dua keputusan di satu tombol, dan tidak bisa dipakai setelah WO sudah berjalan). |
| D7 | Real-time memakai **live props** (`inertia.Lazy(...).LiveOn(...)`) dengan transport `echo()` dari `@inertiajs/react/echo`. | Sesuai docs v0.3.0. Client membuat partial reload sendiri. Payload broadcast cukup ID dan status, sehingga data per-role tetap dimuat ulang lewat handler yang menegakkan policy. | `useEcho` + `router.reload({ only })` manual (lebih banyak kode, hasil sama). `usePoll` (beban server tetap walau tidak ada perubahan). |
| D8 | Realtime aktif di browser hanya bila `VITE_BROADCAST_CONNECTION === 'reverb'` dan `VITE_REVERB_APP_KEY` terisi. Selain itu `configureEcho` dan opsi `live` tidak dipasang. | Saat `BROADCAST_CONNECTION=log`, server menolak semua subscription privat (403). Tanpa gating, client menulis `console.warn` per channel dan pusher-js mencoba menyambung ke server yang tidak ada. | Shared prop `realtime` dari server (createInertiaApp sudah berjalan sebelum props terbaca, opsi `live` hanya bisa dipasang sekali). Selalu konfigurasi Echo (error konsol). |
| D9 | Lampiran disimpan di tabel `work_order_attachments` dengan `kind` `problem` atau `completion`, maksimal 5 file per jenis per WO. | Jumlah foto tidak tetap, setiap file punya pengunggah dan waktu, dan bisa dihapus satu per satu dengan log. Query per WO sederhana dan terindeks. | Kolom `photo_path` tunggal (satu foto saja). Kolom JSONB berisi daftar path (tidak ada FK pengunggah, sulit dihapus atomik). |
| D10 | Penolakan berbasis role mengembalikan 403. Penolakan berbasis status/prasyarat mengembalikan 422 (`web.Invalid`) sehingga muncul sebagai error form. WO yang tidak boleh dilihat mengembalikan 404 (`auth.DenyAsNotFound`) **tanpa** log. | 404 tidak membocorkan keberadaan WO orang lain. Log penolakan hanya untuk WO yang memang terlihat oleh pelaku, sehingga tidak membanjiri log dengan tebakan ID. | 403 untuk semua (membocorkan keberadaan). Log untuk semua percobaan termasuk ID acak (log spam). |
| D11 | Tidak ada endpoint hapus WO. WO berakhir di `completed` atau `cancelled`. | Riwayat perawatan aset dan audit trail tetap utuh. | Soft delete (tidak diminta, menambah filter di setiap query). |
| D12 | Tidak ada dependency Go baru. Dependency npm baru dibatasi pada paket Echo yang didokumentasikan framework (P1, disetujui pengguna). | Melanjutkan prinsip Sprint 1. | — |

### Keputusan yang disetujui pengguna

Semua rekomendasi P1–P6 telah disetujui pengguna. Kolom kanan mencatat alternatif yang ditolak.

| # | Pertanyaan | Keputusan (Disetujui pengguna) | Alternatif yang ditolak |
| --- | --- | --- | --- |
| P1 | **Dependency npm baru untuk real-time.** Sprint 1 berprinsip tanpa dependency baru, sedangkan live props butuh transport WebSocket. | **Disetujui pengguna. Opsi A (sesuai docs):** `npm install @laravel/echo-react laravel-echo pusher-js`, transport `echo()` dari `@inertiajs/react/echo`. Tiga paket, jalur yang didokumentasikan `broadcasting.md` dan `inertia.md`. | **Opsi B (minimal):** hanya `pusher-js`, dengan transport `pusher({ client })` dari `@inertiajs/core/pusher` (ada di 3.11.0 terpasang) dan otorisasi channel lewat opsi `channelAuthorization` pusher-js. Satu paket, tetapi tidak didokumentasikan docs Laravel Go dan `@inertiajs/core` perlu dicantumkan eksplisit di `package.json`. **Opsi C:** tanpa real-time di Sprint 2 (live props tetap ditulis di server, client tidak dipasang transport; halaman hanya diperbarui saat navigasi). |
| P2 | **Visibilitas WO `open` untuk Technician.** | **Disetujui pengguna.** Technician hanya melihat WO dengan `assigned_to` = dirinya (sesuai steering). Setelah di-reassign, teknisi lama kehilangan akses. | Technician juga melihat WO `open` yang belum ditugaskan (baca saja, tanpa ambil sendiri). Menambah satu cabang di `ViewWorkOrder` dan filter Index. |
| P3 | **Model lampiran.** | **Disetujui pengguna.** Tabel `work_order_attachments` (D9), maksimal 5 foto `problem` + 5 foto `completion`, jpg/jpeg/png/webp ≤ 2 MB. | Satu foto per jenis (dua kolom path di `work_orders`). Batas jumlah lain. |
| P4 | **Arti "Admin menutup WO".** Tidak ada status `closed`. | **Disetujui pengguna.** "Tutup" = Admin memindahkan WO `in_progress` atau `on_hold` ke `completed` dengan `resolution_notes` wajib (mis. teknisi berhalangan). | Tambah status `closed` setelah `completed` (verifikasi Admin). Atau Admin tidak bisa menyelesaikan WO. |
| P5 | **Siapa yang boleh membuat WO.** | **Disetujui pengguna.** Requester dan Admin. Technician tidak (steering hanya menyebut Requester). | Technician juga boleh melapor temuan inspeksi. |
| P6 | **Reassign saat `in_progress`/`on_hold`.** | **Disetujui pengguna.** Diizinkan, status tidak berubah, `started_at` tetap. | Reassign mengembalikan status ke `assigned` agar teknisi baru menekan "Mulai". |

### Di luar cakupan Sprint 2

Jadwal PM dan pembuatan WO `preventive` otomatis, suku cadang dan `work_order_spare_parts`, SLA/eskalasi otomatis (durable workflow), notifikasi email/push, komentar/chat di WO, edit judul/deskripsi setelah dibuat, hapus WO, indikator status koneksi WebSocket, dan dashboard statistik WO. Kolom `type = preventive` sudah tersedia agar Sprint PM tidak perlu migrasi ulang.

### Asumsi yang perlu diverifikasi saat implementasi

| # | Asumsi | Cara verifikasi | Fallback |
| --- | --- | --- | --- |
| A1 | `(*model.Builder).LockForUpdate()` tersedia pada query model (Sprint 1 memakainya untuk admin terakhir). | Sudah dipakai di `actions/users.go`; cek ulang saat menulis. | `db.SelectOne[models.WorkOrder](ctx, "select * from work_orders where id = ? for update", id)`. |
| A2 | `db.SelectOne[int64]` dengan `INSERT ... ON CONFLICT ... RETURNING` berjalan di transaksi (`database.md#returning-inserted-ids`). | Test `TestTicketNumbersAreSequentialPerMonth`. | `db.Table("work_order_counters").UpsertSet(...)` lalu `SelectOne` dengan `FOR UPDATE`. |
| A3 | Field `*inertia.Prop` hasil `inertia.Lazy(...).LiveOn(...)` di struct `RenderPage` diserialisasi beserta metadata `liveProps` (Sprint 1 sudah memakai `*inertia.Prop` untuk `Defer`). | Test `AssertProp`/inspeksi respons Inertia JSON memuat `liveProps`. | Pakai `inertia.Render` dengan `inertia.Props{...}` untuk halaman WO. |
| A4 | `laraveltest.Env` yang diberikan setelah default di `tests.New(t, ...)` menimpa `BROADCAST_CONNECTION` menjadi `reverb` untuk test `/broadcasting/auth`. | Test channel HTTP pertama. | Uji callback channel lewat policy saja (sudah dicakup property test), dan satu test HTTP yang memastikan 403 untuk guest. |
| A5 | `broadcast.ToOthers(ctx)` mempertahankan transaksi pada `ctx` turunan, sehingga event tetap menunggu commit. | Test `TestRejectedTransitionBroadcastsNothing` + `TestTransitionBroadcastsOnceAfterCommit`. | Dispatch tanpa `ToOthers` (tab pelaku ikut reload sekali, tidak berbahaya). |
| A6 | `route.Resource("work-orders", ...)` menghasilkan nama route `work-orders.index` dst. dan parameter `{work_order}`. | `laravel route:list`. | Set `Parameter` dan nama route eksplisit. |
| A7 | Opsi `live` pada `createInertiaApp` boleh `undefined`. | `npm run types:check` dan buka halaman dengan `BROADCAST_CONNECTION=log`. | Panggil `createInertiaApp` dengan objek opsi yang dibangun bersyarat. |
| A8 | `laravel-echo` membaca `<meta name="csrf-token">` untuk request otorisasi channel, dan template view menyediakan fungsi `csrfToken` (`csrf.md`). | Subscribe channel di browser lewat HTTP lokal. | Opsi `auth: { headers: { 'X-CSRF-TOKEN': ... } }` di `configureEcho`. |
| A9 | `model.Builder` memiliki `OrWhereIn` dengan subquery `db.Table(...)` di dalam `WhereGroup` (`queries.md#subqueries-and-exists` menunjukkan `WhereIn` dengan subquery). | Test pencarian aset di Index. | Ambil ID aset yang cocok lebih dulu (maks 500) lalu `OrWhereIn` dengan slice. |
| A10 | Tag relasi `model:"belongs_to,foreign_key=assigned_to"` untuk `Assignee` (`model-relationships.md`). | `With("assignee")` di Index. | Muat teknisi dengan query terpisah `WhereIn("id", ids)`. |
| A11 | **Terverifikasi.** `factory.Faker` menyediakan `fake.Unique().Number`, `fake.Sentence()`, dan `fake.Paragraph()` untuk factory `WorkOrder`. `IntBetween` tidak ada sehingga dipakai `Number`; `Sentence` tidak menerima argumen. | Diverifikasi terhadap `database/factories/work_order.go` dan test yang memakai `factories.WorkOrder`. | — |

## Architecture

```mermaid
graph TD
    subgraph Browser
        Pages["pages/WorkOrders/*.tsx"]
        InertiaClient["Inertia client 3.11 (live props)"]
        Echo["Echo + pusher-js (hanya bila realtime aktif)"]
    end

    subgraph App["Laravel Go (single binary)"]
        MW["web group: Session, CSRF, auth.Session, telemetry.UserSpan, inertia.Middleware"]
        Routes["routes/web.go"]
        ChannelAuth["POST /broadcasting/auth → routes/channels.go"]
        H["handlers/workorders, workorderassignments, workordertransitions, workorderassetstatuses, workorderattachments"]
        P["policies/work_order.go"]
        SM["models.CheckTransition / CheckAssignment (murni)"]
        A["actions/work_orders.go"]
        AA["actions.UpdateAsset (Sprint 1)"]
        RA["actions.RecordActivity"]
        EV["events/work_orders.go (BroadcastOn)"]
    end

    Queue[(jobs: queue database)]
    Worker["queue:work"]
    Reverb["laravel reverb:start"]
    PG[(PostgreSQL)]
    Disk[(storage/app/private)]

    Pages --> InertiaClient
    InertiaClient -->|HTTP Inertia| MW --> Routes --> H
    H --> P --> SM
    H --> A
    A --> SM
    A -->|db.Transaction + LockForUpdate| PG
    A --> AA --> RA
    A --> RA --> PG
    A -->|event.Dispatch(ctx tx)| EV
    EV -->|setelah commit| Queue --> Worker --> Reverb
    H -->|upload.Store / web.DiskFile| Disk
    Echo -->|subscribe private-*| Reverb
    Echo -->|otorisasi| ChannelAuth --> P
    Reverb -->|event| Echo --> InertiaClient
    InertiaClient -->|partial reload prop live| MW
```

Alur ringkasnya: handler memeriksa policy, action mengubah data dan log di satu transaksi lalu men-dispatch event, framework menahan event sampai commit, worker queue mengirimnya ke Reverb, Echo menerima di browser, dan Inertia memuat ulang prop live lewat handler yang sama (sehingga policy ditegakkan lagi).

### Struktur file yang ditambah atau diubah

```text
database/migrations/
  2026_02_01_000001_create_work_order_counters_table.go     (baru)
  2026_02_01_000002_create_work_orders_table.go             (baru)
  2026_02_01_000003_create_work_order_attachments_table.go  (baru)
  migrations.go                                             (ubah) daftar 3 migrasi
models/work_order.go                 (baru) WorkOrder, enum, Audit(), aturan transisi, CheckTransition, CheckAssignment
models/work_order_attachment.go      (baru) WorkOrderAttachment, AttachmentKind
policies/work_order.go               (baru) ability per aksi dan role, ability channel
policies/permissions.go              (ubah) view_work_orders, create_work_orders, manage_work_orders
actions/activity.go                  (ubah) EntityWorkOrder + action baru
actions/work_orders.go               (baru) Create, Update, Assign, Transition, ApplyAssetStatus, RecordRejection, NextTicketNumber
actions/work_order_attachments.go    (baru) AddAttachments, RemoveAttachment
actions/assets.go, actions/locations.go (ubah) ErrHasWorkOrders sebelum delete
events/work_orders.go                (baru) WorkOrderCreated, WorkOrderAssigned, WorkOrderStatusUpdated, WorkOrderUpdated
handlers/workorders/                 (baru) Index, Create, Store, Show, Update
handlers/workorderassignments/       (baru) Store
handlers/workordertransitions/       (baru) Store
handlers/workorderassetstatuses/     (baru) Store
handlers/workorderattachments/       (baru) Store, Show, Destroy
handlers/assets, handlers/locations  (ubah) toast untuk ErrHasWorkOrders
support/likes/likes.go               (baru) Escape (dipindah dari handlers/assets.escapeLike, dipakai dua paket)
routes/web.go                        (ubah) route WO
routes/channels.go                   (ubah) channel WO, hapus example-channel
database/factories/work_order.go     (baru)
database/seeders/seeders.go          (ubah) akun demo tambahan + WO demo
resources/views/app.html             (ubah) meta csrf-token
resources/js/app.tsx                 (ubah) Echo + opsi live bersyarat
resources/js/lib/realtime.ts         (baru)
resources/js/lib/labels.ts, types/index.ts, components/Badge.tsx, components/Sidebar.tsx (ubah)
resources/js/components/workorders/  (baru) lihat Struktur Halaman
resources/js/pages/WorkOrders/       (baru) Index, Create, Show
.env.example                         (ubah) contoh REVERB_*, VITE_BROADCAST_CONNECTION
package.json                         (ubah, P1 Opsi A: @laravel/echo-react, laravel-echo, pusher-js)
tests/feature/work_order_*_test.go   (baru)
```

## Data Models

### ER diagram

```mermaid
erDiagram
    users ||--o{ work_orders : "requester_id (RESTRICT)"
    users ||--o{ work_orders : "assigned_to (RESTRICT, nullable)"
    assets ||--o{ work_orders : "asset_id (RESTRICT, nullable)"
    locations ||--o{ work_orders : "location_id (RESTRICT)"
    work_orders ||--o{ work_order_attachments : "work_order_id (RESTRICT)"
    users ||--o{ work_order_attachments : "uploaded_by (RESTRICT)"

    work_order_counters {
        bigint id PK
        string period UK "YYYYMM"
        int last_number
    }
    work_orders {
        bigint id PK
        string ticket_number UK "WO-YYYYMM-XXXX"
        string title
        text description
        bigint asset_id FK "nullable"
        bigint location_id FK
        bigint requester_id FK
        bigint assigned_to FK "nullable"
        enum priority "low|medium|high|urgent"
        enum type "corrective|preventive|inspection"
        enum status "open|assigned|in_progress|on_hold|completed|cancelled"
        date due_date "nullable"
        timestamp started_at "nullable"
        timestamp completed_at "nullable"
        timestamp cancelled_at "nullable"
        text resolution_notes "nullable"
        enum asset_status_before "nullable"
        enum asset_status_applied "nullable: maintenance|down"
        timestamp created_at
        timestamp updated_at
    }
    work_order_attachments {
        bigint id PK
        bigint work_order_id FK
        enum kind "problem|completion"
        string path UK
        string original_name
        string mime
        int size_bytes
        bigint uploaded_by FK
        timestamp created_at
    }
```

`activity_logs` tidak berubah. Log WO memakai `entity_type = 'work_order'` dan `entity_id = work_orders.id`, dilayani indeks Sprint 1 `(entity_type, entity_id, created_at)`.

### Migrasi PostgreSQL

Migrasi maju saja, didaftarkan setelah migrasi Sprint 1:

```go
// database/migrations/migrations.go (tambahan)
{Name: "2026_02_01_000001_create_work_order_counters_table", Run: createWorkOrderCountersTable},
{Name: "2026_02_01_000002_create_work_orders_table", Run: createWorkOrdersTable},
{Name: "2026_02_01_000003_create_work_order_attachments_table", Run: createWorkOrderAttachmentsTable},
```

```go
// database/migrations/2026_02_01_000001_create_work_order_counters_table.go
func createWorkOrderCountersTable(ctx context.Context) error {
	return schema.Create(ctx, "work_order_counters", func(table *schema.Blueprint) {
		table.ID()
		table.String("period").Length(6).Unique()
		table.Integer("last_number").Default(0)

		table.Check("work_order_counters_period_check", "period ~ '^[0-9]{6}$'")
		table.Check("work_order_counters_last_number_check", "last_number >= 0")
	})
}
```

```go
// database/migrations/2026_02_01_000002_create_work_orders_table.go
func createWorkOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "work_orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("ticket_number").Length(20).Unique()
		table.String("title").Length(150)
		table.Text("description")
		table.ForeignID("asset_id").Nullable().References("assets").RestrictOnDelete()
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.ForeignID("requester_id").References("users").RestrictOnDelete()
		table.ForeignID("assigned_to").Nullable().References("users").RestrictOnDelete()
		table.Enum("priority", "low", "medium", "high", "urgent").Default("medium")
		table.Enum("type", "corrective", "preventive", "inspection").Default("corrective")
		table.Enum("status", "open", "assigned", "in_progress", "on_hold", "completed", "cancelled").Default("open")
		table.Date("due_date").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Text("resolution_notes").Nullable()
		table.Enum("asset_status_before", "operational", "maintenance", "down").Nullable()
		table.Enum("asset_status_applied", "maintenance", "down").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("assigned_to", "status")
		table.Index("requester_id", "created_at")
		table.Index("asset_id", "created_at")
		table.Index("location_id")
		table.Index("priority")
		table.Index("type")
		table.Index("due_date")
		table.Index("created_at")

		table.Check("work_orders_ticket_format_check", "ticket_number ~ '^WO-[0-9]{6}-[0-9]{4,}$'")
		table.Check("work_orders_assignee_check",
			"(status = 'open' AND assigned_to IS NULL) OR "+
				"(status IN ('assigned','in_progress','on_hold','completed') AND assigned_to IS NOT NULL) OR "+
				"status = 'cancelled'")
		table.Check("work_orders_started_check",
			"status NOT IN ('in_progress','on_hold','completed') OR started_at IS NOT NULL")
		table.Check("work_orders_completed_check",
			"((status = 'completed') = (completed_at IS NOT NULL)) AND "+
				"(status <> 'completed' OR (resolution_notes IS NOT NULL AND btrim(resolution_notes) <> ''))")
		table.Check("work_orders_cancelled_check", "(status = 'cancelled') = (cancelled_at IS NOT NULL)")
		table.Check("work_orders_time_order_check",
			"completed_at IS NULL OR started_at IS NULL OR completed_at >= started_at")
		table.Check("work_orders_asset_status_pair_check",
			"(asset_status_before IS NULL) = (asset_status_applied IS NULL)")
		table.Check("work_orders_asset_status_needs_asset_check",
			"asset_status_applied IS NULL OR asset_id IS NOT NULL")
	})
}
```

```go
// database/migrations/2026_02_01_000003_create_work_order_attachments_table.go
func createWorkOrderAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "work_order_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("work_order_id").References("work_orders").RestrictOnDelete()
		table.Enum("kind", "problem", "completion")
		table.String("path").Unique()
		table.String("original_name").Length(255)
		table.String("mime").Length(100)
		table.Integer("size_bytes")
		table.ForeignID("uploaded_by").References("users").RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("work_order_id", "kind")
		table.Index("uploaded_by")
		table.Check("work_order_attachments_size_check", "size_bytes > 0 AND size_bytes <= 2097152")
	})
}
```

Catatan skema:

- CHECK constraint adalah jaring pengaman terakhir. Aturan yang sama ditegakkan lebih dulu oleh `models.CheckTransition` agar pengguna mendapat pesan yang jelas.
- `work_orders_assignee_check` mengizinkan `cancelled` dengan atau tanpa teknisi, karena WO bisa dibatalkan dari `open` maupun setelah ditugaskan.
- `completed_at >= started_at` membandingkan dua timestamp dari jam aplikasi yang sama (`date.Now(ctx)`).
- Indeks `(assigned_to, status)` melayani daftar teknisi. `(requester_id, created_at)` melayani daftar requester. `(status, created_at)` melayani daftar admin dengan filter status dan urutan terbaru.
- `ticket_number` unik sekaligus melayani pencarian tiket persis/prefiks. Pencarian `ILIKE '%q%'` pada tiket tidak memakai indeks btree, sama seperti aset di Sprint 1; volume sprint ini cukup kecil.
- FK `RESTRICT` dari `work_orders.asset_id` dan `location_id` membuat aset/lokasi yang punya WO tidak bisa dihapus. `actions.DeleteAsset` dan `actions.DeleteLocation` memeriksa ini lebih dulu dan mengembalikan `ErrHasWorkOrders` (toast error ke halaman index; teks aset dan lokasi berbeda, lihat tabel Error Handling).
- Migrasi Sprint 1 tidak diubah.

### Penomoran tiket yang aman konkurensi

```go
// actions/work_orders.go
var ticketZone = mustLoadLocation("Asia/Jakarta") // tzdata ter-embed lewat paket date

// NextTicketNumber must run inside the transaction that inserts the work order,
// so a rollback also undoes the counter increment.
func NextTicketNumber(ctx context.Context, at time.Time) (string, error) {
	period := at.In(ticketZone).Format("200601")
	n, err := db.SelectOne[int64](ctx,
		`insert into work_order_counters (period, last_number) values (?, 1)
		 on conflict (period) do update set last_number = work_order_counters.last_number + 1
		 returning last_number`, period)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("WO-%s-%04d", period, n), nil
}
```

Cara kerjanya:

1. Request pertama di suatu bulan menyisipkan baris `(202602, 1)`. Request berikutnya menabrak `period` unik dan menjalankan `DO UPDATE`, yang mengunci baris itu.
2. Request bersamaan pada periode yang sama menunggu kunci baris sampai transaksi pertama commit atau rollback, lalu membaca nilai terbaru. Tidak ada dua transaksi yang mendapat `last_number` sama.
3. Bila transaksi WO gagal setelah nomor diambil, kenaikan counter ikut di-rollback. Nomor yang ter-commit per periode selalu 1, 2, 3, … tanpa celah.
4. Kunci hanya ditahan selama transaksi pembuatan WO (satu INSERT WO + satu log + event yang ditahan). Unggahan foto disimpan ke disk **sebelum** transaksi, sehingga I/O file tidak memperpanjang kunci.
5. Lebih dari 9999 WO dalam sebulan menghasilkan 5 digit (`%04d` tidak memotong). CHECK `[0-9]{4,}` mengizinkannya.
6. Periode memakai `Asia/Jakarta`, sehingga WO yang dibuat 1 Maret pukul 00.30 WIB bernomor `WO-202603-…`, bukan Februari (UTC).

### Model Go

```go
// models/work_order.go
type WorkOrderStatus string
type Priority string
type WorkOrderType string

const (
	StatusOpen       WorkOrderStatus = "open"
	StatusAssigned   WorkOrderStatus = "assigned"
	StatusInProgress WorkOrderStatus = "in_progress"
	StatusOnHold     WorkOrderStatus = "on_hold"
	StatusCompleted  WorkOrderStatus = "completed"
	StatusCancelled  WorkOrderStatus = "cancelled"

	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"

	TypeCorrective WorkOrderType = "corrective"
	TypePreventive WorkOrderType = "preventive"
	TypeInspection WorkOrderType = "inspection"
)

var (
	WorkOrderStatuses = []WorkOrderStatus{StatusOpen, StatusAssigned, StatusInProgress, StatusOnHold, StatusCompleted, StatusCancelled}
	Priorities        = []Priority{PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent}
	WorkOrderTypes    = []WorkOrderType{TypeCorrective, TypePreventive, TypeInspection}
)

func (s WorkOrderStatus) Terminal() bool { return s == StatusCompleted || s == StatusCancelled }

type WorkOrder struct {
	ID                 int64           `json:"id"`
	TicketNumber       string          `json:"ticket_number"`
	Title              string          `json:"title"`
	Description        string          `json:"description"`
	AssetID            *int64          `json:"asset_id"`
	LocationID         int64           `json:"location_id"`
	RequesterID        int64           `json:"requester_id"`
	AssignedTo         *int64          `json:"assigned_to"`
	Priority           Priority        `json:"priority"`
	Type               WorkOrderType   `json:"type"`
	Status             WorkOrderStatus `json:"status"`
	DueDate            *date.Date      `json:"due_date"`
	StartedAt          *time.Time      `json:"started_at"`
	CompletedAt        *time.Time      `json:"completed_at"`
	CancelledAt        *time.Time      `json:"cancelled_at"`
	ResolutionNotes    *string         `json:"resolution_notes"`
	AssetStatusBefore  *AssetStatus    `json:"-"`
	AssetStatusApplied *AssetStatus    `json:"-"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`

	Asset     *Asset    `json:"asset,omitzero" model:"belongs_to"`
	Location  *Location `json:"location,omitzero" model:"belongs_to"`
	Requester *User     `json:"requester,omitzero" model:"belongs_to"`
	Assignee  *User     `json:"assignee,omitzero" model:"belongs_to,foreign_key=assigned_to"`
}

// Audit lists the fields recorded in activity logs. Free text stays out of
// "updated" diffs except resolution_notes, which is part of completing.
func (w WorkOrder) Audit() map[string]any {
	return map[string]any{
		"ticket_number": w.TicketNumber,
		"title":         w.Title,
		"asset_id":      derefInt(w.AssetID),
		"location_id":   w.LocationID,
		"requester_id":  w.RequesterID,
		"assigned_to":   derefInt(w.AssignedTo),
		"priority":      string(w.Priority),
		"type":          string(w.Type),
		"status":        string(w.Status),
		"due_date":      auditDate(w.DueDate),
	}
}
```

`description` tidak masuk snapshot audit karena sudah tersimpan di baris WO dan tidak bisa diubah setelah dibuat (di luar cakupan). `AssetStatusBefore`/`Applied` bertag `json:"-"`; frontend menerima ringkasan `asset_hold` yang sudah diolah (lihat `WorkOrderDetail`).

```go
// models/work_order_attachment.go
type AttachmentKind string

const (
	AttachmentProblem    AttachmentKind = "problem"
	AttachmentCompletion AttachmentKind = "completion"
	MaxAttachmentsPerKind                = 5
)

type WorkOrderAttachment struct {
	ID           int64          `json:"id"`
	WorkOrderID  int64          `json:"work_order_id"`
	Kind         AttachmentKind `json:"kind"`
	Path         string         `json:"-"`
	OriginalName string         `json:"original_name"`
	Mime         string         `json:"mime"`
	SizeBytes    int64          `json:"size_bytes"`
	UploadedBy   int64          `json:"uploaded_by"`
	CreatedAt    time.Time      `json:"created_at" db:",default"`

	Uploader *User `json:"uploader,omitzero" model:"belongs_to,foreign_key=uploaded_by"`
}
```

`Path` tidak pernah dikirim ke browser. `OriginalName` dipotong ke 255 karakter dan hanya ditampilkan sebagai teks (React meng-escape), tidak pernah dipakai sebagai nama file di disk.

### Format `activity_logs` untuk WO

`entity_type = 'work_order'`. Nilai `changes` tetap bertipe `map[string]FieldChange` (Sprint 1), sehingga `RecordActivity` dan `ActivityRow` tidak berubah.

| `action` | Kapan | `changes` |
| --- | --- | --- |
| `created` | WO dibuat | `Diff(nil, wo.Audit())` + `attachments: {old: 0, new: n}` bila ada foto |
| `updated` | Admin mengubah prioritas/due date | hanya field yang berubah |
| `assigned` | Penugasan atau reassign | `assigned_to: {old, new}`, plus `status: {open → assigned}` saat penugasan pertama |
| `status_changed` | Transisi status sukses | `status: {old, new}`; opsional `note`, `resolution_notes: {null → teks}`, `asset_status: {applied → before}` atau `asset_restore: {null → "skipped_by_user"|"skipped_changed_elsewhere"}` |
| `asset_status_changed` | Aksi terkonfirmasi ubah status aset | `asset_status: {old: "operational", new: "down"}`, `asset_id: {old: null, new: 7}` |
| `attachment_added` | Foto ditambah setelah WO dibuat (satu log per file) | `attachment: {old: null, new: {id, kind}}` |
| `attachment_removed` | Foto dihapus (satu log per file) | `attachment: {old: {id, kind}, new: null}` |
| `rejected_transition` | Percobaan transisi/penugasan/ubah aset yang ditolak | `operation: {old: null, new: "transition"|"assign"|"asset_status"}`, `status: {old: from, new: to}`, `reason: {old: null, new: kode}`, opsional `assigned_to: {old, new}` |

Kode `reason`: `role_not_allowed`, `not_assignee`, `not_requester`, `invalid_transition`, `terminal_status`, `stale_status`, `missing_resolution_notes`, `technician_invalid`, `same_technician`, `asset_not_eligible`, `asset_status_unchanged`, `asset_held_by_other`. Label Indonesia ada di `resources/js/lib/labels.ts`.

Perubahan status aset tetap menghasilkan log `updated` pada `entity_type = 'asset'` lewat `actions.UpdateAsset` (Sprint 1), sehingga riwayat aset di `Assets/Show` ikut menampilkannya.

## State Machine Work Order

### Diagram status

```mermaid
stateDiagram-v2
    [*] --> open: Requester/Admin membuat WO
    open --> assigned: Admin menugaskan teknisi aktif
    assigned --> assigned: Admin reassign
    assigned --> in_progress: Teknisi yang ditugaskan memulai
    in_progress --> on_hold: Teknisi menunda
    on_hold --> in_progress: Teknisi melanjutkan
    in_progress --> completed: Teknisi/Admin menyelesaikan (resolution_notes wajib)
    on_hold --> completed: Admin menutup (resolution_notes wajib)
    open --> cancelled: Requester pemilik / Admin
    assigned --> cancelled: Admin
    in_progress --> cancelled: Admin
    on_hold --> cancelled: Admin
    completed --> [*]
    cancelled --> [*]

    note right of in_progress
        Reassign oleh Admin juga diizinkan di
        in_progress dan on_hold (status tetap).
        WO corrective + urgent: aksi terkonfirmasi
        ubah status aset ke maintenance/down.
    end note
```

`completed` dan `cancelled` adalah status akhir. Tidak ada transisi, penugasan, perubahan prioritas, atau lampiran baru setelahnya.

### Tabel aturan transisi

Relasi pelaku: **Admin** = role admin. **Assignee** = role technician dan `assigned_to = user.id`. **Owner** = `requester_id = user.id` (role apa pun yang boleh melihat WO-nya).

| # | Operasi | From | To | Pelaku | Prasyarat | Efek samping | Log |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | assign | `open` | `assigned` | Admin | teknisi: role `technician`, `is_active = true` | `assigned_to` diisi | `assigned` |
| T2 | reassign | `assigned`, `in_progress`, `on_hold` | (tetap) | Admin | teknisi valid dan berbeda dari yang sekarang | `assigned_to` diganti | `assigned` |
| T3 | start | `assigned` | `in_progress` | Assignee | — | `started_at = now` bila masih null | `status_changed` |
| T4 | hold | `in_progress` | `on_hold` | Assignee | `note` opsional (≤ 1000) | — | `status_changed` (+ `note`) |
| T5 | resume | `on_hold` | `in_progress` | Assignee | — | — | `status_changed` |
| T6 | complete | `in_progress` | `completed` | Assignee | `resolution_notes` tidak kosong setelah trim (≤ 5000) | `completed_at = now`, simpan `resolution_notes`, pemulihan status aset (R1) | `status_changed` |
| T7 | close | `in_progress`, `on_hold` | `completed` | Admin | sama dengan T6 | sama dengan T6 | `status_changed` |
| T8 | cancel | `open` | `cancelled` | Owner (Requester) | — | `cancelled_at = now` | `status_changed` |
| T9 | cancel | `open`, `assigned`, `in_progress`, `on_hold` | `cancelled` | Admin | `note` opsional | `cancelled_at = now`, pemulihan status aset (R1) | `status_changed` |
| A1 | asset_status | `in_progress` | (tetap) | Assignee atau Admin | `type = corrective`, `priority = urgent`, ada aset, aset bukan `retired`, `asset_status_applied` masih null, tidak ada WO aktif lain yang menahan status aset yang sama, nilai pilihan ≠ status aset sekarang | `asset_status_before = asset.status`, `asset_status_applied = pilihan`, `actions.UpdateAsset(status = pilihan)` | `asset_status_changed` (WO) + `updated` (asset) |
| R1 | (bagian dari T6/T7/T9) | — | — | — | `asset_status_applied` tidak null | Bila `restore_asset = true` dan `asset.status = asset_status_applied`: `UpdateAsset(status = asset_status_before)`. Bila aset sudah diubah pihak lain: dilewati. Kedua kolom dikosongkan. | field `asset_status` atau `asset_restore` di log `status_changed` |

Semua kombinasi lain ditolak. Urutan pemeriksaan di `CheckTransition` menentukan alasan yang dicatat:

1. `terminal_status` bila `from` sudah akhir.
2. `stale_status` bila `expected_status` ≠ status sebenarnya (baris terkunci).
3. `invalid_transition` bila tidak ada aturan `from → to` untuk role mana pun.
4. `role_not_allowed` bila aturan ada tetapi bukan untuk role pelaku.
5. `not_assignee` / `not_requester` bila role cocok tetapi relasi tidak.
6. `missing_resolution_notes` untuk T6/T7.

Urutan ini membuat pesan stabil dan mudah diuji: pengguna yang salah role selalu mendapat 403, sedangkan status basi atau prasyarat kurang selalu mendapat 422.

### Fungsi murni state machine

```go
// models/work_order.go
type Actor struct {
	ID   int64
	Role Role
}

type Relation int

const (
	RelAdmin Relation = iota
	RelAssignee
	RelOwner
)

type TransitionRule struct {
	From []WorkOrderStatus
	To   WorkOrderStatus
	By   Relation
}

var TransitionRules = []TransitionRule{
	{From: []WorkOrderStatus{StatusAssigned}, To: StatusInProgress, By: RelAssignee},                            // T3
	{From: []WorkOrderStatus{StatusInProgress}, To: StatusOnHold, By: RelAssignee},                              // T4
	{From: []WorkOrderStatus{StatusOnHold}, To: StatusInProgress, By: RelAssignee},                              // T5
	{From: []WorkOrderStatus{StatusInProgress}, To: StatusCompleted, By: RelAssignee},                           // T6
	{From: []WorkOrderStatus{StatusInProgress, StatusOnHold}, To: StatusCompleted, By: RelAdmin},                // T7
	{From: []WorkOrderStatus{StatusOpen}, To: StatusCancelled, By: RelOwner},                                    // T8
	{From: []WorkOrderStatus{StatusOpen, StatusAssigned, StatusInProgress, StatusOnHold}, To: StatusCancelled, By: RelAdmin}, // T9
}

type RejectReason string

type TransitionError struct {
	Reason RejectReason
	From   WorkOrderStatus
	To     WorkOrderStatus
}

func (e *TransitionError) Error() string   { return string(e.Reason) }
func (e *TransitionError) Forbidden() bool { /* role_not_allowed, not_assignee, not_requester */ }
func (e *TransitionError) Message() string { /* pesan Indonesia, mis. "Status work order sudah berubah. Muat ulang halaman." */ }

type TransitionRequest struct {
	To              WorkOrderStatus
	ExpectedStatus  WorkOrderStatus
	ResolutionNotes string
}

// CheckTransition returns nil when actor may move wo to req.To. It reads no
// database state, so policies, actions, UI flags and tests share it.
func CheckTransition(actor Actor, wo WorkOrder, req TransitionRequest) *TransitionError

// CheckAssignment covers T1 and T2. technician is the target user as loaded
// inside the transaction (nil when the id does not exist).
func CheckAssignment(actor Actor, wo WorkOrder, technician *User, expected WorkOrderStatus) *TransitionError

// CheckAssetStatus covers A1. heldElsewhere reports another active work order
// holding a status on the same asset. An empty expected skips the stale check
// (snapshot checks for UI flags); handlers always validate it as required.
func CheckAssetStatus(actor Actor, wo WorkOrder, asset *Asset, choice AssetStatus, expected WorkOrderStatus, heldElsewhere bool) *TransitionError
```

Urutan penolakan `CheckAssetStatus` tetap: `terminal_status` → `stale_status` → `role_not_allowed` → `not_assignee` → `asset_not_eligible` → `asset_held_by_other` → `asset_status_unchanged`.

Spesifikasi formal `CheckTransition`:

- **Prasyarat:** `req.To ∈ WorkOrderStatuses` (sudah divalidasi form), `actor.Role ∈ {admin, technician, requester}`.
- **Pascakondisi:** hasil `nil` ⇔ ada aturan `r ∈ TransitionRules` dengan `wo.Status ∈ r.From`, `r.To = req.To`, `relation(actor, wo, r.By)` benar, `req.ExpectedStatus = wo.Status` (bila diisi), dan untuk `req.To = completed` berlaku `trim(req.ResolutionNotes) ≠ ""`. Bila tidak, hasil berisi alasan pertama yang gagal menurut urutan di atas.
- **Tanpa efek samping**, tidak membaca waktu, tidak membaca database.

```text
ALGORITHM CheckTransition(actor, wo, req)
  IF wo.Status ∈ {completed, cancelled} THEN RETURN reject(terminal_status)
  IF req.ExpectedStatus ≠ "" AND req.ExpectedStatus ≠ wo.Status THEN RETURN reject(stale_status)
  candidates ← { r ∈ TransitionRules | wo.Status ∈ r.From ∧ r.To = req.To }
  IF candidates = ∅ THEN RETURN reject(invalid_transition)
  roleMatches ← { r ∈ candidates | roleOf(r.By) = actor.Role ∨ (r.By = RelOwner ∧ actor.Role = requester) }
  IF roleMatches = ∅ THEN RETURN reject(role_not_allowed)
  FOR r IN roleMatches DO
    IF relation(actor, wo, r.By) THEN
      IF req.To = completed ∧ trim(req.ResolutionNotes) = "" THEN RETURN reject(missing_resolution_notes)
      RETURN nil
    END IF
  END FOR
  RETURN reject(RelAssignee ∈ roleMatches.By ? not_assignee : not_requester)
```

`roleOf(RelAdmin) = admin`, `roleOf(RelAssignee) = technician`. `RelOwner` hanya dipakai oleh requester (T8). Admin yang kebetulan menjadi requester WO-nya sendiri memakai aturan T9 yang lebih luas.

### Sequence: transisi status (sukses, ditolak, dan balapan)

```mermaid
sequenceDiagram
    actor T as Teknisi
    participant H as workordertransitions.Store
    participant P as policies.TransitionWorkOrder
    participant X as actions.TransitionWorkOrder
    participant DB as PostgreSQL
    participant EV as event.Dispatch
    participant Q as Queue → Reverb

    T->>H: POST /work-orders/42/transitions {to: completed, expected_status: in_progress, resolution_notes, restore_asset}
    H->>DB: model.FromRoute(work_order)
    H->>H: auth.Authorize(ViewWorkOrder) — gagal ⇒ 404, tanpa log
    H->>H: r.Validate[Input] — enum/panjang salah ⇒ 422, tanpa log
    H->>P: auth.Can(TransitionWorkOrder(&wo, req))
    alt policy menolak (snapshot)
        H->>X: RecordRejection(r, wo, op=transition, err)
        X->>DB: INSERT activity_logs (rejected_transition) [autocommit]
        H-->>T: 403 (role) atau 422 (status/prasyarat)
    else policy mengizinkan
        H->>X: TransitionWorkOrder(r, &wo, req)
        X->>DB: BEGIN
        X->>DB: SELECT ... FROM work_orders WHERE id = 42 FOR UPDATE
        X->>X: CheckTransition(actor, locked, req)
        alt status sudah berubah (stale) atau aturan gagal
            X->>DB: ROLLBACK
            X->>DB: INSERT activity_logs (rejected_transition, reason=stale_status) [ctx pemanggil]
            X-->>H: *TransitionError
            H-->>T: 422 web.Invalid("status", pesan)
        else valid
            X->>DB: UPDATE work_orders SET status, completed_at, resolution_notes
            opt asset_status_applied ≠ null (R1)
                X->>DB: SELECT asset FOR UPDATE
                X->>DB: SAVEPOINT; actions.UpdateAsset(status=before) + log asset; RELEASE
            end
            X->>DB: INSERT activity_logs (status_changed)
            X->>EV: Dispatch(ctx tx, WorkOrderStatusUpdated) — ditahan
            X->>DB: COMMIT
            EV->>Q: push job broadcast (setelah commit)
            H-->>T: 302 back + toast "Work order diselesaikan."
            Q-->>T: private-work-orders.42 → live prop reload (tab lain)
        end
    end
```

### Sequence: pembuatan WO dan penomoran

```mermaid
sequenceDiagram
    actor R as Requester
    participant H as workorders.Store
    participant S as storage (disk local)
    participant X as actions.CreateWorkOrder
    participant DB as PostgreSQL

    R->>H: POST /work-orders (multipart: title, description, asset_id?, location_id?, priority, photos[])
    H->>H: auth.Authorize(CreateWorkOrder) + r.Validate[Input]
    H->>DB: resolve lokasi dari aset (D5)
    H->>S: upload.Store tiap foto → nama file acak buatan server langsung di work-orders/
    H->>X: CreateWorkOrder(r, &wo, input, photos)
    X->>DB: BEGIN
    X->>DB: INSERT ... ON CONFLICT (period) DO UPDATE ... RETURNING last_number
    X->>DB: INSERT work_orders (ticket_number, status=open, requester_id=actor)
    X->>DB: INSERT work_order_attachments (kind=problem) × n
    X->>DB: INSERT activity_logs (created)
    X->>X: event.Dispatch(ctx, WorkOrderCreated) — ditahan
    X->>DB: COMMIT
    alt action gagal
        H->>S: hapus semua path yang baru diunggah
        H-->>R: 500 / 422
    else sukses
        H-->>R: 302 /work-orders/{id} + toast "Laporan WO-202602-0007 berhasil dibuat."
    end
```

### Sequence: aksi terkonfirmasi status aset

```mermaid
sequenceDiagram
    actor T as Teknisi
    participant UI as WorkOrders/Show
    participant H as workorderassetstatuses.Store
    participant X as actions.ApplyAssetStatus
    participant DB as PostgreSQL

    UI->>UI: work_order.can.change_asset_status = true (corrective + urgent + in_progress)
    T->>UI: klik "Ubah status aset"
    UI->>UI: ConfirmDialog: pilih "Dalam perawatan" atau "Rusak"
    T->>H: POST /work-orders/42/asset-status {asset_status: down, expected_status: in_progress}
    H->>H: ViewWorkOrder (404) + Validate + auth.Can(ChangeWorkOrderAssetStatus(&wo, asset, down, in_progress))
    H->>X: ApplyAssetStatus(r, &wo, down, in_progress)
    X->>DB: BEGIN; SELECT wo FOR UPDATE; SELECT asset FOR UPDATE
    X->>DB: EXISTS WO aktif lain dengan asset_status_applied pada aset ini?
    X->>X: CheckAssetStatus(actor, wo, asset, down, in_progress, heldElsewhere)
    X->>DB: UPDATE work_orders SET asset_status_before = 'operational', asset_status_applied = 'down'
    X->>DB: SAVEPOINT; actions.UpdateAsset(status=down) → log asset "updated"; RELEASE
    X->>DB: INSERT activity_logs (asset_status_changed)
    X->>X: Dispatch WorkOrderUpdated (ditahan)
    X->>DB: COMMIT
    H-->>T: 302 back + toast "Status aset diubah menjadi Rusak."
```

Urutan kunci selalu **WO lalu aset**, baik di A1 maupun R1, sehingga dua transaksi pada WO/aset yang sama tidak saling deadlock.

## Components and Interfaces

### Route (`routes/web.go`)

Semua route WO berada di grup `auth.Authenticate{}` yang sudah ada. `route.Resource` hanya memakai aksi CRUD yang relevan. Operasi alur kerja menjadi paket sub-resource sesuai AGENTS.md.

| Method | URI | Nama route | Handler | Policy |
| --- | --- | --- | --- | --- |
| GET | `/work-orders` | `work-orders.index` | `workorders.Index` | `ViewAnyWorkOrder()` |
| GET | `/work-orders/create` | `work-orders.create` | `workorders.Create` | `CreateWorkOrder()` |
| POST | `/work-orders` | `work-orders.store` | `workorders.Store` | `CreateWorkOrder()` |
| GET | `/work-orders/{work_order}` | `work-orders.show` | `workorders.Show` | `ViewWorkOrder(&wo)` |
| PUT/PATCH | `/work-orders/{work_order}` | `work-orders.update` | `workorders.Update` | `UpdateWorkOrder(&wo)` |
| POST | `/work-orders/{work_order}/assignment` | `work-orders.assignment.store` | `workorderassignments.Store` | `ViewWorkOrder` + `AssignWorkOrder(&wo, technician, expected)` |
| POST | `/work-orders/{work_order}/transitions` | `work-orders.transitions.store` | `workordertransitions.Store` | `ViewWorkOrder` + `TransitionWorkOrder(&wo, req)` |
| POST | `/work-orders/{work_order}/asset-status` | `work-orders.asset-status.store` | `workorderassetstatuses.Store` | `ViewWorkOrder` + `ChangeWorkOrderAssetStatus(&wo, asset, choice, expected)` |
| POST | `/work-orders/{work_order}/attachments` | `work-orders.attachments.store` | `workorderattachments.Store` | `ViewWorkOrder` + `AddWorkOrderAttachment(&wo, kind)` |
| GET | `/work-orders/{work_order}/attachments/{attachment}` | `work-orders.attachments.show` | `workorderattachments.Show` | `ViewWorkOrder(&wo)` |
| DELETE | `/work-orders/{work_order}/attachments/{attachment}` | `work-orders.attachments.destroy` | `workorderattachments.Destroy` | `ViewWorkOrder` + `DeleteWorkOrderAttachment(&wo, &att)` |
| POST | `/broadcasting/auth` | (bawaan framework) | `routing.Channels.Authorize` | callback di `routes/channels.go` |

```go
// routes/web.go (tambahan di grup Authenticate)
route.Resource("work-orders", routing.Resource{
	Index: workorders.Index, Create: workorders.Create, Store: workorders.Store,
	Show: workorders.Show, Update: workorders.Update,
})
route.Post("/work-orders/{work_order}/assignment", workorderassignments.Store).Name("work-orders.assignment.store")
route.Post("/work-orders/{work_order}/transitions", workordertransitions.Store).Name("work-orders.transitions.store")
route.Post("/work-orders/{work_order}/asset-status", workorderassetstatuses.Store).Name("work-orders.asset-status.store")
route.Post("/work-orders/{work_order}/attachments", workorderattachments.Store).
	Name("work-orders.attachments.store").Limits(web.Limits{Uploads: 12 << 20})
route.Get("/work-orders/{work_order}/attachments/{attachment}", workorderattachments.Show).Name("work-orders.attachments.show")
route.Delete("/work-orders/{work_order}/attachments/{attachment}", workorderattachments.Destroy).Name("work-orders.attachments.destroy")
```

`workorders.Store` juga menerima foto (maks 5 × 2 MB = 10 MB), masih di bawah batas default 16 MiB. `Limits` pada route lampiran hanya mempersempit batas. `Edit` tidak dibuat karena perubahan prioritas/due date dilakukan dari panel di halaman Show.

### Policy (`policies/work_order.go`)

```go
var actorOf = models.ActorOf // func ActorOf(u *User) Actor { return Actor{ID: u.ID, Role: u.Role} }

func isAssignee(u *models.User, wo *models.WorkOrder) bool {
	return u.Role == models.RoleTechnician && wo.AssignedTo != nil && *wo.AssignedTo == u.ID
}

func ViewAnyWorkOrder() auth.Ability[models.User] { return anyRole }

// ViewWorkOrder hides other people's work orders as 404.
func ViewWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		switch {
		case u.Role == models.RoleAdmin:
			return nil
		case isAssignee(u, wo):
			return nil
		case u.Role == models.RoleRequester && wo.RequesterID == u.ID:
			return nil
		}
		return auth.DenyAsNotFound()
	}
}

func CreateWorkOrder() auth.Ability[models.User] {
	return allowRoles(models.RoleAdmin, models.RoleRequester)
}

// ManageWorkOrders gates the technician filter, the assignment panel and the
// choice of work order type.
func ManageWorkOrders() auth.Ability[models.User] { return adminOnly }

func UpdateWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] {
	return func(ctx context.Context, u *models.User) error {
		if err := adminOnly(ctx, u); err != nil {
			return err
		}
		return auth.Allow(!wo.Status.Terminal())
	}
}

func AssignWorkOrder(wo *models.WorkOrder, technician *models.User, expected models.WorkOrderStatus) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckAssignment(actorOf(u), *wo, technician, expected)
	})
}

func TransitionWorkOrder(wo *models.WorkOrder, req models.TransitionRequest) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckTransition(actorOf(u), *wo, req)
	})
}

// ChangeWorkOrderAssetStatus takes an empty expected status for snapshot checks
// (UI flags). heldElsewhere is re-checked under lock in the action, so the
// policy always passes false.
func ChangeWorkOrderAssetStatus(wo *models.WorkOrder, asset *models.Asset, choice models.AssetStatus, expected models.WorkOrderStatus) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckAssetStatus(actorOf(u), *wo, asset, choice, expected, false)
	})
}

// transitionAbility turns a state-machine rejection into a real denial.
// Returning the *TransitionError itself would be a non-denial error, which
// auth.Authorize answers with a 500 (authorization.md).
func transitionAbility(check func(*models.User) *models.TransitionError) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if rej := check(u); rej != nil {
			return auth.Deny(rej.Message()) // pesan Indonesia per alasan
		}
		return nil
	}
}

func AddWorkOrderAttachment(wo *models.WorkOrder, kind models.AttachmentKind) auth.Ability[models.User]
func DeleteWorkOrderAttachment(wo *models.WorkOrder, att *models.WorkOrderAttachment) auth.Ability[models.User]

// Channel abilities (dipanggil routes/channels.go)
func ListenAllWorkOrders() auth.Ability[models.User]                 { return adminOnly }
func ListenOwnWorkOrders(userID int64) auth.Ability[models.User]     // u.ID == userID
func ListenWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] { return ViewWorkOrder(wo) }
```

Docs `authorization.md` menyatakan ability yang mengembalikan error selain denial menghasilkan 500, dan `auth.Can` tidak pernah mengembalikan error untuk denial. Karena itu ability selalu mengembalikan `auth.Deny(...)`. Handler yang perlu kode alasan (untuk log dan pemetaan 403/422) memanggil `auth.Can` lalu, bila `false`, memanggil `models.CheckTransition` yang sama untuk membaca `Reason`. Fungsi itu murni, jadi hasilnya identik dengan keputusan policy.

Matriks lampiran:

| Operasi | Admin | Assignee | Owner (Requester) |
| --- | --- | --- | --- |
| Tambah `problem` | status bukan akhir | — | status `open` atau `assigned` |
| Tambah `completion` | status bukan akhir | status `in_progress` | — |
| Hapus | status bukan akhir | lampiran yang ia unggah, status bukan akhir | lampiran yang ia unggah, status `open` |
| Lihat | semua WO | WO yang ditugaskan | WO miliknya |

Batas 5 per jenis diperiksa di action di bawah kunci baris WO (`ErrTooManyAttachments` → `web.Invalid("photos", "Maksimal 5 foto per jenis.")`).

### Matriks RBAC work order

| Kemampuan | Admin | Technician | Requester |
| --- | --- | --- | --- |
| Daftar WO | semua | `assigned_to = self` | `requester_id = self` |
| Detail, timeline, lampiran | semua | WO yang ditugaskan | WO miliknya |
| Buat WO | ✓ (pilih tipe) | — | ✓ (tipe `corrective`) |
| Ubah prioritas / due date | ✓ (status bukan akhir) | — | — |
| Tugaskan / reassign | ✓ | — | — |
| start, hold, resume, complete | — | assignee | — |
| Tutup (T7) | ✓ | — | — |
| Batalkan | ✓ (T9) | — | owner, hanya `open` (T8) |
| Ubah status aset (A1) | ✓ | assignee | — |
| Lihat entri `rejected_transition` di timeline | ✓ | — | — |

### Permission untuk frontend

```go
// policies/permissions.go (tambahan field)
type Permissions struct {
	ManageUsers      bool `json:"manage_users"`
	ManageLocations  bool `json:"manage_locations"`
	ManageAssets     bool `json:"manage_assets"`
	ViewAssetDetails bool `json:"view_asset_details"`
	ViewWorkOrders   bool `json:"view_work_orders"`   // ViewAnyWorkOrder()
	CreateWorkOrders bool `json:"create_work_orders"` // CreateWorkOrder()
	ManageWorkOrders bool `json:"manage_work_orders"` // adminOnly: filter teknisi, panel penugasan
}
```

Flag per WO (tombol aksi) dihitung server di `workorders.Show` dengan `auth.Can` terhadap ability yang sama dengan handler tujuan, lalu dikirim sebagai `work_order.can`:

```go
type WorkOrderAbilities struct {
	Update            bool `json:"update"`
	Assign            bool `json:"assign"`
	Start             bool `json:"start"`
	Hold              bool `json:"hold"`
	Resume            bool `json:"resume"`
	Complete          bool `json:"complete"`
	Cancel            bool `json:"cancel"`
	ChangeAssetStatus bool `json:"change_asset_status"`
	AddProblemPhoto   bool `json:"add_problem_photo"`
	AddCompletionPhoto bool `json:"add_completion_photo"`
}
```

`Complete` dihitung dengan `ResolutionNotes: "x"` (prasyarat teks dicek saat submit), `ExpectedStatus = wo.Status`. Untuk `Assign`, teknisi dummy aktif dipakai supaya flag hanya bergantung pada role dan status. `ChangeAssetStatus` dihitung dengan `ChangeWorkOrderAssetStatus(&wo, asset, choice, "")`: `expected` kosong menandai cek snapshot (pemeriksaan `stale_status` dilewati, setara dengan `expected = wo.Status`), dan flag `true` bila salah satu pilihan `maintenance`/`down` lolos. Handler `workorderassetstatuses.Store` selalu mengirim `expected_status` dari form (wajib). Frontend tidak pernah membaca string role untuk memutuskan tombol.

### Form struct dan handler

#### `handlers/workorders`

```go
type Input struct {
	Title       string               `json:"title"`
	Description string               `json:"description"`
	AssetID     *int64               `json:"asset_id"`
	LocationID  *int64               `json:"location_id"`
	Priority    models.Priority      `json:"priority"`
	Type        models.WorkOrderType `json:"type"`
	DueDate     *date.Date           `json:"due_date"`
	Photos      []*web.Upload        `json:"photos"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.AssetID, model.Exists[models.Asset]()),
		rule.Field(&f.LocationID, model.Exists[models.Location]()),
		rule.Field(&f.Priority, rule.Required, rule.In(models.Priorities...)),
		rule.Field(&f.Type, rule.In(models.WorkOrderTypes...)),
		rule.Field(&f.DueDate, rule.Date),
		rule.Field(&f.Photos, rule.Max(models.MaxAttachmentsPerKind),
			rule.Each(rule.Image, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(2048))),
	), nil
}
```

Setelah validasi deklaratif, `Store` menerapkan aturan yang bergantung data:

| Aturan | Respons |
| --- | --- |
| `asset_id` kosong dan `location_id` kosong | `web.Invalid("location_id", "Pilih aset atau lokasi.")` |
| aset berstatus `retired` | `web.Invalid("asset_id", "Aset sudah tidak digunakan.")` |
| `location_id` diisi dan ≠ lokasi aset | `web.Invalid("location_id", "Lokasi harus sama dengan lokasi aset.")` |
| `location_id` kosong dan aset diisi | `location_id := asset.LocationID` |
| pelaku Requester | `Type := corrective`, `DueDate := nil` (field diabaikan) |
| pelaku Admin dan `Type` kosong | `Type := corrective` |
| `due_date` sebelum hari ini (WIB) | `web.Invalid("due_date", "Tenggat tidak boleh di masa lalu.")` (hanya `Store`; `Update` memakai aturan berbeda, lihat bagian `Update`) |

```go
type Filters struct {
	Q           string                 `json:"q"`
	Status      models.WorkOrderStatus `json:"status"`
	Priority    models.Priority        `json:"priority"`
	Type        models.WorkOrderType   `json:"type"`
	AssignedTo  int64                  `json:"assigned_to"` // hanya dipakai bila manage_work_orders
	CreatedFrom *date.Date             `json:"created_from"`
	CreatedTo   *date.Date             `json:"created_to"`
	Page        int                    `json:"page"`
}
```

`Index` memakai pola `assets.Index`:

```go
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyWorkOrder()); err != nil {
		return web.Fail(err)
	}
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	query := visibleTo(user, model.Query[models.WorkOrder]()).
		With("asset").With("location").With("assignee").
		OrderByDesc("created_at").OrderByDesc("id")
	query = applyFilters(query, filters, user)

	page := IndexPage{
		Filters: filters,
		Options: newOptions(),
		WorkOrders: inertia.Lazy(func(ctx context.Context) (any, error) {
			return paginate(ctx, r, query)
		}).LiveOn(listChannel(user), events.WorkOrderCreated{}, events.WorkOrderAssigned{},
			events.WorkOrderStatusUpdated{}, events.WorkOrderUpdated{}).Throttle(2 * time.Second),
		StatusCounts: inertia.Defer(func(ctx context.Context) (map[models.WorkOrderStatus]int, error) {
			return statusCounts(ctx, visibleTo(user, model.Query[models.WorkOrder]()))
		}).Rescue(),
	}
	if ok, _ := auth.Can(r, policies.ManageWorkOrders()); ok {
		page.Technicians = activeTechnicians(r)
	}
	return inertia.RenderPage(page)
}

// visibleTo is the single place that scopes rows per role (Property 4).
func visibleTo(u *models.User, q *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
	switch u.Role {
	case models.RoleAdmin:
		return q
	case models.RoleTechnician:
		return q.WhereEq("assigned_to", u.ID)
	default:
		return q.WhereEq("requester_id", u.ID)
	}
}
```

- `listChannel(user)` = `broadcast.Private("work-orders")` untuk admin, `broadcast.Private(fmt.Sprintf("users.%d.work-orders", u.ID))` untuk yang lain.
- Filter: `status`, `priority`, `type` dengan `WhereEq`. `assigned_to` hanya diterapkan bila pengguna memiliki `manage_work_orders`. Rentang tanggal `created_at >= awalHari(from, WIB)` dan `created_at < awalHari(to+1, WIB)`; bila `to < from`, kedua nilai ditukar.
- Pencarian `q`: `WhereGroup(ticket_number ILIKE %q% OR asset_id IN (SELECT id FROM assets WHERE asset_code ILIKE %q% OR name ILIKE %q%))`, memakai `likes.Escape` (dipindah dari `handlers/assets.escapeLike`).
- `statusCounts` memakai satu query `GROUP BY status` dan di-defer (statistik, sesuai steering).
- Pagination 15 baris, `WithQueryString()`, koreksi halaman melewati batas seperti `assets.Index`.

```go
type WorkOrderRow struct {
	ID           int64                  `json:"id"`
	TicketNumber string                 `json:"ticket_number"`
	Title        string                 `json:"title"`
	Status       models.WorkOrderStatus `json:"status"`
	Priority     models.Priority        `json:"priority"`
	Type         models.WorkOrderType   `json:"type"`
	DueDate      *date.Date             `json:"due_date"`
	IsOverdue    bool                   `json:"is_overdue"` // due_date < hari ini (WIB) dan status bukan akhir
	CreatedAt    time.Time              `json:"created_at"`
	Asset        *AssetRef              `json:"asset"`    // id, asset_code, name
	Location     *LocationRef           `json:"location"` // id, code, name
	Assignee     *UserRef               `json:"assignee"` // id, name
}

type IndexPage struct {
	WorkOrders   *inertia.Prop `json:"work_orders"`
	StatusCounts *inertia.Prop `json:"status_counts,omitzero"`
	Filters      Filters       `json:"filters"`
	Options      Options       `json:"options"`     // statuses, priorities, types
	Technicians  []UserRef     `json:"technicians,omitzero"`
}

func (IndexPage) Component() string { return "WorkOrders/Index" }
```

```go
type CreatePage struct {
	Assets    []AssetOption     `json:"assets"`    // id, asset_code, name, location_id; status ≠ retired
	Locations []models.Location `json:"locations"`
	Options   Options           `json:"options"`
	CanChooseType bool          `json:"can_choose_type"` // auth.Can(ManageWorkOrders())
}

func (CreatePage) Component() string { return "WorkOrders/Create" }
```

```go
type WorkOrderDetail struct {
	WorkOrderRow
	Description     string               `json:"description"`
	ResolutionNotes *string              `json:"resolution_notes"`
	StartedAt       *time.Time           `json:"started_at"`
	CompletedAt     *time.Time           `json:"completed_at"`
	CancelledAt     *time.Time           `json:"cancelled_at"`
	Requester       UserRef              `json:"requester"`
	AssigneeActive  *bool                `json:"assignee_active,omitzero"` // hanya untuk admin
	LocationPath    []LocationCrumb      `json:"location_path"`
	AssetHold       *AssetHold           `json:"asset_hold"` // {before, applied} bila ada
	AssetStatus     *models.AssetStatus  `json:"asset_status"`
	Attachments     []AttachmentRow      `json:"attachments"` // id, kind, original_name, size_bytes, uploader, created_at, url, can_delete
	Can             WorkOrderAbilities   `json:"can"`
}

type ShowPage struct {
	WorkOrder   *inertia.Prop `json:"work_order"`         // Lazy + LiveOn(work-orders.{id})
	Timeline    *inertia.Prop `json:"timeline"`           // Defer + LiveOn(work-orders.{id}), 100 entri terbaru
	Technicians []UserRef     `json:"technicians,omitzero"` // admin saja
}

func (ShowPage) Component() string { return "WorkOrders/Show" }
```

`Show` memuat WO lewat `model.FromRoute`, memanggil `auth.Authorize(r, policies.ViewWorkOrder(&wo))` (404 bila bukan miliknya), lalu membangun detail di dalam closure `Lazy`. Closure membaca ulang WO dan mengulang `ViewWorkOrder`, sehingga reload karena event setelah reassign tidak membocorkan data ke teknisi lama (ia mendapat 404). Timeline memakai pola `assets.recentActivity` dengan `entity_type = 'work_order'`, dan membuang entri `rejected_transition` untuk non-admin.

`Update` (Admin): form `UpdateInput{Priority, DueDate, ExpectedStatus}` → `actions.UpdateWorkOrder`. Hanya field yang berubah yang dicatat. Bila `priority` berubah dari/ke `urgent`, flag `change_asset_status` ikut berubah setelah reload.

**Aturan tenggat lampau pada `Update` (Req 11.6).** `Store` selalu menolak `due_date` sebelum hari ini (WIB). `Update` menolak `due_date` sebelum hari ini **kecuali** nilainya sama persis dengan `due_date` yang tersimpan, agar Admin dapat mengubah `priority` pada WO yang terlambat tanpa menggeser tenggat. Nilai tersimpan harus dibaca di bawah kunci baris, sehingga pemeriksaan tidak boleh di handler (yang hanya memegang snapshot `wo`). Pemeriksaan berada di `actions.UpdateWorkOrder`, sesudah pemeriksaan status akhir/basi dan sebelum `Diff`:

```go
var ErrPastDueDate = errors.New("due date is in the past")

// di dalam transaksi, setelah current dikunci dan pemeriksaan status:
if in.DueDate != nil && in.DueDate.Before(date.TodayIn(ctx, ticketZone)) && !sameDate(in.DueDate, current.DueDate) {
	return ErrPastDueDate // transaksi rollback; tanpa log, tanpa event
}
```

`sameDate(a, b *date.Date)` true bila keduanya nil atau keduanya terisi dengan tanggal kalender yang sama. "Hari ini" dihitung di action dengan `ticketZone` (`Asia/Jakarta`, sama dengan `wib` di handler) lewat `date.TodayIn(ctx, ...)`, sehingga `client.TravelTo` memengaruhi keduanya; `WorkOrderUpdate` tidak perlu field baru. Handler menghapus pemeriksaan sendiri dan memetakan hasil action:

```go
if errors.Is(err, actions.ErrPastDueDate) {
	return web.Invalid("due_date", "Tenggat tidak boleh di masa lalu.")
}
```

Mengosongkan tenggat (`nil`) selalu diterima. Tenggat lampau tersimpan yang diubah ke tanggal lampau lain ditolak. Tenggat lampau yang tidak berubah dan hanya `priority` berubah menghasilkan satu log `updated` yang memuat `priority` saja.

#### `handlers/workordertransitions`

```go
type Input struct {
	To              models.WorkOrderStatus `json:"to"`
	ExpectedStatus  models.WorkOrderStatus `json:"expected_status"`
	ResolutionNotes string                 `json:"resolution_notes"`
	Note            string                 `json:"note"`
	RestoreAsset    *bool                  `json:"restore_asset"` // nil ⇒ true
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.To, rule.Required, rule.In(models.StatusInProgress, models.StatusOnHold,
			models.StatusCompleted, models.StatusCancelled)),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.In(models.WorkOrderStatuses...)),
		rule.Field(&f.ResolutionNotes, rule.Max(5000)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewWorkOrder(&wo)); err != nil {
		return web.Fail(err) // 404, tanpa log
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err) // 422 struktur input, tanpa log
	}

	req := form.toRequest()
	ok, err := auth.Can(r, policies.TransitionWorkOrder(&wo, req))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		rej := models.CheckTransition(models.ActorOf(models.CurrentUser(r)), wo, req)
		return rejected(r, &wo, actions.OpTransition, req.To, rej)
	}
	if err := actions.TransitionWorkOrder(r, &wo, form.toAction()); err != nil {
		return rejected(r, &wo, actions.OpTransition, req.To, err)
	}

	notify.Success(r, successMessage(req.To, wo.TicketNumber))
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// rejected logs a state-machine rejection that happened before or inside the
// action. The action already logged rejections it found under lock, so this
// only logs policy-stage ones.
func rejected(r *web.Request, wo *models.WorkOrder, op actions.Operation, to models.WorkOrderStatus, err error) *web.Response
```

`rejected` memetakan:

| Error | Log | Respons |
| --- | --- | --- |
| `*TransitionError` dengan `Forbidden()` | `rejected_transition` (bila dari tahap policy) | 403 (`web.Fail(auth.Deny(rej.Message()))`) |
| `*TransitionError` lainnya | `rejected_transition` (bila dari tahap policy) | `web.Invalid("status" atau "resolution_notes", pesan Indonesia)` |
| error lain (DB, dsb.) | tidak ada (rollback penuh, Property 5) | `web.Fail(err)` → 500 |

Supaya tidak dobel, action mengembalikan `*actions.RejectedError{Logged: true, ...}` untuk penolakan di bawah kunci, dan `rejected` hanya mencatat bila `Logged = false`.

`workorderassignments.Store` (`{assigned_to, expected_status}`) dan `workorderassetstatuses.Store` (`{asset_status, expected_status}`) memakai alur yang identik dengan `OpAssign` dan `OpAssetStatus`.

#### `handlers/workorderattachments`

- `Store`: `{kind, photos[]}`; ViewWorkOrder (404) → `AddWorkOrderAttachment(&wo, kind)` (403) → simpan file ke `work-orders/{id}` → `actions.AddAttachments` (kunci WO, cek batas, insert, satu log `attachment_added` per file dengan `changes` `attachment {id, kind}`, dispatch `WorkOrderUpdated`). Gagal ⇒ file baru dihapus.
- `Show`: ViewWorkOrder → `model.FromRoute[models.WorkOrderAttachment](r, "attachment")` → bila `att.WorkOrderID ≠ wo.ID` ⇒ 404 → `web.DiskFile(storage.Use("local"), att.Path)`.
- `Destroy`: ViewWorkOrder → policy → `actions.RemoveAttachment` (hapus baris + log di transaksi) → hapus file setelah commit (gagal hapus file tidak menggagalkan request, sama seperti `assets.cleanupPhoto`).

### Actions (`actions/work_orders.go`)

```go
const EntityWorkOrder Entity = "work_order"

const (
	ActionAssigned           Action = "assigned"
	ActionStatusChanged      Action = "status_changed"
	ActionAssetStatusChanged Action = "asset_status_changed"
	ActionAttachmentAdded    Action = "attachment_added"
	ActionAttachmentRemoved  Action = "attachment_removed"
	ActionRejectedTransition Action = "rejected_transition"
)

type Operation string

const (
	OpTransition  Operation = "transition"
	OpAssign      Operation = "assign"
	OpAssetStatus Operation = "asset_status"
)

type RejectedError struct {
	*models.TransitionError
	Logged bool
}

var (
	ErrTooManyAttachments = errors.New("too many attachments")
	ErrHasWorkOrders      = errors.New("record has work orders")
)

func CreateWorkOrder(ctx context.Context, wo *models.WorkOrder, in WorkOrderInput, photos []StoredFile) error
func UpdateWorkOrder(ctx context.Context, wo *models.WorkOrder, in WorkOrderUpdate) error
func AssignWorkOrder(ctx context.Context, wo *models.WorkOrder, technicianID int64, expected models.WorkOrderStatus) error
func TransitionWorkOrder(ctx context.Context, wo *models.WorkOrder, in TransitionInput) error
func ApplyAssetStatus(ctx context.Context, wo *models.WorkOrder, choice models.AssetStatus, expected models.WorkOrderStatus) error
func RecordRejection(ctx context.Context, wo *models.WorkOrder, op Operation, rej *models.TransitionError, extra map[string]models.FieldChange) error
func NextTicketNumber(ctx context.Context, at time.Time) (string, error)
```

Bentuk umum setiap aksi alur kerja (Assign, Transition, ApplyAssetStatus):

```go
func TransitionWorkOrder(ctx context.Context, wo *models.WorkOrder, in TransitionInput) error {
	ctx, span := tracing.Start(ctx, "workorder.transition",
		"work_order.id", wo.ID, "work_order.to", string(in.To))
	defer span.End()

	var rej *models.TransitionError
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if rej = models.CheckTransition(actorFrom(ctx), current, in.request()); rej != nil {
			return rej // rollback: nothing written
		}

		before := current.Status
		next, changes := applyTransition(ctx, current, in) // sets timestamps, notes
		if err := restoreAssetIfHeld(ctx, &next, in.RestoreAsset, changes); err != nil {
			return err
		}
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		if err := RecordActivity(ctx, ActionStatusChanged, EntityWorkOrder, next.ID, changes); err != nil {
			return err
		}
		*wo = next
		return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderStatusUpdated{
			WorkOrderID: next.ID, TicketNumber: next.TicketNumber, From: before, Status: next.Status,
			RequesterID: next.RequesterID, AssigneeID: next.AssignedTo,
		})
	})

	if rej != nil {
		span.SetAttributes("work_order.outcome", "rejected", "work_order.reason", string(rej.Reason))
		// ctx here is the caller's: outside any transaction in production, so this survives the rollback.
		if logErr := RecordRejection(ctx, wo, OpTransition, rej, nil); logErr != nil {
			return errors.Join(rej, logErr)
		}
		return &RejectedError{TransitionError: rej, Logged: true}
	}
	return err
}
```

Spesifikasi formal `TransitionWorkOrder`:

- **Prasyarat:** `ctx` membawa pengguna (`models.CurrentUser(ctx) ≠ nil`), `wo.ID` ada, `in.To` valid secara enum.
- **Pascakondisi sukses (`err = nil`):** baris WO berstatus `in.To`; tepat satu log `status_changed` dengan `user_id` = pelaku; bila R1 berlaku dan dipulihkan, tepat satu log `updated` pada aset; tepat satu `WorkOrderStatusUpdated` tertahan dan dikirim setelah commit.
- **Pascakondisi ditolak (`RejectedError`):** tidak ada perubahan pada `work_orders`, `assets`, `work_order_attachments`; tepat satu log `rejected_transition`; tidak ada event.
- **Pascakondisi gagal lain:** tidak ada perubahan dan tidak ada log apa pun (rollback penuh); tidak ada event.

`restoreAssetIfHeld` (R1):

```text
IF next.AssetStatusApplied = nil THEN RETURN
asset ← SELECT assets WHERE id = next.AssetID FOR UPDATE
IF restore = false THEN changes["asset_restore"] ← {null, "skipped_by_user"}
ELSE IF asset.Status ≠ *next.AssetStatusApplied THEN changes["asset_restore"] ← {null, "skipped_changed_elsewhere"}
ELSE
    UpdateAsset(ctx, &asset, inputFrom(asset) with Status = *next.AssetStatusBefore)   // savepoint + log asset
    changes["asset_status"] ← {*next.AssetStatusApplied, *next.AssetStatusBefore}
END IF
next.AssetStatusBefore, next.AssetStatusApplied ← nil, nil
```

`ApplyAssetStatus` (A1) memeriksa `heldElsewhere` dengan `EXISTS (SELECT 1 FROM work_orders WHERE asset_id = ? AND id <> ? AND asset_status_applied IS NOT NULL AND status NOT IN ('completed','cancelled'))` setelah aset dikunci, sehingga dua WO darurat pada aset yang sama tidak saling menimpa status "sebelum".

Tentang interaksi dengan Req audit Sprint 1 ("perubahan sukses ⇔ log ada"): invarian itu tetap berlaku untuk semua log selain `rejected_transition`. Invarian baru: "percobaan alur kerja ditolak pada WO yang terlihat ⇔ satu log `rejected_transition` dan nol perubahan data". Log penolakan tidak menggambarkan perubahan, sehingga Property 4 Sprint 1 (yang menghitung log per mutasi `user`/`location`/`asset`) tidak terpengaruh. Test audit Sprint 1 tidak menyentuh WO dan tetap lulus tanpa perubahan.

`actions.DeleteAsset` dan `actions.DeleteLocation` menambah pemeriksaan `EXISTS work_orders WHERE asset_id = ?` / `location_id = ?` di awal transaksi dan mengembalikan `ErrHasWorkOrders`. Handler `assets.Destroy` dan `locations.Destroy` menampilkan toast error.

### Events (`events/work_orders.go`)

```go
type WorkOrderCreated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
}

func (e WorkOrderCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{adminChannel(), userChannel(e.RequesterID)}
}

type WorkOrderAssigned struct {
	WorkOrderID        int64                  `json:"work_order_id"`
	TicketNumber       string                 `json:"ticket_number"`
	Status             models.WorkOrderStatus `json:"status"`
	RequesterID        int64                  `json:"-"`
	AssigneeID         int64                  `json:"-"`
	PreviousAssigneeID *int64                 `json:"-"`
}

func (e WorkOrderAssigned) BroadcastOn() []broadcast.Channel {
	chs := []broadcast.Channel{adminChannel(), workOrderChannel(e.WorkOrderID), userChannel(e.RequesterID), userChannel(e.AssigneeID)}
	if e.PreviousAssigneeID != nil {
		chs = append(chs, userChannel(*e.PreviousAssigneeID))
	}
	return chs
}

type WorkOrderStatusUpdated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	From         models.WorkOrderStatus `json:"from"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
	AssigneeID   *int64                 `json:"-"`
}

// WorkOrderUpdated covers priority/due date, attachments, and asset status changes.
type WorkOrderUpdated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
	AssigneeID   *int64                 `json:"-"`
}

func adminChannel() broadcast.Channel              { return broadcast.Private("work-orders") }
func workOrderChannel(id int64) broadcast.Channel  { return broadcast.Private(fmt.Sprintf("work-orders.%d", id)) }
func userChannel(id int64) broadcast.Channel       { return broadcast.Private(fmt.Sprintf("users.%d.work-orders", id)) }
```

- Event `StatusUpdated` dan `Updated` menyiarkan ke admin, WO, requester, dan assignee (bila ada). Saluran duplikat (mis. admin yang juga requester) tidak masalah karena live prop di-throttle.
- **Payload minimal:** hanya `work_order_id`, `ticket_number`, `status` (dan `from` untuk perubahan status). Judul, deskripsi, catatan, nama, ID pengguna, dan path file tidak pernah dikirim. Field routing bertag `json:"-"`. `ticket_number` aman karena semua penerima pernah berhak melihat WO tersebut (termasuk teknisi lama saat reassign).
- Nama event default = nama tipe (`WorkOrderStatusUpdated`), tanpa titik, jadi tidak perlu awalan `.` di Echo.
- `BroadcastNow` tidak dipakai: broadcast lewat queue agar Reverb yang mati tidak menggagalkan request (`broadcasting.md`).
- Tidak ada listener. Event hanya untuk broadcast.

### Channel (`routes/channels.go`)

```go
func Channels(channel *routing.Channels) {
	channel.Private("work-orders", func(r *web.Request, u *models.User) (bool, error) {
		return auth.Can(r, policies.ListenAllWorkOrders())
	})
	channel.Private("users.{user}.work-orders", func(r *web.Request, u *models.User) (bool, error) {
		id, err := r.PathInt("user")
		if err != nil {
			return false, nil
		}
		return auth.Can(r, policies.ListenOwnWorkOrders(int64(id)))
	})
	channel.Private("work-orders.{work_order}", func(r *web.Request, u *models.User) (bool, error) {
		wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
		if err != nil {
			return false, err // 404 ⇒ framework menjawab 403
		}
		return auth.Can(r, policies.ListenWorkOrder(&wo))
	})
}
```

`example-channel` dihapus. Pola `work-orders` (tanpa parameter) dan `work-orders.{work_order}` tidak bertabrakan karena parameter mencocokkan tepat satu segmen bertitik. Guest ditolak framework sebelum callback berjalan.

| Channel | Admin | Technician | Requester |
| --- | --- | --- | --- |
| `private-work-orders` | ✓ | — | — |
| `private-users.{id}.work-orders` | hanya `{id}` = dirinya | hanya dirinya | hanya dirinya |
| `private-work-orders.{id}` | ✓ | bila assignee | bila owner |

### Konfigurasi `.env` dan menjalankan Reverb

```ini
# Real-time (Sprint 2). Dengan "log", UI tetap jalan tanpa pembaruan langsung.
BROADCAST_CONNECTION=log
# Untuk mencoba real-time lokal:
# BROADCAST_CONNECTION=reverb
REVERB_APP_ID=cmms-local
REVERB_APP_KEY=cmms-local-key
REVERB_APP_SECRET=cmms-local-secret
REVERB_HOST=localhost
REVERB_PORT=8080
REVERB_SCHEME=http
# Alamat bind server lokal (opsional, default 0.0.0.0:8080)
# REVERB_SERVER_HOST=0.0.0.0
# REVERB_SERVER_PORT=8080
# BROADCAST_QUEUE=broadcasts

VITE_BROADCAST_CONNECTION="${BROADCAST_CONNECTION}"
VITE_REVERB_APP_KEY="${REVERB_APP_KEY}"
VITE_REVERB_HOST="${REVERB_HOST}"
VITE_REVERB_PORT="${REVERB_PORT}"
VITE_REVERB_SCHEME="${REVERB_SCHEME}"
```

`REVERB_APP_SECRET` hanya dibaca server. Browser hanya menerima key. Nilai contoh di `.env.example` hanya untuk lokal; produksi memakai kredensial dari Laravel Cloud atau vault.

Menjalankan secara lokal (tiga proses, dijalankan manual oleh pengguna):

```sh
# Terminal 1: app + queue worker + Vite
npm run dev
# Terminal 2: server WebSocket
laravel reverb:start        # atau: go run . reverb:start
```

`laravel reverb:start` keluar dengan error bila salah satu dari `REVERB_APP_ID/KEY/SECRET` kosong (`websockets.md`). Setelah mengubah `VITE_*`, Vite perlu di-restart karena nilainya dibaca saat build.

## Struktur Halaman Frontend

```text
resources/js/
├── app.tsx                          (ubah) Echo + opsi live bersyarat
├── lib/
│   ├── realtime.ts                  (baru) realtimeEnabled
│   └── labels.ts                    (ubah) label status, prioritas, tipe, aksi, alasan penolakan, field WO
├── types/index.ts                   (ubah) WorkOrder*, Permissions baru, ActivityAction baru
├── components/
│   ├── Badge.tsx                    (ubah) WorkOrderStatusBadge, PriorityBadge, WorkOrderTypeBadge
│   ├── Sidebar.tsx                  (ubah) menu "Work Order" bila auth.can.view_work_orders
│   └── workorders/
│       ├── WorkOrderFilters.tsx     filter + pencarian (debounce 300 ms)
│       ├── WorkOrderForm.tsx        form pembuatan, mobile-first
│       ├── StatusActions.tsx        tombol transisi dari work_order.can + dialog
│       ├── AssignmentPanel.tsx      pilih teknisi (admin)
│       ├── PlanningPanel.tsx        prioritas + due date (admin)
│       ├── AssetStatusPanel.tsx     aksi terkonfirmasi status aset
│       ├── AttachmentGallery.tsx    grid foto problem/completion + unggah + hapus
│       └── Timeline.tsx             activity_logs WO
└── pages/WorkOrders/
    ├── Index.tsx
    ├── Create.tsx
    └── Show.tsx
```

### Real-time dan fallback

```ts
// resources/js/lib/realtime.ts
export const realtimeEnabled =
    import.meta.env.VITE_BROADCAST_CONNECTION === 'reverb' && Boolean(import.meta.env.VITE_REVERB_APP_KEY);
```

```tsx
// resources/js/app.tsx (perubahan, Opsi A di P1)
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';
import { realtimeEnabled } from '@/lib/realtime';

if (realtimeEnabled) {
    configureEcho({ broadcaster: 'reverb', namespace: false });
}

void createInertiaApp({
    serverHead: true,
    progress: { color: '#F53003' },
    live: realtimeEnabled ? echo() : undefined,
    layout: /* tetap seperti Sprint 1 */,
});
```

- **Realtime nonaktif** (`BROADCAST_CONNECTION=log`, default `.env.example`): Echo tidak dikonfigurasi, tidak ada koneksi WebSocket, tidak ada request `/broadcasting/auth`. Server tetap mengirim metadata `liveProps`, tetapi `Live.sync()` di client berhenti karena tidak ada transport. Data diperbarui saat navigasi atau setelah aksi sendiri (redirect). Tidak ada error konsol.
- **Realtime aktif tetapi Reverb mati:** pusher-js mencoba menyambung ulang dan browser dapat mencatat kegagalan WebSocket di konsol. Halaman tetap berfungsi. Ini perilaku pusher-js, bukan error aplikasi.
- **Subscription ditolak** (mis. teknisi lama membuka WO yang sudah di-reassign): client Inertia menulis satu `console.warn`. Halaman tidak rusak.
- **Tab pelaku:** client mengirim socket ID, dan action memakai `broadcast.ToOthers(ctx)`, sehingga tab yang memicu perubahan tidak me-reload dua kali.
- `resources/views/app.html` menambah `<meta name="csrf-token" content="{{csrfToken}}">` untuk otorisasi channel lewat HTTP lokal (Asumsi A8).

### `WorkOrders/Index`

| Bagian | Perilaku |
| --- | --- |
| Header | Judul "Work Order", tombol "Buat laporan" bila `auth.can.create_work_orders` |
| Ringkasan status | Chip jumlah per status dari `status_counts` (deferred, skeleton saat `undefined`). Klik chip menyetel filter status |
| Filter | Status, Prioritas, Tipe, Teknisi (hanya bila `auth.can.manage_work_orders`), Dibuat dari/sampai (`<input type="date">`), Cari nomor tiket/aset. Query string: `q`, `status`, `priority`, `type`, `assigned_to`, `created_from`, `created_to`, `page`. `router.get` dengan `preserveState` + `replace` |
| Tabel (≥ `md`) | Nomor tiket (link), Judul, Aset/Lokasi, Prioritas, Status, Teknisi, Tenggat (merah + "Terlambat" bila `is_overdue`), Dibuat |
| Kartu (< `md`) | Satu kartu per WO: tiket + badge status/prioritas di baris atas, judul, aset, tenggat |
| Kosong | "Belum ada work order." / "Tidak ada work order yang cocok dengan filter." |
| Pagination | Komponen `Pagination` Sprint 1 |
| Live | Prop `work_orders` ter-reload saat event tiba di channel daftar milik pengguna |

### `WorkOrders/Create` (ramah mobile)

- Satu kolom, label di atas input, target sentuh ≥ 44 px, tombol "Kirim laporan" menempel di bawah layar pada ukuran kecil (`sticky bottom-0`).
- Urutan field: Aset (opsional, input pencarian yang menyaring daftar `assets` di client, menampilkan `asset_code — name`), Lokasi (otomatis terisi dan terkunci saat aset dipilih; wajib bila tanpa aset), Judul, Deskripsi (textarea, penghitung karakter 5000), Prioritas (radio besar: Rendah/Sedang/Tinggi/Darurat), Tipe (hanya bila `can_choose_type`), Tenggat (hanya admin), Foto masalah (`<input type="file" accept="image/jpeg,image/png,image/webp" capture="environment" multiple>`, pratinjau thumbnail, maks 5).
- `<Form>` Inertia dengan `forceFormData` untuk multipart, error per field dari `errors`, termasuk `photos.0`, `photos.1`, ….
- Setelah sukses: redirect ke `WorkOrders/Show` dan toast.

### `WorkOrders/Show`

| Panel | Isi | Tampil bila |
| --- | --- | --- |
| Header | Nomor tiket, judul, badge status/prioritas/tipe, "Terlambat" | selalu |
| Ringkasan | Pelapor, teknisi (dengan badge "Nonaktif" bila `assignee_active = false`), aset (link ke `Assets/Show`), jalur lokasi, tenggat, dibuat, mulai, selesai/dibatalkan | selalu |
| Deskripsi & penyelesaian | Deskripsi, `resolution_notes` | selalu (catatan bila ada) |
| Aksi status (`StatusActions`) | Tombol "Mulai", "Tunda", "Lanjutkan", "Selesaikan", "Batalkan" sesuai `work_order.can.*`. Setiap tombol membuka `ConfirmDialog`. "Tunda"/"Batalkan" memuat textarea catatan opsional. "Selesaikan" memuat textarea `resolution_notes` wajib. Bila `asset_hold` ada, dialog "Selesaikan"/"Batalkan" menampilkan "Status aset akan dikembalikan dari Rusak ke Beroperasi" dengan checkbox `restore_asset` (tercentang) | flag terkait `true` |
| Status aset (`AssetStatusPanel`) | Peringatan kuning "WO darurat sedang dikerjakan", status aset sekarang, tombol "Ubah status aset" → dialog radio "Dalam perawatan" / "Rusak" | `work_order.can.change_asset_status` |
| Penugasan (`AssignmentPanel`) | Select teknisi aktif (`technicians`), tombol "Tugaskan"/"Ganti teknisi" | `work_order.can.assign` |
| Perencanaan (`PlanningPanel`) | Prioritas, tenggat, tombol "Simpan" | `work_order.can.update` |
| Lampiran (`AttachmentGallery`) | Dua bagian "Foto masalah" dan "Bukti selesai". Thumbnail `<img src={attachment.url} loading="lazy">`, tombol hapus bila `attachment.can_delete`, unggah bila `can.add_problem_photo`/`can.add_completion_photo` | selalu (unggah sesuai flag) |
| Timeline (`Timeline`) | `<Deferred data="timeline">`, entri terbaru di atas: waktu, nama pengguna, label aksi, rincian perubahan (status lama → baru, teknisi, catatan, status aset). Entri `rejected_transition` berlatar merah muda dengan alasan (hanya admin yang menerimanya) | selalu |

Setiap form aksi mengirim `expected_status = work_order.status`. Error `status` (stale) ditampilkan sebagai toast/alert "Status work order sudah berubah. Halaman dimuat ulang." lalu `router.reload({ only: ['work_order', 'timeline'] })`.

### Tipe TypeScript (ringkas)

```ts
export type WorkOrderStatus = 'open' | 'assigned' | 'in_progress' | 'on_hold' | 'completed' | 'cancelled';
export type Priority = 'low' | 'medium' | 'high' | 'urgent';
export type WorkOrderType = 'corrective' | 'preventive' | 'inspection';
export type AttachmentKind = 'problem' | 'completion';
export type ActivityAction =
    | 'created' | 'updated' | 'deleted' | 'activated' | 'deactivated'
    | 'assigned' | 'status_changed' | 'asset_status_changed'
    | 'attachment_added' | 'attachment_removed' | 'rejected_transition';

export interface Permissions {
    manage_users: boolean;
    manage_locations: boolean;
    manage_assets: boolean;
    view_asset_details: boolean;
    view_work_orders: boolean;
    create_work_orders: boolean;
    manage_work_orders: boolean;
}

export interface WorkOrderAbilities {
    update: boolean; assign: boolean; start: boolean; hold: boolean; resume: boolean;
    complete: boolean; cancel: boolean; change_asset_status: boolean;
    add_problem_photo: boolean; add_completion_photo: boolean;
}

export interface WorkOrderRow {
    id: number; ticket_number: string; title: string;
    status: WorkOrderStatus; priority: Priority; type: WorkOrderType;
    due_date: DateString | null; is_overdue: boolean; created_at: Timestamp;
    asset: { id: number; asset_code: string; name: string } | null;
    location: LocationRef | null;
    assignee: { id: number; name: string } | null;
}

export interface WorkOrderDetail extends WorkOrderRow {
    description: string; resolution_notes: string | null;
    started_at: Timestamp | null; completed_at: Timestamp | null; cancelled_at: Timestamp | null;
    requester: { id: number; name: string };
    assignee_active?: boolean;
    location_path: LocationCrumb[];
    asset_hold: { before: AssetStatus; applied: AssetStatus } | null;
    asset_status: AssetStatus | null;
    attachments: AttachmentRow[];
    can: WorkOrderAbilities;
}
```

Label Indonesia (`labels.ts`):

| Kunci | Label |
| --- | --- |
| `open`, `assigned`, `in_progress`, `on_hold`, `completed`, `cancelled` | Terbuka, Ditugaskan, Dikerjakan, Ditunda, Selesai, Dibatalkan |
| `low`, `medium`, `high`, `urgent` | Rendah, Sedang, Tinggi, Darurat |
| `corrective`, `preventive`, `inspection` | Perbaikan, Preventif, Inspeksi |
| `assigned`, `status_changed`, `asset_status_changed`, `attachment_added`, `attachment_removed`, `rejected_transition` | Ditugaskan, Status diubah, Status aset diubah, Foto ditambahkan, Foto dihapus, Percobaan ditolak |
| `problem`, `completion` | Foto masalah, Bukti selesai |

Warna badge status: open biru, assigned abu, in_progress kuning, on_hold oranye, completed hijau, cancelled abu. Prioritas: low abu, medium biru, high oranye, urgent merah.

### Sidebar

Urutan menu: Dashboard, **Work Order** (bila `auth.can.view_work_orders`), Aset, Lokasi, Pengguna (bila `manage_users`). Semua role memiliki `view_work_orders`, tetapi menu tetap dibaca dari flag, bukan dari string role.

## Seeder dan Factory

Seeder `cmms` diperluas (tetap menolak `production`, tetap menulis langsung lewat model tanpa log, seperti Sprint 1).

Akun demo tambahan:

| Akun | Email | Role |
| --- | --- | --- |
| Teknisi Dua | `technician2@cmms.test` | technician |
| Pelapor Dua | `requester2@cmms.test` | requester |

Work order demo (dicari berdasarkan pasangan `title` + `requester_id`; dibuat hanya bila belum ada, sehingga idempoten):

| Judul | Aset | Pelapor | Teknisi | Prioritas | Tipe | Status | Catatan |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AC ruang server mati total | `AST-0007` | requester | technician | urgent | corrective | in_progress | `asset_status_before = operational`, `applied = down` (aset sudah `down` di seed Sprint 1) |
| Mesin CNC Lathe bunyi kasar | `AST-0002` | requester | technician | high | corrective | on_hold | due date kemarin (terlambat) |
| Kebocoran oli kompresor | `AST-0003` | requester2 | technician2 | medium | corrective | assigned | due date +3 hari |
| Lampu area pengemasan redup | — (lokasi `GP-L2-PKG`) | requester | — | low | corrective | open | tanpa aset |
| Switch core sering putus | `AST-0012` | requester2 | — | high | corrective | open | — |
| Inspeksi genset bulanan | `AST-0004` | admin | technician2 | medium | inspection | completed | `resolution_notes`, `started_at`, `completed_at` |
| Forklift rem kurang pakem | `AST-0010` | requester | technician | high | corrective | completed | `resolution_notes` |
| Panel LV-1 dicek ulang | `AST-0005` | requester2 | — | low | corrective | cancelled | `cancelled_at` |

Nomor tiket WO demo diambil dari `actions.NextTicketNumber(ctx, date.Now(ctx))` hanya saat baris baru dibuat, sehingga counter tetap konsisten dengan WO yang dibuat pengguna kemudian. Set ini mencakup keenam status, keempat prioritas, dua dari tiga tipe, WO tanpa aset, satu WO terlambat (tenggat dihitung dari tanggal hari ini saat baris dibuat), dan dua pasangan requester/teknisi untuk mencoba isolasi akses.

Factory test (`database/factories/work_order.go`):

```go
var WorkOrder = factory.New(func(fake *factory.Faker) models.WorkOrder {
	return models.WorkOrder{
		TicketNumber: fmt.Sprintf("WO-209901-%04d", fake.Unique().Number(1, 999_999)),
		Title:        fake.Sentence(),
		Description:  fake.Paragraph(),
		Priority:     models.PriorityMedium,
		Type:         models.TypeCorrective,
		Status:       models.StatusOpen,
	}
}).For("location", Location).For("requester", User.State(AsRequester))
```

State: `AssignedTo(tech)`, `InStatus(status)` (mengisi `started_at`, `completed_at`, `cancelled_at`, `resolution_notes` sesuai CHECK), `Urgent`, `WithAsset(asset)` (menyamakan `location_id`). Periode `209901` dipakai factory agar tidak pernah bentrok dengan nomor dari `NextTicketNumber` di test yang sama. **Asumsi A11 (terverifikasi):** `factory.Faker` tidak memiliki `IntBetween`, sehingga factory memakai `fake.Unique().Number(1, 999_999)`. `fake.Sentence()` tidak menerima argumen. `fake.Paragraph()` tersedia.

## Correctness Properties

Setiap property adalah pernyataan yang harus benar untuk setiap eksekusi sistem yang sah, bukan hanya untuk contoh tertentu. Setiap property di bawah dirumuskan dengan kuantor universal dan menjadi dasar test properti ber-seed di bagian Testing Strategy. Penomoran mengikuti rujukan yang sudah ada di bagian lain dokumen ini (isolasi akses di `visibleTo` bernomor 4, audit di pemetaan error `rejected` bernomor 5).

Notasi: `U` = himpunan pengguna dengan role `{admin, technician, requester}`, `W` = himpunan WO, `S` = `WorkOrderStatuses`, `op` = salah satu operasi alur kerja (`transition`, `assign`, `asset_status`). `rel(u, w)` = `admin` bila role admin, `assignee` bila technician dan `w.assigned_to = u.id`, `owner` bila `w.requester_id = u.id`, selain itu `none`.

### Property 1: Transisi status hanya lewat tabel aturan

*Untuk setiap* status `from ∈ S`, status tujuan `to ∈ S`, role, dan relasi pelaku `rel ∈ {admin, assignee, owner, none}`: `CheckTransition` mengembalikan `nil` **jika dan hanya jika** ada baris T3–T9 dengan `from ∈ From`, `to = To`, pelaku cocok, `expected_status = from`, dan untuk `to = completed` `trim(resolution_notes) ≠ ""`. Hal yang sama berlaku untuk `CheckAssignment` terhadap T1/T2 (teknisi target ber-role `technician`, aktif, dan berbeda dari assignee sekarang saat reassign) dan `CheckAssetStatus` terhadap A1.

Akibat yang juga diuji lewat HTTP: *untuk setiap* urutan acak operasi oleh pengguna acak, status WO yang tersimpan selalu sama dengan status hasil mensimulasikan urutan yang sama pada tabel aturan di test (oracle independen, bukan `TransitionRules` itu sendiri). Status akhir `completed`/`cancelled` tidak pernah berubah lagi, dan tidak ada penugasan, perubahan prioritas, atau lampiran baru pada WO berstatus akhir.

**Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**

### Property 2: Transisi ditolak tidak mengubah data tetapi selalu tercatat

*Untuk setiap* percobaan `op` oleh pengguna `u` pada WO `w` yang **terlihat** oleh `u` (`ViewWorkOrder` lolos) dan lolos validasi struktur input, bila percobaan ditolak oleh state machine (tahap policy maupun di bawah kunci):

- baris `work_orders`, `assets`, `work_order_attachments`, dan `work_order_counters` identik sebelum dan sesudah;
- bertambah **tepat satu** baris `activity_logs` dengan `action = rejected_transition`, `entity_type = work_order`, `entity_id = w.id`, `user_id = u.id`, `created_at` terisi, dan `changes` memuat `operation`, `status {from → to}`, dan `reason` sesuai urutan pemeriksaan (terminal → stale → invalid → role → relasi → prasyarat);
- respons 403 bila `reason ∈ {role_not_allowed, not_assignee, not_requester}`, selain itu 422;
- tidak ada event broadcast.

Sebaliknya, percobaan pada WO yang **tidak** terlihat (404) dan input yang gagal validasi struktur (422 dari `r.Validate`) tidak menulis log apa pun (D10).

**Validates: Requirements 4.6, 7.12, 7.13, 7.14, 7.15, 8.2, 8.3, 8.4, 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.10**

### Property 3: `resolution_notes` wajib saat `completed`

*Untuk setiap* WO yang tersimpan: `status = completed` ⇒ `resolution_notes ≠ null` ∧ `trim(resolution_notes) ≠ ""` ∧ `completed_at ≠ null` ∧ `started_at ≠ null` ∧ `completed_at ≥ started_at`. *Untuk setiap* percobaan T6/T7 dengan `resolution_notes` kosong atau hanya spasi, hasilnya penolakan `missing_resolution_notes` (422 pada field `resolution_notes`) dan Property 2 berlaku. Konsistensi stempel waktu lain juga dijaga: `status = cancelled` ⇔ `cancelled_at ≠ null`, dan `status = open` ⇔ `assigned_to = null` (kecuali `cancelled`), sesuai CHECK constraint di migrasi.

**Validates: Requirements 1.6, 1.7, 1.8, 1.9, 1.10, 7.4, 7.5, 7.10, 25.4**

### Property 4: Isolasi akses Requester dan Technician

*Untuk setiap* pengguna `u` dan WO `w`:

- `w` muncul di `GET /work-orders` (setiap kombinasi filter dan halaman), `status_counts`, dan `GET /work-orders/{w}` ⇔ `rel(u, w) ≠ none` dengan aturan: admin selalu; technician hanya bila `assigned_to = u.id`; requester hanya bila `requester_id = u.id`;
- bila `rel(u, w) = none`, setiap route di bawah `/work-orders/{w}` (detail, lampiran, assignment, transitions, asset-status) menjawab 404, tanpa log, tanpa perubahan data;
- jumlah `status_counts` per status sama dengan jumlah baris yang terlihat oleh `u` per status;
- filter `assigned_to` diabaikan untuk non-admin (hasil tidak pernah lebih luas dari `visibleTo`);
- setelah reassign dari `t1` ke `t2`, `t1` mendapat 404 pada detail dan reload prop live, dan `w` hilang dari daftar `t1`.

Entri timeline `rejected_transition` hanya dikirim ke admin.

**Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.9, 4.10, 5.6, 5.11, 5.14, 6.5, 6.6**

### Property 5: Audit lengkap untuk setiap perubahan sukses

*Untuk setiap* operasi tulis yang sukses (create, update prioritas/due date, assign, transition, asset_status, attachment add/remove) oleh pengguna `u` pada WO `w`: bertambah **tepat satu** log WO (untuk attachment add: tepat satu log `attachment_added` per file, sehingga n file menambah n log) dengan `action` sesuai tabel "Format `activity_logs` untuk WO", `user_id = u.id`, `created_at` terisi, dan `changes` hanya memuat field yang benar-benar berubah. Bila operasi juga mengubah status aset (A1 atau R1), bertambah tepat satu log `updated` pada `entity_type = asset` dengan `user_id` yang sama.

*Untuk setiap* operasi yang gagal karena error selain penolakan state machine (error DB, error disk sebelum commit), tidak ada perubahan data dan tidak ada log sama sekali (rollback penuh). Invarian Sprint 1 ("mutasi `user`/`location`/`asset` ⇔ satu log") tetap berlaku.

**Validates: Requirements 3.4, 10.1, 10.2, 10.10, 11.1, 11.2, 12.11, 12.13, 13.5, 13.6, 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8, 15.9, 15.11, 15.12, 15.13**

### Property 6: Nomor tiket unik, berurutan, dan berformat

*Untuk setiap* WO yang ter-commit: `ticket_number` cocok dengan `^WO-[0-9]{6}-[0-9]{4,}$`, `YYYYMM` sama dengan bulan `created_at` di zona `Asia/Jakarta`, dan tidak ada dua WO dengan `ticket_number` sama. *Untuk setiap* periode `p`, himpunan nomor urut yang ter-commit pada `p` adalah `{1, …, n}` tanpa celah, dengan `n = work_order_counters[p].last_number`. Ini tetap benar untuk `k` pembuatan WO yang berjalan bersamaan dan untuk pembuatan yang di-rollback (rollback tidak menghabiskan nomor).

**Validates: Requirements 1.3, 1.5, 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.8, 2.9, 2.12, 3.20, 25.5**

### Property 7: Event hanya terkirim setelah commit dan hanya ke channel yang berhak

*Untuk setiap* operasi tulis sukses, tepat satu event yang sesuai (`WorkOrderCreated`, `WorkOrderAssigned`, `WorkOrderStatusUpdated`, `WorkOrderUpdated`) disiarkan, dan hanya setelah transaksi terluar commit. *Untuk setiap* operasi yang ditolak atau di-rollback, tidak ada event.

*Untuk setiap* event `e` dan setiap channel `c ∈ e.BroadcastOn()`: `c` adalah salah satu dari `private-work-orders`, `private-work-orders.{e.work_order_id}`, atau `private-users.{id}.work-orders` dengan `id ∈ {requester, assignee, assignee sebelumnya}`. *Untuk setiap* pengguna `u` dan channel `c`, otorisasi `/broadcasting/auth` lolos ⇔ ability channel di `policies/` mengizinkan (`private-work-orders` hanya admin; `users.{id}` hanya `u.id = id`; `work-orders.{w}` ⇔ `ViewWorkOrder(w)`). Guest selalu ditolak.

**Validates: Requirements 9.5, 17.1, 17.2, 17.3, 17.4, 17.5, 17.6, 18.2, 18.3, 18.4, 18.5, 18.6, 18.7, 18.8, 18.10**

### Property 8: Tanpa kebocoran data sensitif atau path lampiran

*Untuk setiap* respons Inertia (halaman maupun partial reload), respons JSON, payload broadcast, dan nilai `changes` di `activity_logs`:

- tidak ada `work_order_attachments.path`, path disk apa pun (`work-orders/…`), `password`, `remember_token`, atau `REVERB_APP_SECRET`;
- lampiran hanya dirujuk lewat URL route `work-orders.attachments.show` yang selalu melewati `ViewWorkOrder`;
- payload broadcast hanya berisi kunci `work_order_id`, `ticket_number`, `status`, dan `from` (untuk `WorkOrderStatusUpdated`); judul, deskripsi, catatan, nama, email, dan ID pengguna tidak pernah dikirim;
- `asset_status_before`/`asset_status_applied` hanya keluar sebagai ringkasan `asset_hold`.

**Validates: Requirements 6.3, 14.14, 17.7, 26.1, 26.2, 26.3, 26.4, 26.8, 26.9**

### Property 9: Lampiran konsisten dengan disk

*Untuk setiap* keadaan setelah request apa pun selesai:

- setiap baris `work_order_attachments` punya file di disk `local` pada `path`-nya;
- setiap upload yang tidak berakhir sebagai baris yang ter-commit (validasi gagal, policy menolak, batas 5 per jenis terlampaui, action gagal) tidak meninggalkan file di disk;
- setelah `Destroy` sukses, baris dan file hilang (kegagalan hapus file hanya dicatat di log aplikasi, request tetap sukses, sama seperti Sprint 1);
- jumlah lampiran per `(work_order_id, kind)` tidak pernah melebihi `MaxAttachmentsPerKind = 5`, juga saat dua unggahan berjalan bersamaan (batas dicek di bawah kunci baris WO);
- `path` dibuat server (nama acak), tidak pernah berasal dari `original_name`.

**Validates: Requirements 3.20, 14.2, 14.3, 14.4, 14.5, 14.8, 14.10, 14.11, 14.12, 14.15, 14.16, 26.5**

### Property 10: Status aset dikembalikan setelah WO selesai atau batal

*Untuk setiap* WO `w` dengan `asset_status_applied ≠ null` yang berpindah ke `completed` atau `cancelled`:

- bila `restore_asset ≠ false` dan status aset saat itu sama dengan `asset_status_applied`, status aset menjadi `asset_status_before`, dengan satu log `updated` pada aset dan field `asset_status` pada log `status_changed`;
- bila `restore_asset = false` atau status aset sudah diubah pihak lain, status aset tidak disentuh dan log `status_changed` memuat `asset_restore` dengan alasan yang sesuai;
- dalam semua kasus, setelah transisi `asset_status_before = asset_status_applied = null`.

*Untuk setiap* transisi lain (T3–T5) dan setiap WO tanpa `asset_status_applied`, status aset tidak berubah. *Untuk setiap* aset, paling banyak satu WO aktif (status bukan akhir) yang memegang `asset_status_applied`. Status aset tidak pernah berubah tanpa aksi terkonfirmasi A1 atau konfirmasi `restore_asset` (D6).

**Validates: Requirements 1.11, 12.5, 12.8, 12.9, 13.1, 13.2, 13.3, 13.4, 13.8**

## Error Handling

Prinsip umum: handler memeriksa `ViewWorkOrder` lebih dulu (404 tanpa log), lalu validasi struktur (422 tanpa log), lalu policy/state machine (403 atau 422 dengan log `rejected_transition`), lalu action (transaksi). Error Inertia 422 muncul sebagai `errors.<field>` di form. Error 403/404/500 dirender halaman error Sprint 1. Toast memakai `notify.Success`/`notify.Error` seperti Sprint 1.

| Kondisi | Respons HTTP / Inertia | Pesan (Bahasa Indonesia) | Log |
| --- | --- | --- | --- |
| Guest membuka route `/work-orders*` | 302 ke `/login` (`auth.Authenticate`) | — | tidak ada |
| WO tidak ada atau tidak terlihat (`rel = none`) | 404 (`auth.DenyAsNotFound`) | halaman "Halaman tidak ditemukan" | tidak ada |
| Lampiran tidak milik WO di URL, atau file hilang dari disk | 404 (`web.DiskFile` menjawab 404 bila file tidak ada) | halaman "Halaman tidak ditemukan" | file hilang: `Warn` di log aplikasi dengan `attachment.id` |
| Role tidak boleh membuat WO (Technician) atau membuka panel admin | 403 | "Anda tidak memiliki akses untuk tindakan ini." | tidak ada (bukan operasi alur kerja) |
| Input gagal validasi (judul/deskripsi kosong, enum salah, panjang lebih) | 422, `errors.<field>` | pesan bawaan aturan `validation.For`, sama seperti form Sprint 1 (Sprint 1 hanya memakai pesan Indonesia khusus lewat `web.Invalid`, mis. "Kata sandi wajib diisi."). Menerjemahkan pesan bawaan di luar cakupan sprint ini. | tidak ada |
| Tanpa aset dan tanpa lokasi | 422 `errors.location_id` | "Pilih aset atau lokasi." | tidak ada |
| Aset `retired` | 422 `errors.asset_id` | "Aset sudah tidak digunakan." | tidak ada |
| Lokasi berbeda dari lokasi aset | 422 `errors.location_id` | "Lokasi harus sama dengan lokasi aset." | tidak ada |
| Tenggat di masa lalu pada `Store` (selalu ditolak) | 422 `errors.due_date` | "Tenggat tidak boleh di masa lalu." | tidak ada |
| Tenggat di masa lalu pada `Update` yang berbeda dari `due_date` tersimpan (`actions.ErrPastDueDate`, dicek di bawah kunci) | 422 `errors.due_date` | "Tenggat tidak boleh di masa lalu." | tidak ada |
| Foto bukan gambar/format lain/lebih dari 2 MB | 422 `errors.photos.N` | "Foto harus berformat JPG, PNG, atau WEBP." / "Ukuran foto maksimal 2 MB." | tidak ada; file tidak disimpan |
| Lebih dari 5 foto dalam satu form | 422 `errors.photos` | "Maksimal 5 foto per jenis." | tidak ada |
| Total lampiran per jenis akan melebihi 5 (`ErrTooManyAttachments`, dicek di bawah kunci) | 422 `errors.photos` | "Maksimal 5 foto per jenis." | tidak ada; file baru dihapus |
| Form melebihi batas ukuran route (16 MiB default, 12 MiB untuk lampiran) atau lebih dari 20 file | 413 sebelum handler berjalan (`requests.md`) | halaman error 413; frontend menampilkan "Ukuran unggahan terlalu besar." | tidak ada |
| `role_not_allowed`, `not_assignee`, `not_requester` (transisi, assign, asset_status) | 403 (`auth.Deny(rej.Message())`) | "Anda tidak berhak mengubah status work order ini." / "Work order ini tidak ditugaskan kepada Anda." / "Hanya pelapor yang dapat membatalkan laporan ini." | `rejected_transition` |
| `stale_status` | 422 `errors.status`; frontend reload `work_order` + `timeline` | "Status work order sudah berubah. Muat ulang halaman." | `rejected_transition` |
| `terminal_status` | 422 `errors.status` | "Work order sudah selesai atau dibatalkan." | `rejected_transition` |
| `invalid_transition` | 422 `errors.status` | "Perubahan status ini tidak diizinkan." | `rejected_transition` |
| `missing_resolution_notes` | 422 `errors.resolution_notes` | "Catatan penyelesaian wajib diisi." | `rejected_transition` |
| `technician_invalid` (bukan technician, nonaktif, atau tidak ada) | 422 `errors.assigned_to` | "Pilih teknisi aktif." | `rejected_transition` (`operation = assign`) |
| `same_technician` | 422 `errors.assigned_to` | "Work order sudah ditugaskan ke teknisi ini." | `rejected_transition` |
| `asset_not_eligible` (bukan corrective+urgent+in_progress, tanpa aset, aset retired, sudah ada `asset_status_applied`) | 422 `errors.asset_status` | "Status aset hanya dapat diubah untuk WO perbaikan darurat yang sedang dikerjakan." | `rejected_transition` (`operation = asset_status`) |
| `asset_status_unchanged` | 422 `errors.asset_status` | "Aset sudah berstatus tersebut." | `rejected_transition` |
| `asset_held_by_other` | 422 `errors.asset_status` | "Status aset sedang ditahan oleh work order lain." | `rejected_transition` |
| Admin mengubah prioritas/tenggat pada WO berstatus akhir | 403 (`UpdateWorkOrder`) | "Work order sudah selesai atau dibatalkan." | tidak ada (bukan operasi alur kerja) |
| Hapus lampiran yang bukan unggahannya / status tidak mengizinkan | 403 | "Anda tidak dapat menghapus foto ini." | tidak ada |
| Hapus aset/lokasi yang punya WO (`ErrHasWorkOrders`) | 302 ke halaman index (`/assets`, `/locations`, pola Sprint 1) + toast error | Aset: "Aset memiliki work order. Ubah status menjadi Tidak digunakan sebagai gantinya." Lokasi: "Lokasi memiliki work order. Hapus atau pindahkan work order terkait terlebih dahulu." | tidak ada (transaksi rollback) |
| Error DB di dalam action (termasuk lock wait timeout/deadlock) | 500 | halaman "Terjadi kesalahan" | rollback penuh, tidak ada `activity_logs`; error tercatat di log aplikasi dan span OTel `work_order.outcome = error` |
| Gagal menulis log `rejected_transition` setelah rollback | 500 (`errors.Join(rej, logErr)`) | halaman "Terjadi kesalahan" | error di log aplikasi; data WO tetap tidak berubah |
| Gagal menyimpan file upload sebelum transaksi | 500 | halaman "Terjadi kesalahan" | file yang sudah tersimpan di request yang sama dihapus |
| Gagal menghapus file setelah commit `Destroy` | 302 + toast sukses | "Foto dihapus." | `Warn` di log aplikasi dengan path (path hanya di log server, tidak di respons) |
| Job broadcast gagal (Reverb mati) | request sudah sukses; job dicoba ulang oleh worker queue | — | error di log worker; data dan `activity_logs` tidak terpengaruh |
| `POST /broadcasting/auth` tanpa sesi | 403 (framework) | — | tidak ada |
| `POST /broadcasting/auth` ditolak callback, WO tidak ada, atau ID non-numerik | 403 | client menulis satu `console.warn` | tidak ada |
| `BROADCAST_CONNECTION=log`/`discard` | semua subscription privat 403; frontend tidak mencoba subscribe (D8) | — | event ditulis ke log oleh driver `log` |

## Testing Strategy

Semua test Go berada di `tests/feature/` dan memakai `tests.New(t, ...)` (RefreshDatabase, `BROADCAST_CONNECTION=discard`, `QUEUE_CONNECTION=sync`). Tidak ada library test baru. Test properti memakai `math/rand/v2` dengan seed tetap lewat helper `newRand(stream)` yang sudah ada di `access_property_test.go`, sehingga kegagalan bisa diulang; pesan gagal mencetak seed dan urutan operasi. Test yang menyentuh lampiran memakai `laraveltest.FakeDisk("local")` dan `webtest.FakeImage(...)`. Test broadcast memakai `broadcasttest.New(client)` (`broadcasting.md#testing`), yang tersedia di v0.3.0. Data dibuat dengan factory (`factories.WorkOrder` dan state-nya), bukan seeder, kecuali test seeder.

Catatan lingkungan test dari `testing.md`: setiap client berjalan di transaksi yang tidak pernah commit, transaksi aplikasi menjadi savepoint, dan baris test tidak terlihat oleh koneksi lain. Karena itu test konkurensi sungguhan dipisah (lihat `work_order_ticket_test.go`).

### Rencana per file

| File | Test | Property |
| --- | --- | --- |
| `work_order_state_machine_property_test.go` | `TestPropertyTransitionsFollowRuleTable`: enumerasi lengkap `from × to × role × rel × expected (sama/beda) × notes (kosong/spasi/isi)` terhadap tabel oracle yang ditulis ulang di file test. `TestPropertyAssignmentRules`: `from × role pelaku × target (technician aktif, nonaktif, admin, requester, nil, sama)`. `TestPropertyAssetStatusRules`: kombinasi type/priority/status/aset/held/pilihan. `TestPropertyRejectionReasonOrder`: kasus yang melanggar beberapa aturan sekaligus mendapat alasan pertama. Semua murni, tanpa DB. | 1, 3 |
| `work_order_transition_property_test.go` | `TestPropertyRandomWorkflowMatchesOracle`: seed 1..N, tiap seed membuat WO + admin + dua teknisi + dua requester, lalu menjalankan 20–40 operasi acak (`POST /transitions`, `/assignment`, `/asset-status`) dari pengguna acak dengan `expected_status` kadang basi. Setelah tiap langkah: status di DB = oracle, CHECK tidak pernah gagal (tidak ada 500), kode respons sesuai (2xx/403/404/422). `TestCompletedRequiresResolutionNotes`, `TestTerminalWorkOrdersRejectEverything`. | 1, 2, 3 |
| `work_order_audit_property_test.go` | `TestPropertyEverySuccessfulChangeWritesOneLog`: operasi sukses acak, hitung selisih `activity_logs` per `(entity_type, action)` dan cek `user_id`, `created_at`, isi `changes`. `TestPropertyRejectedAttemptChangesNothingButIsLogged`: snapshot baris `work_orders`, `assets`, `work_order_attachments`, `work_order_counters` sebelum/sesudah percobaan ditolak (tahap policy dan stale di bawah kunci), tepat satu `rejected_transition` dengan `reason` yang benar. `TestInvisibleOrInvalidAttemptsAreNotLogged`: 404 dan 422 validasi tidak menulis log. `TestFailedActionRollsBackLogs`: memaksa error di dalam action (mis. aset target dihapus lewat `client.Context()` agar `UpdateAsset` gagal) lalu cek tidak ada log dan tidak ada perubahan. | 2, 5 |
| `work_order_access_property_test.go` | `TestPropertyListShowsOnlyVisibleWorkOrders`: populasi acak WO dengan requester/assignee acak, untuk tiap pengguna dan kombinasi filter acak (`status`, `priority`, `type`, `assigned_to`, `q`, rentang tanggal, `page`) bandingkan ID di prop `work_orders` dengan `visibleTo` versi oracle. `TestStatusCountsMatchVisibleRows` (memuat prop deferred). `TestPropertyHiddenWorkOrderRoutesAre404`: setiap route `/work-orders/{w}/*` untuk `rel = none` → 404, tanpa log/perubahan. `TestReassignRevokesPreviousTechnician`. `TestTimelineHidesRejectionsFromNonAdmins`. `TestTechnicianCannotCreateWorkOrder`. | 4 |
| `work_order_ticket_test.go` | `TestTicketNumbersAreSequentialPerMonth`: beberapa WO lewat HTTP dengan jam aplikasi dipindah ke dua bulan berbeda lewat `client.TravelTo(...)` (`testing.md#time-travel`), cek format, urutan 0001, 0002, …, reset di bulan baru. `TestTicketPeriodUsesJakartaTime`: 28 Feb 17.30 UTC → `WO-202603-…`. `TestRolledBackCreationDoesNotConsumeNumber`: paksa `CreateWorkOrder` gagal setelah nomor diambil, nomor berikutnya tetap berurutan. `TestConcurrentTicketNumbersAreUnique`: memakai periode khusus `209912`, `k = 20` goroutine masing-masing menjalankan `db.Transaction(db.Outside(client.Context()), ...)` yang memanggil `actions.NextTicketNumber`, lalu cek hasil = `{1..20}` tanpa duplikat. Baris counter benar-benar commit, jadi `t.Cleanup` menghapus periode `209912` lewat `db.Outside`. Test di-skip bila `select version()` tidak diawali `PostgreSQL` (SQLite mengunci per database, sehingga tidak menguji kunci baris). | 6 |
| `work_order_broadcast_test.go` | `TestTransitionBroadcastsOnceAfterCommit`: `broadcasttest.New(client)`, transisi sukses → `AssertBroadcastedTimes[events.WorkOrderStatusUpdated](1)`, channel sesuai `BroadcastOn`, payload hanya kunci yang diizinkan. `TestRejectedTransitionBroadcastsNothing` dan `TestRolledBackActionBroadcastsNothing`: `AssertNothingBroadcasted`. `TestEventChannelsArePermitted`: untuk setiap event dan setiap penerima, ability channel mengizinkan pengguna yang dituju. Satu test per event untuk create/assign (termasuk assignee sebelumnya)/update/lampiran. | 7, 8 |
| `work_order_channels_test.go` | `TestPropertyChannelAuthorizationMatchesPolicy`: pengguna × WO acak, panggil ability channel di `policies/` dan bandingkan dengan oracle visibilitas. `TestBroadcastingAuthEndpoint`: `tests.New(t, laraveltest.Env({BROADCAST_CONNECTION: reverb, REVERB_APP_ID/KEY/SECRET: nilai test}))` (Asumsi A4), `POST /broadcasting/auth` dengan `socket_id` berformat valid dan `channel_name` (`private-work-orders`, `private-users.{id}.work-orders`, `private-work-orders.{id}`) → 200 hanya untuk yang berhak, 403 untuk lainnya, guest, ID asing, dan WO yang tidak ada. Bila A4 gagal, test HTTP dikurangi menjadi guest → 403 dan sisanya dicakup property ability. | 7 |
| `work_order_attachment_test.go` | Lifecycle: buat WO dengan 2 foto, tambah `completion` oleh assignee saat `in_progress`, lihat via route (200 untuk yang berhak, 404 untuk lainnya), hapus. Setelah tiap langkah: setiap baris punya file (`client.Disk("local").AssertExists`) dan tidak ada file yatim (bandingkan daftar file di `work-orders/` dengan kolom `path`). Penolakan: format salah, > 2 MB, 6 foto, batas 5 per jenis dari unggahan kedua, policy menolak, action gagal → tidak ada file tersisa. `TestAttachmentPathNeverExposed`: cari string `work-orders/` dan nilai `path` di respons Inertia Show/Index, timeline, dan payload broadcast. `TestAttachmentOfOtherWorkOrderIs404`. | 8, 9 |
| `work_order_asset_status_test.go` | A1 sukses (corrective + urgent + in_progress) dengan log WO + log aset. Penolakan tiap alasan `asset_*`. R1: complete/cancel dengan `restore_asset` true, false, dan aset sudah diubah pihak lain; kolom `asset_status_*` kosong setelahnya. Transisi T3–T5 tidak mengubah aset. Dua WO darurat pada aset yang sama: yang kedua `asset_held_by_other`. Hapus aset/lokasi yang punya WO → toast, baris tetap ada. | 5, 10 |
| `work_order_handler_test.go` | Validasi form create (lokasi diturunkan dari aset, lokasi beda ditolak, requester tidak bisa memilih tipe/tenggat, tenggat lampau), update prioritas/tenggat oleh admin (tenggat lampau baru ditolak; tenggat lampau yang sama dengan tersimpan diterima), flag `work_order.can` per role/status sesuai ability, prop `liveProps` ada di respons Inertia (Asumsi A3), shared `auth.can` memuat tiga flag baru. | 1, 4 |
| `seeder_test.go` (ubah) | `TestSeederCoversDemoWorkOrders`: setelah `client.Seed("cmms")`, keenam status dan keempat prioritas ada, satu WO tanpa aset, satu terlambat, akun `technician2`/`requester2` ada, setiap WO `completed` punya `resolution_notes`, nomor tiket berformat dan unik. `TestSeederIsIdempotent` diperluas: seeding dua kali tidak menambah WO maupun menaikkan counter. Seeder tidak menulis `activity_logs` (sama seperti Sprint 1). | 3, 6 |

Test Sprint 1 yang ada (`audit_property_test.go`, `access_property_test.go`, `rbac_test.go`, dll.) harus tetap lulus tanpa diubah, kecuali penyesuaian yang memang diakibatkan desain: `seeder_test.go` (akun demo baru) dan test yang memeriksa `example-channel` bila ada.

### Validasi frontend dan build

Tidak ada test runner JavaScript di proyek ini, jadi frontend divalidasi lewat tipe dan build:

```sh
npm run types:check   # tipe WorkOrder*, Permissions baru, opsi live bersyarat (Asumsi A7)
npm run check         # lint/format
npm run build         # memastikan import @inertiajs/react/echo dan @laravel/echo-react (P1 Opsi A) ter-bundle
```

### Pengecekan akhir implementasi

```sh
gofmt -l .            # harus kosong
go vet ./...
go build .
go test ./...
laravel migrate       # tiga migrasi baru berjalan di PostgreSQL
laravel route:list    # nama route dan parameter {work_order} sesuai tabel route (Asumsi A6)
```

Pengecekan manual real-time (dijalankan pengguna, bukan agen): `BROADCAST_CONNECTION=reverb`, `npm run dev` di satu terminal, `laravel reverb:start` di terminal lain, buka WO yang sama sebagai admin dan teknisi di dua browser, lalu ubah status dan pastikan halaman lain diperbarui tanpa refresh. Ulangi dengan `BROADCAST_CONNECTION=log` dan pastikan konsol browser bersih.
