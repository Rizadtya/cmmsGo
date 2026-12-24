# Implementation Plan: CMMS Sprint 1 — Fondasi, Autentikasi, RBAC, Lokasi, dan Aset

## Overview

Implementasi dalam Go (Laravel Go `go.laravel.com v0.3.0`) dan React + TypeScript (Inertia), mengikuti `design.md` dan `requirements.md`. Urutannya: migrasi dan model, autentikasi dan policy, actions dan activity logger, handler pengguna/lokasi/aset, foto aset, telemetri, shell frontend dan halaman, seeder, test, lalu pembersihan starter.

Aturan umum untuk setiap task:

- **Docs dulu.** Jangan menebak API framework. Cari lokasi docs yang cocok dengan versi terpasang lewat `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` (docs v0.3.0 ada di `~/go/pkg/mod/go.laravel.com@v0.3.0/docs`), lalu baca halaman yang relevan dan skill terkait di `.agents/skills/` sebelum menulis kode. Periksa juga `go.mod` sebelum menambah import.
- **Konvensi.** Handler tipis, satu paket per resource, validasi deklaratif, setiap aksi tulis lewat policy dan `actions/` dalam satu transaksi dengan `activity_logs`. Teks UI berbahasa Indonesia, nama kode berbahasa Inggris. Tidak ada dependency Go atau npm baru.
- **Verifikasi per tahap.** Jalankan `gofmt -l .`, `go build .`, `go vet ./...` setelah perubahan Go. Jalankan `laravel migrate` (atau `go run . migrate`) setelah migrasi, `laravel route:list` setelah perubahan route, `go test ./...` setelah test, dan `npm run types:check` serta `npm run check` setelah perubahan frontend. Di WSL non-login, tambahkan `/usr/local/go/bin` ke `PATH`.
- Direktori `catatan-app/` adalah proyek terpisah dan tidak disentuh.

## Tasks

- [x] 1. Migrasi, model, dan factory
  - [x] 1.1 Buat empat migrasi maju-saja dan daftarkan di `migrations.go`
    - File: `2026_01_01_000001_add_role_to_users_table.go` (`schema.Alter`: `role` enum default `requester` + indeks, `is_active` boolean default true), `..._000002_create_locations_table.go`, `..._000003_create_assets_table.go`, `..._000004_create_activity_logs_table.go`, sesuai bagian "Migrasi PostgreSQL" di design
    - Constraint CHECK (induk bukan diri sendiri, aturan building/floor/area, `warranty_until >= purchase_date`), FK `RESTRICT`, `activity_logs.entity_id` tanpa FK, dan semua indeks yang disebut design
    - Verifikasi asumsi design: FK self-reference di `schema.Create` (bila ditolak, pisah menjadi `Create` lalu `Alter`) dan `Enum` + `Default` di `schema.Alter` pada PostgreSQL
    - Jangan ubah file migrasi lama. Jalankan `laravel migrate` pada database kosong dan pada database yang sudah berisi baris `users`
    - _Requirements: 4.1, 9.9, 22.1, 22.2, 22.3, 22.4, 22.5, 22.6, 22.7, 22.8_

  - [x] 1.2 Buat dan perbarui model beserta audit helper
    - `models/user.go`: `Role` + konstanta, `IsActive`, `HasRole`, `Users` provider (`Find` dengan `is_active = true`), `Audit()` tanpa `password`/`remember_token`/timestamp, `Password` dan `RememberToken` bertag `json:"-"`
    - `models/location.go`: `LocationType`, `Level()`, `Location`, `Audit()`, `WithDescendants(locations, id)`
    - `models/asset.go`: `AssetStatus`, `Criticality`, `AssetCategories`, `Asset` (`PhotoPath` bertag `json:"-"`), `Audit()` dengan tanggal `YYYY-MM-DD`
    - `models/activity_log.go`: `FieldChange`, `ActivityLog`, `Diff(before, after)`; `Diff(nil, x)` untuk created dan `Diff(x, nil)` untuk deleted
    - Pastikan `go build .` lolos
    - _Requirements: 4.1, 9.1, 10.1, 11.1, 15.5, 15.6, 15.7, 15.9, 15.10, 16.1, 16.2, 16.4_

  - [x] 1.3 Perluas dan tambah factory
    - `database/factories/user.go`: default `Role: requester`, `IsActive: true`, state `AsAdmin`, `AsTechnician`, `AsRequester`, `Inactive`, password `"password"`
    - Baru: `factories/location.go` dan `factories/asset.go` dengan `fake.Unique()` untuk `code` dan `asset_code`, relasi `For("location", ...)`
    - _Requirements: 4.1, 9.1, 11.1_

  - [x]* 1.4 Tulis test skema dan integritas database
    - `tests/feature/schema_test.go`: duplikat `email`/`code`/`asset_code` ditolak, FK `RESTRICT` pada `parent_id`/`location_id`/`user_id`, CHECK tanggal garansi (sama dengan tanggal beli dan NULL diterima), CHECK `role`, CHECK hierarki lokasi, `activity_logs` dapat dibuat untuk `entity_id` tanpa entitas
    - _Requirements: 22.2, 22.3, 22.4, 22.5, 22.8, 9.9_

