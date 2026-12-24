# Requirements Document

## Introduction

Sprint 3 menambah Preventive Maintenance (PM), KPI dashboard, dan laporan di atas Sprint 1 dan Sprint 2. Admin membuat jadwal PM berulang. Generator otomatis membuat Work Order (WO) bertipe `preventive` dari jadwal yang jatuh tempo, tanpa duplikat, lalu memajukan jadwal berikutnya. Dashboard menampilkan metrik WO nyata sesuai role. Admin membuka halaman laporan dengan filter dan mengunduh CSV yang aman. Dokumen ini diturunkan dari `design.md` pada spec yang sama. Bila keduanya berbeda, `design.md` menjadi acuan.

Di luar cakupan: suku cadang, SLA dan eskalasi otomatis, notifikasi email atau push, tombol "buat WO sekarang" manual, laporan untuk Technician, ekspor selain CSV, grafik interaktif, pencatatan audit untuk ekspor, dan penerjemahan pesan validasi bawaan framework.

## Glossary

- **System**: Aplikasi CMMS (backend Laravel Go dan frontend Inertia).
- **Schedule**: Baris `maintenance_schedules` (jadwal PM).
- **Occurrence**: Satu tanggal jatuh tempo hasil perhitungan dari `start_date` dan frekuensi (kemunculan).
- **PM_Generator**: `actions.GeneratePreventiveWorkOrders`, command `pm:generate`, dan entri scheduler-nya.
- **Schedule_Manager**: Action dan handler CRUD jadwal (`actions/maintenance_schedules.go`, `handlers/maintenanceschedules`).
- **Recurrence_Rules**: Fungsi murni `Recurrence.Occurrence`, `OnOrAfter`, dan `Plan` di `models/schedule_rules.go`.
- **Dashboard_Service**: Handler `/dashboard` beserta query KPI.
- **Report_Service**: Handler `/reports` dan `/reports/export`.
- **CSV_Guard**: `support/csvsafe.Cell`.
- **Policy_Engine**: Paket `policies/`.
- **Permission_Provider**: `policies.For`, yang mengisi `auth.can`.
- **Activity_Logger**: `actions.RecordActivity`.
- **Broadcaster**: Event `WorkOrderCreated` dan `WorkOrderAssigned` beserta `event.Dispatch`.
- **PM_UI**: Halaman `PreventiveMaintenance/*`, `Reports/Index`, dan bagian KPI di `Dashboard`.
- **Today_WIB**: Tanggal kalender hari ini menurut zona waktu `Asia/Jakarta`.
- **Active_Work_Order**: WO dengan status selain `completed` dan `cancelled`.
- **Visible_Work_Order**: WO yang terlihat bagi pengguna menurut `VisibleTo` (Admin semua, Technician yang ditugaskan kepadanya, Requester buatannya).
- **Technician_Active**: Pengguna ber-role Technician dengan `is_active = true`.

## Requirements

### Requirement 1: Skema jadwal PM

**User Story:** As a Admin, I want jadwal PM tersimpan dengan data yang valid, so that generator dapat bekerja tanpa ambiguitas.

#### Acceptance Criteria

1. THE System SHALL menyimpan Schedule pada tabel `maintenance_schedules` dengan kolom `title` (maks 140 karakter), `checklist` (opsional), `asset_id` (opsional), `location_id`, `assignee_id` (opsional), `created_by`, `priority`, `frequency`, `interval_days` (opsional), `start_date`, `next_due_at`, `last_generated_at` (opsional), `is_active`, dan timestamps.
2. THE System SHALL menerima `frequency` hanya `daily`, `weekly`, `monthly`, `yearly`, atau `custom`, dan THE System SHALL mewajibkan `interval_days` antara 1 dan 365 bila dan hanya bila `frequency = custom`, ditegakkan oleh CHECK database.
3. THE System SHALL menyimpan `next_due_at` dan `start_date` sebagai tanggal kalender, dan `last_generated_at` sebagai waktu nyata.
4. THE System SHALL menambah kolom `maintenance_schedule_id` dan `scheduled_for` (keduanya opsional) pada `work_orders`, mewajibkan keduanya terisi bersamaan atau kosong bersamaan, dan menolak dua WO dengan pasangan `(maintenance_schedule_id, scheduled_for)` yang sama lewat indeks unik.
5. THE System SHALL menolak penghapusan baris yang dirujuk Schedule (aset, lokasi, pengguna) di tingkat database dan menambah migrasi hanya secara maju tanpa mengubah migrasi Sprint 1 dan Sprint 2.

