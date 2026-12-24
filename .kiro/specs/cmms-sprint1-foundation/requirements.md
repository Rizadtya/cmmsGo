# Requirements Document

## Introduction

Sprint 1 membangun fondasi aplikasi CMMS: autentikasi berbasis sesi, tiga role (Admin, Technician, Requester) dengan otorisasi lewat policy, manajemen pengguna, hierarki lokasi, manajemen aset dengan foto opsional, audit trail `activity_logs`, shell UI berbahasa Indonesia, seeder demo, dan observability dasar dengan OpenTelemetry. Requirements ini diturunkan dari `design.md` pada spec yang sama.

Di luar cakupan: reset/ubah password, verifikasi email, halaman profil, work order, jadwal PM, suku cadang, analitik, Reverb/WebSocket, workflow durable, dan soft delete.

## Glossary

- **CMMS**: Aplikasi Computerized Maintenance Management System yang dibangun dalam spec ini.
- **System**: Aplikasi CMMS secara keseluruhan (backend Laravel Go dan frontend Inertia).
- **Auth_Service**: Komponen autentikasi (`handlers/sessions`, `auth.Session`, `models.Users`).
- **Policy_Engine**: Paket `policies/` yang berisi ability bertipe `auth.Ability[models.User]`.
- **Permission_Provider**: Fungsi `policies.For` yang menghitung flag izin untuk shared props.
- **User_Manager**: Komponen manajemen pengguna (`handlers/users`, `handlers/useractivations`, `actions/users.go`).
- **Location_Manager**: Komponen manajemen lokasi (`handlers/locations`, `actions/locations.go`).
- **Asset_Manager**: Komponen manajemen aset (`handlers/assets`, `actions/assets.go`).
- **Asset_Photo_Service**: Komponen penyimpanan dan penyajian foto aset (`handlers/assetphotos`).
- **Activity_Logger**: Fungsi `actions.RecordActivity` yang menulis baris `activity_logs`.
- **Telemetry_Middleware**: Middleware `telemetry.UserSpan`.
- **Seeder**: Seeder `cmms` di `database/seeders`.
- **UI_Shell**: Layout aplikasi (`AppLayout`, `GuestLayout`, `Sidebar`, `Topbar`, `FlashToast`).
- **Error_Page**: Halaman `Error.tsx`.
- **Admin**: Pengguna dengan `role = admin`.
- **Technician**: Pengguna dengan `role = technician`.
- **Requester**: Pengguna dengan `role = requester`.
- **Guest**: Pengunjung tanpa sesi valid, atau dengan sesi milik akun nonaktif.
- **Active_Admin**: Pengguna dengan `role = admin` dan `is_active = true`.
- **Location_Level**: Tingkat tipe lokasi: `building` = 1, `floor` = 2, `area` = 3.
- **Asset_Code**: Nilai kolom `assets.asset_code`, unik, disimpan dalam huruf besar.
- **Location_Code**: Nilai kolom `locations.code`, unik, disimpan dalam huruf besar.
- **Basic_Asset_Fields**: `asset_code`, `name`, `category`, `status`, `criticality`, jalur lokasi, dan `has_photo`.
- **Detail_Asset_Fields**: `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, dan `notes`.
- **Activity_Entry**: Satu baris `activity_logs` dengan `user_id`, `action`, `entity_type`, `entity_id`, `changes`, dan `created_at`.
- **Audited_Entity**: Record `user`, `location`, atau `asset`.
- **Toast**: Pesan flash `{type, message}` dengan `type` bernilai `success` atau `error`.

## Requirements

### Requirement 1: Login

**User Story:** As a pengguna terdaftar, I want masuk dengan email dan kata sandi, so that saya dapat mengakses fitur sesuai role saya.

#### Acceptance Criteria

1. WHEN Guest membuka `/login`, THE Auth_Service SHALL menampilkan halaman `Auth/Login` yang berisi field `email`, field `password`, dan opsi "ingat saya".
2. WHEN pengguna dengan `is_active = true` mengirim email dan kata sandi yang benar, THE Auth_Service SHALL membuat sesi baru dan mengarahkan pengguna ke URL tujuan semula, atau ke `dashboard` bila tidak ada URL tujuan.
3. WHEN pengguna mengirim email, THE Auth_Service SHALL menghapus spasi di awal dan akhir email, lalu mengubahnya ke huruf kecil sebelum pencocokan.
4. IF email atau kata sandi tidak cocok dengan akun mana pun, THEN THE Auth_Service SHALL menolak login, tidak membuat sesi, mempertahankan nilai field `email` pada form, mengosongkan field `password`, dan menampilkan pesan "Email atau kata sandi salah." pada field `email`.
5. IF kredensial benar dan akun memiliki `is_active = false`, THEN THE Auth_Service SHALL menolak login, tidak membuat sesi, dan menampilkan pesan "Akun Anda dinonaktifkan. Hubungi administrator." pada field `email`.
6. IF kredensial salah, THEN THE Auth_Service SHALL menampilkan pesan yang sama persis untuk email yang terdaftar maupun tidak terdaftar.
7. IF field `email` kosong, lebih dari 255 karakter, atau bukan format email, atau field `password` kosong, THEN THE Auth_Service SHALL menampilkan error validasi pada field yang bersangkutan tanpa mencoba autentikasi dan tanpa menambah hitungan percobaan gagal.
8. IF jumlah percobaan login gagal untuk kombinasi email dan alamat IP yang sama sudah mencapai 5 dalam jendela 60 detik, THEN THE Auth_Service SHALL menolak percobaan ke-6 dan berikutnya tanpa memeriksa kredensial, dengan pesan "Terlalu banyak percobaan. Coba lagi beberapa saat." pada field `email`, sampai hitungan percobaan gagal dalam jendela 60 detik turun di bawah 5.
9. WHEN login berhasil, THE Auth_Service SHALL mereset hitungan percobaan gagal untuk kombinasi email dan alamat IP tersebut menjadi 0.
10. WHERE pengguna mencentang opsi "ingat saya", THE Auth_Service SHALL membuat sesi persisten yang tetap valid setelah browser ditutup selama 400 hari sejak login terakhir.

   > Catatan: masa 400 hari adalah batasan bawaan framework Laravel Go v0.3.0 (cookie `remember_web` berumur 400 hari dan tidak dapat dikonfigurasi).
11. WHILE pengguna memiliki sesi valid, WHEN pengguna membuka `/login`, THE Auth_Service SHALL mengarahkan pengguna ke `dashboard` tanpa menampilkan halaman `Auth/Login`.
12. IF pengguna dengan sesi valid memiliki `is_active = false`, THEN THE Auth_Service SHALL mengakhiri sesi tersebut dan mengarahkan pengguna ke `/login`.

### Requirement 2: Logout

**User Story:** As a pengguna yang sudah masuk, I want keluar dari aplikasi, so that akun saya aman di perangkat bersama.

#### Acceptance Criteria

1. WHEN pengguna terautentikasi mengirim `POST /logout`, THE Auth_Service SHALL mengakhiri sesi pengguna tersebut, membatalkan cookie sesi yang digunakan, dan mengarahkan pengguna ke halaman `login`.
2. WHEN logout berhasil, THE Auth_Service SHALL menginstruksikan browser untuk menghapus riwayat halaman Inertia yang tersimpan, sehingga tombol "Kembali" pada browser tidak menampilkan data halaman terautentikasi sebelumnya.
3. THE System SHALL mengenkripsi riwayat halaman Inertia yang tersimpan di browser pada setiap halaman terautentikasi.
4. WHEN sesi telah berakhir, THE System SHALL memperlakukan setiap request berikutnya yang membawa cookie sesi lama sebagai request Guest, menolak akses ke halaman terautentikasi, dan mengarahkan request tersebut ke halaman `login`.
5. IF pengguna Guest (tanpa sesi valid) mengirim `POST /logout`, THEN THE Auth_Service SHALL tidak mengubah data apa pun dan mengarahkan pengguna ke halaman `login`.
6. IF permintaan `POST /logout` tidak menyertakan token CSRF yang valid, THEN THE Auth_Service SHALL menolak permintaan tersebut, mempertahankan sesi pengguna tetap aktif, dan menampilkan indikasi kesalahan bahwa permintaan tidak valid.

### Requirement 3: Proteksi route dan isolasi Guest

**User Story:** As a pemilik sistem, I want semua halaman data hanya dapat dibuka setelah login, so that data fasilitas tidak terbuka untuk umum.

#### Acceptance Criteria

1. IF Guest membuka route di grup `Authenticate` dengan request halaman (non-JSON), THEN THE System SHALL mengarahkan Guest ke `/login`, menyimpan URL tujuan semula agar dapat dipakai kembali setelah login berhasil, dan tidak menjalankan handler route tersebut.
2. IF Guest mengirim request JSON ke route di grup `Authenticate`, THEN THE System SHALL membalas dengan status 401, tidak menyertakan data aplikasi pada body respons, dan tidak menjalankan handler route tersebut.
3. IF sesi pengguna sudah berakhir atau tidak valid saat pengguna membuka route di grup `Authenticate`, THEN THE System SHALL memperlakukan pengguna sebagai Guest sesuai kriteria 1 atau 2.
4. WHEN pengguna terautentikasi membuka `/`, THE System SHALL mengarahkan pengguna ke route `dashboard`.
5. WHEN pengguna terautentikasi dengan role Admin, Technician, atau Requester membuka route `dashboard`, THE System SHALL menampilkan halaman `Dashboard` dengan status 200.
6. WHEN pengguna terautentikasi membuka path yang tidak terdaftar sebagai route, THE System SHALL membalas dengan status 404.
7. THE System SHALL tidak lagi memiliki route `/halo`, handler `welcome`, halaman `Welcome.tsx`, dan `welcome_test.go` bawaan starter, sehingga request ke `/halo` membalas dengan status 404 dan `go build .` serta `go test ./...` berhasil tanpa error.

### Requirement 4: Otorisasi berbasis role dan policy

**User Story:** As a administrator, I want hak akses dibatasi menurut role, so that setiap pengguna hanya melakukan aksi yang menjadi wewenangnya.

#### Acceptance Criteria

1. THE System SHALL menyimpan role pengguna pada kolom `users.role` dengan tepat satu nilai dari `admin`, `technician`, atau `requester`, dengan nilai bawaan `requester` saat role tidak diberikan pada pembuatan pengguna.
2. WHEN pengguna terautentikasi dengan role Admin meminta aksi lihat, buat, ubah, hapus, atau ubah status aktif akun pada pengguna, THE Policy_Engine SHALL mengizinkan aksi tersebut.
3. IF pengguna terautentikasi dengan role Technician atau Requester meminta aksi lihat, buat, ubah, hapus, atau ubah status aktif akun pada pengguna, THEN THE Policy_Engine SHALL menolak dengan status 403 dan tidak mengubah data apa pun.
4. WHEN pengguna terautentikasi dengan role Admin, Technician, atau Requester meminta daftar atau detail lokasi, THE Policy_Engine SHALL mengizinkan aksi tersebut.
5. IF pengguna terautentikasi dengan role Technician atau Requester meminta aksi buat, ubah, atau hapus lokasi, THEN THE Policy_Engine SHALL menolak dengan status 403 dan tidak mengubah baris apa pun di `locations`.
6. WHEN pengguna terautentikasi dengan role Admin meminta aksi buat, ubah, atau hapus lokasi, THE Policy_Engine SHALL mengizinkan aksi tersebut.
7. WHEN pengguna terautentikasi dengan role Admin, Technician, atau Requester meminta daftar aset, THE Policy_Engine SHALL mengizinkan aksi tersebut dan SHALL hanya menyertakan Basic_Asset_Fields pada respons untuk Requester.
8. WHEN pengguna terautentikasi dengan role Admin atau Technician meminta Detail_Asset_Fields atau riwayat aktivitas aset, THE Policy_Engine SHALL mengizinkan aksi tersebut.
9. IF pengguna terautentikasi dengan role Requester meminta Detail_Asset_Fields atau riwayat aktivitas aset, THEN THE Policy_Engine SHALL menolak dengan status 403 dan tidak menyertakan data tersebut pada respons.
10. WHEN pengguna terautentikasi dengan role Admin meminta aksi buat, ubah, hapus aset, atau hapus foto aset, THE Policy_Engine SHALL mengizinkan aksi tersebut.
11. IF pengguna terautentikasi dengan role Technician atau Requester meminta aksi buat, ubah, hapus aset, atau hapus foto aset, THEN THE Policy_Engine SHALL menolak dengan status 403 dan tidak mengubah baris apa pun di `assets`.
12. IF Admin menghapus pengguna dengan ID yang sama dengan ID Admin tersebut, THEN THE Policy_Engine SHALL menolak aksi dengan pesan "Anda tidak dapat menghapus akun sendiri." dan tidak menghapus baris apa pun di `users`.
13. IF Admin mengubah status aktif akun dengan ID yang sama dengan ID Admin tersebut, THEN THE Policy_Engine SHALL menolak aksi dengan pesan "Anda tidak dapat menonaktifkan akun sendiri." dan mempertahankan status aktif akun tersebut.
14. IF pengguna terautentikasi yang tidak berhak memanggil route tulis, THEN THE System SHALL membalas dengan status 403 dan tidak mengubah baris apa pun di `users`, `locations`, `assets`, maupun `activity_logs`.
15. IF permintaan ke route yang dilindungi dikirim tanpa sesi terautentikasi, THEN THE System SHALL menolak permintaan tanpa menjalankan aksi dan tanpa mengubah baris apa pun di `users`, `locations`, `assets`, maupun `activity_logs`.
16. THE System SHALL memanggil `auth.Authorize` pada setiap handler yang menulis data dan setiap handler yang membaca data sensitif, sebelum handler membaca input permintaan atau menjalankan aksi.
17. WHEN permintaan mengirim payload dengan field `role`, THE User_Manager SHALL menerima nilai `role` hanya setelah Policy_Engine mengizinkan aksi tersebut dan nilai tepat sama dengan `admin`, `technician`, atau `requester`.
18. IF payload berisi field `role` dengan nilai selain `admin`, `technician`, atau `requester`, THEN THE User_Manager SHALL menolak permintaan dengan galat validasi pada field `role` dan tidak mengubah baris apa pun di `users`.

### Requirement 5: Shared props permission

**User Story:** As a pengguna, I want menu dan tombol hanya menampilkan aksi yang boleh saya lakukan, so that antarmuka tidak membingungkan.

#### Acceptance Criteria

1. WHEN sebuah request Inertia diproses, THE Permission_Provider SHALL menghitung flag boolean `manage_users`, `manage_locations`, `manage_assets`, dan `view_asset_details` dengan memanggil policy yang sesuai di `policies/` untuk pengguna pada request tersebut.
2. WHEN sebuah request Inertia diproses, THE System SHALL menyertakan `auth.user` yang hanya berisi `id`, `name`, `email`, dan `role` (tanpa field lain seperti password atau remember token) serta `auth.can` yang berisi tepat empat flag dari kriteria 1 pada shared props.
3. WHEN pengguna yang terautentikasi adalah Admin, THE Permission_Provider SHALL menghasilkan nilai `true` untuk keempat flag.
4. WHEN pengguna yang terautentikasi adalah Technician, THE Permission_Provider SHALL menghasilkan `view_asset_details = true` dan `false` untuk `manage_users`, `manage_locations`, dan `manage_assets`.
5. WHEN pengguna yang terautentikasi adalah Requester, THE Permission_Provider SHALL menghasilkan `false` untuk keempat flag.
6. WHEN request Inertia berasal dari Guest (tanpa sesi autentikasi), THE System SHALL mengirim `auth.user = null` dan `false` untuk keempat flag pada `auth.can`.
7. THE System SHALL menegakkan otorisasi pada setiap aksi tulis dan akses data sensitif di server melalui policy, dengan hasil yang tidak dipengaruhi oleh nilai `auth.can` atau data apa pun yang dikirim browser.
8. IF pengguna mengirim request ke aksi yang tidak diizinkan policy (termasuk saat flag `auth.can` pada browser dimanipulasi), THEN THE System SHALL menolak request tersebut dengan respons penolakan akses, dan THE System SHALL tidak mengubah data apa pun.
9. IF pemanggilan policy gagal saat menghitung flag (misalnya karena error internal), THEN THE Permission_Provider SHALL menetapkan `false` untuk seluruh flag pada request tersebut dan THE System SHALL tetap merender halaman tanpa menampilkan aksi yang dibatasi.

### Requirement 6: Manajemen pengguna oleh Admin

**User Story:** As a Admin, I want membuat, melihat, mengubah, dan menghapus pengguna, so that saya dapat mengelola akses ke CMMS.

#### Acceptance Criteria

1. WHEN Admin membuka `users.index`, THE User_Manager SHALL menampilkan daftar pengguna terurut menaik menurut `name` (urutan kedua menurut `id` menaik) dengan 15 baris per halaman.
2. WHEN Admin mengirim form pengguna baru yang valid, THE User_Manager SHALL menyimpan pengguna dengan `is_active = true` dan kata sandi ter-hash, mencatat Activity_Entry `created` dengan `user_id` Admin dan timestamp, lalu mengarahkan ke `users.index` dengan Toast sukses "Pengguna berhasil dibuat."
3. WHEN Admin mengirim form ubah pengguna yang valid, THE User_Manager SHALL menyimpan perubahan tanpa mengubah nilai `is_active`, mencatat Activity_Entry `updated` dengan `user_id` Admin dan timestamp, lalu mengarahkan ke `users.index` dengan Toast sukses "Pengguna berhasil diperbarui."
4. WHEN Admin mengirim form ubah pengguna yang valid dengan field `password` kosong, THE User_Manager SHALL mempertahankan hash kata sandi yang ada tanpa perubahan.
5. IF Admin mengirim form pengguna baru dengan field `password` kosong, THEN THE User_Manager SHALL menolak input dengan pesan "Kata sandi wajib diisi." pada field `password` dan tidak menyimpan pengguna.
6. IF `name` kosong atau lebih dari 150 karakter, THEN THE User_Manager SHALL menolak input dengan error validasi pada field `name` dan tidak menyimpan perubahan.
7. IF `email` kosong, bukan format email, lebih dari 255 karakter, atau sudah dipakai pengguna lain (tidak termasuk pengguna yang sedang diubah), THEN THE User_Manager SHALL menolak input dengan error validasi pada field `email` dan tidak menyimpan perubahan.
8. IF `password` yang diisi kurang dari 8 karakter, lebih dari 72 karakter, atau konfirmasinya tidak cocok, THEN THE User_Manager SHALL menolak input dengan error validasi pada field `password` dan tidak menyimpan perubahan.
9. IF `role` kosong atau bukan salah satu dari `admin`, `technician`, `requester`, THEN THE User_Manager SHALL menolak input dengan error validasi pada field `role` dan tidak menyimpan perubahan.
10. IF Admin mengubah `role` akunnya sendiri menjadi nilai yang berbeda dari `role` saat ini, THEN THE User_Manager SHALL menolak perubahan dengan error validasi pada field `role` dan tidak menyimpan perubahan apa pun pada form tersebut.
11. WHEN Admin menghapus pengguna lain yang tidak memiliki Activity_Entry, THE User_Manager SHALL menghapus pengguna, mencatat Activity_Entry `deleted` dengan `user_id` Admin dan timestamp, lalu mengarahkan ke `users.index` dengan Toast sukses.
12. IF Admin menghapus pengguna yang memiliki Activity_Entry, THEN THE User_Manager SHALL membatalkan penghapusan, mempertahankan seluruh data pengguna, dan menampilkan Toast error "Pengguna memiliki riwayat aktivitas. Nonaktifkan akun sebagai gantinya."
13. THE User_Manager SHALL menyimpan kata sandi hanya dalam bentuk hash bcrypt dan tidak pernah menampilkan atau mengembalikan hash maupun kata sandi asli pada halaman mana pun.
14. IF Admin menghapus akunnya sendiri, THEN THE User_Manager SHALL membatalkan penghapusan, mempertahankan data, dan menampilkan Toast error yang menyatakan akun sendiri tidak dapat dihapus.
15. IF pengguna dengan role `technician` atau `requester`, atau pengunjung tanpa sesi, mengakses aksi `users.index`, buat, lihat, ubah, atau hapus pengguna, THEN THE User_Manager SHALL menolak akses dan tidak membaca atau mengubah data pengguna.

### Requirement 7: Aktivasi dan nonaktivasi akun

**User Story:** As a Admin, I want menonaktifkan dan mengaktifkan kembali akun pengguna, so that saya dapat mencabut akses tanpa menghilangkan riwayat.

#### Acceptance Criteria

1. WHEN Admin mengirim `POST /users/{user}/activation` untuk akun dengan `is_active = false`, THE User_Manager SHALL mengubah `is_active` menjadi `true` dan mencatat satu Activity_Entry `activated` yang memuat `user_id` Admin pelaku, ID akun target, dan timestamp, dalam satu transaksi database yang sama dengan perubahan `is_active`.
2. WHEN Admin mengirim `DELETE /users/{user}/activation` untuk akun dengan `is_active = true`, THE User_Manager SHALL mengubah `is_active` menjadi `false` dan mencatat satu Activity_Entry `deactivated` yang memuat `user_id` Admin pelaku, ID akun target, dan timestamp, dalam satu transaksi database yang sama dengan perubahan `is_active`.
3. WHEN Admin mengirim `POST /users/{user}/activation` untuk akun yang sudah `is_active = true`, atau `DELETE /users/{user}/activation` untuk akun yang sudah `is_active = false`, THE User_Manager SHALL mempertahankan nilai `is_active` tanpa perubahan, tidak membuat Activity_Entry baru, dan mengembalikan respons sukses (idempoten).
4. IF pengguna yang mengirim `POST` atau `DELETE /users/{user}/activation` bukan Admin, THEN THE User_Manager SHALL menolak request dengan respons terlarang, mempertahankan nilai `is_active`, dan tidak membuat Activity_Entry.
5. IF Admin mengirim `DELETE /users/{user}/activation` untuk akunnya sendiri, THEN THE User_Manager SHALL menolak request dengan pesan kesalahan yang menyatakan Admin tidak dapat menonaktifkan akunnya sendiri, mempertahankan `is_active = true`, dan tidak membuat Activity_Entry.
6. IF `{user}` pada `POST` atau `DELETE /users/{user}/activation` tidak merujuk ke akun yang ada, THEN THE User_Manager SHALL mengembalikan respons tidak ditemukan tanpa mengubah data apa pun dan tanpa membuat Activity_Entry.
7. WHILE akun memiliki `is_active = false`, THE Auth_Service SHALL memperlakukan sesi lama akun tersebut sebagai Guest pada request berikutnya, dengan batas maksimal 1 request setelah `is_active` berubah menjadi `false`.
8. WHILE akun memiliki `is_active = false`, WHEN pemilik akun mengirim login dengan kredensial yang benar, THE Auth_Service SHALL menolak login, tidak membuat sesi baru, dan menampilkan pesan kesalahan yang menyatakan akun nonaktif.
9. WHEN Admin mengaktifkan kembali akun, THE Auth_Service SHALL mengizinkan akun tersebut login dengan kredensial yang benar dan membuat sesi baru pada percobaan login berikutnya.

### Requirement 8: Perlindungan Admin aktif terakhir

**User Story:** As a pemilik sistem, I want selalu ada minimal satu Admin aktif, so that sistem tidak kehilangan akses administrasi.

#### Acceptance Criteria

1. IF operasi ubah role akan membuat jumlah Active_Admin menjadi nol (termasuk saat Admin mengubah role dirinya sendiri), THEN THE User_Manager SHALL menolak operasi dengan error pada field `role` yang menyatakan bahwa minimal satu Admin aktif harus tetap ada, dan mempertahankan seluruh data pengguna tanpa perubahan.
2. IF operasi nonaktifkan akun akan membuat jumlah Active_Admin menjadi nol (termasuk saat Admin menonaktifkan akunnya sendiri), THEN THE User_Manager SHALL menolak operasi dengan pesan error yang menyatakan bahwa minimal satu Admin aktif harus tetap ada, dan mempertahankan seluruh data pengguna tanpa perubahan.
3. IF operasi hapus pengguna akan membuat jumlah Active_Admin menjadi nol (termasuk saat Admin menghapus akunnya sendiri), THEN THE User_Manager SHALL menolak operasi dengan pesan error yang menyatakan bahwa minimal satu Admin aktif harus tetap ada, dan mempertahankan seluruh data pengguna tanpa perubahan.
4. WHEN dua operasi pengguna yang masing-masing dapat menghilangkan Active_Admin terakhir dijalankan bersamaan, THE User_Manager SHALL membiarkan tepat satu operasi berhasil dan menolak operasi lainnya dengan error yang sama seperti kriteria 1, 2, atau 3 sesuai jenis operasinya, dengan mengunci baris Active_Admin di dalam transaksi sehingga jumlah Active_Admin setelah kedua operasi selesai minimal satu.
5. WHEN operasi ubah role, nonaktifkan akun, atau hapus pengguna dijalankan dan jumlah Active_Admin setelah operasi tetap minimal satu, THE User_Manager SHALL memproses operasi tersebut seperti biasa.
6. WHEN operasi ubah role, nonaktifkan akun, atau hapus pengguna dijalankan pada pengguna yang bukan Active_Admin, THE User_Manager SHALL memproses operasi tersebut tanpa pembatasan dari aturan Admin aktif terakhir.

### Requirement 9: Hierarki lokasi

**User Story:** As a Admin, I want lokasi tersusun dalam hierarki gedung, lantai, dan area, so that aset dapat ditempatkan secara terstruktur.

#### Acceptance Criteria

1. THE System SHALL menyimpan setiap lokasi dengan `type` bernilai tepat salah satu dari `building`, `floor`, atau `area`.
2. IF Admin menyimpan lokasi dengan `type` selain `building`, `floor`, atau `area`, THEN THE Location_Manager SHALL menolak input dengan pesan kesalahan pada field `type` dan tidak menyimpan perubahan apa pun.
3. IF `type` adalah `building` dan `parent_id` terisi, THEN THE Location_Manager SHALL menolak input dengan pesan "Gedung tidak boleh memiliki induk." pada field `parent_id` dan tidak menyimpan perubahan apa pun.
4. IF `type` adalah `floor` dan `parent_id` kosong atau induk tidak bertipe `building`, THEN THE Location_Manager SHALL menolak input dengan pesan "Lantai harus berada di dalam gedung." pada field `parent_id` dan tidak menyimpan perubahan apa pun.
5. IF `type` adalah `area` dan `parent_id` kosong atau induk tidak bertipe `floor` atau `building`, THEN THE Location_Manager SHALL menolak input dengan pesan "Area harus berada di dalam lantai atau gedung." pada field `parent_id` dan tidak menyimpan perubahan apa pun.
6. IF `parent_id` tidak merujuk ke lokasi yang ada, THEN THE Location_Manager SHALL menolak input dengan pesan "Induk tidak valid." pada field `parent_id` dan tidak menyimpan perubahan apa pun.
7. IF `parent_id` sama dengan ID lokasi yang diubah, THEN THE Location_Manager SHALL menolak input dengan pesan "Induk tidak valid." pada field `parent_id` dan tidak menyimpan perubahan apa pun.
8. IF Admin mengubah `type` lokasi yang memiliki sedikitnya 1 sub-lokasi, THEN THE Location_Manager SHALL menolak input dengan pesan "Tipe tidak dapat diubah karena lokasi memiliki sub-lokasi." pada field `type` dan mempertahankan `type` semula.
9. THE System SHALL menegakkan di database bahwa `parent_id` tidak sama dengan `id`, lokasi bertipe `building` memiliki `parent_id` kosong, dan lokasi bertipe `floor` atau `area` memiliki `parent_id` terisi.
10. THE Location_Manager SHALL menjamin bahwa untuk setiap lokasi dengan induk, Location_Level induk lebih kecil daripada Location_Level lokasi tersebut (`building` = 1, `floor` = 2, `area` = 3), sehingga graf `parent_id` tidak memiliki siklus dan kedalaman hierarki paling banyak 3 tingkat.

### Requirement 10: CRUD lokasi

**User Story:** As a Admin, I want mengelola lokasi, and as Technician atau Requester, I want melihat lokasi, so that kami dapat memilih dan mencari lokasi aset.

#### Acceptance Criteria

1. WHEN pengguna terautentikasi membuka `locations.index`, THE Location_Manager SHALL mengirim seluruh lokasi (id, `code`, `name`, `type`, `parent_id`) terurut menurut `code` secara menaik agar frontend dapat membentuk pohon lokasi.
2. WHEN pengguna terautentikasi membuka `locations.show` untuk lokasi yang ada, THE Location_Manager SHALL menampilkan lokasi, jalur induk dari lokasi akar sampai induk langsung, sub-lokasi langsung, dan jumlah aset yang `location_id`-nya sama dengan lokasi tersebut.
3. IF pengguna membuka `locations.show` untuk lokasi yang tidak ada, THEN THE Location_Manager SHALL menampilkan halaman tidak ditemukan dan tidak menampilkan data lokasi apa pun.
4. WHEN Admin mengirim form lokasi yang valid, THE Location_Manager SHALL menyimpan lokasi, mencatat Activity_Entry `created` atau `updated` dengan `user_id` dan timestamp, dan menampilkan Toast sukses.
5. IF `name` kosong atau lebih dari 150 karakter, THEN THE Location_Manager SHALL menolak input dengan error validasi pada field `name` dan tidak mengubah data lokasi.
6. IF `code` kosong, lebih dari 50 karakter, atau sudah dipakai lokasi lain, THEN THE Location_Manager SHALL menolak input dengan error validasi pada field `code` dan tidak mengubah data lokasi.
7. WHEN Admin mengirim `code`, THE Location_Manager SHALL menghapus spasi di awal dan akhir, lalu mengubahnya ke huruf besar sebelum validasi keunikan dan penyimpanan.
8. IF `type` bukan salah satu dari `building`, `floor`, `area`, THEN THE Location_Manager SHALL menolak input dengan error validasi pada field `type` dan tidak mengubah data lokasi.
9. IF `parent_id` terisi dan tidak merujuk ke lokasi yang ada, THEN THE Location_Manager SHALL menolak input dengan error validasi pada field `parent_id` dan tidak mengubah data lokasi.
10. IF Admin mengubah lokasi dengan `parent_id` berisi id lokasi itu sendiri atau id salah satu turunannya, THEN THE Location_Manager SHALL menolak input dengan error validasi pada field `parent_id` dan tidak mengubah data lokasi.
11. WHEN Admin menghapus lokasi tanpa sub-lokasi dan tanpa aset, THE Location_Manager SHALL menghapus lokasi, mencatat Activity_Entry `deleted` dengan `user_id` dan timestamp, dan menampilkan Toast sukses.
12. IF Admin menghapus lokasi yang masih memiliki sub-lokasi atau aset, THEN THE Location_Manager SHALL membatalkan penghapusan, mempertahankan seluruh data lokasi, sub-lokasi, dan aset, tidak mencatat Activity_Entry `deleted`, dan menampilkan Toast error "Lokasi masih memiliki sub-lokasi atau aset."
13. IF Technician atau Requester mengirim permintaan tambah, ubah, atau hapus lokasi, THEN THE Location_Manager SHALL menolak permintaan dengan respons akses ditolak dan tidak mengubah data lokasi.
14. WHILE pengguna adalah Technician atau Requester, THE UI_Shell SHALL menyembunyikan tombol tambah, ubah, dan hapus lokasi.

### Requirement 11: Data aset

**User Story:** As a Admin, I want membuat dan memelihara data aset yang lengkap, so that seluruh peralatan fasilitas tercatat dengan benar.

#### Acceptance Criteria

1. THE Asset_Manager SHALL menyimpan aset dengan field `asset_code`, `name`, `category`, `location_id`, `status`, `criticality`, `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `photo_path`, dan `notes`, dengan `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `photo_path`, dan `notes` bersifat opsional.
2. WHEN Admin mengirim form tambah aset yang valid, THE Asset_Manager SHALL menyimpan aset, mencatat Activity_Entry `created` dengan `user_id` Admin dan timestamp, dan mengarahkan ke `assets.show` dengan Toast sukses "Aset berhasil dibuat."
3. WHEN Admin mengirim form ubah aset yang valid, THE Asset_Manager SHALL menyimpan perubahan, mencatat Activity_Entry `updated` dengan `user_id` Admin dan timestamp (termasuk perubahan `status` aset), dan menampilkan Toast sukses "Aset berhasil diperbarui."
4. WHEN Admin mengirim `asset_code`, THE Asset_Manager SHALL menghapus spasi di awal dan akhir, lalu mengubahnya ke huruf besar sebelum validasi keunikan dan penyimpanan.
5. IF `asset_code` kosong, lebih dari 50 karakter, mengandung karakter selain huruf A-Z, angka 0-9, tanda hubung, dan garis bawah, atau sudah dipakai aset lain (tidak membedakan huruf besar/kecil, dan tidak menghitung aset yang sedang diubah), THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `asset_code`, tidak menyimpan perubahan apa pun, dan mempertahankan nilai yang telah diisi pada form.
6. IF `name` kosong atau lebih dari 150 karakter, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `name`, tidak menyimpan perubahan apa pun, dan mempertahankan nilai yang telah diisi pada form.
7. IF `category` kosong atau bukan salah satu dari `production_machine`, `hvac`, `electrical`, `utility`, `vehicle`, `it_network`, `other`, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `category`, dan tidak menyimpan perubahan apa pun.
8. IF `location_id` kosong atau tidak merujuk ke lokasi yang ada, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `location_id`, dan tidak menyimpan perubahan apa pun.
9. IF `status` kosong atau bukan salah satu dari `operational`, `maintenance`, `down`, `retired`, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `status`, dan tidak menyimpan perubahan apa pun.
10. IF `criticality` kosong atau bukan salah satu dari `low`, `medium`, `high`, `critical`, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `criticality`, dan tidak menyimpan perubahan apa pun.
11. IF `brand`, `model`, atau `serial_number` lebih dari 100 karakter, atau `notes` lebih dari 2000 karakter, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field yang bersangkutan, dan tidak menyimpan perubahan apa pun.
12. IF `purchase_date` atau `warranty_until` bukan tanggal valid berformat YYYY-MM-DD, atau `warranty_until` lebih awal daripada `purchase_date` ketika keduanya diisi, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field `warranty_until` (atau `purchase_date` jika formatnya yang tidak valid), dan tidak menyimpan perubahan apa pun.
13. IF berkas foto yang diunggah bukan berformat JPG, PNG, atau WebP, atau berukuran lebih dari 2 MB, THEN THE Asset_Manager SHALL menolak input dengan error validasi pada field foto, tidak menyimpan perubahan apa pun, dan mempertahankan foto yang sudah ada.
14. WHEN Admin menghapus aset, THE Asset_Manager SHALL menghapus aset dan foto terkait dalam satu operasi, mencatat Activity_Entry `deleted` dengan `user_id` Admin dan timestamp, dan menampilkan Toast sukses.
15. IF penghapusan aset gagal, THEN THE Asset_Manager SHALL mempertahankan aset dan foto terkait tanpa perubahan, tidak mencatat Activity_Entry `deleted`, dan menampilkan Toast error.
16. WHEN Admin mengirim form ubah aset sebagai multipart dengan metode `PUT`, THE Asset_Manager SHALL memproses field teks dan berkas foto, dan mengganti foto lama dengan foto baru hanya jika berkas foto dikirim.
17. WHILE pengguna adalah Technician atau Requester, THE UI_Shell SHALL menyembunyikan tombol tambah, ubah, dan hapus aset.
18. IF pengguna dengan peran Technician atau Requester mengirim permintaan tambah, ubah, atau hapus aset, THEN THE Asset_Manager SHALL menolak permintaan karena tidak berwenang, dan tidak mengubah data aset.

### Requirement 12: Foto aset

**User Story:** As a Admin, I want mengunggah foto aset, so that teknisi dapat mengenali aset secara visual.

#### Acceptance Criteria

1. WHEN Admin menyimpan aset dengan menyertakan berkas foto yang valid, THE Asset_Photo_Service SHALL menyimpan berkas pada disk privat `local` dengan nama acak yang dibuat server, dan mengisi `photo_path` dengan lokasi berkas tersebut.
2. IF berkas foto bukan gambar berformat `jpg`, `jpeg`, `png`, atau `webp`, THEN THE Asset_Photo_Service SHALL menolak input dengan error validasi pada field `photo`, tidak menyimpan berkas, dan mempertahankan `photo_path` serta berkas foto yang sudah ada tanpa perubahan.
3. IF ukuran berkas foto melebihi 2048 KB, THEN THE Asset_Photo_Service SHALL menolak input dengan error validasi pada field `photo`, tidak menyimpan berkas, dan mempertahankan `photo_path` serta berkas foto yang sudah ada tanpa perubahan.
4. WHEN pengguna terautentikasi yang berhak melihat aset membuka `assets.photo.show` untuk aset yang memiliki foto, THE Asset_Photo_Service SHALL mengirim berkas foto dari disk privat dengan status 200 dan tipe konten gambar yang sesuai dengan format berkas.
5. IF pengguna terautentikasi tidak berhak melihat aset, THEN THE Asset_Photo_Service SHALL menolak permintaan `assets.photo.show` dengan status 403 tanpa mengirim berkas.
6. IF aset tidak memiliki foto, THEN THE Asset_Photo_Service SHALL membalas `assets.photo.show` dengan status 404.
7. IF Guest membuka `assets.photo.show`, THEN THE System SHALL mengarahkan Guest ke `/login` tanpa mengirim berkas.
8. WHEN Admin mengganti foto aset dan penyimpanan perubahan berhasil, THE Asset_Photo_Service SHALL menghapus berkas foto lama dari disk dan mengisi `photo_path` dengan lokasi berkas foto baru.
9. IF penyimpanan aset gagal setelah berkas foto baru diunggah, THEN THE Asset_Photo_Service SHALL menghapus berkas foto baru dari disk, mempertahankan `photo_path` dan berkas foto lama tanpa perubahan, dan menampilkan error kepada Admin.
10. WHEN Admin mengirim `DELETE /assets/{asset}/photo` untuk aset yang memiliki foto, THE Asset_Photo_Service SHALL mengosongkan `photo_path`, menghapus berkasnya dari disk, dan mencatat Activity_Entry `updated` dengan `user_id` Admin dan timestamp.
11. IF pengguna selain Admin mengirim `DELETE /assets/{asset}/photo`, THEN THE Asset_Photo_Service SHALL menolak permintaan dengan status 403 dan mempertahankan `photo_path` serta berkas foto tanpa perubahan.
12. THE Asset_Photo_Service SHALL menjaga bahwa `photo_path` tidak null jika dan hanya jika berkas yang dirujuknya ada di disk.
13. THE System SHALL mengirim `has_photo` (boolean) kepada browser sebagai pengganti `photo_path`, dan tidak menyertakan `photo_path` pada respons ke browser.

### Requirement 13: Daftar aset dengan pencarian, filter, dan pagination

**User Story:** As a pengguna, I want mencari dan menyaring daftar aset, so that saya cepat menemukan aset yang dibutuhkan.

#### Acceptance Criteria

1. WHEN pengguna terautentikasi membuka `assets.index`, THE Asset_Manager SHALL menampilkan aset terurut menaik menurut `asset_code` dengan 15 baris per halaman beserta total hasil.
2. WHEN pengguna mengisi `q` dengan 1 sampai 100 karakter, THE Asset_Manager SHALL menampilkan aset yang `asset_code`, `name`, `serial_number`, `brand`, atau `model`-nya mengandung `q` tanpa membedakan huruf besar dan kecil.
3. WHEN `q` mengandung karakter `%`, `_`, `\`, atau tanda kutip, THE Asset_Manager SHALL mencarinya sebagai teks biasa tanpa mengubah struktur query.
4. WHEN pengguna mengisi filter `status`, `category`, atau `criticality` dengan nilai yang termasuk daftar nilai yang diizinkan untuk filter tersebut, THE Asset_Manager SHALL menampilkan hanya aset dengan nilai yang sama persis.
5. WHEN pengguna mengisi filter `location_id` dengan id lokasi yang ada, THE Asset_Manager SHALL menampilkan aset pada lokasi tersebut dan seluruh turunan lokasinya pada semua tingkat kedalaman.
6. WHEN beberapa filter dan `q` diisi bersamaan, THE Asset_Manager SHALL menampilkan hanya aset yang memenuhi semua filter dan `q`.
7. THE Asset_Manager SHALL menjaga bahwa gabungan semua halaman hasil sama dengan hasil lengkap tanpa duplikat dan terurut menaik menurut `asset_code`.
8. IF nilai `status`, `category`, `criticality`, atau `location_id` di query string tidak valid, THEN THE Asset_Manager SHALL mengabaikan hanya nilai tidak valid tersebut, tetap menerapkan filter lain yang valid, dan menampilkan daftar tanpa pesan error.
9. IF `q` lebih dari 100 karakter, THEN THE Asset_Manager SHALL mengabaikan nilai `q` tersebut, tetap menerapkan filter lain yang valid, dan menampilkan daftar tanpa pesan error.
10. IF nomor halaman di query string bukan bilangan bulat antara 1 dan halaman terakhir, THEN THE Asset_Manager SHALL menampilkan halaman 1 untuk nomor yang bukan bilangan bulat atau kurang dari 1, dan halaman terakhir untuk nomor yang melebihi halaman terakhir, tanpa pesan error.
11. THE Asset_Manager SHALL memuat lokasi seluruh baris pada satu halaman dengan tepat satu query tambahan, tanpa query lokasi per baris.
12. THE Asset_Manager SHALL mengirim setiap baris daftar hanya dengan `id`, `asset_code`, `name`, `category`, `status`, `criticality`, `has_photo`, dan `location {id, code, name}`.
13. WHEN pengguna berpindah halaman, THE UI_Shell SHALL mempertahankan semua filter dan `q` yang aktif di query string.
14. WHEN pengguna mengetik pada kolom pencarian, THE UI_Shell SHALL mengirim request tepat satu kali, 300 ms setelah ketikan terakhir, dan membatalkan pengiriman yang tertunda jika ada ketikan baru dalam 300 ms tersebut.

### Requirement 14: Detail aset dan riwayat

**User Story:** As a Technician, I want melihat detail lengkap aset beserta riwayat perubahannya, so that saya memahami kondisi aset sebelum bekerja.

#### Acceptance Criteria

1. WHEN pengguna terautentikasi membuka `assets.show` untuk aset yang ada, THE Asset_Manager SHALL menampilkan Basic_Asset_Fields dan jalur lokasi aset, yaitu nama lokasi induk sampai lokasi aset dengan urutan dari lokasi teratas ke lokasi aset.
2. WHILE pengguna adalah Admin atau Technician, WHEN pengguna membuka `assets.show` untuk aset yang ada, THE Asset_Manager SHALL menyertakan Detail_Asset_Fields pada halaman detail.
3. WHILE pengguna adalah Admin atau Technician, WHEN pengguna membuka `assets.show` untuk aset yang ada, THE Asset_Manager SHALL memuat paling banyak 50 Activity_Entry terbaru untuk aset tersebut, diurutkan dari timestamp terbaru ke terlama, sebagai deferred prop, dan setiap entri memuat nama pelaku, deskripsi perubahan, dan timestamp.
4. WHILE pengguna adalah Admin atau Technician dan aset belum memiliki Activity_Entry, THE Asset_Manager SHALL mengembalikan daftar riwayat kosong, dan THE UI_Shell SHALL menampilkan teks status kosong dalam Bahasa Indonesia pada bagian riwayat.
5. WHILE deferred prop riwayat aset belum selesai dimuat, THE UI_Shell SHALL menampilkan skeleton pada bagian riwayat.
6. IF deferred prop riwayat aset gagal dimuat, THEN THE UI_Shell SHALL mengganti skeleton dengan pesan kesalahan dalam Bahasa Indonesia pada bagian riwayat, dan bagian lain pada halaman detail tetap ditampilkan.
7. WHILE pengguna adalah Requester, THE Asset_Manager SHALL tidak mengirim `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `notes`, `activity`, maupun `photo_path` ke browser, termasuk dalam props awal maupun deferred props.
8. IF `asset` pada route tidak ditemukan, THEN THE System SHALL membalas dengan status 404 dan tidak mengirim data aset apa pun.