- [x] 2. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .`, `go build .`, `laravel migrate`, `go test ./...`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 3. Autentikasi, sesi, policy, dan shared props
  - [x] 3.1 Buat policy, permissions, dan helper notifikasi
    - `policies/roles.go` (`allowRoles`, `adminOnly`, `anyRole`, `staffOnly`), `policies/user.go` (`DeleteUser` dan `ChangeUserActivation` menolak akun sendiri dengan pesan dari R4.12 dan R4.13), `policies/location.go`, `policies/asset.go`
    - `policies/permissions.go`: struct `Permissions` dan `For(ctx)` dengan empat flag
    - `support/notify/notify.go`: `Toast`, `Success`, `Error` via `inertia.Flash`
    - _Requirements: 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.11, 4.12, 4.13, 5.1, 5.3, 5.4, 5.5, 19.1, 19.2_

  - [x] 3.2 Buat handler sesi, dashboard dasar, route auth, dan konfigurasi `bootstrap/app.go`
    - `handlers/sessions` (`Create`, `Store`, `Destroy`) dengan normalisasi email, `rate.PerMinute(5)` per email+IP, pesan login persis seperti R1, `auth.Login(remember)`, `rate.Clear`, `inertia.ClearHistory` saat logout
    - `handlers/dashboard.Show` menampilkan nama pengguna (statistik ditambah di task 7.4)
    - `routes/web.go`: grup guest (`/login`), grup `Authenticate` (`/`, `/logout`, `/dashboard`), fallback 404. Ganti route `/` starter ke redirect `dashboard` dan hapus route `/halo` serta import `welcome`
    - `bootstrap/app.go`: `Users` provider, `EncryptHistory: true`, `share` dengan `SharedUser{id,name,email,role}`, `auth.user`, `auth.can` (semua flag `false` bila `policies.For` gagal atau guest), pertahankan prop `status` starter
    - Konfirmasi sesi 400 hari (cookie `remember_web`, bawaan Laravel Go v0.3.0) untuk "ingat saya" dan penolakan CSRF pada `POST /logout` sesuai docs; jalankan `laravel route:list`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 1.11, 1.12, 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 5.2, 5.6, 5.9, 7.7, 7.8, 7.9, 17.13_

  - [x] 3.2a Hapus test starter `welcome_test.go`
    - Hapus `tests/feature/welcome_test.go` karena route `/` starter sudah diganti di task 3.2 dan test tersebut tidak lagi valid
    - Jalankan `go build .` dan `go vet ./...`
    - _Requirements: 3.7_

  - [x]* 3.3 Tulis test autentikasi dan shared props
    - `tests/feature/auth_test.go`: login valid, password salah, email tidak terdaftar (pesan sama), normalisasi email, akun nonaktif, sesi nonaktif berakhir, throttle 5 gagal, reset hitungan setelah sukses, validasi field kosong tidak menambah hitungan, `GET /login` sebagai pengguna masuk, logout (dan guest `POST /logout`), shared props per role dan guest (`AssertPropMissing("auth.user.password")`)
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.11, 1.12, 2.1, 2.4, 2.5, 5.2, 5.3, 5.4, 5.5, 5.6, 7.7, 7.8, 7.9_

  - [x]* 3.4 Tulis property test untuk isolasi guest dan akun nonaktif
    - `tests/feature/access_property_test.go`, generator ber-seed tetap (`math/rand/v2`), tanpa library baru
    - **Property 1: Isolasi guest**
    - **Validates: Requirements 3.1, 3.2, 3.3, 12.7**
    - **Property 3: Akun nonaktif**
    - **Validates: Requirements 1.5, 1.12, 7.7, 7.8**

- [x] 4. Checkpoint - Ensure all tests pass
  - Jalankan `go build .`, `laravel route:list`, `go test ./...`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 5. Actions dan activity logger
  - [x] 5.1 Implementasi `actions/activity.go`
    - `Action`, `Entity`, `RecordActivity` dengan span `activity.record` (`activity.action`, `activity.entity_type`, `activity.entity_id`, tanpa email/nama), status error pada span bila gagal dan error dikembalikan apa adanya, `user_id` dari `models.CurrentUser`
    - Tidak ada API update/delete untuk `activity_logs`
    - _Requirements: 15.1, 15.2, 15.12, 15.15, 21.4, 21.5, 21.6_

  - [x] 5.2 Implementasi `actions/users.go`
    - `CreateUser` (hash `hash.Make`), `UpdateUser` (password hanya bila diisi, dicatat `[redacted]`, `ErrOwnRole`, `ErrLastAdmin`), `SetUserActive` (idempoten tanpa log bila tidak berubah, `ErrLastAdmin`), `DeleteUser` (`ErrHasActivity`, `ErrLastAdmin`)
    - Pemeriksaan admin terakhir membaca baris admin aktif dengan `LockForUpdate()` + `Get` di dalam `db.Transaction`
    - _Requirements: 6.2, 6.3, 6.4, 6.10, 6.11, 6.12, 6.13, 7.1, 7.2, 7.3, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 15.2, 15.3, 15.9, 15.13_

  - [x] 5.3 Implementasi `actions/locations.go`
    - `CreateLocation`, `UpdateLocation`, `DeleteLocation`, `CheckLocationParent` dengan pesan hierarki persis seperti R9, tipe tidak berubah bila punya anak, induk bukan diri sendiri atau turunan, hapus ditolak bila punya sub-lokasi atau aset
    - _Requirements: 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 9.10, 10.4, 10.9, 10.10, 10.11, 10.12, 15.3_

  - [x] 5.4 Implementasi `actions/assets.go`
    - `CreateAsset`, `UpdateAsset` (tanpa log bila tidak ada perubahan), `DeleteAsset`, semuanya dalam `db.Transaction` bersama `RecordActivity`
    - _Requirements: 11.2, 11.3, 11.14, 11.15, 15.1, 15.3, 15.4, 15.8, 15.11_

  - [x]* 5.5 Tulis property test kelengkapan audit dan test unit `Diff`
    - `tests/feature/audit_property_test.go` dan `activity_logs_test.go`: tabel user/location/asset × create/update/delete + activate/deactivate menghasilkan tepat satu log dengan `user_id`, `entity_id`, `created_at` benar; aksi gagal (FK tidak ada) tidak meninggalkan data maupun log; update tanpa perubahan tidak menulis log; log aset tetap ada setelah aset dihapus; tanggal `YYYY-MM-DD`
    - **Property 4: Kelengkapan audit**
    - **Validates: Requirements 7.1, 7.2, 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8, 15.10, 15.11, 15.12**

  - [x]* 5.6 Tulis property test tanpa kebocoran rahasia
    - `tests/feature/secrets_property_test.go`: JSON `User`, `changes` log, prop Inertia, dan JSON `Asset` tidak memuat `password`, `remember_token`, hash bcrypt, atau `photo_path`
    - **Property 5: Tanpa kebocoran rahasia**
    - **Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**

  - [x]* 5.7 Tulis property test admin aktif tidak pernah nol
    - `tests/feature/last_admin_property_test.go`: urutan acak operasi ubah role/nonaktifkan/hapus pada sekumpulan pengguna; jumlah admin aktif tetap ≥ 1. Tambahkan skenario dua operasi bersamaan (goroutine) yang masing-masing dapat menghilangkan admin terakhir, tepat satu yang berhasil
    - **Property 7: Admin aktif tidak pernah nol**
    - **Validates: Requirements 6.10, 8.1, 8.2, 8.3, 8.4**

  - [x]* 5.8 Tulis property test hierarki lokasi
    - `tests/feature/location_property_test.go`: pembangkit pasangan (tipe, induk) acak; setiap lokasi tersimpan memenuhi `level(induk) < level(anak)`, gedung tanpa induk, tidak ada siklus
    - **Property 6: Hierarki lokasi**
    - **Validates: Requirements 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 9.10**

- [x] 6. Checkpoint - Ensure all tests pass
  - Jalankan `gofmt -l .`, `go build .`, `go vet ./...`, `go test ./...`. Tanyakan ke pengguna bila ada pertanyaan.

- [x] 7. Handler pengguna, lokasi, dan aset
  - [x] 7.1 Implementasi `handlers/users` dan `handlers/useractivations`
    - `Index` (urut `name`, `id`, 15 per halaman), `Create`, `Store`, `Edit`, `Update`, `Destroy`; `Input` dengan validasi (name maks 150, email unik dengan `Ignore`, role `rule.In`, password min 8/maks 72/`Confirmed`); `auth.Authorize` dipanggil sebelum membaca input
    - Pesan: "Kata sandi wajib diisi." saat create tanpa password; toast sukses/error persis seperti R6; `ErrLastAdmin`/`ErrOwnRole` menjadi `web.Invalid("role", ...)`; `useractivations.Store` dan `Destroy`
    - Daftarkan route `users.*` dan `users.activation.*` di `routes/web.go`; jalankan `laravel route:list`
    - _Requirements: 4.16, 4.17, 4.18, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10, 6.11, 6.12, 6.14, 6.15, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 8.1, 8.2, 8.3, 19.1, 19.2_

  - [x] 7.2 Implementasi `handlers/locations`
    - `Index` (semua lokasi urut `code`), `Show` (lokasi, jalur induk, sub-lokasi langsung, jumlah aset, 404 bila tidak ada), `Create`, `Store`, `Edit`, `Update`, `Destroy`; `Code` di-trim dan di-uppercase sebelum validasi unik; `model.Exists` untuk `parent_id`; hierarki lewat `actions.CheckLocationParent` menjadi `web.Invalid("parent_id"|"type", ...)`
    - Toast error "Lokasi masih memiliki sub-lokasi atau aset." pada hapus yang ditolak
    - Daftarkan route `locations.*`
    - _Requirements: 4.4, 4.5, 4.6, 4.16, 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7, 10.8, 10.9, 10.10, 10.11, 10.12, 10.13, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8_

  - [x] 7.3 Implementasi `handlers/assets` (tanpa foto)
    - `Index`: `Filters` via `r.QueryInto` (nilai tidak valid diabaikan, `q` > 100 diabaikan, halaman diklem ke 1..terakhir), filter status/kategori/kritikalitas, `location_id` dengan `WithDescendants`, pencarian `ILIKE` dengan `escapeLike`, `With("location")` (satu query tambahan), urut `asset_code`, 15 per halaman, `WithQueryString()`, baris `AssetRow` (`has_photo`, tanpa `photo_path`)
    - `Show`: `ShowPage` bertipe, field detail dan `activity` (deferred, 50 entri terbaru dengan `With("user")`) hanya bila `auth.Can(ViewAssetDetails)`; jalur lokasi; 404 bila tidak ada
    - `Create`, `Store`, `Edit`, `Update`, `Destroy` dengan `Input` lengkap (kecuali upload foto, ditambah di task 8.1): `AlphaDash`, unik tanpa membedakan huruf besar/kecil, `rule.In`, `AfterOrEqual`, batas panjang
    - Daftarkan route `assets.*` (tanpa route foto)
    - _Requirements: 4.7, 4.8, 4.9, 4.10, 4.11, 4.16, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8, 11.9, 11.10, 11.11, 11.12, 11.14, 11.15, 11.18, 12.13, 13.1, 13.2, 13.3, 13.4, 13.5, 13.6, 13.7, 13.8, 13.9, 13.10, 13.11, 13.12, 14.1, 14.2, 14.3, 14.4, 14.7, 14.8_

  - [x] 7.4 Tambahkan statistik deferred pada `handlers/dashboard`
    - Gunakan `inertia.RenderPage` bertipe dan `inertia.Defer` untuk jumlah aset per status (empat nilai, 0 bila kosong), hanya untuk Admin dan Technician; Requester tidak menerima prop `stats`
    - _Requirements: 17.13, 17.14, 17.15, 17.16_

  - [x]* 7.5 Tulis test pengguna
    - `tests/feature/users_test.go`: hash password dan login, email unik (ignore diri sendiri), validasi password, password kosong saat update, role tidak valid, admin tidak bisa mengubah role sendiri, aktivasi/nonaktivasi (idempoten, 404, tanpa log bila tidak berubah), `ErrLastAdmin` pada ubah role/nonaktifkan/hapus, hapus pengguna beriwayat ditolak dengan toast, pengguna tanpa riwayat dihapus dengan log `deleted`
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10, 6.11, 6.12, 6.13, 6.14, 7.1, 7.2, 7.3, 7.5, 7.6, 8.1, 8.2, 8.3_

  - [x]* 7.6 Tulis test lokasi
    - `tests/feature/locations_test.go`: tabel kombinasi (tipe, induk) valid dan tidak valid dengan pesan yang tepat, tipe tidak berubah bila punya anak, induk diri sendiri/turunan, normalisasi dan keunikan `code`, hapus ditolak bila punya anak atau aset, `Show` (jalur, anak, jumlah aset, 404)
    - _Requirements: 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 10.2, 10.3, 10.5, 10.6, 10.7, 10.8, 10.9, 10.10, 10.11, 10.12_

  - [x]* 7.7 Tulis test CRUD, filter, dan pencarian aset
    - `tests/feature/assets_test.go`: semua kasus tabel "CRUD aset" di design (kode unik setelah normalisasi, enum dan lokasi tidak valid, garansi sebelum tanggal beli, update/tanpa perubahan/hapus, filter per field dan kombinasi, filter lokasi mencakup turunan, pencarian kolom + wildcard literal, pagination 40 aset deterministik, filter tidak valid diabaikan, `AssertDeferred("activity")`, riwayat terbaru dahulu)
    - _Requirements: 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8, 11.9, 11.10, 11.11, 11.12, 11.14, 13.1, 13.2, 13.3, 13.4, 13.5, 13.6, 13.7, 13.8, 13.9, 13.10, 14.3, 14.4_

  - [x]* 7.8 Tulis property test matriks role dan minimisasi data Requester
    - `tests/feature/rbac_test.go`: tabel (role × route) termasuk route tulis dan route foto (jalankan setelah task 8.1); untuk setiap penolakan, `AssertDatabaseCount`/`AssertDatabaseMissing` memastikan `users`, `locations`, `assets`, `activity_logs` tidak berubah; Requester tidak menerima `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `notes`, `activity`, `photo_path`; Technician menerima detail dan `activity` deferred; Admin tidak bisa menghapus/menonaktifkan diri sendiri
    - **Property 2: Matriks role**
    - **Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.11, 4.12, 4.13, 4.14**
    - **Property 12: Minimisasi data Requester**
    - **Validates: Requirements 4.7, 4.9, 12.13, 14.7, 16.4**

  - [x]* 7.9 Tulis property test integritas referensial
    - `tests/feature/integrity_property_test.go`: lokasi dengan anak/aset tidak bisa dihapus, pengguna beriwayat tidak bisa dihapus, `code` dan `asset_code` unik setelah normalisasi huruf besar untuk input acak
    - **Property 8: Integritas referensial**
    - **Validates: Requirements 6.12, 10.6, 10.7, 10.9, 10.10, 10.12, 11.4, 11.5, 15.13, 22.2, 22.3**

  - [x]* 7.10 Tulis property test kebenaran filter dan keamanan pencarian
    - `tests/feature/asset_filter_property_test.go`: dataset acak ber-seed; hasil daftar sama dengan himpunan referensi yang dihitung di memori (dengan turunan lokasi), gabungan semua halaman tanpa duplikat dan terurut; `q` berisi `%`, `_`, `\`, `'`, `"` diperlakukan sebagai teks biasa
    - **Property 9: Kebenaran filter**
    - **Validates: Requirements 13.1, 13.2, 13.4, 13.5, 13.6, 13.7**
    - **Property 10: Pencarian aman**
    - **Validates: Requirements 13.3**

