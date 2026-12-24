# Requirements Document

## Introduction

Sprint 2 menambahkan modul work order (WO) di atas fondasi Sprint 1. Requester dan Admin melaporkan kerusakan, Admin menugaskan teknisi aktif serta mengatur prioritas dan tenggat, dan Technician mengerjakan WO yang ditugaskan kepadanya sampai selesai. Setiap perubahan status melewati satu state machine di backend, tercatat di `activity_logs`, dan disiarkan lewat Reverb ke browser yang berhak setelah transaksi commit. Sprint ini juga mencakup nomor tiket `WO-YYYYMM-XXXX`, lampiran foto, aksi terkonfirmasi untuk status aset pada WO darurat, halaman `WorkOrders/Index`, `WorkOrders/Create`, dan `WorkOrders/Show`, perluasan shared props, seeder demo, dan telemetri. Requirements ini diturunkan dari `design.md` pada spec yang sama. Keputusan P1–P6 dan D6 pada `design.md` sudah disetujui pengguna.

Di luar cakupan: jadwal PM dan pembuatan WO `preventive` otomatis, suku cadang dan `work_order_spare_parts`, SLA/eskalasi otomatis (durable workflow), notifikasi email/push, komentar/chat di WO, edit judul/deskripsi setelah WO dibuat, hapus WO, indikator status koneksi WebSocket, dashboard statistik WO, dan penerjemahan pesan validasi bawaan aturan `validation.For` ke Bahasa Indonesia.

## Glossary

- **System**: Aplikasi CMMS secara keseluruhan (backend Laravel Go dan frontend Inertia).
- **WorkOrder_Manager**: Komponen daftar, detail, pembuatan, dan perubahan perencanaan WO (`handlers/workorders`, `actions.CreateWorkOrder`, `actions.UpdateWorkOrder`).
- **Ticket_Numberer**: Fungsi `actions.NextTicketNumber` beserta tabel `work_order_counters`.
- **State_Machine**: Fungsi murni `models.CheckTransition`, `models.CheckAssignment`, dan `models.CheckAssetStatus` beserta tabel aturan transisi T1–T9 dan A1 pada `design.md`.
- **Transition_Service**: Komponen perubahan status WO (`handlers/workordertransitions`, `actions.TransitionWorkOrder`).
- **Assignment_Service**: Komponen penugasan dan reassign teknisi (`handlers/workorderassignments`, `actions.AssignWorkOrder`).
- **Asset_Status_Service**: Komponen aksi terkonfirmasi status aset dan pengembalian status aset (`handlers/workorderassetstatuses`, `actions.ApplyAssetStatus`, dan langkah R1 di `actions.TransitionWorkOrder`).
- **Attachment_Service**: Komponen lampiran foto WO (`handlers/workorderattachments`, `actions/work_order_attachments.go`).
- **Policy_Engine**: Paket `policies/` yang berisi ability bertipe `auth.Ability[models.User]`, termasuk `policies/work_order.go`.
- **Permission_Provider**: Fungsi `policies.For` yang menghitung flag `auth.can` untuk shared props.
- **Activity_Logger**: Fungsi `actions.RecordActivity` dan `actions.RecordRejection` yang menulis baris `activity_logs`.
- **Broadcaster**: Event di `events/work_orders.go` beserta `event.Dispatch` dan driver broadcast yang dikonfigurasi `BROADCAST_CONNECTION`.
- **Channel_Authorizer**: Definisi channel privat di `routes/channels.go` yang dilayani `POST /broadcasting/auth`.
- **Realtime_Client**: Konfigurasi Echo dan opsi `live` Inertia di `resources/js/app.tsx` dan `resources/js/lib/realtime.ts`.
- **WorkOrder_UI**: Halaman `resources/js/pages/WorkOrders/*.tsx` dan komponen di `resources/js/components/workorders/`.
- **UI_Shell**: Layout aplikasi Sprint 1 (`AppLayout`, `Sidebar`, `Topbar`, `FlashToast`).
- **Asset_Manager**: Komponen manajemen aset Sprint 1 (`handlers/assets`, `actions/assets.go`).
- **Location_Manager**: Komponen manajemen lokasi Sprint 1 (`handlers/locations`, `actions/locations.go`).
- **Seeder**: Seeder `cmms` di `database/seeders`.
- **Admin**: Pengguna dengan `role = admin`.
- **Technician**: Pengguna dengan `role = technician`.
- **Requester**: Pengguna dengan `role = requester`.
- **Guest**: Pengunjung tanpa sesi valid, atau dengan sesi milik akun nonaktif.
- **Work_Order**: Satu baris tabel `work_orders`.
- **Ticket_Number**: Nilai kolom `work_orders.ticket_number` berformat `WO-YYYYMM-XXXX`.
- **Ticket_Period**: Nilai `YYYYMM` (tahun dan bulan) dari waktu pembuatan WO dihitung di zona waktu `Asia/Jakarta`.
- **WIB**: Zona waktu `Asia/Jakarta`.
- **Terminal_Status**: Status `completed` atau `cancelled`.
- **Active_Work_Order**: Work_Order dengan status selain Terminal_Status.
- **Assignee**: Technician dengan `users.id` sama dengan `work_orders.assigned_to` pada Work_Order tersebut.
- **Owner**: Pengguna dengan `users.id` sama dengan `work_orders.requester_id` pada Work_Order tersebut.
- **Visible_Work_Order**: Work_Order yang boleh dilihat pengguna: semua Work_Order bagi Admin, Work_Order dengan `assigned_to` = ID pengguna bagi Technician, dan Work_Order dengan `requester_id` = ID pengguna bagi Requester.
- **Active_Technician**: Pengguna dengan `role = technician` dan `is_active = true`.
- **Emergency_Work_Order**: Work_Order dengan `type = corrective` dan `priority = urgent`.
- **Asset_Hold**: Keadaan Work_Order dengan `asset_status_applied` terisi, yaitu Work_Order tersebut sedang menahan status aset hasil aksi terkonfirmasi.
- **Workflow_Operation**: Salah satu operasi `transition` (perubahan status), `assign` (penugasan atau reassign), atau `asset_status` (aksi terkonfirmasi status aset).
- **Expected_Status**: Nilai field `expected_status` pada request Workflow_Operation, yaitu status WO yang dilihat pengguna saat mengirim request.
- **Rejection_Reason**: Kode alasan penolakan: `role_not_allowed`, `not_assignee`, `not_requester`, `invalid_transition`, `terminal_status`, `stale_status`, `missing_resolution_notes`, `technician_invalid`, `same_technician`, `asset_not_eligible`, `asset_status_unchanged`, atau `asset_held_by_other`.
- **Forbidden_Reason**: Rejection_Reason `role_not_allowed`, `not_assignee`, atau `not_requester`.
- **Activity_Entry**: Satu baris `activity_logs` dengan `user_id`, `action`, `entity_type`, `entity_id`, `changes`, dan `created_at`.
- **Rejection_Entry**: Activity_Entry dengan `action = rejected_transition` dan `entity_type = work_order`.
- **Work_Order_Audit_Fields**: Field `ticket_number`, `title`, `asset_id`, `location_id`, `requester_id`, `assigned_to`, `priority`, `type`, `status`, dan `due_date`.
- **Attachment**: Satu baris tabel `work_order_attachments` beserta berkasnya di disk `local`.
- **Attachment_Kind**: Nilai `work_order_attachments.kind`, yaitu `problem` (foto masalah) atau `completion` (bukti selesai).
- **Allowed_Photo**: Berkas gambar berformat `jpg`, `jpeg`, `png`, atau `webp` dengan ukuran paling besar 2048 KB.
- **Work_Order_Event**: Event `WorkOrderCreated`, `WorkOrderAssigned`, `WorkOrderStatusUpdated`, atau `WorkOrderUpdated`.
- **Admin_Channel**: Channel privat `private-work-orders`.
- **User_Channel**: Channel privat `private-users.{id}.work-orders` untuk pengguna dengan ID `{id}`.
- **Work_Order_Channel**: Channel privat `private-work-orders.{id}` untuk Work_Order dengan ID `{id}`.
- **Realtime_Enabled**: Keadaan saat `VITE_BROADCAST_CONNECTION` bernilai `reverb` dan `VITE_REVERB_APP_KEY` tidak kosong pada saat build frontend.
- **Live_Prop**: Prop Inertia yang dibuat dengan `inertia.Lazy(...).LiveOn(...)` sehingga client memuat ulang prop tersebut lewat partial reload saat event yang terdaftar tiba.
- **Toast**: Pesan flash `{type, message}` dengan `type` bernilai `success` atau `error` (Sprint 1).
- **Planning_Form**: Form perubahan `priority` dan `due_date` oleh Admin yang dikirim ke `PUT` atau `PATCH /work-orders/{work_order}` dari panel perencanaan di `WorkOrders/Show`. Tenggat lampau hanya diterima bila sama persis dengan `due_date` yang tersimpan (kriteria 11.6).
- **Status_Dialog**: Dialog konfirmasi (`ConfirmDialog`) yang dibuka tombol aksi status "Mulai", "Tunda", "Lanjutkan", "Selesaikan", atau "Batalkan" di `WorkOrders/Show`.

## Requirements

### Requirement 1: Skema dan integritas data work order

**User Story:** As a developer, I want skema work order yang menegakkan integritas di database, so that data WO tetap konsisten walau terjadi kesalahan di lapisan aplikasi.

#### Acceptance Criteria

1. THE System SHALL membuat tabel `work_order_counters`, `work_orders`, dan `work_order_attachments` melalui tiga migrasi maju-saja yang didaftarkan setelah migrasi Sprint 1, tanpa mengubah file migrasi Sprint 1.
2. WHEN baris `work_orders` disisipkan tanpa menyertakan nilai `priority`, `type`, atau `status`, THE System SHALL mengisi kolom yang tidak disertakan dengan nilai bawaan: `priority = medium`, `type = corrective`, dan `status = open`.
3. IF operasi tulis menghasilkan nilai duplikat pada `work_orders.ticket_number`, `work_order_counters.period`, atau `work_order_attachments.path`, THEN THE System SHALL menolak operasi tersebut di tingkat database dengan error pelanggaran keunikan dan tidak menyimpan baris duplikat.
4. IF penghapusan sebuah baris akan meninggalkan rujukan yatim dari `work_orders.asset_id` ke `assets`, `work_orders.location_id` ke `locations`, `work_orders.requester_id` atau `work_orders.assigned_to` ke `users`, `work_order_attachments.work_order_id` ke `work_orders`, atau `work_order_attachments.uploaded_by` ke `users`, THEN THE System SHALL menolak penghapusan tersebut dengan error pelanggaran foreign key (`RESTRICT`) dan mempertahankan baris induk serta baris anak tanpa perubahan.
5. IF operasi tulis pada `work_orders` menghasilkan `ticket_number` kosong (NULL) atau `ticket_number` yang tidak cocok dengan pola `^WO-[0-9]{6}-[0-9]{4,}$`, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
6. IF operasi tulis pada `work_orders` menghasilkan status `open` dengan `assigned_to` terisi, atau status `assigned`, `in_progress`, `on_hold`, atau `completed` dengan `assigned_to` kosong, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
7. THE System SHALL menerima baris `work_orders` berstatus `cancelled` baik dengan `assigned_to` kosong maupun terisi.
8. IF operasi tulis pada `work_orders` menghasilkan status `in_progress`, `on_hold`, atau `completed` dengan `started_at` kosong, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
9. IF operasi tulis pada `work_orders` menghasilkan status `completed` tanpa `completed_at`, `completed_at` terisi pada status selain `completed`, status `completed` dengan `resolution_notes` kosong atau hanya berisi spasi, status `cancelled` tanpa `cancelled_at`, atau `cancelled_at` terisi pada status selain `cancelled`, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
10. IF operasi tulis pada `work_orders` menghasilkan `completed_at` yang lebih awal daripada `started_at` saat keduanya terisi, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan, sedangkan `completed_at` yang sama persis dengan `started_at` SHALL diterima.
11. IF operasi tulis pada `work_orders` menghasilkan hanya salah satu dari `asset_status_before` dan `asset_status_applied` yang terisi, atau `asset_status_applied` terisi dengan `asset_id` kosong, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
12. IF operasi tulis pada `work_orders` menghasilkan `asset_status_before` terisi dengan nilai selain `operational`, `maintenance`, atau `down`, atau `asset_status_applied` terisi dengan nilai selain `maintenance` atau `down`, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan, sedangkan nilai kosong (NULL) pada kedua kolom SHALL diterima selama kriteria 11 terpenuhi.
13. IF operasi tulis pada `work_order_counters` menghasilkan `period` yang bukan tepat 6 digit angka atau `last_number` bernilai negatif, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
14. IF operasi tulis pada `work_order_attachments` menghasilkan `size_bytes` kurang dari 1 atau lebih dari 2097152, atau `kind` selain `problem` dan `completion`, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
15. THE System SHALL menyediakan indeks pada `work_orders (status, created_at)`, `work_orders (assigned_to, status)`, `work_orders (requester_id, created_at)`, `work_orders (asset_id, created_at)`, `work_orders.location_id`, `work_orders.priority`, `work_orders.type`, `work_orders.due_date`, `work_orders.created_at`, `work_order_attachments (work_order_id, kind)`, dan `work_order_attachments.uploaded_by`.
16. WHEN migrasi dijalankan pada database yang sudah berisi data Sprint 1, THE System SHALL menyelesaikan ketiga migrasi dengan kode keluar 0 dan mempertahankan jumlah baris serta nilai setiap kolom di `users`, `locations`, `assets`, dan `activity_logs` identik dengan kondisi sebelum migrasi.
17. THE System SHALL mencatat Activity_Entry milik WO pada tabel `activity_logs` yang sudah ada dengan `entity_type` bernilai tepat `work_order` dan `entity_id = work_orders.id`, tanpa mengubah struktur tabel `activity_logs`.
18. IF operasi tulis pada `work_orders` menghasilkan `priority`, `type`, atau `status` bernilai kosong (NULL) atau bernilai di luar daftar (`low`, `medium`, `high`, `urgent`; `corrective`, `preventive`, `inspection`; `open`, `assigned`, `in_progress`, `on_hold`, `completed`, `cancelled`), THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
19. IF salah satu dari ketiga migrasi Sprint 2 gagal di tengah eksekusi, THEN THE System SHALL keluar dengan kode bukan 0, menampilkan error yang menyebut migrasi yang gagal, tidak menandai migrasi tersebut sebagai sudah dijalankan, dan tidak mengubah baris yang sudah ada di `users`, `locations`, `assets`, dan `activity_logs`.
20. WHEN perintah migrasi dijalankan kembali setelah ketiga migrasi Sprint 2 berhasil diterapkan, THE System SHALL keluar dengan kode 0 tanpa menjalankan ulang ketiga migrasi tersebut dan tanpa mengubah struktur maupun isi tabel `work_order_counters`, `work_orders`, dan `work_order_attachments`.