### Requirement 15: Audit trail activity_logs

**User Story:** As a Admin, I want setiap perubahan penting tercatat, so that saya dapat menelusuri siapa mengubah apa dan kapan.

#### Acceptance Criteria

1. WHEN pembuatan, perubahan, atau penghapusan Audited_Entity berhasil, THE Activity_Logger SHALL menulis tepat satu Activity_Entry dengan `action` `created`, `updated`, atau `deleted`, `entity_type` sama dengan tipe Audited_Entity, `entity_id` sama dengan ID record, dan `user_id` sama dengan ID pelaku.
2. WHEN aktivasi atau nonaktivasi akun berhasil, THE Activity_Logger SHALL menulis tepat satu Activity_Entry dengan `action` `activated` atau `deactivated` dan `changes` `{"is_active": {old, new}}`.
3. THE System SHALL menulis perubahan data Audited_Entity dan Activity_Entry-nya dalam satu transaksi database.
4. IF penulisan data atau Activity_Entry gagal, THEN THE System SHALL membatalkan seluruh transaksi, menampilkan pesan kesalahan kepada pelaku yang menyatakan operasi gagal, dan tidak menyimpan perubahan data maupun Activity_Entry apa pun.
5. WHEN Activity_Entry bertipe `created` ditulis, THE Activity_Logger SHALL mengisi `changes` dengan setiap field audit bernilai `old = null` dan `new` sama dengan nilai baru.
6. WHEN Activity_Entry bertipe `updated` ditulis, THE Activity_Logger SHALL mengisi `changes` hanya dengan field audit yang nilainya berbeda, masing-masing berisi `old` dan `new`.
7. WHEN Activity_Entry bertipe `deleted` ditulis, THE Activity_Logger SHALL mengisi `changes` dengan setiap field audit bernilai `new = null` dan `old` sama dengan nilai terakhir sebelum penghapusan.
8. IF operasi ubah tidak mengubah nilai field audit apa pun, THEN THE System SHALL menyimpan data tanpa menulis Activity_Entry.
9. WHEN password pengguna diubah, THE Activity_Logger SHALL mencatat `{"password": {"old": "[redacted]", "new": "[redacted]"}}` dan tidak menyimpan nilai password asli maupun hash-nya di `changes`.
10. THE System SHALL menyimpan setiap nilai tanggal dalam `changes` dengan format `YYYY-MM-DD`.
11. WHEN aset dihapus, THE System SHALL mempertahankan seluruh Activity_Entry milik aset tersebut tanpa perubahan isi.
12. THE System SHALL menyimpan `created_at` pada setiap Activity_Entry dengan waktu penulisan, dengan selisih paling banyak 5 detik dari waktu server saat operasi dilakukan.
13. IF Admin menghapus pengguna yang memiliki Activity_Entry, THEN THE System SHALL menolak penghapusan, menampilkan pesan kesalahan yang menyatakan pengguna memiliki riwayat aktivitas, dan mempertahankan data pengguna serta setiap `user_id` yang merujuk pengguna tersebut.
14. THE System SHALL menulis Activity_Entry hanya melalui action yang dipanggil dari handler, sehingga data demo dari Seeder tidak menghasilkan Activity_Entry.
15. THE System SHALL menolak setiap operasi ubah atau hapus terhadap Activity_Entry yang sudah tersimpan, sehingga `action`, `entity_type`, `entity_id`, `user_id`, `changes`, dan `created_at` tidak berubah setelah ditulis.