### Requirement 2: Aturan kemunculan jadwal

**User Story:** As a Admin, I want tanggal jatuh tempo dihitung konsisten, so that PM tidak bergeser atau terlewat.

#### Acceptance Criteria

1. THE Recurrence_Rules SHALL menghitung Occurrence ke-k dari `start_date`: `daily` +k hari, `weekly` +7k hari, `custom` +k × `interval_days` hari, `monthly` +k bulan, dan `yearly` +k tahun.
2. WHEN hari pada `start_date` tidak ada di bulan tujuan, THE Recurrence_Rules SHALL memakai hari terakhir bulan itu tanpa menggeser Occurrence berikutnya (31 Jan → 28 atau 29 Feb → 31 Mar).
3. THE Recurrence_Rules SHALL menghasilkan Occurrence yang naik ketat menurut k.
4. THE Recurrence_Rules SHALL menghitung `OnOrAfter(d)` sebagai Occurrence pertama yang sama dengan atau setelah `d`.
5. THE Recurrence_Rules SHALL menghitung `Plan(stored, today)` dengan `ScheduledFor` = Occurrence terakhir yang sama dengan atau sebelum `today`, `Next` = Occurrence pertama setelah `today`, dan `Skipped` = jumlah Occurrence antara `stored` (termasuk) dan `ScheduledFor` (tidak termasuk).
6. WHEN Schedule dibuat, THE Schedule_Manager SHALL mengisi `next_due_at` dengan `OnOrAfter(Today_WIB)`, sehingga `start_date` di masa lalu tidak menghasilkan WO langsung untuk Occurrence lama.
7. THE Recurrence_Rules SHALL berupa fungsi murni tanpa akses database.

### Requirement 3: Pembuatan WO preventive otomatis

**User Story:** As a Admin, I want WO PM dibuat otomatis saat jadwal jatuh tempo, so that teknisi menerima tugas tanpa input manual.

#### Acceptance Criteria

1. WHEN PM_Generator berjalan, THE PM_Generator SHALL memproses Schedule berstatus `is_active = true` dengan `next_due_at` sama dengan atau sebelum Today_WIB, urut `next_due_at` lalu `id`, paling banyak 500 Schedule per run.
2. THE PM_Generator SHALL membuat tepat satu WO per Schedule yang diproses dengan `type = preventive`, `priority` dan `location_id` dari Schedule, `asset_id` dari Schedule, `requester_id = created_by`, `due_date = ScheduledFor`, `maintenance_schedule_id`, `scheduled_for = ScheduledFor`, dan nomor tiket dari `actions.NextTicketNumber`.
3. THE PM_Generator SHALL mengisi `title` WO dengan "PM: " diikuti judul Schedule, dan `description` dengan keterangan jadwal PM serta checklist bila ada.
4. IF `assignee_id` Schedule menunjuk Technician_Active, THEN THE PM_Generator SHALL membuat WO berstatus `assigned` dengan `assigned_to` sama dengan `assignee_id`, dan IF tidak, THEN THE PM_Generator SHALL membuat WO berstatus `open` tanpa teknisi.
5. WHEN `assignee_id` terisi tetapi tidak memenuhi Technician_Active, THE PM_Generator SHALL tetap membuat WO berstatus `open` dan mencatat `assignee_fallback` pada log jadwal.
6. WHEN WO dibuat, THE PM_Generator SHALL memajukan `next_due_at` ke `Plan.Next` dan mengisi `last_generated_at` dengan waktu saat ini, dalam transaksi yang sama dengan pembuatan WO.
7. WHEN jadwal terlambat lebih dari satu Occurrence, THE PM_Generator SHALL membuat satu WO untuk `Plan.ScheduledFor`, tidak membuat WO untuk Occurrence yang dilewati, dan mencatat `skipped_occurrences` pada log jadwal bila lebih dari nol.
8. WHEN PM_Generator berjalan kedua kali pada hari yang sama atau bersamaan dengan run lain, THE PM_Generator SHALL tidak membuat WO, log, atau broadcast tambahan untuk Occurrence yang sudah diproses.
9. IF pembuatan untuk satu Schedule gagal, THEN THE PM_Generator SHALL membatalkan seluruh perubahan Schedule itu, memproses Schedule lain, mencatat kesalahan di log aplikasi dengan `maintenance_schedule.id` tanpa judul atau nama, dan mengembalikan error sehingga command berstatus gagal.
10. WHEN aset Schedule berstatus `retired`, THE PM_Generator SHALL menonaktifkan Schedule (`is_active = false`), mencatat log `deactivated` dengan `reason = asset_retired`, dan tidak membuat WO.