- [x] 8. Foto aset
  - [x] 8.1 Implementasi upload, penyajian, dan penghapusan foto
    - Perluas `assets.Input` dengan `Photo *web.Upload` (`rule.Image`, `rule.Mimes("jpg","jpeg","png","webp")`, `rule.Max(2048)`), simpan ke disk privat `local` dengan nama acak di `Store`/`Update`; foto lama dihapus hanya setelah commit; foto baru dihapus bila action gagal (`cleanupPhoto`)
    - `handlers/assetphotos.Show` (`ViewAsset`, `web.DiskFile`, 404 bila tanpa foto) dan `Destroy` (`UpdateAsset`, kosongkan `photo_path` lewat `actions.UpdateAsset`, hapus berkas, log `updated`); daftarkan route `assets.photo.*`
    - Hapus aset ikut menghapus berkas foto. Verifikasi asumsi multipart `PUT` dari design (fallback: `POST /assets/{asset}` dengan `_method`)
    - _Requirements: 11.13, 11.16, 11.14, 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8, 12.9, 12.10, 12.11, 12.12, 12.13_

  - [x]* 8.2 Tulis test foto aset
    - Tambahkan ke `assets_test.go` (`laraveltest.FakeDisk()`, `webtest.FakeImage`): upload valid, bukan gambar, > 2 MB, `TestAssetUpdateAcceptsMultipartPut`, ganti foto menghapus berkas lama, hapus foto (Admin 200/redirect, role lain 403), hapus aset menghapus foto, akses foto per role, guest diarahkan ke `/login`, 404 tanpa foto
    - _Requirements: 11.13, 11.16, 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8, 12.10, 12.11_

  - [x]* 8.3 Tulis property test konsistensi foto
    - `tests/feature/photo_property_test.go`: urutan acak create/update(dengan/ tanpa foto)/hapus foto/hapus aset, termasuk kegagalan transaksi; setelah tiap langkah `photo_path` tidak null ⇔ berkas ada di disk dan tidak ada berkas yatim
    - **Property 11: Konsistensi foto**
    - **Validates: Requirements 12.1, 12.8, 12.9, 12.10, 12.12**