### Requirement 16: Perlindungan rahasia

**User Story:** As a pemilik sistem, I want data rahasia tidak pernah keluar dari server, so that kredensial pengguna aman.

#### Acceptance Criteria

1. WHEN model `User` diserialisasi ke JSON, THE System SHALL menghasilkan keluaran yang tidak memuat field `password` dan `remember_token`, baik nilainya kosong maupun terisi.
2. WHEN Activity_Logger mencatat sebuah entri `activity_logs`, THE Activity_Logger SHALL menghilangkan field `password` dan `remember_token` beserta nilainya dari `changes`, dan hanya field tersebut yang dihilangkan sedangkan field lain tetap tercatat.
3. WHEN System mengirim prop Inertia atau respons JSON yang memuat data `User`, THE System SHALL menghasilkan keluaran tanpa field `password` dan `remember_token`, serta tanpa nilai hash kata sandi di field mana pun termasuk objek relasi bersarang (misalnya pengguna di `activity_logs`).
4. WHEN model `Asset` diserialisasi ke JSON, THE System SHALL menghasilkan keluaran yang tidak memuat field `photo_path`.
5. IF sebuah respons Inertia atau JSON mengandung field `password` atau `remember_token`, THEN THE System SHALL tetap tidak mengirim field tersebut ke klien dan SHALL mempertahankan data di database tanpa perubahan.