### Requirement 4: Idempotensi dan konkurensi generator

**User Story:** As a pemilik sistem, I want generator aman dijalankan berulang dan paralel, so that tidak ada WO ganda.

#### Acceptance Criteria

1. THE PM_Generator SHALL memproses setiap Schedule dalam satu `db.Transaction` terpisah.
2. THE PM_Generator SHALL mengunci baris Schedule dengan `FOR UPDATE` dan memeriksa ulang `is_active` serta `next_due_at` di dalam transaksi sebelum membuat WO.
3. THE System SHALL menegakkan keunikan `(maintenance_schedule_id, scheduled_for)` di tingkat database sebagai pengaman terakhir.
4. WHEN dua run berjalan bersamaan untuk Schedule yang sama, THE PM_Generator SHALL menghasilkan tepat satu WO.
5. THE PM_Generator SHALL tidak membuat WO, menaikkan `work_order_counters`, atau menulis log untuk Schedule yang transaksinya dibatalkan.

### Requirement 5: Command dan scheduler

**User Story:** As a operator, I want generator berjalan otomatis dan bisa dijalankan manual, so that PM tidak terlewat.

#### Acceptance Criteria

1. THE System SHALL menyediakan command `pm:generate` yang menjalankan PM_Generator, mencetak jumlah WO dibuat, jadwal dinonaktifkan, dan kegagalan, dan berstatus gagal bila ada kegagalan.
2. THE System SHALL mendaftarkan tugas terjadwal `pm:generate` tiap jam pada `commands/schedule.go` dengan `WithoutOverlapping` dan `OnOneRunner`.
3. THE System SHALL menyediakan fungsi bernama yang dipakai bersama oleh command dan scheduler agar dapat diuji langsung.
4. THE System SHALL membaca waktu lewat `date.Now(ctx)` dan `date.TodayIn(ctx, Asia/Jakarta)` sehingga test dapat mengatur hari.

### Requirement 6: CRUD jadwal PM

**User Story:** As a Admin, I want mengelola jadwal PM, so that perawatan terencana tercatat dan dapat diubah.

#### Acceptance Criteria