- [x] 9. Telemetri
  - [x] 9.1 Implementasi `telemetry.UserSpan` dan konfigurasi OTEL
    - `telemetry/telemetry.go`: span `cmms.request` dengan `user.id` dan `user.role` saja, teruskan context ke handler, lewati tanpa span untuk guest, request tetap diteruskan bila span gagal
    - Daftarkan di `bootstrap/app.go` setelah `auth.Session`; tambahkan `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_ENDPOINT`, dan opsi sampler sebagai baris komentar `#` di `.env.example`. Jangan mengubah span otomatis framework
    - _Requirements: 21.1, 21.2, 21.3, 21.6, 21.7, 21.8, 21.9_

  - [x]* 9.2 Tulis test telemetri
    - `tests/feature/telemetry_test.go`: respons dan status sama untuk guest dan pengguna masuk, tanpa panic saat SDK dimatikan; bila memungkinkan, span `cmms.request` dan `activity.record` tidak memuat email/nama (pakai in-memory span exporter jika docs menyediakannya)
    - _Requirements: 21.1, 21.3, 21.4, 21.6, 21.7_

- [x] 10. Frontend: shell dan halaman
  - [x] 10.1 Tipe dan label
    - `resources/js/types/index.ts`: `SharedProps` (`auth.user`, `auth.can`, `flash.toast`), `Paginated<T>`, `User`, `Location`, `Asset`, `AssetRow`, `ActivityLog`
    - `resources/js/lib/labels.ts`: label Indonesia untuk role (`Admin`, `Teknisi`, `Pelapor`), status, kritikalitas, kategori, tipe lokasi, dan aksi log
    - Baca skill `inertia-frontend` dan docs Inertia v3 sebelum menulis (bentuk API layout persisten)
    - _Requirements: 17.1, 17.6_

  - [x] 10.2 Layout dan komponen bersama
    - `layouts/AppLayout.tsx`, `layouts/GuestLayout.tsx`; `components/Sidebar.tsx` (menu dari `auth.can`, drawer di bawah `lg`), `Topbar.tsx` (nama, label role, Keluar lewat `POST /logout`), `FlashToast.tsx` (validasi bentuk `toast`, `role="status"`/`"alert"`, tutup 5 detik, beberapa toast independen), `Pagination.tsx`, `Badge.tsx`, `ConfirmDialog.tsx`, `FormField.tsx`
    - Tabel dibungkus kontainer gulir horizontal
    - _Requirements: 17.2, 17.3, 17.4, 17.5, 17.6, 17.7, 17.8, 17.9, 17.10, 17.11, 17.12, 19.3, 19.4, 19.5, 19.6, 19.7, 19.8_

  - [x] 10.3 Halaman `Error`, `Auth/Login`, dan `Dashboard`
    - `Error.tsx` dengan peta judul dan pesan per status (403, 404, 419, 429, 5xx, lainnya) dan tautan "Kembali ke dashboard" ke `/dashboard`, termasuk untuk guest
    - `Auth/Login.tsx` (email, password, "ingat saya", error validasi, password dikosongkan saat gagal); `Dashboard.tsx` (nama pengguna, ringkasan status deferred dengan indikator pemuatan, tersembunyi untuk Requester)
    - Jalankan `npm run types:check`
    - _Requirements: 1.1, 1.4, 18.1, 18.2, 18.3, 18.4, 18.5, 18.6, 18.7, 18.8, 18.9, 17.13, 17.14, 17.15, 17.16_

  - [x] 10.4 Halaman pengguna
    - `Users/Index`, `Users/Create`, `Users/Edit`, `components/users/UserForm.tsx`; tombol aktifkan/nonaktifkan dengan `ConfirmDialog`, hapus dengan konfirmasi; field password tidak dikembalikan saat validasi gagal
    - _Requirements: 6.1, 6.2, 6.3, 6.5, 7.1, 7.2, 17.11, 17.12, 18.8_

  - [x] 10.5 Halaman lokasi
    - `Locations/Index` (pohon dibentuk dari daftar datar, tombol kelola mengikuti `auth.can.manage_locations`), `Locations/Show`, `Locations/Create`, `Locations/Edit`, `components/locations/LocationForm.tsx`
    - _Requirements: 10.1, 10.2, 10.14, 17.11, 17.12_

  - [x] 10.6 Halaman aset
    - `Assets/Index` dengan `AssetFilters` (`q`, status, kategori, lokasi, kritikalitas), debounce 300 ms satu request, `router.get` dengan `preserveState` dan `replace`, filter dipertahankan saat berpindah halaman; `Assets/Show` (field dasar, detail bila tersedia, skeleton riwayat saat deferred, pesan kosong, pesan error bila gagal dimuat, foto lewat `assets.photo.show`); `Assets/Create`, `Assets/Edit` dengan upload foto multipart dan tombol hapus foto; tombol kelola hanya bila `auth.can.manage_assets`
    - Jalankan `npm run types:check`, `npm run check`, `npm run build`
    - _Requirements: 11.17, 12.13, 13.13, 13.14, 14.1, 14.2, 14.4, 14.5, 14.6, 17.11, 17.12_