### Requirement 17: Shell UI berbahasa Indonesia

**User Story:** As a pengguna, I want antarmuka berbahasa Indonesia yang responsif, so that saya nyaman memakai aplikasi di desktop maupun perangkat kecil.

#### Acceptance Criteria

1. THE UI_Shell SHALL menampilkan seluruh label, tombol, judul halaman, pesan validasi, dan pesan konfirmasi yang terlihat oleh pengguna dalam Bahasa Indonesia, kecuali nilai data yang dimasukkan pengguna dan nilai status teknis (`operational`, `maintenance`, `down`, `retired`) yang boleh ditampilkan dalam label Bahasa Indonesia yang setara.
2. THE UI_Shell SHALL menampilkan sidebar dengan menu Dashboard, Aset, dan Lokasi untuk Admin, Technician, dan Requester.
3. WHERE `auth.can.manage_users` bernilai `true`, THE UI_Shell SHALL menampilkan menu Pengguna pada sidebar.
4. IF `auth.can.manage_users` bernilai `false` atau tidak ada, THEN THE UI_Shell SHALL menyembunyikan menu Pengguna dari sidebar.
5. THE UI_Shell SHALL menentukan visibilitas menu hanya dari nilai `auth.can`, tanpa membandingkan string role.
6. THE UI_Shell SHALL menampilkan nama pengguna, label role (`Admin` untuk Admin, `Teknisi` untuk Technician, `Pelapor` untuk Requester), dan tombol Keluar pada topbar.
7. WHILE lebar layar sama dengan atau lebih dari 1024 piksel (breakpoint `lg`), THE UI_Shell SHALL menampilkan sidebar tetap yang selalu terlihat dan tidak menampilkan tombol menu drawer di topbar.
8. WHILE lebar layar kurang dari 1024 piksel, THE UI_Shell SHALL menyembunyikan sidebar secara default dan menampilkan tombol menu pada topbar.
9. WHEN pengguna menekan tombol menu pada topbar saat lebar layar kurang dari 1024 piksel, THE UI_Shell SHALL membuka sidebar sebagai drawer dan menutupnya saat pengguna menekan area di luar drawer, menekan tombol tutup, atau memilih salah satu menu.
10. WHILE lebar layar kurang dari 1024 piksel, THE UI_Shell SHALL menampilkan tabel data dalam kontainer dengan gulir horizontal tanpa membuat halaman melebar melebihi lebar layar.
11. WHEN Admin menghapus record atau menonaktifkan akun, THE UI_Shell SHALL menampilkan dialog konfirmasi dengan tombol Batal dan tombol konfirmasi sebelum mengirim request.
12. IF Admin menekan Batal atau menutup dialog konfirmasi, THEN THE UI_Shell SHALL menutup dialog tanpa mengirim request dan tanpa mengubah data.
13. WHEN pengguna terautentikasi membuka `dashboard`, THE System SHALL menampilkan nama pengguna tersebut.
14. WHILE pengguna adalah Admin atau Technician, THE System SHALL menampilkan jumlah aset per status `operational`, `maintenance`, `down`, dan `retired` pada `dashboard` sebagai deferred prop, dengan nilai 0 untuk status yang tidak memiliki aset.
15. WHILE ringkasan jumlah aset per status belum selesai dimuat, THE System SHALL menampilkan indikator pemuatan pada area ringkasan di `dashboard`.
16. WHILE pengguna adalah Requester, THE System SHALL tidak mengirim ringkasan jumlah aset per status pada respons `dashboard` dan tidak menampilkan area ringkasan tersebut.