1. WHEN Admin mengirim form pembuatan yang valid, THE Schedule_Manager SHALL menyimpan Schedule dengan `created_by` pelaku, `is_active = true`, dan `next_due_at` sesuai Requirement 2.6.
2. THE Schedule_Manager SHALL memvalidasi `title` wajib maks 140, `checklist` maks 2000, `priority` dan `frequency` wajib dalam daftar, `start_date` tanggal valid, `interval_days` wajib 1–365 hanya untuk `custom`, serta `asset_id`, `location_id`, dan `assignee_id` merujuk baris yang ada.
3. THE Schedule_Manager SHALL menolak form tanpa aset dan tanpa lokasi ("Pilih aset atau lokasi."), aset `retired` ("Aset sudah tidak digunakan."), lokasi berbeda dari lokasi aset ("Lokasi harus sama dengan lokasi aset."), dan `assignee_id` yang bukan Technician_Active ("Pilih teknisi yang aktif."), serta menurunkan `location_id` dari aset bila aset dipilih.
4. WHEN Schedule dibuat, THE Activity_Logger SHALL mencatat satu log `created` dengan entitas `maintenance_schedule` dan `user_id` pelaku.
5. WHEN Admin mengubah `frequency`, `interval_days`, atau `start_date`, THE Schedule_Manager SHALL menghitung ulang `next_due_at` dengan `OnOrAfter(Today_WIB)`.
6. WHEN Admin menyimpan perubahan yang bermakna, THE Activity_Logger SHALL mencatat satu log `updated` yang hanya memuat field yang berubah, dan WHEN tidak ada perubahan, THE Schedule_Manager SHALL tidak menulis log.
7. WHEN Admin mengaktifkan Schedule (`POST …/activation`), THE Schedule_Manager SHALL menetapkan `is_active = true`, menghitung ulang `next_due_at` dengan `OnOrAfter(Today_WIB)`, dan mencatat log `activated`. WHEN Admin menonaktifkan (`DELETE …/activation`), THE Schedule_Manager SHALL menetapkan `is_active = false` dan mencatat log `deactivated`. Permintaan yang tidak mengubah status tidak menulis log.
8. IF Schedule sudah menghasilkan WO, THEN THE Schedule_Manager SHALL menolak penghapusan dengan toast "Jadwal sudah menghasilkan work order. Nonaktifkan jadwal sebagai gantinya." tanpa mengubah data.
9. WHEN Admin menghapus Schedule yang belum menghasilkan WO, THE Schedule_Manager SHALL menghapusnya dan mencatat log `deleted`.
10. THE Activity_Logger SHALL tidak memuat isi `checklist` pada `changes`; THE Activity_Logger SHALL mencatat keberadaannya sebagai boolean `checklist`.
11. WHEN form tidak valid, THE Schedule_Manager SHALL tidak mengubah data atau menulis log.

### Requirement 7: Otorisasi dan visibilitas jadwal

**User Story:** As a pemilik sistem, I want akses jadwal dibatasi per role, so that data tetap terisolasi.

#### Acceptance Criteria

1. THE Policy_Engine SHALL mengizinkan Admin membuat, melihat, mengubah, mengaktifkan, menonaktifkan, dan menghapus semua Schedule.
2. THE Policy_Engine SHALL mengizinkan Technician melihat daftar jadwal dan detail Schedule yang `assignee_id`-nya dirinya, dan menjawab 404 untuk Schedule lain.
3. THE Policy_Engine SHALL menolak Technician pada route create, store, edit, update, destroy, dan activation dengan status 403.
4. THE Policy_Engine SHALL menolak Requester pada daftar jadwal dengan status 403 dan menjawab 404 pada detail Schedule.
5. THE Schedule_Manager SHALL membatasi baris daftar Technician pada Schedule dengan `assignee_id` dirinya, dan daftar Admin memuat semua Schedule.
6. WHEN guest mengakses route Sprint 3, THE System SHALL mengarahkan ke `/login`.
7. THE System SHALL mempertahankan 403 pada `/broadcasting/auth` untuk channel yang tidak berhak dan tidak menambah channel baru.

### Requirement 8: Halaman jadwal PM

**User Story:** As a Admin dan Technician, I want halaman jadwal PM yang jelas, so that saya dapat mengelola dan memantau PM.

#### Acceptance Criteria

1. THE PM_UI SHALL menyediakan `PreventiveMaintenance/Index`, `Create`, `Edit`, dan `Show` berbahasa Indonesia dengan tema gray, sidebar putih, dan tombol utama `bg-gray-900`.
2. THE PM_UI SHALL menampilkan pada Index: judul, aset atau lokasi, frekuensi ("Setiap hari", "Setiap 14 hari"), `next_due_at`, teknisi, badge Aktif atau Nonaktif, dan penanda merah "Jatuh tempo" bila `is_due`.
3. THE PM_UI SHALL menyediakan filter pencarian judul (debounce 300 ms), status aktif atau nonaktif, frekuensi, dan teknisi (hanya bila `auth.can.manage_schedules`), dengan paginasi 15 baris.
4. THE PM_UI SHALL menampilkan pada Show: ringkasan, checklist sebagai daftar teks biasa, 10 WO terbaru dari jadwal itu yang Visible_Work_Order bagi pengguna, dan timeline aktivitas (pelaku kosong tampil "Sistem") dengan `<Deferred>`.
5. THE PM_UI SHALL menampilkan tombol tambah, ubah, aktifkan atau nonaktifkan, dan hapus hanya sesuai `auth.can.manage_schedules` dan flag `can` pada props, dan THE PM_UI SHALL meminta konfirmasi sebelum menonaktifkan atau menghapus.
6. THE PM_UI SHALL tidak membandingkan string role.