### Requirement 2: Penomoran tiket

**User Story:** As a pengguna, I want setiap WO memiliki nomor tiket yang mudah dibaca dan unik, so that saya dapat merujuk laporan dengan pasti.

#### Acceptance Criteria

1. WHEN Work_Order dibuat, THE Ticket_Numberer SHALL mengisi Ticket_Number dengan format `WO-{Ticket_Period}-{nomor urut}`, dengan Ticket_Period berupa tepat 6 digit `YYYYMM` dan nomor urut berupa bilangan bulat desimal ≥ 1 yang diisi nol di depan sampai tepat 4 digit untuk nomor urut 1 sampai 9999 (misalnya 7 menjadi `0007`, 123 menjadi `0123`).
2. WHEN Work_Order pertama pada sebuah Ticket_Period dibuat, THE Ticket_Numberer SHALL memberi nomor urut 1 (`0001`), misalnya `WO-202602-0001` untuk Work_Order pertama yang ter-commit pada Februari 2026 WIB.
3. WHEN Work_Order berikutnya pada Ticket_Period yang sama dibuat, THE Ticket_Numberer SHALL memberi nomor urut sama dengan nomor urut terakhir yang ter-commit pada periode tersebut ditambah 1, dengan satu deret nomor urut per Ticket_Period yang dipakai bersama oleh semua Work_Order tanpa memandang pembuat, lokasi, aset, prioritas, maupun tipe Work_Order.
4. WHEN Work_Order pertama dibuat pada Ticket_Period yang belum memiliki nomor urut ter-commit, THE Ticket_Numberer SHALL memulai nomor urut dari 1 untuk periode baru tanpa mengubah Ticket_Number maupun nomor urut terakhir periode sebelumnya (misalnya WO yang dibuat 31 Januari 2026 pukul 23.59.59 WIB bernomor `WO-202601-…`, sedangkan WO pertama yang dibuat 1 Februari 2026 pukul 00.00.00 WIB bernomor `WO-202602-0001`).
5. WHEN tahun dan bulan waktu pembuatan berbeda antara zona UTC dan WIB, THE Ticket_Numberer SHALL memakai tahun dan bulan menurut WIB, dengan waktu pembuatan diambil dari jam server saat Work_Order disimpan dan bukan dari nilai waktu yang dikirim browser (misalnya WO yang dibuat pada 28 Februari 2026 pukul 17.30 UTC bernomor `WO-202603-…`).
6. WHEN nomor urut pada sebuah Ticket_Period melebihi 9999, THE Ticket_Numberer SHALL menulis nomor urut lengkap tanpa pemotongan dan tanpa nol di depan (misalnya `WO-202602-10000`), dan Ticket_Number tersebut tetap cocok dengan pola `^WO-[0-9]{6}-[0-9]{4,}$`.
7. WHEN dua atau lebih pembuatan Work_Order pada Ticket_Period yang sama berjalan bersamaan, THE Ticket_Numberer SHALL memberi nomor urut yang berbeda untuk setiap pembuatan yang ter-commit, tanpa ada pembuatan yang gagal karena Ticket_Number duplikat.
8. IF transaksi pembuatan Work_Order di-rollback setelah nomor urut diambil, THEN THE Ticket_Numberer SHALL membatalkan kenaikan counter pada transaksi yang sama, sehingga Work_Order berikutnya yang ter-commit memakai nomor urut tersebut.
9. THE Ticket_Numberer SHALL menjaga bahwa untuk setiap Ticket_Period, himpunan nomor urut Work_Order yang ter-commit sama dengan `{1, …, n}` tanpa celah, dengan `n` sama dengan `work_order_counters.last_number` periode tersebut.
10. WHEN Work_Order dibuat, THE WorkOrder_Manager SHALL menetapkan Ticket_Number hanya di server melalui Ticket_Numberer dan mengabaikan nilai `ticket_number` yang dikirim browser.
11. WHEN Work_Order diperbarui melalui WorkOrder_Manager atau Transition_Service, THE System SHALL mempertahankan Ticket_Number tanpa perubahan, termasuk ketika permintaan perubahan menyertakan nilai `ticket_number` yang berbeda.
12. IF pengambilan nomor urut oleh Ticket_Numberer gagal karena error database, THEN THE WorkOrder_Manager SHALL membatalkan seluruh pembuatan Work_Order dan tidak menyimpan Work_Order maupun kenaikan counter.

### Requirement 3: Pembuatan work order

**User Story:** As a Requester atau Admin, I want melaporkan kerusakan pada aset atau lokasi, so that kerusakan dapat ditangani oleh teknisi.

#### Acceptance Criteria

1. WHEN Requester atau Admin membuka `work-orders.create`, THE WorkOrder_Manager SHALL menampilkan halaman `WorkOrders/Create` yang memuat daftar semua aset berstatus selain `retired` (masing-masing `id`, `asset_code`, `name`, `location_id`), daftar lokasi, opsi prioritas, opsi tipe, dan flag `can_choose_type`.
2. WHEN WorkOrder_Manager menampilkan halaman `WorkOrders/Create`, THE WorkOrder_Manager SHALL mengirim `can_choose_type = true` hanya kepada Admin dan `can_choose_type = false` kepada Requester.
3. IF Technician membuka `work-orders.create` atau mengirim `POST /work-orders`, THEN THE Policy_Engine SHALL menolak dengan status 403 dan THE System SHALL tidak membuat Work_Order, Attachment, maupun Activity_Entry, dan tidak menaikkan `work_order_counters`.
4. WHEN Requester atau Admin mengirim form pembuatan yang valid, THE WorkOrder_Manager SHALL menyimpan Work_Order dengan `status = open`, `assigned_to` kosong, `requester_id` sama dengan ID pelaku, `started_at`, `completed_at`, `cancelled_at`, `resolution_notes`, `asset_status_before`, dan `asset_status_applied` kosong, serta Ticket_Number dari Ticket_Numberer, dengan mengabaikan nilai field tersebut yang dikirim browser, lalu mengarahkan ke `work-orders.show` milik Work_Order baru dengan Toast sukses "Laporan {Ticket_Number} berhasil dibuat."
5. IF `title` kosong atau lebih dari 150 karakter, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `title` dan tidak menyimpan Work_Order.
6. IF `description` kosong atau lebih dari 5000 karakter, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `description` dan tidak menyimpan Work_Order.
7. IF `priority` kosong atau bukan salah satu dari `low`, `medium`, `high`, `urgent`, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `priority` dan tidak menyimpan Work_Order.
8. IF `type` diisi dengan nilai selain `corrective`, `preventive`, atau `inspection`, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `type` dan tidak menyimpan Work_Order.
9. IF `asset_id` diisi dengan nilai yang tidak merujuk ke aset yang ada saat request diproses, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `asset_id` dan tidak menyimpan Work_Order.
10. IF `location_id` diisi dengan nilai yang tidak merujuk ke lokasi yang ada saat request diproses, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `location_id` dan tidak menyimpan Work_Order.
11. IF `asset_id` dan `location_id` keduanya kosong, THEN THE WorkOrder_Manager SHALL menolak input dengan pesan "Pilih aset atau lokasi." pada field `location_id` dan tidak menyimpan Work_Order.
12. IF `asset_id` merujuk ke aset yang berstatus `retired` saat request diproses, termasuk aset yang berubah menjadi `retired` setelah halaman `WorkOrders/Create` dimuat, THEN THE WorkOrder_Manager SHALL menolak input dengan pesan "Aset sudah tidak digunakan." pada field `asset_id` dan tidak menyimpan Work_Order.
13. IF `asset_id` dan `location_id` keduanya diisi dan `location_id` berbeda dari `location_id` aset tersebut saat request diproses, THEN THE WorkOrder_Manager SHALL menolak input dengan pesan "Lokasi harus sama dengan lokasi aset." pada field `location_id` dan tidak menyimpan Work_Order.
14. WHEN form pembuatan yang valid dikirim dengan `asset_id` diisi dan `location_id` kosong, THE WorkOrder_Manager SHALL mengisi `location_id` Work_Order dengan `location_id` aset saat Work_Order dibuat.
15. WHEN aset dipindahkan ke lokasi lain setelah Work_Order dibuat, THE System SHALL mempertahankan `location_id` dan `asset_id` Work_Order tanpa perubahan.
16. WHEN Requester mengirim form pembuatan yang valid, THE WorkOrder_Manager SHALL menyimpan `type = corrective` dan `due_date` kosong, dengan mengabaikan nilai `type` dan `due_date` yang dikirim.
17. WHEN Admin mengirim form pembuatan yang valid dengan `type` kosong, THE WorkOrder_Manager SHALL menyimpan `type = corrective`.
18. IF `due_date` diisi dengan nilai yang bukan tanggal kalender valid berformat `YYYY-MM-DD` (misalnya `2026-02-30`), THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada field `due_date` dan tidak menyimpan Work_Order.
19. IF pelaku adalah Admin dan `due_date` lebih awal daripada tanggal hari ini menurut WIB, THEN THE WorkOrder_Manager SHALL menolak input dengan pesan "Tenggat tidak boleh di masa lalu." pada field `due_date` dan tidak menyimpan Work_Order, sedangkan `due_date` yang sama dengan tanggal hari ini menurut WIB atau `due_date` kosong SHALL diterima.
20. IF form pembuatan gagal validasi, THEN THE WorkOrder_Manager SHALL tidak menyimpan Work_Order, Attachment, berkas foto, maupun Activity_Entry, dan tidak menaikkan `work_order_counters`.
21. IF form pembuatan gagal validasi deklaratif pada lebih dari satu field, THEN THE WorkOrder_Manager SHALL mengembalikan pengguna ke halaman `WorkOrders/Create` dengan error untuk setiap field yang gagal dalam satu respons, dan THE WorkOrder_UI SHALL tetap menampilkan nilai `title`, `description`, `priority`, `type`, `asset_id`, `location_id`, dan `due_date` yang sudah diisi.

### Requirement 4: Visibilitas dan isolasi akses work order

**User Story:** As a pemilik sistem, I want setiap pengguna hanya melihat WO yang menjadi urusannya, so that laporan orang lain tidak terbuka.

#### Acceptance Criteria