### Requirement 18: Halaman error

**User Story:** As a pengguna, I want pesan error yang jelas dalam Bahasa Indonesia, so that saya tahu apa yang terjadi dan apa yang harus dilakukan.

#### Acceptance Criteria

1. WHEN respons berstatus 403, THE Error_Page SHALL menampilkan judul "Akses ditolak" dan pesan "Anda tidak memiliki izin untuk membuka halaman ini."
2. WHEN respons berstatus 404, THE Error_Page SHALL menampilkan judul "Halaman tidak ditemukan" dan pesan "Halaman yang Anda cari tidak ada atau sudah dipindahkan."
3. WHEN respons berstatus 419, THE Error_Page SHALL menampilkan judul "Sesi berakhir" dan pesan "Sesi Anda sudah berakhir. Muat ulang halaman lalu coba lagi."
4. WHEN respons berstatus 429, THE Error_Page SHALL menampilkan judul "Terlalu banyak permintaan" dan pesan "Coba lagi beberapa saat."
5. WHEN respons berstatus 500 sampai 599, THE Error_Page SHALL menampilkan judul "Terjadi kesalahan" dan pesan "Terjadi kesalahan pada server. Silakan coba lagi nanti."
6. WHEN respons berstatus 4xx atau 5xx selain 403, 404, 419, 429, dan 500 sampai 599, THE Error_Page SHALL menampilkan judul "Terjadi kesalahan" dan pesan "Terjadi kesalahan pada server. Silakan coba lagi nanti."
7. WHEN Error_Page ditampilkan untuk status apa pun pada kriteria 1 sampai 6, THE Error_Page SHALL menampilkan tautan "Kembali ke dashboard" yang mengarah ke `/dashboard`.
8. IF validasi form gagal, THEN THE System SHALL mengarahkan kembali ke halaman form dengan pesan error dalam Bahasa Indonesia yang ditampilkan di bawah setiap field yang tidak valid, mempertahankan nilai input sebelumnya pada semua field kecuali field kata sandi, dan tidak menyimpan data apa pun ke database.
9. IF pengguna yang belum login menerima respons berstatus 403, 404, 419, 429, atau 500 sampai 599, THEN THE Error_Page SHALL tetap ditampilkan dengan judul dan pesan sesuai kriteria 1 sampai 5, dan tautan "Kembali ke dashboard" SHALL tetap mengarah ke `/dashboard`.