### Requirement 9: Dashboard KPI

**User Story:** As a pengguna, I want ringkasan WO nyata di dashboard, so that saya cepat melihat beban kerja.

#### Acceptance Criteria

1. THE Dashboard_Service SHALL menghitung semua metrik WO di atas Visible_Work_Order bagi pengguna: Admin semua WO, Technician WO yang ditugaskan kepadanya, Requester WO buatannya.
2. THE Dashboard_Service SHALL menghitung `active_work_orders` sebagai jumlah Active_Work_Order.
3. THE Dashboard_Service SHALL menghitung `overdue_work_orders` sebagai jumlah Active_Work_Order dengan `due_date` lebih awal dari Today_WIB.
4. THE Dashboard_Service SHALL menghitung `completed_this_month` sebagai jumlah WO `completed` dengan `completed_at` pada bulan kalender berjalan menurut WIB.
5. THE Dashboard_Service SHALL menghitung `mttr_hours` sebagai rata-rata `completed_at − started_at` dalam jam, satu desimal, atas WO `corrective` `completed` pada bulan berjalan yang punya `started_at`, dan THE Dashboard_Service SHALL mengembalikan `null` tanpa data serta tidak menampilkannya kepada Requester.
6. WHEN pengguna dapat melihat jadwal, THE Dashboard_Service SHALL menambahkan `pm_due_soon` = jumlah Schedule aktif yang terlihat dengan `next_due_at` paling lambat 7 hari dari Today_WIB.
7. WHERE pengguna memiliki `auth.can.view_asset_details`, THE Dashboard_Service SHALL mempertahankan prop `stats` (hitungan aset per status `operational`, `maintenance`, `down`, `retired`) dan menambah `top_assets`: lima aset dengan WO `corrective` terbanyak yang dibuat dalam 90 hari terakhir, urut jumlah menurun lalu kode aset naik.
8. THE Dashboard_Service SHALL mengirim `kpi` dan `top_assets` sebagai prop deferred, dan `kpi` SHALL memuat ulang lewat live props pada event WO untuk channel pengguna dengan jeda minimal 5 detik.
9. THE PM_UI SHALL menampilkan kartu KPI dengan skeleton saat memuat, label Indonesia, "—" untuk MTTR tanpa data, dan tabel aset paling sering rusak hanya bila `top_assets` ada.

### Requirement 10: Halaman laporan

**User Story:** As a Admin, I want laporan WO dengan filter, so that saya dapat menganalisis kinerja pemeliharaan.

#### Acceptance Criteria

1. THE Report_Service SHALL menyediakan `GET /reports` dengan filter `from`, `to`, `location_id`, dan `type`, nilai tidak valid diabaikan, dan nilai bawaan `from` = tanggal 1 bulan berjalan WIB serta `to` = Today_WIB.
2. THE Policy_Engine SHALL mengizinkan hanya Admin membuka `/reports` dan `/reports/export`; Technician dan Requester SHALL menerima 403.
3. THE Report_Service SHALL memfilter WO pada `created_at` dari awal hari `from` hingga akhir hari `to` menurut WIB, dan SHALL menukar `from` dan `to` bila `to` lebih awal.
4. WHEN `location_id` diberikan, THE Report_Service SHALL menyertakan WO pada lokasi itu dan seluruh turunannya.
5. THE Report_Service SHALL menghitung ringkasan atas WO dalam filter: `total`, `completed`, `cancelled`, `active`, `overdue`, rincian per status (enam status, 0 bila kosong), rincian per tipe, dan `mttr_hours` (definisi Requirement 9.5 atas WO dalam filter, `null` bila tidak ada WO `corrective` `completed`).
6. THE Report_Service SHALL menyediakan `top_assets`: sepuluh aset dengan WO `corrective` terbanyak dalam filter.
7. THE Report_Service SHALL menampilkan tabel WO dalam filter, 15 per halaman, urut `created_at` menurun lalu `id` menurun, dengan paginasi yang mempertahankan filter.
8. THE PM_UI SHALL menampilkan `Reports/Index` berbahasa Indonesia dengan filter, kartu ringkasan, tabel, skeleton pada prop deferred, dan tombol "Unduh CSV" yang membawa filter aktif.