1. WHEN Admin, Technician, atau Requester yang aktif membuka `work-orders.index`, THE Policy_Engine SHALL mengizinkan request tersebut dan THE WorkOrder_Manager SHALL membalas dengan halaman `WorkOrders/Index` berisi daftar Visible_Work_Order pengguna tersebut, termasuk daftar kosong jika pengguna tidak memiliki Visible_Work_Order.
2. WHILE pengguna adalah Admin, THE Policy_Engine SHALL memperlakukan setiap Work_Order sebagai Visible_Work_Order bagi pengguna tersebut, apa pun nilai `status`, `assigned_to`, dan `requester_id`-nya, termasuk Work_Order dengan Terminal_Status.
3. WHILE pengguna adalah Technician, THE Policy_Engine SHALL memperlakukan hanya Work_Order dengan `assigned_to` sama dengan ID pengguna sebagai Visible_Work_Order, sehingga Work_Order dengan `assigned_to` kosong tidak menjadi Visible_Work_Order bagi Technician mana pun.
4. WHILE pengguna adalah Requester, THE Policy_Engine SHALL memperlakukan hanya Work_Order dengan `requester_id` sama dengan ID pengguna sebagai Visible_Work_Order, termasuk Work_Order milik pengguna tersebut yang sudah berstatus Terminal_Status.
5. THE WorkOrder_Manager SHALL menyertakan sebuah Work_Order pada daftar `work-orders.index`, jumlah `status_counts`, dan detail `work-orders.show` jika dan hanya jika Work_Order tersebut adalah Visible_Work_Order bagi pengguna.
6. IF pengguna terautentikasi mengirim request dengan method HTTP apa pun ke `/work-orders/{work_order}` atau sub-route di bawahnya (`attachments`, `assignment`, `transitions`, `asset-status`) untuk Work_Order yang bukan Visible_Work_Order bagi pengguna atau tidak ada, THEN THE System SHALL membalas dengan status 404 dengan isi respons yang sama untuk kedua kasus tersebut, tanpa data Work_Order, tanpa menulis Activity_Entry maupun Rejection_Entry, dan tanpa mengubah data apa pun.
7. WHEN Admin me-reassign Work_Order dari Technician A ke Technician B dan transaksi reassign sudah commit, THE Policy_Engine SHALL mencabut akses Technician A mulai request pertama setelah commit tersebut, sehingga Technician A menerima status 404 pada `work-orders.show` dan pada partial reload prop `work_order`, Work_Order tersebut tidak lagi muncul di daftar maupun `status_counts` Technician A, dan Technician B dapat membuka `work-orders.show` untuk Work_Order tersebut.
8. IF Guest membuka route `/work-orders` atau route di bawahnya dengan request halaman, THEN THE System SHALL mengarahkan Guest ke `/login` tanpa menjalankan handler route tersebut, tanpa menyertakan data Work_Order apa pun di respons, dan tanpa menulis Activity_Entry.
9. THE System SHALL menentukan Visible_Work_Order hanya dari role dan ID pengguna pada sesi di server, sehingga parameter query apa pun hanya dapat mempersempit hasil di dalam himpunan Visible_Work_Order, dan nilai flag `auth.can` yang dikirim atau dimanipulasi browser tidak mengubah hasil visibilitas.
10. THE WorkOrder_Manager SHALL mengirim `status_counts` yang jumlah totalnya untuk keenam status sama dengan jumlah total Visible_Work_Order pengguna tanpa filter, dan tidak memasukkan Work_Order yang bukan Visible_Work_Order bagi pengguna.
11. IF akun pengguna diubah menjadi `is_active = false` selama sesinya masih tersimpan, THEN THE System SHALL memperlakukan request berikutnya dari sesi tersebut sebagai request Guest sesuai kriteria 8, tanpa menampilkan data Work_Order apa pun.

### Requirement 5: Daftar work order dengan filter, pencarian, dan pagination

**User Story:** As a pengguna, I want mencari dan menyaring daftar WO, so that saya cepat menemukan WO yang perlu ditangani.

#### Acceptance Criteria