### Requirement 19: Notifikasi flash

**User Story:** As a pengguna, I want umpan balik setelah setiap aksi, so that saya tahu aksi berhasil atau gagal.

#### Acceptance Criteria

1. WHEN aksi tulis berhasil dan data tersimpan, THE System SHALL mengirim flash `toast` berupa objek dengan `type = success` dan `message` berupa string Bahasa Indonesia tidak kosong dengan panjang 1 sampai 200 karakter pada respons berikutnya.
2. IF aksi tulis ditolak karena aturan relasi, THEN THE System SHALL membatalkan seluruh perubahan data dari aksi tersebut dan mengirim flash `toast` berupa objek dengan `type = error` dan `message` berupa string Bahasa Indonesia tidak kosong dengan panjang 1 sampai 200 karakter yang menyebutkan penyebab penolakan.
3. WHEN halaman memuat flash `toast` berupa objek dengan `type` bertipe string bernilai `success` atau `error` dan `message` bertipe string tidak kosong, THE UI_Shell SHALL menampilkan teks `message` tersebut sebagai satu Toast.
4. WHEN Toast ditampilkan, THE UI_Shell SHALL menutupnya otomatis tepat 5 detik (toleransi ±0,5 detik) setelah Toast muncul.
5. WHERE Toast bertipe `success`, THE UI_Shell SHALL memberi atribut `role="status"` pada elemen Toast.
6. WHERE Toast bertipe `error`, THE UI_Shell SHALL memberi atribut `role="alert"` pada elemen Toast.
7. IF flash `toast` bukan objek, atau `type` bukan string `success` atau `error`, atau `message` bukan string, atau `message` berupa string kosong, THEN THE UI_Shell SHALL tidak menampilkan Toast dan SHALL tetap menampilkan halaman tanpa galat.
8. WHEN halaman memuat flash `toast` baru saat Toast sebelumnya masih tampil, THE UI_Shell SHALL menampilkan Toast baru tanpa menghapus Toast yang masih tampil dan SHALL menutup masing-masing Toast sesuai waktu 5 detiknya sendiri.