### Requirement 11: Ekspor CSV aman

**User Story:** As a Admin, I want mengunduh laporan sebagai CSV yang aman dibuka di spreadsheet, so that data dapat dianalisis tanpa risiko formula.

#### Acceptance Criteria

1. WHEN bukan Admin mengakses `GET /reports/export`, THE Report_Service SHALL membalas 403 tanpa mengirim berkas, dan WHEN guest, THE System SHALL mengarahkan ke `/login`.
2. WHEN Admin mengekspor, THE Report_Service SHALL mengalirkan berkas lewat `web.StreamDownload` bernama `laporan-work-order-{from}-{to}.csv` dengan filter yang sama seperti `/reports`, awalan BOM UTF-8, dan baris judul berbahasa Indonesia.
3. THE Report_Service SHALL mengekspor kolom Nomor Tiket, Judul, Tipe, Prioritas, Status, Kode Aset, Nama Aset, Kode Lokasi, Nama Lokasi, Pelapor, Teknisi, Tenggat, Dibuat, Dimulai, Selesai, dan Durasi (jam), dan THE Report_Service SHALL tidak mengekspor deskripsi, catatan penyelesaian, email, kata sandi, atau path lampiran.
4. THE CSV_Guard SHALL mengawali dengan tanda kutip tunggal setiap sel teks yang karakter pertamanya (setelah spasi di depan dibuang) adalah `=`, `+`, `-`, `@`, tab, atau carriage return.
5. THE Report_Service SHALL meneruskan setiap sel teks bebas (judul, kode dan nama aset, kode dan nama lokasi, nama pelapor dan teknisi) melalui CSV_Guard dan menulis berkas lewat `encoding/csv` sehingga koma, kutip, dan baris baru tidak merusak struktur baris.
6. THE Report_Service SHALL menulis tanggal sebagai `YYYY-MM-DD`, waktu sebagai `YYYY-MM-DD HH:MM` dalam WIB, dan durasi sebagai angka satu desimal hanya untuk WO yang punya `started_at` dan `completed_at`.
7. THE Report_Service SHALL membaca baris bertahap (tanpa memuat seluruh hasil di memori) dan SHALL memeriksa otorisasi dan jumlah baris sebelum mengirim header.
8. IF jumlah baris melebihi 50.000, THEN THE Report_Service SHALL tidak mengirim berkas, mengarahkan ke `/reports` dengan filter yang sama, dan menampilkan toast error "Data terlalu banyak (maksimal 50.000 baris). Persempit rentang tanggal atau filter."

### Requirement 12: Shared props, menu, dan konsistensi UI

**User Story:** As a pengguna, I want menu dan tombol yang sesuai hak akses, so that saya hanya melihat yang boleh saya pakai.

#### Acceptance Criteria

1. THE Permission_Provider SHALL mengirim sepuluh flag `auth.can`: tujuh flag Sprint 1 dan 2 ditambah `view_schedules` (Admin dan Technician true), `manage_schedules` (Admin true), dan `view_reports` (Admin true).
2. THE Permission_Provider SHALL mengirim semua flag `false` untuk guest dan WHEN `policies.For` gagal, tanpa error halaman.
3. THE PM_UI SHALL menampilkan menu "Preventive Maintenance" hanya bila `view_schedules` dan menu "Laporan" hanya bila `view_reports`, dan SHALL tidak mengubah menu Sprint 1 dan 2.
4. THE PM_UI SHALL memakai tipe TypeScript `Permissions` dengan sepuluh flag dan label Indonesia untuk frekuensi dan aksi log baru, serta lulus `npm run types:check` dan `npx vp check resources/js`.
5. THE PM_UI SHALL menampilkan pada halaman WO `Show` tautan ke Schedule asal hanya bila pengguna lolos `ViewMaintenanceSchedule`, tanpa mengirim kolom `maintenance_schedule_id` mentah.

### Requirement 13: Integrasi dengan aset, lokasi, dan pengguna