1. WHEN pengguna membuka `work-orders.index`, THE WorkOrder_Manager SHALL menampilkan Visible_Work_Order terurut menurun menurut `created_at` (urutan kedua menurut `id` menurun) dengan 15 baris per halaman.
2. THE WorkOrder_Manager SHALL mengirim setiap baris daftar hanya dengan `id`, `ticket_number`, `title`, `status`, `priority`, `type`, `due_date`, `is_overdue`, `created_at`, `asset {id, asset_code, name}`, `location {id, code, name}`, dan `assignee {id, name}`, dengan `asset = null` jika `asset_id` kosong, `assignee = null` jika `assigned_to` kosong, dan `due_date = null` jika tenggat tidak diisi.
3. THE WorkOrder_Manager SHALL mengisi `is_overdue = true` jika dan hanya jika `due_date` terisi, `due_date` lebih awal daripada tanggal hari ini menurut WIB, dan status Work_Order bukan Terminal_Status, sehingga Work_Order dengan `due_date` sama dengan tanggal hari ini menurut WIB mendapat `is_overdue = false`.
4. WHEN pengguna mengisi filter `status`, `priority`, atau `type` dengan nilai yang termasuk daftar nilai yang diizinkan, THE WorkOrder_Manager SHALL menampilkan hanya Work_Order dengan nilai yang sama persis.
5. WHERE pengguna memiliki `auth.can.manage_work_orders = true`, WHEN pengguna mengisi filter `assigned_to`, THE WorkOrder_Manager SHALL menampilkan hanya Work_Order dengan `assigned_to` sama dengan nilai filter tersebut.
6. IF pengguna tanpa `auth.can.manage_work_orders` mengisi filter `assigned_to`, THEN THE WorkOrder_Manager SHALL mengabaikan filter tersebut dan tetap menampilkan hanya Visible_Work_Order.
7. WHEN pengguna mengisi `created_from` dan/atau `created_to` berformat `YYYY-MM-DD`, THE WorkOrder_Manager SHALL menampilkan hanya Work_Order dengan `created_at` sama dengan atau setelah awal hari `created_from` menurut WIB (jika diisi) dan sebelum awal hari setelah `created_to` menurut WIB (jika diisi), tanpa batas pada sisi yang tidak diisi.
8. IF `created_to` lebih awal daripada `created_from`, THEN THE WorkOrder_Manager SHALL menukar kedua nilai sebelum menerapkan filter rentang tanggal.
9. WHEN pengguna mengisi `q`, THE WorkOrder_Manager SHALL menampilkan Work_Order yang `ticket_number`-nya, atau `asset_code` maupun `name` asetnya, mengandung `q` tanpa membedakan huruf besar dan kecil.
10. WHEN `q` mengandung karakter `%`, `_`, `\`, atau tanda kutip, THE WorkOrder_Manager SHALL mencarinya sebagai teks biasa tanpa mengubah struktur query.
11. WHEN beberapa filter dan `q` diisi bersamaan, THE WorkOrder_Manager SHALL menampilkan hanya Visible_Work_Order yang memenuhi semua filter dan `q`.
12. IF nilai `status`, `priority`, `type`, `assigned_to`, `created_from`, atau `created_to` di query string tidak valid, THEN THE WorkOrder_Manager SHALL mengabaikan hanya nilai tidak valid tersebut, tetap menerapkan filter lain yang valid, dan menampilkan daftar tanpa pesan error.
13. IF nomor halaman di query string bukan bilangan bulat antara 1 dan halaman terakhir, THEN THE WorkOrder_Manager SHALL menampilkan halaman 1 untuk nomor yang bukan bilangan bulat atau kurang dari 1, dan halaman terakhir untuk nomor yang melebihi halaman terakhir, tanpa pesan error.
14. THE WorkOrder_Manager SHALL mengirim `status_counts` sebagai deferred prop berisi jumlah Visible_Work_Order per status untuk keenam status, dengan nilai 0 untuk status tanpa Work_Order, dihitung dari seluruh Visible_Work_Order tanpa terpengaruh filter, `q`, maupun nomor halaman.
15. THE WorkOrder_Manager SHALL memuat aset, lokasi, dan teknisi seluruh baris pada satu halaman dengan eager loading, tanpa query per baris.
16. WHERE pengguna memiliki `auth.can.manage_work_orders = true`, THE WorkOrder_Manager SHALL mengirim daftar `technicians` yang hanya berisi Active_Technician (`id`, `name`).
17. WHEN pengguna berpindah halaman pada `work-orders.index`, THE WorkOrder_Manager SHALL mempertahankan semua nilai filter dan `q` yang valid pada tautan halaman.
18. IF tidak ada Visible_Work_Order yang memenuhi filter dan `q`, THEN THE WorkOrder_Manager SHALL menampilkan halaman 1 dengan daftar kosong dan total 0 tanpa pesan error.

### Requirement 6: Detail work order dan timeline

**User Story:** As a pengguna, I want melihat detail WO beserta riwayatnya, so that saya memahami kondisi dan progres laporan.

#### Acceptance Criteria

1. WHEN pengguna membuka `work-orders.show` untuk Visible_Work_Order, THE WorkOrder_Manager SHALL menampilkan field baris daftar ditambah `description`, `resolution_notes`, `started_at`, `completed_at`, `cancelled_at`, `requester {id, name}`, `location_path`, `asset_hold`, `asset_status`, `attachments`, dan `can`, dengan nilai `null` untuk kolom kosong, `location_path` berisi jalur lokasi Work_Order, dan `attachments` berisi seluruh Attachment milik Work_Order (array kosong bila tidak ada).
2. WHILE pengguna adalah Admin, THE WorkOrder_Manager SHALL menyertakan daftar `technicians` berisi seluruh Active_Technician pada `work-orders.show`, dan menyertakan `assignee_active` bernilai `true` atau `false` bila `assigned_to` terisi.
3. WHILE Work_Order berada dalam Asset_Hold, THE WorkOrder_Manager SHALL mengisi `asset_hold` dengan `{before, applied}` sesuai `asset_status_before` dan `asset_status_applied`, dan mengisi `asset_hold = null` pada keadaan lain.
4. WHEN pengguna membuka `work-orders.show`, THE WorkOrder_Manager SHALL memuat timeline sebagai deferred prop berisi paling banyak 100 Activity_Entry terbaru dengan `entity_type = work_order` dan `entity_id` Work_Order tersebut, terurut dari `created_at` terbaru ke terlama, dengan setiap entri memuat nama pelaku, `action`, `changes`, dan `created_at`, dan berupa array kosong bila tidak ada entri.
5. WHILE pengguna bukan Admin, THE WorkOrder_Manager SHALL mengecualikan Rejection_Entry dari timeline.
6. WHEN prop `work_order` atau `timeline` dimuat ulang lewat partial reload, THE WorkOrder_Manager SHALL membaca ulang Work_Order dan memeriksa ulang visibilitas, lalu membalas dengan status 404 tanpa data bila Work_Order bukan lagi Visible_Work_Order bagi pengguna atau sudah tidak ada.
7. THE WorkOrder_Manager SHALL menghitung setiap flag pada `work_order.can` (`update`, `assign`, `start`, `hold`, `resume`, `complete`, `cancel`, `change_asset_status`, `add_problem_photo`, `add_completion_photo`) di server dengan ability yang sama dengan handler tujuan dan `Expected_Status` sama dengan status Work_Order saat itu, sehingga flag bernilai `true` jika dan hanya jika request aksi tersebut dengan input prasyarat yang terisi akan diizinkan.
8. WHILE pengguna bukan Admin, THE WorkOrder_Manager SHALL menghilangkan `assignee_active` dan `technicians` dari props `work-orders.show`.
9. WHEN pengguna membuka `work-orders.show` atau memuat ulang prop `timeline`, THE WorkOrder_Manager SHALL membaca data tanpa menulis Activity_Entry dan tanpa mengubah baris `work_orders`, `assets`, maupun `work_order_attachments`.

### Requirement 7: State machine transisi status

**User Story:** As a Technician dan Admin, I want status WO hanya berpindah menurut aturan yang jelas, so that progres pekerjaan dapat dipercaya.

#### Acceptance Criteria

1. WHEN Assignee mengirim transisi `to = in_progress` untuk Work_Order berstatus `assigned`, THE Transition_Service SHALL mengubah status menjadi `in_progress` dan mengisi `started_at` dengan waktu server bila `started_at` masih kosong, atau mempertahankan `started_at` yang sudah terisi (T3).
2. WHEN Assignee mengirim transisi `to = on_hold` untuk Work_Order berstatus `in_progress`, THE Transition_Service SHALL mengubah status menjadi `on_hold` dan mencatat `note` pada Activity_Entry bila `note` diisi (T4).
3. WHEN Assignee mengirim transisi `to = in_progress` untuk Work_Order berstatus `on_hold`, THE Transition_Service SHALL mengubah status menjadi `in_progress` dan mempertahankan `started_at` tanpa perubahan (T5).
4. WHEN Assignee mengirim transisi `to = completed` untuk Work_Order berstatus `in_progress` dengan `resolution_notes` yang tidak kosong setelah spasi di awal dan akhir dihapus, THE Transition_Service SHALL mengubah status menjadi `completed`, mengisi `completed_at` dengan waktu server, mempertahankan `started_at`, dan menyimpan `resolution_notes` (T6).
5. WHEN Admin mengirim transisi `to = completed` untuk Work_Order berstatus `in_progress` atau `on_hold` dengan `resolution_notes` yang tidak kosong setelah spasi di awal dan akhir dihapus, THE Transition_Service SHALL mengubah status menjadi `completed`, mengisi `completed_at` dengan waktu server, mempertahankan `started_at`, dan menyimpan `resolution_notes`, tanpa mensyaratkan Admin sebagai Assignee (T7).
6. WHEN Requester yang merupakan Owner mengirim transisi `to = cancelled` untuk Work_Order berstatus `open`, THE Transition_Service SHALL mengubah status menjadi `cancelled` dan mengisi `cancelled_at` dengan waktu server (T8).
7. WHEN Admin mengirim transisi `to = cancelled` untuk Work_Order berstatus `open`, `assigned`, `in_progress`, atau `on_hold`, THE Transition_Service SHALL mengubah status menjadi `cancelled`, mengisi `cancelled_at` dengan waktu server, dan mencatat `note` pada Activity_Entry bila `note` diisi (T9).
8. WHEN Admin yang juga Owner sebuah Work_Order mengirim transisi `to = cancelled`, THE State_Machine SHALL menilai request tersebut hanya dengan aturan T9.
9. IF kombinasi status asal, status tujuan, role, dan relasi pelaku tidak termasuk aturan T3–T9, THEN THE State_Machine SHALL menolak transisi dengan Rejection_Reason `invalid_transition` (pasangan status asal dan tujuan tidak ada pada aturan untuk role mana pun), `role_not_allowed` (aturan ada tetapi role pelaku tidak tercantum), atau `not_assignee`/`not_requester` (role cocok tetapi pelaku bukan Assignee/Owner), dan THE Transition_Service SHALL tidak mengubah Work_Order.
10. IF transisi `to = completed` dikirim dengan `resolution_notes` kosong atau hanya berisi spasi, THEN THE State_Machine SHALL menolak transisi dengan Rejection_Reason `missing_resolution_notes` dan THE Transition_Service SHALL membalas status 422 dengan pesan "Catatan penyelesaian wajib diisi." pada field `resolution_notes`.
11. IF Workflow_Operation dikirim untuk Work_Order berstatus Terminal_Status, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `terminal_status` dan THE System SHALL membalas status 422 dengan pesan "Work order sudah selesai atau dibatalkan." pada field `status`.
12. IF sebuah request transisi yang lolos validasi input melanggar lebih dari satu aturan State_Machine, THEN THE State_Machine SHALL mengembalikan tepat satu Rejection_Reason, yaitu yang pertama gagal menurut urutan: `terminal_status`, `stale_status`, `invalid_transition`, `role_not_allowed`, `not_assignee` atau `not_requester`, lalu `missing_resolution_notes`.
13. IF State_Machine menolak dengan Forbidden_Reason, THEN THE Transition_Service SHALL membalas status 403 dengan pesan "Anda tidak berhak mengubah status work order ini." (`role_not_allowed`), "Work order ini tidak ditugaskan kepada Anda." (`not_assignee`), atau "Hanya pelapor yang dapat membatalkan laporan ini." (`not_requester`).
14. IF State_Machine menolak dengan `invalid_transition`, THEN THE Transition_Service SHALL membalas status 422 dengan pesan "Perubahan status ini tidak diizinkan." pada field `status`.
15. IF field `to` kosong atau bukan salah satu dari `in_progress`, `on_hold`, `completed`, `cancelled`, `expected_status` kosong atau bukan status yang valid, `resolution_notes` lebih dari 5000 karakter, atau `note` lebih dari 1000 karakter, THEN THE Transition_Service SHALL menolak input dengan error validasi pada field yang bersangkutan sebelum aturan State_Machine dievaluasi, tidak mengubah data, dan tidak menulis Activity_Entry.
16. WHEN transisi berhasil, THE Transition_Service SHALL mengarahkan ke `work-orders.show` dengan Toast sukses berbahasa Indonesia sesuai status tujuan (misalnya "Work order diselesaikan." untuk `completed`).
17. THE System SHALL memakai State_Machine yang sama untuk otorisasi handler, flag `work_order.can`, otorisasi channel, dan pemeriksaan ulang di dalam transaksi, sehingga untuk input yang sama keputusannya sama.
18. WHEN transisi berhasil, THE Transition_Service SHALL menulis perubahan status Work_Order, kolom waktu terkait, `resolution_notes`, dan tepat satu Activity_Entry `status_changed` dalam satu transaksi.

### Requirement 8: Konkurensi dan status basi

**User Story:** As a pengguna, I want perubahan saya ditolak bila status WO sudah berubah oleh orang lain, so that saya tidak menimpa keputusan orang lain tanpa sadar.

#### Acceptance Criteria

1. THE System SHALL mewajibkan field `expected_status` pada setiap request Workflow_Operation yang diterima Transition_Service, Assignment_Service, dan Asset_Status_Service.
2. IF field `expected_status` pada request Workflow_Operation kosong atau bukan salah satu dari `open`, `assigned`, `in_progress`, `on_hold`, `completed`, `cancelled`, THEN THE System SHALL menolak input dengan error validasi pada field `expected_status`, tanpa mengubah data dan tanpa menulis Activity_Entry maupun Rejection_Entry.
3. IF Expected_Status berbeda dari status Work_Order yang dibaca dari baris terkunci di dalam transaksi, atau pada tahap policy berbeda dari status tersimpan saat itu, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `stale_status` dan THE System SHALL membalas status 422 dengan pesan "Status work order sudah berubah. Muat ulang halaman." pada field `status`, tanpa mengubah `work_orders` dan `assets`.
4. WHEN Workflow_Operation lolos pemeriksaan policy, THE System SHALL mengunci baris Work_Order di dalam transaksi, membaca ulang status dari baris terkunci, dan memeriksa ulang seluruh aturan State_Machine sebelum menulis perubahan, lalu me-rollback transaksi perubahan bila pemeriksaan ulang gagal.
5. WHEN dua Workflow_Operation pada Work_Order yang sama dikirim bersamaan dengan Expected_Status yang sama dan masing-masing mengubah status, THE System SHALL membiarkan tepat satu operasi berhasil dan menolak operasi lainnya dengan `stale_status` atau alasan lain yang lebih awal menurut urutan State_Machine.
6. WHEN sebuah transaksi mengunci baris Work_Order dan baris aset, THE System SHALL mengunci baris Work_Order lebih dulu lalu baris aset.
7. WHEN WorkOrder_UI menerima error `status` karena `stale_status`, THE WorkOrder_UI SHALL menampilkan pesan "Status work order sudah berubah. Halaman dimuat ulang." dan memuat ulang prop `work_order` dan `timeline` lewat partial reload.
8. WHEN dua Workflow_Operation pada Work_Order yang sama dikirim bersamaan dan sedikitnya satu tidak mengubah status (reassign T2 atau `asset_status`), THE System SHALL memprosesnya berurutan di bawah kunci baris Work_Order sehingga operasi kedua dinilai terhadap hasil operasi pertama yang sudah di-commit.

### Requirement 9: Penolakan transisi dan pencatatan rejected_transition

**User Story:** As a Admin, I want setiap percobaan perubahan yang ditolak tercatat, so that saya dapat menelusuri percobaan yang tidak sah atau keliru.

#### Acceptance Criteria

1. WHEN Workflow_Operation pada Visible_Work_Order yang lolos validasi struktur input ditolak oleh State_Machine, baik pada tahap policy maupun di bawah kunci baris, THE Activity_Logger SHALL menulis tepat satu Rejection_Entry per request dengan `entity_id` Work_Order, `user_id` pengguna terautentikasi, dan `created_at` waktu penulisan, sehingga N request yang ditolak menghasilkan tepat N Rejection_Entry.
2. THE Activity_Logger SHALL mengisi `changes` Rejection_Entry dengan `operation {old: null, new: transition|assign|asset_status}`, `status {old: status Work_Order yang tersimpan, new: status tujuan}`, dan `reason {old: null, new: Rejection_Reason}`, ditambah `assigned_to {old, new}` untuk operasi `assign`.
3. WHEN Workflow_Operation ditolak oleh State_Machine, THE System SHALL mempertahankan seluruh kolom baris `work_orders`, `assets`, `work_order_attachments`, dan `work_order_counters` identik dengan nilai sebelum request.
4. THE Activity_Logger SHALL menulis Rejection_Entry di luar transaksi perubahan yang di-rollback, sehingga Rejection_Entry tetap tersimpan dan tidak ada Activity_Entry lain dari request tersebut.
5. WHEN Workflow_Operation ditolak oleh State_Machine, THE Broadcaster SHALL tidak menyiarkan Work_Order_Event apa pun.
6. IF Workflow_Operation dikirim oleh Guest, untuk Work_Order yang tidak ada atau bukan Visible_Work_Order (404), atau gagal validasi struktur input (422), THEN THE Activity_Logger SHALL tidak menulis Activity_Entry apa pun.
7. WHEN penolakan ditemukan di bawah kunci baris setelah policy mengizinkan, THE Activity_Logger SHALL menulis Rejection_Entry tepat satu kali tanpa entri ganda dari tahap handler.
8. IF penulisan Rejection_Entry gagal, THEN THE System SHALL membalas dengan status 500, mempertahankan Work_Order dan aset tanpa perubahan, dan tidak menyiarkan Work_Order_Event.
9. THE Activity_Logger SHALL menulis Rejection_Entry hanya untuk Workflow_Operation, sehingga penolakan pembuatan WO, perubahan prioritas/tenggat, dan lampiran tidak menghasilkan Rejection_Entry.
10. WHEN satu request Workflow_Operation ditolak oleh State_Machine, THE System SHALL membalas dengan status dan pesan yang sama untuk Rejection_Reason tersebut, baik penolakan diputuskan pada tahap policy maupun di bawah kunci baris.

### Requirement 10: Penugasan dan reassign teknisi

**User Story:** As a Admin, I want menugaskan dan mengganti teknisi pada WO, so that setiap WO dikerjakan oleh orang yang tepat.

#### Acceptance Criteria

1. WHEN Admin mengirim penugasan Active_Technician dengan Expected_Status `open` untuk Work_Order berstatus `open`, THE Assignment_Service SHALL mengisi `assigned_to` dengan ID teknisi tersebut, mengubah status menjadi `assigned`, dan mencatat tepat satu Activity_Entry `assigned` dengan `changes` `assigned_to {null → id}` dan `status {open → assigned}` (T1).
2. WHEN Admin mengirim penugasan Active_Technician yang berbeda dari Assignee saat ini untuk Work_Order berstatus `assigned`, `in_progress`, atau `on_hold`, THE Assignment_Service SHALL mengganti `assigned_to`, mempertahankan status dan `started_at` tanpa perubahan, dan mencatat tepat satu Activity_Entry `assigned` dengan `changes` hanya `assigned_to {old → new}` (T2).
3. IF teknisi target tidak ada, tidak ber-role `technician`, atau memiliki `is_active = false`, THEN THE State_Machine SHALL menolak penugasan dengan Rejection_Reason `technician_invalid` dan THE Assignment_Service SHALL membalas status 422 dengan pesan "Pilih teknisi aktif." pada field `assigned_to`.
4. IF teknisi target sama dengan Assignee saat ini, THEN THE State_Machine SHALL menolak penugasan dengan Rejection_Reason `same_technician` dan THE Assignment_Service SHALL membalas status 422 dengan pesan "Work order sudah ditugaskan ke teknisi ini." pada field `assigned_to`.
5. IF Technician atau Requester mengirim penugasan untuk Visible_Work_Order, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `role_not_allowed` dan THE Assignment_Service SHALL membalas status 403 tanpa mengubah Work_Order.
6. IF field `assigned_to` kosong atau bukan bilangan bulat, atau `expected_status` kosong atau tidak valid, THEN THE Assignment_Service SHALL menolak input dengan status 422 dan error validasi pada field yang bersangkutan, tanpa mengubah data dan tanpa menulis Activity_Entry maupun Rejection_Entry.
7. WHEN penugasan berhasil, THE Assignment_Service SHALL mengarahkan ke `work-orders.show` dengan Toast sukses berbahasa Indonesia.
8. WHILE Assignee sebuah Work_Order memiliki `is_active = false`, THE WorkOrder_Manager SHALL mengirim `assignee_active = false` kepada Admin dan THE WorkOrder_UI SHALL menampilkan badge "Nonaktif" di samping nama teknisi.
9. IF sebuah request penugasan melanggar lebih dari satu aturan State_Machine, THEN THE State_Machine SHALL mengembalikan tepat satu Rejection_Reason menurut urutan pemeriksaan tetap di `models.CheckAssignment`, sehingga input yang sama selalu menghasilkan Rejection_Reason yang sama.
10. IF penulisan Activity_Entry `assigned` gagal, THEN THE Assignment_Service SHALL membatalkan seluruh perubahan dalam transaksi yang sama, membalas status 500, dan mempertahankan `assigned_to` serta `status` tanpa perubahan.

### Requirement 11: Perubahan prioritas dan tenggat oleh Admin

**User Story:** As a Admin, I want mengatur prioritas dan tenggat WO, so that pekerjaan penting ditangani lebih dulu.

#### Acceptance Criteria

1. WHEN Admin mengirim Planning_Form yang valid (`priority`, `due_date`, `expected_status`) untuk Active_Work_Order dan sedikitnya satu nilai `priority` atau `due_date` berubah, THE WorkOrder_Manager SHALL menyimpan perubahan dan tepat satu Activity_Entry `updated` yang hanya memuat field yang berubah dalam satu transaksi, lalu menampilkan Toast sukses berbahasa Indonesia.
2. IF Planning_Form tidak mengubah nilai `priority` maupun `due_date`, THEN THE WorkOrder_Manager SHALL menyimpan tanpa menulis Activity_Entry.
3. IF Technician atau Requester mengirim `PUT` atau `PATCH /work-orders/{work_order}` untuk Visible_Work_Order, THEN THE Policy_Engine SHALL menolak dengan status 403 dan THE WorkOrder_Manager SHALL tidak mengubah Work_Order maupun menulis Activity_Entry.
4. IF Admin mengirim Planning_Form untuk Work_Order berstatus Terminal_Status, THEN THE Policy_Engine SHALL menolak dengan status 403 dan pesan "Work order sudah selesai atau dibatalkan.", dan THE WorkOrder_Manager SHALL tidak mengubah Work_Order maupun menulis Activity_Entry.
5. IF `priority` kosong atau bukan salah satu dari `low`, `medium`, `high`, `urgent`, atau `due_date` diisi dengan nilai yang bukan tanggal valid berformat `YYYY-MM-DD`, THEN THE WorkOrder_Manager SHALL menolak input dengan error validasi pada setiap field yang gagal dan tidak mengubah Work_Order.
6. IF `due_date` pada Planning_Form lebih awal daripada tanggal hari ini menurut WIB dan tidak sama persis dengan `due_date` yang tersimpan pada Work_Order, THEN THE WorkOrder_Manager SHALL menolak input dengan pesan "Tenggat tidak boleh di masa lalu." pada field `due_date` dan tidak mengubah Work_Order, dengan `due_date` tersimpan dibaca dari baris Work_Order yang terkunci saat penyimpanan dan bukan dari snapshot halaman. `due_date` lampau yang sama persis dengan `due_date` tersimpan SHALL diterima, sehingga Admin dapat mengubah `priority` pada Work_Order yang terlambat tanpa mengubah tenggat (aturan ini hanya berlaku pada Planning_Form; kriteria 3.19 untuk pembuatan tidak berubah).
7. WHEN perubahan `priority` dari atau ke `urgent` tersimpan, THE WorkOrder_Manager SHALL mengirim flag `work_order.can.change_asset_status` pada respons `work-orders.show` berikutnya, termasuk partial reload, yang dihitung dari `priority` baru.
8. WHEN Admin mengirim Planning_Form dengan `due_date` kosong untuk Work_Order yang memiliki `due_date`, THE WorkOrder_Manager SHALL mengosongkan `due_date` dan mencatat perubahan `due_date {old: tanggal lama, new: null}` pada Activity_Entry `updated`.
9. WHEN WorkOrder_UI mengirim Planning_Form, THE WorkOrder_UI SHALL menyertakan `expected_status` sama dengan `work_order.status` yang sedang ditampilkan.

### Requirement 12: Aksi terkonfirmasi status aset

**User Story:** As a Technician yang ditugaskan atau Admin, I want menandai aset sebagai dalam perawatan atau rusak saat WO darurat dikerjakan, so that status aset mencerminkan kondisi lapangan.

#### Acceptance Criteria

1. WHEN Assignee atau Admin mengirim `POST /work-orders/{work_order}/asset-status` dengan `asset_status` bernilai `maintenance` atau `down` dan Expected_Status sama dengan status Work_Order, untuk Emergency_Work_Order berstatus `in_progress` yang memiliki aset berstatus selain `retired`, tidak berada dalam Asset_Hold, dan nilai pilihan berbeda dari status aset saat itu, THE Asset_Status_Service SHALL menyimpan `asset_status_before` sama dengan status aset saat itu, menyimpan `asset_status_applied` sama dengan nilai pilihan, dan mengubah status aset menjadi nilai pilihan dalam satu transaksi tanpa mengubah status Work_Order (A1).
2. WHEN aksi A1 berhasil, THE Asset_Status_Service SHALL mengarahkan ke `work-orders.show` dengan Toast sukses "Status aset diubah menjadi {label status}.", dengan label "Dalam perawatan" untuk `maintenance` dan "Rusak" untuk `down`.
3. IF Work_Order bukan Emergency_Work_Order, tidak berstatus `in_progress`, tidak memiliki aset, asetnya berstatus `retired`, atau sudah berada dalam Asset_Hold, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `asset_not_eligible` dan THE Asset_Status_Service SHALL membalas status 422 dengan pesan "Status aset hanya dapat diubah untuk WO perbaikan darurat yang sedang dikerjakan." pada field `asset_status`.
4. IF nilai pilihan sama dengan status aset saat itu, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `asset_status_unchanged` dan THE Asset_Status_Service SHALL membalas status 422 dengan pesan "Aset sudah berstatus tersebut." pada field `asset_status`.
5. IF Active_Work_Order lain sedang berada dalam Asset_Hold pada aset yang sama, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `asset_held_by_other` dan THE Asset_Status_Service SHALL membalas status 422 dengan pesan "Status aset sedang ditahan oleh work order lain." pada field `asset_status`.
6. IF Requester mengirim aksi A1 untuk Visible_Work_Order miliknya, THEN THE State_Machine SHALL menolak dengan Rejection_Reason `role_not_allowed` dan THE Asset_Status_Service SHALL membalas status 403 tanpa mengubah Work_Order maupun aset.
7. IF field `asset_status` kosong atau bukan `maintenance` atau `down`, atau `expected_status` kosong atau tidak valid, THEN THE Asset_Status_Service SHALL menolak input dengan error validasi pada field yang bersangkutan, tidak mengubah data, dan tidak menulis Activity_Entry.
8. THE Asset_Status_Service SHALL memeriksa keberadaan Asset_Hold pada Work_Order lain setelah baris aset dikunci, sehingga setiap aset paling banyak dipegang oleh satu Active_Work_Order dalam Asset_Hold, termasuk saat dua aksi A1 pada aset yang sama berjalan bersamaan.
9. THE System SHALL mengubah status aset dari modul work order hanya melalui aksi A1 atau pengembalian dengan konfirmasi `restore_asset`, sehingga transisi T3, T4, dan T5 tidak mengubah status aset.
10. WHILE `work_order.can.change_asset_status` bernilai `true`, WHEN pengguna menekan tombol "Ubah status aset", THE WorkOrder_UI SHALL menampilkan dialog konfirmasi dengan pilihan "Dalam perawatan" dan "Rusak", dan mengirim request hanya setelah pengguna mengonfirmasi.
11. WHEN aksi A1 berhasil, THE Activity_Logger SHALL menulis dalam transaksi yang sama tepat satu Activity_Entry `asset_status_changed` dengan `entity_type = work_order` dan tepat satu Activity_Entry `updated` dengan `entity_type = asset`, keduanya dengan `user_id` pelaku.
12. IF sebuah request A1 melanggar lebih dari satu aturan State_Machine, THEN THE State_Machine SHALL mengembalikan tepat satu Rejection_Reason menurut urutan pemeriksaan tetap di `models.CheckAssetStatus`, sehingga input yang sama selalu menghasilkan Rejection_Reason yang sama.
13. IF penyimpanan data atau penulisan Activity_Entry pada aksi A1 gagal, THEN THE System SHALL membatalkan seluruh transaksi dan mempertahankan Work_Order, status aset, dan `activity_logs` seperti sebelum request.

### Requirement 13: Pengembalian status aset saat WO selesai atau batal

**User Story:** As a Technician atau Admin, I want status aset dikembalikan setelah pekerjaan darurat selesai, so that aset tidak tertinggal berstatus rusak.

#### Acceptance Criteria

1. WHEN Work_Order dalam Asset_Hold berhasil berpindah ke `completed` atau `cancelled` dengan `restore_asset` bernilai `true` atau tidak dikirim, dan status aset yang dibaca setelah baris aset dikunci sama dengan `asset_status_applied`, THE Asset_Status_Service SHALL mengubah status aset menjadi `asset_status_before` dan mencatat `asset_status {old: applied, new: before}` pada Activity_Entry `status_changed` (R1).
2. IF `restore_asset` bernilai `false` pada transisi Work_Order dalam Asset_Hold ke `completed` atau `cancelled`, THEN THE Asset_Status_Service SHALL mempertahankan status aset tanpa perubahan dan mencatat `asset_restore {old: null, new: skipped_by_user}` pada Activity_Entry `status_changed`.
3. IF `restore_asset` tidak bernilai `false` dan status aset saat transisi berbeda dari `asset_status_applied`, THEN THE Asset_Status_Service SHALL mempertahankan status aset tanpa perubahan, tetap menjalankan transisi, dan mencatat `asset_restore {old: null, new: skipped_changed_elsewhere}` pada Activity_Entry `status_changed`.
4. WHEN Work_Order dalam Asset_Hold berpindah ke `completed` atau `cancelled`, THE Asset_Status_Service SHALL mengosongkan `asset_status_before` dan `asset_status_applied` pada setiap kasus kriteria 1 sampai 3.
5. THE Asset_Status_Service SHALL mengunci baris aset sebelum membandingkan status aset, dan menulis perubahan status Work_Order, pengembalian status aset, pengosongan Asset_Hold, dan Activity_Entry terkait dalam satu transaksi.
6. IF pengembalian status aset atau penulisan Activity_Entry terkait gagal, THEN THE System SHALL membatalkan seluruh transaksi, sehingga status Work_Order, status aset, dan `activity_logs` tetap seperti sebelum request.
7. WHILE Work_Order berada dalam Asset_Hold, WHEN pengguna membuka Status_Dialog "Selesaikan" atau "Batalkan", THE WorkOrder_UI SHALL menampilkan teks "Status aset akan dikembalikan dari {label applied} ke {label before}" beserta checkbox `restore_asset` yang tercentang secara bawaan, dan mengirim nilai checkbox tersebut bersama request transisi.
8. IF Work_Order tidak berada dalam Asset_Hold, THEN THE Asset_Status_Service SHALL mengabaikan `restore_asset` tanpa mencatat `asset_status` maupun `asset_restore`, dan THE WorkOrder_UI SHALL tidak menampilkan teks maupun checkbox pengembalian.
9. IF transisi untuk Work_Order dalam Asset_Hold ditolak atau gagal validasi, THEN THE Asset_Status_Service SHALL mempertahankan status aset, `asset_status_before`, dan `asset_status_applied` tanpa perubahan.

### Requirement 14: Lampiran foto work order

**User Story:** As a pelapor dan teknisi, I want melampirkan foto masalah dan bukti selesai, so that kondisi lapangan terdokumentasi.

#### Acceptance Criteria

1. WHEN form pembuatan WO menyertakan 1 sampai 5 Allowed_Photo, THE Attachment_Service SHALL menyimpan setiap foto sebagai Attachment ber-Attachment_Kind `problem` dengan `uploaded_by` sama dengan ID pelaku, dalam transaksi yang sama dengan pembuatan Work_Order, sedangkan form tanpa foto SHALL menghasilkan Work_Order tanpa Attachment.
2. IF berkas foto bukan Allowed_Photo, THEN THE Attachment_Service SHALL menolak input dengan error validasi pada field `photos.N` (N = indeks berkas), tidak menyimpan berkas apa pun dari request tersebut, dan pada `POST /work-orders` tidak membuat Work_Order maupun Activity_Entry.
3. IF satu request berisi lebih dari 5 foto, THEN THE Attachment_Service SHALL menolak input dengan pesan "Maksimal 5 foto per jenis." pada field `photos` dan tidak menyimpan berkas apa pun.
4. IF jumlah Attachment tersimpan pada pasangan Work_Order dan Attachment_Kind ditambah jumlah foto pada request akan melebihi 5, termasuk saat dua unggahan berjalan bersamaan, THEN THE Attachment_Service SHALL menolak seluruh request dengan pesan "Maksimal 5 foto per jenis." pada field `photos`, memeriksa batas tersebut di bawah kunci baris Work_Order, dan menghapus berkas baru dari request tersebut.
5. WHEN pengguna yang berhak mengirim lampiran valid ke `POST /work-orders/{work_order}/attachments`, THE Attachment_Service SHALL menyimpan berkas di disk privat `local` pada direktori `work-orders/{id}` dengan nama acak yang dibuat server, menyimpan baris berisi `kind`, `original_name` (dipotong ke 255 karakter), `mime`, `size_bytes`, dan `uploaded_by`, dan mencatat satu Activity_Entry `attachment_added` per berkas tersimpan (n berkas menghasilkan n Activity_Entry) dengan `changes` `attachment {old: null, new: {id, kind}}` sesuai tabel "Format activity_logs untuk WO" pada `design.md`.
6. THE Policy_Engine SHALL mengizinkan penambahan Attachment `problem` hanya oleh Admin pada Active_Work_Order atau oleh Owner ber-role Requester pada Work_Order berstatus `open` atau `assigned`.
7. THE Policy_Engine SHALL mengizinkan penambahan Attachment `completion` hanya oleh Admin pada Active_Work_Order atau oleh Assignee pada Work_Order berstatus `in_progress`.
8. IF pengguna yang dapat melihat Work_Order tetapi tidak memenuhi kriteria 6 atau 7 mengirim lampiran, termasuk pada Work_Order berstatus Terminal_Status, THEN THE Policy_Engine SHALL menolak dengan status 403 dan THE Attachment_Service SHALL tidak menyimpan berkas, baris, maupun Activity_Entry.
9. THE Policy_Engine SHALL mengizinkan penghapusan Attachment hanya oleh Admin pada Active_Work_Order, oleh Assignee untuk Attachment yang ia unggah pada Active_Work_Order, atau oleh Owner ber-role Requester untuk Attachment yang ia unggah pada Work_Order berstatus `open`.
10. IF pengguna yang dapat melihat Work_Order tetapi tidak memenuhi kriteria 9 menghapus Attachment, THEN THE Policy_Engine SHALL menolak dengan status 403 dan pesan "Anda tidak dapat menghapus foto ini.", dan THE Attachment_Service SHALL mempertahankan baris dan berkas.
11. WHEN penghapusan Attachment berhasil, THE Attachment_Service SHALL menghapus baris dan mencatat Activity_Entry `attachment_removed` dalam satu transaksi, lalu menghapus berkas dari disk setelah commit dan menampilkan Toast sukses "Foto dihapus."
12. IF penghapusan berkas dari disk gagal setelah commit, THEN THE Attachment_Service SHALL tetap membalas sukses dan mencatat peringatan di log aplikasi server.
13. WHEN pengguna yang dapat melihat Work_Order membuka `work-orders.attachments.show` untuk Attachment milik Work_Order tersebut, THE Attachment_Service SHALL mengirim berkas dari disk privat dengan status 200 dan tipe konten gambar yang sesuai.
14. IF Attachment pada URL bukan milik Work_Order pada URL, tidak ada, berkasnya hilang dari disk, atau Work_Order bukan Visible_Work_Order bagi pengguna, THEN THE Attachment_Service SHALL membalas dengan status 404 tanpa mengirim berkas.
15. IF unggahan tidak berakhir sebagai baris Attachment yang ter-commit (validasi gagal, policy menolak, batas terlampaui, atau action gagal), THEN THE Attachment_Service SHALL menghapus setiap berkas yang sudah disimpan oleh request tersebut.
16. THE Attachment_Service SHALL menjaga bahwa setiap baris `work_order_attachments` memiliki berkas di disk `local` pada `path`-nya.
17. IF ukuran form melebihi 16 MiB pada `POST /work-orders`, melebihi 12 MiB pada `POST /work-orders/{work_order}/attachments`, atau berisi lebih dari 20 berkas, THEN THE System SHALL membalas dengan status 413 sebelum handler berjalan, dan THE WorkOrder_UI SHALL menampilkan pesan "Ukuran unggahan terlalu besar."
18. IF request ke `POST /work-orders/{work_order}/attachments` tidak berisi berkas pada field `photos`, THEN THE Attachment_Service SHALL menolak input dengan error validasi pada field `photos` tanpa menyimpan baris maupun Activity_Entry.
19. IF field `kind` pada `POST /work-orders/{work_order}/attachments` kosong atau bukan Attachment_Kind, THEN THE Attachment_Service SHALL menolak input dengan error validasi pada field `kind` tanpa menyimpan berkas, baris, maupun Activity_Entry.

### Requirement 15: Audit trail work order

**User Story:** As a Admin, I want setiap perubahan WO tercatat lengkap, so that saya dapat menelusuri siapa mengubah apa dan kapan.

#### Acceptance Criteria

1. WHEN operasi tulis WO berhasil (pembuatan, perubahan prioritas/tenggat, penugasan, transisi, aksi status aset, penambahan lampiran, atau penghapusan lampiran), THE Activity_Logger SHALL menulis tepat satu Activity_Entry per operasi, kecuali penambahan lampiran yang menulis tepat satu Activity_Entry per berkas dan penghapusan lampiran yang menulis tepat satu Activity_Entry per Attachment, dengan `entity_type = work_order`, `entity_id` Work_Order tersebut, `user_id` pengguna terautentikasi, `created_at` waktu penulisan, dan `action` masing-masing `created`, `updated`, `assigned`, `status_changed`, `asset_status_changed`, `attachment_added`, atau `attachment_removed`.
2. WHEN Activity_Entry `created` untuk Work_Order ditulis, THE Activity_Logger SHALL mengisi `changes` dengan seluruh Work_Order_Audit_Fields bernilai `old = null` dan `new` sama dengan nilai tersimpan, ditambah `attachments {old: 0, new: n}` bila Work_Order dibuat dengan n ≥ 1 foto.
3. WHEN Activity_Entry `updated` untuk Work_Order ditulis, THE Activity_Logger SHALL mengisi `changes` hanya dengan Work_Order_Audit_Fields yang nilainya berbeda.
4. WHEN Activity_Entry `status_changed` ditulis, THE Activity_Logger SHALL mengisi `changes` dengan `status {old, new}` dan, bila berlaku, `note`, `resolution_notes {old: null, new: teks}`, `asset_status`, atau `asset_restore`.
5. WHEN Activity_Entry `asset_status_changed` ditulis, THE Activity_Logger SHALL mengisi `changes` dengan `asset_status {old, new}` dan `asset_id {old: null, new: id aset}`.
6. WHEN Activity_Entry `attachment_added` atau `attachment_removed` ditulis, THE Activity_Logger SHALL mengisi `changes` setiap entri dengan satu Attachment, yaitu `attachment {old: null, new: {id, kind}}` untuk penambahan atau `attachment {old: {id, kind}, new: null}` untuk penghapusan, sesuai tabel "Format activity_logs untuk WO" pada `design.md`.
7. WHEN operasi WO juga mengubah status aset (aksi A1 atau pengembalian R1), THE Activity_Logger SHALL menulis tepat satu Activity_Entry `updated` tambahan dengan `entity_type = asset` dan `user_id` yang sama, sehingga perubahan tersebut tampil di riwayat `Assets/Show`.
8. THE System SHALL menulis perubahan data WO, perubahan status aset, dan seluruh Activity_Entry terkait dalam satu transaksi database.
9. IF penulisan data atau Activity_Entry gagal karena error selain penolakan State_Machine, THEN THE System SHALL membatalkan seluruh transaksi, membalas dengan status 500, tidak menyimpan perubahan data maupun Activity_Entry apa pun, dan tidak menyiarkan Work_Order_Event.
10. THE Activity_Logger SHALL menyimpan `due_date` dalam `changes` dengan format `YYYY-MM-DD` atau `null`, dan mengecualikan `description` dari `changes`.
11. THE System SHALL mempertahankan invarian audit Sprint 1, sehingga setiap mutasi `user`, `location`, atau `asset` yang berhasil tetap menghasilkan tepat satu Activity_Entry dan test audit Sprint 1 tetap lulus tanpa perubahan.
12. IF request perubahan prioritas/tenggat tidak mengubah Work_Order_Audit_Fields, THEN THE Activity_Logger SHALL tidak menulis Activity_Entry `updated`.
13. IF pembuatan WO, perubahan prioritas/tenggat, atau lampiran gagal validasi (422), ditolak policy (403), atau menargetkan Work_Order yang bukan Visible_Work_Order (404), THEN THE Activity_Logger SHALL tidak menulis Activity_Entry apa pun.

### Requirement 16: Telemetri work order

**User Story:** As a operator, I want aksi alur kerja WO terekam sebagai span, so that saya dapat menelusuri penolakan dan error tanpa membocorkan data pribadi.

#### Acceptance Criteria

1. WHEN Transition_Service menjalankan transisi, THE System SHALL membuka tepat satu span `workorder.transition` per request dengan atribut `work_order.id` dan `work_order.to`, dan menutup span tersebut setelah aksi selesai, baik berhasil, ditolak, maupun gagal.
2. WHEN Assignment_Service atau Asset_Status_Service menjalankan aksinya, THE System SHALL membuka tepat satu span per request dengan nama berawalan `workorder.` dan atribut `work_order.id`, dan menutup span tersebut setelah aksi selesai.
3. WHEN Workflow_Operation ditolak oleh State_Machine, THE System SHALL menambahkan atribut `work_order.outcome = rejected` dan `work_order.reason` berisi Rejection_Reason pada span aksi tersebut.
4. IF aksi Workflow_Operation gagal karena error database, THEN THE System SHALL menambahkan atribut `work_order.outcome = error` pada span aksi tersebut dan mencatat error di log aplikasi.
5. THE System SHALL membuat span aksi WO sebagai turunan span `cmms.request` dari request yang sama.
6. THE System SHALL mengecualikan `title`, `description`, `resolution_notes`, `note`, nama, dan email pengguna dari seluruh atribut span aksi WO.

### Requirement 17: Event broadcast work order

**User Story:** As a pengguna, I want perubahan WO diberitahukan ke browser yang berhak, so that saya melihat status terbaru tanpa memuat ulang halaman.

#### Acceptance Criteria

1. WHEN pembuatan Work_Order berhasil dan transaksinya commit, THE Broadcaster SHALL menyiarkan tepat satu `WorkOrderCreated` ke Admin_Channel dan User_Channel milik Owner.
2. WHEN penugasan atau reassign berhasil dan transaksinya commit, THE Broadcaster SHALL menyiarkan tepat satu `WorkOrderAssigned` ke Admin_Channel, Work_Order_Channel, User_Channel milik Owner, User_Channel milik Assignee baru, dan User_Channel milik Assignee sebelumnya bila ada.
3. WHEN transisi status berhasil dan transaksinya commit, THE Broadcaster SHALL menyiarkan tepat satu `WorkOrderStatusUpdated` ke Admin_Channel, Work_Order_Channel, User_Channel milik Owner, dan User_Channel milik Assignee bila ada, dengan `from` berisi status sebelum transisi dan `status` berisi status sesudah transisi.
4. WHEN perubahan prioritas/tenggat, penambahan atau penghapusan lampiran, atau aksi status aset berhasil dan transaksinya commit, THE Broadcaster SHALL menyiarkan tepat satu `WorkOrderUpdated` per operasi ke Admin_Channel, Work_Order_Channel, User_Channel milik Owner, dan User_Channel milik Assignee bila ada.
5. THE Broadcaster SHALL mengirim Work_Order_Event hanya setelah transaksi database terluar commit.
6. IF transaksi di-rollback, operasi ditolak, atau request gagal validasi, THEN THE Broadcaster SHALL tidak menyiarkan Work_Order_Event apa pun untuk operasi tersebut.
7. THE Broadcaster SHALL mengirim payload Work_Order_Event yang hanya berisi kunci `work_order_id`, `ticket_number`, dan `status`, ditambah `from` untuk `WorkOrderStatusUpdated`.
8. THE Broadcaster SHALL mengirim Work_Order_Event melalui queue, sehingga request pelaku tetap sukses dan data tetap tersimpan walau koneksi ke Reverb gagal.
9. THE Broadcaster SHALL memakai nama tipe event (`WorkOrderCreated`, `WorkOrderAssigned`, `WorkOrderStatusUpdated`, `WorkOrderUpdated`) sebagai nama event broadcast.
10. WHEN request pelaku membawa socket ID, THE Broadcaster SHALL mengecualikan hanya koneksi socket tersebut dari penerima Work_Order_Event.
11. IF job broadcast gagal karena Reverb tidak dapat dihubungi, THEN THE Broadcaster SHALL menyerahkan percobaan ulang job tersebut kepada worker queue tanpa mengubah `work_orders` maupun `activity_logs` yang sudah tersimpan.

### Requirement 18: Channel privat dan otorisasinya

**User Story:** As a pemilik sistem, I want hanya pengguna yang berhak dapat berlangganan channel WO, so that pembaruan WO tidak bocor ke pengguna lain.

#### Acceptance Criteria

1. THE Channel_Authorizer SHALL mendefinisikan tepat tiga pola channel privat `work-orders`, `users.{user}.work-orders`, dan `work-orders.{work_order}`, dan tidak lagi mendefinisikan `example-channel`.
2. WHEN pengguna terautentikasi meminta otorisasi Admin_Channel, THE Channel_Authorizer SHALL mengizinkan jika dan hanya jika pengguna adalah Admin, dan menolak pengguna lain dengan status 403.
3. WHEN pengguna terautentikasi meminta otorisasi User_Channel, THE Channel_Authorizer SHALL mengizinkan jika dan hanya jika `{id}` pada channel sama dengan ID pengguna, dan menolak permintaan lain dengan status 403, termasuk permintaan dari Admin untuk `{id}` milik pengguna lain.
4. WHEN pengguna terautentikasi meminta otorisasi Work_Order_Channel, THE Channel_Authorizer SHALL mengizinkan jika dan hanya jika Work_Order tersebut adalah Visible_Work_Order bagi pengguna saat permintaan diproses, dan menolak permintaan lain dengan status 403.
5. IF Guest meminta `POST /broadcasting/auth`, termasuk dengan sesi milik akun nonaktif, THEN THE Channel_Authorizer SHALL menolak dengan status 403.
6. IF channel yang diminta merujuk ke Work_Order yang tidak ada atau berisi segmen ID non-numerik, THEN THE Channel_Authorizer SHALL menolak dengan status 403 tanpa membedakan respons antara Work_Order yang tidak ada dan Work_Order yang tidak terlihat.
7. THE Channel_Authorizer SHALL memutuskan otorisasi setiap channel dengan memanggil ability di `policies/`, sehingga hasilnya sama dengan keputusan Policy_Engine.
8. THE Broadcaster SHALL menyiarkan Work_Order_Event hanya ke Admin_Channel, Work_Order_Channel milik Work_Order yang bersangkutan, atau User_Channel milik Owner, Assignee, atau Assignee sebelumnya.
9. IF channel yang diminta tidak cocok dengan ketiga pola pada kriteria 1, THEN THE Channel_Authorizer SHALL menolak dengan status 403.
10. WHEN Assignee sebuah Work_Order diganti, THE Channel_Authorizer SHALL menolak permintaan otorisasi Work_Order_Channel berikutnya dari Assignee sebelumnya dengan status 403, kecuali Work_Order tersebut masih Visible_Work_Order bagi pengguna tersebut.

### Requirement 19: Klien real-time, fallback, dan konfigurasi

**User Story:** As a developer, I want real-time aktif hanya bila dikonfigurasi dan aplikasi tetap berjalan tanpa Reverb, so that pengembangan lokal tidak terganggu.

#### Acceptance Criteria

1. WHILE Realtime_Enabled, THE Realtime_Client SHALL mengonfigurasi Echo dengan broadcaster `reverb` yang memakai `VITE_REVERB_APP_KEY`, `VITE_REVERB_HOST`, `VITE_REVERB_PORT`, dan `VITE_REVERB_SCHEME`, lalu memasang transport `echo()` pada opsi `live` Inertia.
2. WHILE Realtime_Enabled tidak terpenuhi, THE Realtime_Client SHALL tidak mengonfigurasi Echo, tidak membuka koneksi WebSocket, dan tidak mengirim request `POST /broadcasting/auth`.
3. WHILE Realtime_Enabled tidak terpenuhi, THE WorkOrder_UI SHALL berfungsi tanpa error konsol dari aplikasi dan menampilkan data terbaru setelah navigasi atau setelah aksi pengguna sendiri.
4. THE WorkOrder_Manager SHALL mengirim `work_orders` pada `WorkOrders/Index` serta `work_order` dan `timeline` pada `WorkOrders/Show` sebagai Live_Prop yang terdaftar pada channel yang sesuai dengan pengguna (Admin_Channel untuk Admin dan User_Channel untuk pengguna lain pada Index, Work_Order_Channel pada Show).
5. WHILE Realtime_Enabled, WHEN Work_Order_Event tiba pada channel yang dilanggani, THE Realtime_Client SHALL memuat ulang hanya Live_Prop terkait lewat partial reload ke handler yang menegakkan policy, dengan throttle 2 detik untuk prop `work_orders`.
6. WHILE Realtime_Enabled dan server Reverb tidak dapat dihubungi, THE WorkOrder_UI SHALL tetap menyelesaikan seluruh aksi berbasis HTTP tanpa Toast error akibat kegagalan WebSocket.
7. IF otorisasi subscription channel ditolak, THEN THE WorkOrder_UI SHALL mempertahankan data yang sudah dirender dan tetap menjalankan aksi berbasis HTTP.
8. THE System SHALL menyertakan elemen `<meta name="csrf-token">` pada `resources/views/app.html`, sehingga request otorisasi channel membawa token CSRF.
9. THE System SHALL menyediakan pada `.env.example` nilai `BROADCAST_CONNECTION=log` sebagai bawaan, opsi `BROADCAST_CONNECTION=reverb` sebagai komentar, contoh nilai lokal `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET`, `REVERB_HOST`, `REVERB_PORT`, dan `REVERB_SCHEME`, komentar opsional `REVERB_SERVER_HOST`, `REVERB_SERVER_PORT`, dan `BROADCAST_QUEUE`, serta `VITE_BROADCAST_CONNECTION`, `VITE_REVERB_APP_KEY`, `VITE_REVERB_HOST`, `VITE_REVERB_PORT`, dan `VITE_REVERB_SCHEME` yang merujuk nilai server.
10. THE System SHALL menambahkan dependency npm `@laravel/echo-react`, `laravel-echo`, dan `pusher-js` (P1 Opsi A) tanpa menambah dependency Go baru.

### Requirement 20: Halaman daftar work order

**User Story:** As a pengguna, I want halaman daftar WO yang informatif di desktop dan ponsel, so that saya dapat memantau WO dengan cepat.

#### Acceptance Criteria

1. THE WorkOrder_UI SHALL menampilkan judul "Work Order" pada `WorkOrders/Index`.
2. WHERE `auth.can.create_work_orders` bernilai `true`, THE WorkOrder_UI SHALL menampilkan tombol "Buat laporan" yang menuju `work-orders.create` pada `WorkOrders/Index`.
3. IF `auth.can.create_work_orders` bernilai `false`, THEN THE WorkOrder_UI SHALL tidak merender tombol "Buat laporan".
4. THE WorkOrder_UI SHALL menampilkan chip jumlah untuk keenam status dari prop `status_counts`.
5. WHILE prop `status_counts` belum dimuat, THE WorkOrder_UI SHALL menampilkan skeleton pada area chip status.
6. WHEN pengguna menekan chip status, THE WorkOrder_UI SHALL menyetel filter `status` ke status chip tersebut.
7. THE WorkOrder_UI SHALL menampilkan filter Status, Prioritas, Tipe, Dibuat dari, dan Dibuat sampai (`<input type="date">`), serta kolom pencarian nomor tiket/aset, dengan nilai tersimpan di query string `q`, `status`, `priority`, `type`, `assigned_to`, `created_from`, `created_to`, dan `page`.
8. WHEN halaman `WorkOrders/Index` dimuat, THE WorkOrder_UI SHALL mengisi nilai awal setiap kontrol filter dan pencarian dari prop `filters`.
9. WHEN pengguna mengubah nilai filter, THE WorkOrder_UI SHALL memuat ulang daftar dengan `router.get` memakai query string baru dengan opsi `preserveState` dan `replace`.
10. WHERE `auth.can.manage_work_orders` bernilai `true`, THE WorkOrder_UI SHALL menampilkan filter Teknisi berisi daftar `technicians`.
11. WHEN pengguna mengetik pada kolom pencarian, THE WorkOrder_UI SHALL mengirim request tepat satu kali, 300 ms setelah ketikan terakhir.
12. WHEN pengguna berpindah halaman, THE WorkOrder_UI SHALL mempertahankan semua filter dan `q` yang aktif di query string.
13. THE WorkOrder_UI SHALL menampilkan navigasi halaman memakai komponen `Pagination` Sprint 1.
14. WHILE lebar layar sama dengan atau lebih dari breakpoint `md` (768 piksel), THE WorkOrder_UI SHALL menampilkan tabel dengan kolom Nomor tiket (tautan ke `work-orders.show`), Judul, Aset/Lokasi, Prioritas, Status, Teknisi, Tenggat, dan Dibuat.
15. WHILE lebar layar kurang dari breakpoint `md` (768 piksel), THE WorkOrder_UI SHALL menampilkan satu kartu per Work_Order berisi nomor tiket serta badge status dan prioritas di baris atas, judul, aset, dan tenggat.
16. WHERE baris memiliki `is_overdue = true`, THE WorkOrder_UI SHALL menampilkan tenggat berwarna merah dengan label "Terlambat".
17. IF daftar kosong tanpa filter maupun `q` aktif, THEN THE WorkOrder_UI SHALL menampilkan teks "Belum ada work order."
18. IF daftar kosong dengan sedikitnya satu filter atau `q` aktif, THEN THE WorkOrder_UI SHALL menampilkan teks "Tidak ada work order yang cocok dengan filter."

### Requirement 21: Form pembuatan work order ramah mobile

**User Story:** As a Requester di lapangan, I want form laporan yang mudah diisi dari ponsel, so that saya dapat melapor kerusakan langsung di lokasi.

#### Acceptance Criteria

1. THE WorkOrder_UI SHALL menampilkan form `WorkOrders/Create` dalam satu kolom dengan label di atas setiap input dan target sentuh minimal 44 piksel.
2. WHILE lebar layar kurang dari breakpoint `md` (768 piksel), THE WorkOrder_UI SHALL menampilkan tombol "Kirim laporan" menempel di bagian bawah layar.
3. THE WorkOrder_UI SHALL menampilkan field dengan urutan Aset, Lokasi, Judul, Deskripsi, Prioritas, Tipe, Tenggat, dan Foto masalah, dengan melewati field yang tidak ditampilkan.
4. WHEN pengguna mengetik pada input Aset, THE WorkOrder_UI SHALL menyaring daftar `assets` di browser dan menampilkan setiap pilihan sebagai `asset_code — name`.
5. WHEN pengguna memilih aset, THE WorkOrder_UI SHALL mengisi Lokasi dengan lokasi aset tersebut dan mengunci input Lokasi.
6. WHILE tidak ada aset yang dipilih, THE WorkOrder_UI SHALL menampilkan input Lokasi sebagai field wajib.
7. THE WorkOrder_UI SHALL menampilkan penghitung karakter pada Deskripsi dengan batas 5000 karakter.
8. THE WorkOrder_UI SHALL menampilkan Prioritas sebagai pilihan radio "Rendah", "Sedang", "Tinggi", dan "Darurat".
9. WHERE `can_choose_type` bernilai `true`, THE WorkOrder_UI SHALL menampilkan field Tipe dan Tenggat.
10. IF `can_choose_type` bernilai `false`, THEN THE WorkOrder_UI SHALL tidak merender field Tipe maupun Tenggat.
11. THE WorkOrder_UI SHALL menyediakan input foto yang menerima `image/jpeg`, `image/png`, dan `image/webp`, mendukung kamera belakang (`capture="environment"`) dan banyak berkas, menampilkan thumbnail pratinjau, dan membatasi pilihan sampai 5 foto.
12. WHEN form dikirim, THE WorkOrder_UI SHALL mengirim data sebagai multipart (`forceFormData`) dan menampilkan error per field di bawah field yang bersangkutan, termasuk `photos.N`.

### Requirement 22: Halaman detail work order

**User Story:** As a pengguna, I want halaman detail WO yang menampilkan aksi sesuai hak saya, so that saya dapat memproses WO tanpa menebak tombol mana yang boleh dipakai.

#### Acceptance Criteria

1. THE WorkOrder_UI SHALL menampilkan pada `WorkOrders/Show` header berisi nomor tiket, judul, badge status, prioritas, dan tipe, serta label "Terlambat" bila `is_overdue = true`.
2. THE WorkOrder_UI SHALL menampilkan ringkasan berisi pelapor, teknisi, aset (tautan ke `Assets/Show`), jalur lokasi, tenggat, waktu dibuat, waktu mulai, dan waktu selesai atau dibatalkan.
3. THE WorkOrder_UI SHALL menampilkan `description`, dan menampilkan `resolution_notes` bila nilainya tidak `null`.
4. WHERE flag `work_order.can.start`, `hold`, `resume`, `complete`, atau `cancel` bernilai `true`, THE WorkOrder_UI SHALL menampilkan tombol "Mulai", "Tunda", "Lanjutkan", "Selesaikan", atau "Batalkan" yang bersangkutan.
5. IF flag `work_order.can` untuk sebuah tombol aksi status bernilai `false`, THEN THE WorkOrder_UI SHALL tidak merender tombol tersebut.
6. WHEN pengguna menekan tombol aksi status, THE WorkOrder_UI SHALL membuka Status_Dialog sebelum mengirim request.
7. WHEN Status_Dialog untuk "Tunda" atau "Batalkan" dibuka, THE WorkOrder_UI SHALL menampilkan textarea catatan opsional.
8. WHEN Status_Dialog untuk "Selesaikan" dibuka, THE WorkOrder_UI SHALL menampilkan textarea `resolution_notes` yang wajib diisi.
9. IF pengguna menekan Batal atau menutup Status_Dialog, THEN THE WorkOrder_UI SHALL menutup dialog tanpa mengirim request.
10. WHERE `work_order.can.change_asset_status` bernilai `true`, THE WorkOrder_UI SHALL menampilkan panel status aset berisi peringatan "WO darurat sedang dikerjakan", status aset saat ini, dan tombol "Ubah status aset".
11. WHERE `work_order.can.assign` bernilai `true`, THE WorkOrder_UI SHALL menampilkan panel penugasan dengan pilihan teknisi dari prop `technicians` dan tombol "Tugaskan" bila `assignee = null` atau "Ganti teknisi" bila `assignee` terisi.
12. WHERE `work_order.can.update` bernilai `true`, THE WorkOrder_UI SHALL menampilkan panel perencanaan dengan field Prioritas, Tenggat, dan tombol "Simpan".
13. THE WorkOrder_UI SHALL menampilkan lampiran dalam dua bagian "Foto masalah" dan "Bukti selesai" dengan thumbnail `<img loading="lazy">` dari `attachment.url`, dan tombol hapus hanya bila `attachment.can_delete = true`.
14. WHERE `work_order.can.add_problem_photo` atau `work_order.can.add_completion_photo` bernilai `true`, THE WorkOrder_UI SHALL menampilkan kontrol unggah pada bagian lampiran yang bersangkutan.
15. WHILE prop `timeline` belum selesai dimuat, THE WorkOrder_UI SHALL menampilkan skeleton pada bagian timeline.
16. THE WorkOrder_UI SHALL menampilkan entri timeline dari yang terbaru di atas, dengan setiap entri berisi waktu, nama pengguna, label aksi, dan rincian perubahan (status lama ke baru, teknisi, catatan, status aset).
17. WHEN timeline memuat Rejection_Entry, THE WorkOrder_UI SHALL menampilkan entri tersebut dengan latar merah muda beserta label alasan dalam Bahasa Indonesia.
18. WHEN pengguna mengirim form aksi alur kerja, THE WorkOrder_UI SHALL menyertakan `expected_status` sama dengan `work_order.status` yang sedang ditampilkan.
19. THE WorkOrder_UI SHALL menentukan tampilan setiap tombol dan panel aksi hanya dari flag `auth.can` dan `work_order.can`, tanpa membandingkan string role.
20. THE WorkOrder_UI SHALL menampilkan label Bahasa Indonesia untuk status (Terbuka, Ditugaskan, Dikerjakan, Ditunda, Selesai, Dibatalkan), prioritas (Rendah, Sedang, Tinggi, Darurat), tipe (Perbaikan, Preventif, Inspeksi), Attachment_Kind (Foto masalah, Bukti selesai), dan aksi log (Ditugaskan, Status diubah, Status aset diubah, Foto ditambahkan, Foto dihapus, Percobaan ditolak).

### Requirement 23: Shared props permission dan menu sidebar

**User Story:** As a pengguna, I want menu dan tombol WO hanya muncul bila saya berhak, so that antarmuka tidak membingungkan.

#### Acceptance Criteria

1. WHEN sebuah request Inertia diproses, THE Permission_Provider SHALL menghitung flag `view_work_orders`, `create_work_orders`, dan `manage_work_orders` dengan memanggil policy yang sesuai di `policies/` berdasarkan role pengguna saat request diproses, di samping empat flag Sprint 1 yang tidak berubah.
2. THE System SHALL mengirim `auth.can` yang berisi tepat tujuh flag boolean: `manage_users`, `manage_locations`, `manage_assets`, `view_asset_details`, `view_work_orders`, `create_work_orders`, dan `manage_work_orders`.
3. WHEN pengguna adalah Admin, THE Permission_Provider SHALL menghasilkan `true` untuk `view_work_orders`, `create_work_orders`, dan `manage_work_orders`.
4. WHEN pengguna adalah Technician, THE Permission_Provider SHALL menghasilkan `view_work_orders = true`, `create_work_orders = false`, dan `manage_work_orders = false`.
5. WHEN pengguna adalah Requester, THE Permission_Provider SHALL menghasilkan `view_work_orders = true`, `create_work_orders = true`, dan `manage_work_orders = false`.
6. WHEN request Inertia berasal dari Guest, THE Permission_Provider SHALL menghasilkan `false` untuk ketujuh flag.
7. IF pemanggilan policy gagal saat menghitung flag, THEN THE Permission_Provider SHALL menetapkan `false` untuk ketujuh flag pada request tersebut dan THE System SHALL tetap merender halaman tanpa pesan error.
8. THE UI_Shell SHALL menyusun menu sidebar dengan urutan Dashboard, Work Order, Aset, Lokasi, dan Pengguna, dengan melewati menu yang tidak ditampilkan dan visibilitas menu Pengguna tetap mengikuti `auth.can.manage_users` (Sprint 1).
9. WHERE `auth.can.view_work_orders` bernilai `true`, THE UI_Shell SHALL menampilkan menu Work Order tepat di antara menu Dashboard dan Aset.
10. THE UI_Shell SHALL menentukan visibilitas menu Work Order hanya dari nilai `auth.can.view_work_orders`, tanpa membandingkan string role.
11. IF `auth.can.view_work_orders` bernilai `false`, THEN THE UI_Shell SHALL tidak merender menu Work Order.
12. WHEN role pengguna diubah oleh Admin, THE Permission_Provider SHALL mengirim flag sesuai role baru pada request Inertia berikutnya dari pengguna tersebut tanpa perlu login ulang.

### Requirement 24: Integrasi dengan aset dan lokasi Sprint 1

**User Story:** As a Admin, I want aset dan lokasi yang memiliki WO tidak terhapus, so that riwayat perawatan tetap utuh.

#### Acceptance Criteria

1. IF Admin menghapus aset yang dirujuk sedikitnya satu Work_Order dengan status apa pun, THEN THE Asset_Manager SHALL membatalkan penghapusan, mempertahankan aset dan Work_Order tanpa perubahan, tidak mencatat Activity_Entry `deleted`, dan menampilkan Toast error "Aset memiliki work order. Ubah status menjadi Tidak digunakan sebagai gantinya."
2. IF Admin menghapus lokasi yang dirujuk sedikitnya satu Work_Order dengan status apa pun, THEN THE Location_Manager SHALL membatalkan penghapusan, mempertahankan lokasi dan Work_Order tanpa perubahan, tidak mencatat Activity_Entry `deleted`, dan menampilkan Toast error "Lokasi memiliki work order. Hapus atau pindahkan work order terkait terlebih dahulu."
3. WHEN Admin menghapus aset yang tidak dirujuk Work_Order mana pun, THE Asset_Manager SHALL memproses penghapusan sesuai aturan Sprint 1.
4. WHEN Admin menghapus lokasi yang tidak dirujuk Work_Order mana pun, THE Location_Manager SHALL memproses penghapusan sesuai aturan Sprint 1.
5. THE System SHALL mempertahankan perilaku Sprint 1 lainnya, sehingga test Sprint 1 tetap lulus kecuali penyesuaian yang diakibatkan desain Sprint 2 (`seeder_test.go` untuk akun demo baru dan test yang memeriksa `example-channel`).
6. IF pembuatan Work_Order dan penghapusan aset atau lokasi yang dirujuknya terjadi bersamaan, THEN THE System SHALL memastikan melalui foreign key `RESTRICT` bahwa tidak ada Work_Order yang ter-commit dengan rujukan ke aset atau lokasi yang terhapus.
7. IF Technician, Requester, atau Guest meminta penghapusan aset atau lokasi, THEN THE Asset_Manager dan Location_Manager SHALL menolak permintaan sesuai aturan Sprint 1 tanpa mengubah data.

### Requirement 25: Seeder data demo work order

**User Story:** As a developer, I want data demo WO yang mencakup semua status, so that saya dapat mencoba alur kerja dan isolasi akses secara manual.

#### Acceptance Criteria

1. WHEN Seeder dijalankan, THE Seeder SHALL membuat akun tambahan `technician2@cmms.test` (role `technician`) dan `requester2@cmms.test` (role `requester`), masing-masing aktif dengan kata sandi `password` tersimpan sebagai hash, sehingga total akun demo menjadi lima.
2. WHEN Seeder dijalankan, THE Seeder SHALL membuat delapan Work_Order demo dengan judul, aset, pelapor, teknisi, prioritas, tipe, dan status sesuai tabel work order demo pada `design.md`.
3. THE Seeder SHALL menjaga bahwa Work_Order demo secara keseluruhan memuat keenam status, keempat prioritas, tipe `corrective` dan `inspection`, satu Work_Order tanpa aset, satu Work_Order dengan `is_overdue = true` saat dibuat, dan dua pasangan requester/teknisi yang berbeda.
4. THE Seeder SHALL mengisi setiap Work_Order demo berstatus `completed` dengan `resolution_notes`, `started_at`, dan `completed_at`, setiap Work_Order demo berstatus `cancelled` dengan `cancelled_at`, dan Work_Order "AC ruang server mati total" dengan `asset_status_before = operational` dan `asset_status_applied = down`.
5. WHEN Seeder membuat Work_Order demo baru, THE Seeder SHALL mengambil Ticket_Number dari Ticket_Numberer, sehingga counter tetap konsisten dengan Work_Order yang dibuat pengguna kemudian.
6. WHEN Seeder dijalankan untuk kedua kali atau lebih, THE Seeder SHALL mencari Work_Order demo berdasarkan pasangan `title` dan `requester_id`, selesai tanpa error, tidak menambah Work_Order, dan tidak menaikkan `work_order_counters`.
7. IF Seeder dijalankan saat `cfg.App.Env` bernilai `production`, THEN THE Seeder SHALL menolak berjalan, mengembalikan error yang menyatakan seeder tidak boleh dijalankan di production, dan tidak menulis satu baris pun ke database.
8. THE Seeder SHALL menulis data demo WO langsung lewat model tanpa menghasilkan Activity_Entry.
9. IF akun `technician2@cmms.test` atau `requester2@cmms.test` sudah ada saat Seeder dijalankan, THEN THE Seeder SHALL memakai akun tersebut tanpa membuat akun duplikat.

### Requirement 26: Perlindungan rahasia dan path lampiran

**User Story:** As a pemilik sistem, I want path berkas, kredensial, dan kolom internal tidak pernah keluar dari server, so that data dan infrastruktur tetap aman.

#### Acceptance Criteria

1. WHEN model `WorkOrderAttachment` diserialisasi ke JSON, baik sendiri, dalam koleksi, maupun sebagai relasi, THE System SHALL menghasilkan keluaran tanpa field `path`.
2. WHEN model `WorkOrder` diserialisasi ke JSON, THE System SHALL menghasilkan keluaran tanpa field `asset_status_before` dan `asset_status_applied`, dan THE WorkOrder_Manager SHALL mengirim kedua nilai tersebut hanya sebagai ringkasan `asset_hold`.
3. THE System SHALL menghasilkan setiap respons Inertia (halaman, partial reload, maupun deferred prop), respons JSON, flash, pesan error validasi, payload Work_Order_Event, dan nilai `changes` di `activity_logs` tanpa nilai `work_order_attachments.path`, path disk apa pun (termasuk yang berawalan `work-orders/`), `password`, `remember_token`, maupun `REVERB_APP_SECRET`.
4. THE System SHALL merujuk Attachment ke browser hanya melalui URL route `work-orders.attachments.show`.
5. THE Attachment_Service SHALL membuat `path` berkas di server dengan nama acak yang dibuat server dan tidak memakai `original_name` sebagai bagian nama berkas maupun direktori di disk.
6. THE WorkOrder_UI SHALL menampilkan `original_name` hanya sebagai teks yang di-escape.
7. THE System SHALL membaca `REVERB_APP_SECRET` hanya di server dan mengirim ke browser hanya `REVERB_APP_KEY` melalui `VITE_REVERB_APP_KEY`, sehingga bundle hasil build dan props Inertia tidak memuat secret tersebut.
8. THE Broadcaster SHALL mengecualikan judul, deskripsi, catatan, nama, email, dan ID pengguna dari payload Work_Order_Event.
9. IF pengguna yang Work_Order induknya bukan Visible_Work_Order baginya meminta `work-orders.attachments.show`, THEN THE Attachment_Service SHALL membalas dengan status 404 tanpa isi berkas, `path`, `original_name`, maupun keterangan keberadaan berkas.
10. IF berkas Attachment tidak ditemukan di disk atau gagal dibaca, THEN THE Attachment_Service SHALL membalas dengan status 404 tanpa `path`, path disk, maupun stack trace.