### Requirement 20: Seeder data demo

**User Story:** As a developer, I want data demo yang siap pakai, so that saya dapat mencoba semua fitur secara manual.

#### Acceptance Criteria

1. WHEN Seeder dijalankan, THE Seeder SHALL membuat tepat tiga akun: `admin@cmms.test` (role `admin`), `technician@cmms.test` (role `technician`), dan `requester@cmms.test` (role `requester`), masing-masing dengan status aktif dan kata sandi `password` yang tersimpan dalam bentuk hash (nilai tersimpan tidak sama dengan teks `password`, dan login dengan `password` berhasil).
2. WHEN Seeder dijalankan, THE Seeder SHALL membuat tepat 10 lokasi demo dengan hierarki gedung, lantai, dan area, dengan nama, tipe, dan induk setiap lokasi sama dengan tabel lokasi pada `design.md`.
3. WHEN Seeder dijalankan, THE Seeder SHALL membuat tepat 12 aset demo dengan kode `AST-0001` sampai `AST-0012`, yang secara keseluruhan memuat minimal satu aset untuk setiap keempat nilai `status`, minimal satu aset untuk setiap keempat nilai `criticality`, dan minimal satu aset untuk setiap enam kategori.
4. WHEN Seeder dijalankan untuk kedua kali atau lebih pada database yang sudah terisi data demo, THE Seeder SHALL selesai tanpa error, tanpa membuat baris ganda, dan jumlah baris pada tabel `users`, `locations`, dan `assets` SHALL tetap sama dengan jumlah setelah eksekusi pertama (3 akun, 10 lokasi, 12 aset).
5. IF Seeder dijalankan saat `cfg.App.Env` bernilai `production`, THEN THE Seeder SHALL menolak berjalan, mengembalikan error yang menyatakan seeder tidak boleh dijalankan di production, dan tidak menulis satu baris pun ke database.
6. THE Seeder SHALL menggantikan seeder bawaan yang membuat "Test User", sehingga setelah Seeder dijalankan tidak ada pengguna bernama "Test User" di tabel `users`.
7. THE Seeder SHALL menempatkan setiap dari 12 aset demo pada tepat satu lokasi demo yang ada di antara 10 lokasi demo, sehingga tidak ada aset dengan referensi lokasi kosong atau tidak valid.
8. IF pembuatan salah satu data demo gagal saat Seeder berjalan, THEN THE Seeder SHALL membatalkan seluruh perubahan dari eksekusi tersebut (tidak ada data parsial yang tersimpan) dan menampilkan error yang menyatakan penyebab kegagalan.