**User Story:** As a Admin, I want data yang dirujuk jadwal tidak terhapus tanpa sengaja, so that jadwal PM tetap konsisten.

#### Acceptance Criteria

1. IF aset dirujuk Schedule, THEN `actions.DeleteAsset` SHALL mengembalikan `ErrHasSchedules` tanpa menghapus atau menulis log `deleted`, dan handler SHALL menampilkan toast error "Aset memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu." dan mengarahkan ke `/assets`.
2. IF lokasi dirujuk Schedule, THEN `actions.DeleteLocation` SHALL mengembalikan `ErrHasSchedules` tanpa menghapus atau menulis log `deleted`, dan handler SHALL menampilkan toast error "Lokasi memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu." dan mengarahkan ke `/locations`.
3. THE System SHALL memeriksa work order sebelum jadwal pada penghapusan aset dan lokasi, sehingga aturan dan pesan Sprint 2 tidak berubah bila keduanya berlaku.
4. IF pengguna dirujuk Schedule sebagai `created_by` atau `assignee_id`, THEN `actions.DeleteUser` SHALL menolak dengan perilaku yang sama seperti pengguna yang memiliki riwayat aktivitas (`ErrHasActivity`).
5. WHEN penghapusan aset, lokasi, atau pengguna yang tidak dirujuk Schedule diminta, THE System SHALL memprosesnya sesuai aturan Sprint 1 dan 2.

### Requirement 14: Seeder data demo

**User Story:** As a pengembang, I want data demo PM, so that fitur dapat dicoba di lingkungan lokal.

#### Acceptance Criteria

1. THE Seeder SHALL membuat lima Schedule demo sesuai tabel pada `design.md` (empat aktif dan satu nonaktif; satu jatuh tempo hari ini, satu terlambat dua hari, dua jatuh tempo di masa depan, dan satu nonaktif di masa depan; satu memakai lokasi tanpa aset; dua tanpa teknisi) dengan `created_by` `admin@cmms.test`.
2. THE Seeder SHALL mencari Schedule berdasarkan `title` dan `created_by` dan membuatnya hanya bila belum ada, sehingga seeding berulang tidak menggandakan data.
3. THE Seeder SHALL tidak membuat WO PM, tidak menulis `activity_logs`, tidak mengubah jumlah akun (5), lokasi (10), aset (12), dan WO demo (8), dan SHALL menolak `production` sebelum menulis apa pun.
4. WHEN operator menjalankan `pm:generate` setelah seeding, THE PM_Generator SHALL membuat WO untuk Schedule demo yang jatuh tempo.
5. THE System SHALL menyesuaikan `seeder_test.go` agar menegaskan lima Schedule dan idempotensinya.

### Requirement 15: Audit dan telemetri

**User Story:** As a Admin, I want setiap perubahan PM tercatat, so that saya dapat menelusuri asal WO otomatis.

#### Acceptance Criteria

1. WHEN PM_Generator membuat WO, THE Activity_Logger SHALL mencatat tepat satu log `created` pada WO dengan `maintenance_schedule_id {null → id}`, tanpa `user_id`, di dalam transaksi yang sama.
2. WHEN PM_Generator membuat WO, THE Activity_Logger SHALL mencatat tepat satu log `generated` pada Schedule dengan `next_due_at {lama → baru}` dan `work_order_id {null → id}`, tanpa `user_id`.
3. THE Activity_Logger SHALL mencatat setiap perubahan Schedule oleh pengguna (create, update, activate, deactivate, delete) dengan `user_id` pelaku dan `created_at`, di dalam transaksi yang sama dengan perubahan.
4. THE Activity_Logger SHALL tidak menulis log ganda untuk satu perubahan.
5. THE Broadcaster SHALL mengirim tepat satu event per WO yang dibuat generator di dalam transaksi (`WorkOrderAssigned` untuk WO `assigned`, selain itu `WorkOrderCreated`), sehingga terkirim setelah commit dan tidak terkirim bila transaksi dibatalkan.
6. THE PM_Generator SHALL membuat span `pm.generate` dan menaruh hanya jumlah dan ID pada atribut span dan log, tanpa judul Schedule, checklist, atau nama pengguna.