- [x] 11. Seeder
  - [x] 11.1 Ganti seeder bawaan dengan seeder `cmms`
    - `database/seeders/seeders.go`: tiga akun demo, 10 lokasi, dan 12 aset sesuai tabel di design; `model.FirstOrCreate` dengan kunci `email`/`code`/`asset_code` agar idempoten; hash password lewat `hash.Make`; menolak berjalan saat `cfg.App.Env` production sebelum menulis apa pun; seluruh eksekusi dalam satu transaksi; tidak memanggil `actions` (tanpa log); hapus pembuatan "Test User"
    - _Requirements: 20.1, 20.2, 20.3, 20.4, 20.5, 20.6, 20.7, 20.8, 15.14_

  - [x]* 11.2 Tulis test seeder
    - `tests/feature/seeder_test.go`: jumlah 3/10/12, login `password` berhasil dan hash tersimpan, cakupan status/kritikalitas/kategori, idempoten pada dua kali jalan, ditolak di production tanpa baris tertulis, tidak ada "Test User", `activity_logs` kosong, rollback bila satu langkah gagal
    - _Requirements: 20.1, 20.2, 20.3, 20.4, 20.5, 20.6, 20.7, 20.8, 15.14_

- [x] 12. Pembersihan starter
  - [x] 12.1 Hapus kode starter
    - Hapus `handlers/welcome/`, `resources/js/pages/Welcome.tsx`, dan `resources/js/welcome/`; pastikan tidak ada import atau referensi tersisa. Perbarui `tests/feature/api_test.go` bila bergantung pada starter
    - Tambahkan test kecil: `GET /halo` mengembalikan 404 dan `GET /` mengarah ke `/dashboard`
    - Jalankan `go build .`, `go vet ./...`, `go test ./...`
    - _Requirements: 3.4, 3.6_