### Requirement 21: Observability dasar OpenTelemetry

**User Story:** As a operator, I want jejak request dan aktivitas audit terekam sebagai trace, so that saya dapat menelusuri masalah tanpa membocorkan data pribadi.

#### Acceptance Criteria

1. WHEN pengguna terautentikasi mengirim request web, THE Telemetry_Middleware SHALL membuka tepat satu span `cmms.request` per request dengan atribut `user.id` (ID numerik pengguna) dan `user.role` (salah satu dari `admin`, `technician`, `requester`), dan menutup span tersebut saat response selesai dikirim.
2. WHEN Telemetry_Middleware membuka span `cmms.request`, THE Telemetry_Middleware SHALL meneruskan context span ke handler, sehingga setiap query database dan span `activity.record` yang dibuat selama request tersebut menjadi anak langsung atau turunan dari span `cmms.request` yang sama.
3. WHEN request berasal dari Guest, THE Telemetry_Middleware SHALL meneruskan request ke handler tanpa membuka span `cmms.request` dan tanpa mengubah response.
4. WHEN Activity_Logger menulis Activity_Entry, THE Activity_Logger SHALL membuka span `activity.record` dengan atribut `activity.action`, `activity.entity_type`, dan `activity.entity_id`, dan menutup span tersebut setelah penulisan Activity_Entry selesai.
5. IF penulisan Activity_Entry gagal, THEN THE Activity_Logger SHALL menandai span `activity.record` dengan status error dan mengembalikan error tersebut kepada pemanggil tanpa menyembunyikannya.
6. THE Telemetry_Middleware SHALL mengecualikan email dan nama pengguna dari seluruh atribut span `cmms.request`, dan THE Activity_Logger SHALL mengecualikan email dan nama pengguna dari seluruh atribut span `activity.record`.
7. IF Telemetry_Middleware gagal membuka atau menutup span `cmms.request` (misalnya exporter OTLP tidak dapat dihubungi), THEN THE Telemetry_Middleware SHALL tetap meneruskan request ke handler dan mengembalikan response normal tanpa menambah error pada response.
8. THE System SHALL menyediakan contoh `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_ENDPOINT`, dan opsi sampler sebagai baris komentar (diawali `#`) pada `.env.example`, sehingga aplikasi tetap berjalan tanpa nilai tersebut diaktifkan.
9. THE System SHALL tetap memakai span otomatis framework untuk request HTTP, query database, dan transaksi tanpa mengubah nama span maupun atribut bawaannya.

### Requirement 22: Skema dan integritas data

**User Story:** As a developer, I want skema database yang menegakkan integritas, so that data tetap konsisten walau terjadi kesalahan di lapisan aplikasi.

#### Acceptance Criteria

1. THE System SHALL membuat tabel `locations`, `assets`, dan `activity_logs` serta kolom `users.role` dan `users.is_active` melalui migrasi maju-saja tanpa mengubah file migrasi yang sudah ada.
2. IF operasi tulis menyebabkan nilai duplikat pada `users.email`, `locations.code`, atau `assets.asset_code`, THEN THE System SHALL menolak operasi tersebut di tingkat database dengan error pelanggaran keunikan dan tidak menyimpan baris duplikat.
3. IF penghapusan atau perubahan kunci sebuah baris akan meninggalkan rujukan yatim dari `locations.parent_id` ke `locations`, `assets.location_id` ke `locations`, atau `activity_logs.user_id` ke `users`, THEN THE System SHALL menolak operasi tersebut dengan error pelanggaran foreign key (`RESTRICT`) dan mempertahankan baris induk serta baris anak tanpa perubahan.
4. IF operasi tulis pada `assets` menghasilkan `warranty_until` yang lebih awal daripada `purchase_date` dan keduanya terisi, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan. Nilai `warranty_until` yang sama dengan `purchase_date`, atau salah satu kolom kosong (NULL), SHALL diterima.
5. THE System SHALL menyimpan `activity_logs.entity_id` tanpa foreign key, sehingga baris `activity_logs` tetap tersimpan dan dapat dibuat walau entitas yang dirujuk telah dihapus atau tidak ada.
6. WHEN migrasi dijalankan pada database kosong atau pada database yang sudah memiliki tabel `users` berisi baris data, THE System SHALL menyelesaikan semua migrasi dengan kode keluar 0 dan tanpa error, serta mengisi setiap baris `users` yang sudah ada dengan `role` = `requester` dan `is_active` = true.
7. THE System SHALL menyediakan indeks pada `activity_logs (entity_type, entity_id, created_at)`, `assets.location_id`, `assets.status`, `assets.category`, dan `assets.criticality`.
8. IF operasi tulis pada `users.role` menggunakan nilai selain `admin`, `technician`, atau `requester`, THEN THE System SHALL menolak operasi tersebut di tingkat database dan tidak menyimpan perubahan.