- [x] 13. Final checkpoint - Ensure all tests pass
  - Jalankan berurutan: `gofmt -l .` (harus kosong), `go build .`, `go vet ./...`, `laravel migrate`, `laravel route:list` (cocokkan dengan tabel route di design), `go test ./...`, `npm run types:check`, `npm run check`, `npm run build`. Tanyakan ke pengguna bila ada pertanyaan.

## Notes

- Tugas bertanda `*` bersifat opsional (test) dan dapat dilewati untuk MVP lebih cepat. Tugas implementasi tidak pernah opsional.
- Design tidak memakai library property-based. Setiap property test ditulis sebagai test tabel dengan generator `math/rand/v2` ber-seed tetap, sesuai bagian Testing Strategy.
- Setiap task merujuk granular ke acceptance criteria di `requirements.md`.
- Checkpoint memastikan validasi bertahap lewat `go build .`, `laravel migrate`, `laravel route:list`, `go test ./...`, dan `npm run types:check`.
- Workflow ini hanya menghasilkan rencana. Implementasi dimulai dengan membuka `tasks.md` lalu menekan "Start task".

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["1.3", "1.4"] },
    { "id": 3, "tasks": ["3.1", "5.1", "10.1", "11.1"] },
    { "id": 4, "tasks": ["3.2", "5.2", "5.3", "5.4", "10.2", "11.2"] },
    { "id": 5, "tasks": ["3.2a"] },
    { "id": 6, "tasks": ["3.3", "3.4", "5.5", "5.6", "5.7", "5.8", "7.1", "9.1", "10.3", "12.1"] },
    { "id": 7, "tasks": ["7.2", "7.4", "7.5", "9.2", "10.4"] },
    { "id": 8, "tasks": ["7.3", "7.6", "10.5"] },
    { "id": 9, "tasks": ["8.1", "7.7", "7.9", "7.10", "10.6"] },
    { "id": 10, "tasks": ["8.2", "8.3", "7.8"] }
  ]
}
```
