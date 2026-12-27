# CMMS

CMMS (Computerized Maintenance Management System) adalah aplikasi web untuk mengelola perawatan aset, misalnya mesin, AC, genset, atau panel listrik di sebuah gedung.

Masalah yang diselesaikan:

- Laporan kerusakan lewat chat atau lisan mudah hilang. Di sini setiap laporan menjadi **work order** dengan nomor tiket, status, teknisi, dan riwayat.
- Perawatan rutin sering terlupa. **Jadwal preventive maintenance (PM)** membuat work order secara otomatis saat jatuh tempo.
- Sulit melihat aset mana yang sering rusak. Dashboard dan laporan merangkumnya.

## Fitur utama

- **Dashboard** sesuai peran: ringkasan work order, daftar pekerjaan, status aset, dan aset paling sering rusak.
- **Work order:** buat laporan dengan foto, tugaskan teknisi, ubah status, catat hasil perbaikan, pencarian dan filter, serta riwayat perubahan.
- **Preventive maintenance:** jadwal harian, mingguan, bulanan, tahunan, atau tiap sekian hari, lengkap dengan checklist.
- **Aset dan lokasi:** data aset beserta foto dan daftar work order-nya, serta lokasi bertingkat (gedung, lantai, area).
- **Suku cadang:** stok, batas stok minimum, dan pemakaian per work order.
- **Laporan:** filter tanggal, lokasi, dan jenis, grafik batang per status dan per jenis, waktu perbaikan rata-rata (MTTR), serta ekspor CSV.
- **Pengguna:** tambah, ubah, dan nonaktifkan akun. Setiap pengguna bisa mengganti kata sandinya sendiri.
- **Keamanan:** hak akses diperiksa di server, percobaan login dibatasi 5 kali per menit, dan perubahan penting dicatat.

### Status work order

```
Terbuka → Ditugaskan → Dikerjakan ⇄ Ditunda → Selesai
```

Work order juga bisa menjadi **Dibatalkan**. Status Selesai dan Dibatalkan tidak bisa diubah lagi.

## Peran pengguna

| Kemampuan | Admin | Teknisi | Requester (pelapor) |
|---|---|---|---|
| Membuat laporan kerusakan | Ya | Tidak | Ya |
| Melihat work order | Semua | Yang ditugaskan kepadanya | Yang ia buat |
| Menugaskan teknisi | Ya | Tidak | Tidak |
| Mulai, tunda, lanjutkan pekerjaan | Tidak | Ya | Tidak |
| Menyelesaikan | Ya | Ya | Tidak |
| Membatalkan | Ya | Tidak | Miliknya, selama masih Terbuka |
| Jadwal PM | Kelola | Lihat yang ditugaskan kepadanya | Tidak |
| Aset dan lokasi | Kelola | Lihat | Lihat |
| Suku cadang | Kelola | Lihat dan catat pemakaian | Tidak |
| Laporan dan pengguna | Ya | Tidak | Tidak |

## Teknologi

| Teknologi | Versi | Fungsi |
|---|---|---|
| Go | 1.27 (diuji 1.27.5) | Bahasa backend |
| [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com`) | 0.7.0, masih beta | Framework backend |
| PostgreSQL | 16 (diuji 16.16) | Database |
| Node.js | 22.18+, 24.11+, atau 26+ (diuji 24.18.1) | Membangun frontend |
| React | 19.3 | Tampilan |
| TypeScript | 5.9 | Bahasa frontend |
| Inertia.js | 3 | Penghubung Go dan React |
| Tailwind CSS | 4.3 | Styling |
| Vite Plus | 1.8 | Build frontend |
| Laravel Echo dan Reverb | Echo 2.6 | Update otomatis (opsional) |
| OpenTelemetry | 1.47 | Pelacakan (opsional) |

## Menjalankan dari nol

Langkah di bawah sudah diuji di **Ubuntu 24.04 (WSL)** pada salinan bersih, kecuali yang ditandai **belum diuji**. Windows tanpa WSL dan macOS **belum diuji**.

### 1. Kebutuhan

- [Git](https://git-scm.com/)
- [Go](https://go.dev/dl/) 1.27
- [Node.js](https://nodejs.org/) sesuai versi di atas, beserta npm
- [PostgreSQL](https://www.postgresql.org/download/) 16
- Koneksi internet untuk mengunduh dependency

Redis tidak diperlukan.

### 2. Ambil source code

Repository ini privat, jadi akun GitHub Anda harus punya akses.

```bash
git clone https://github.com/Rizadtya/cmmsGo.git
cd cmmsGo
npm ci
```

### 3. Siapkan `.env`

```bash
cp .env.example .env
go run . key:generate
```

Lalu buka `.env` dan ubah `DATABASE_URL` sesuai PostgreSQL di komputer Anda:

```ini
DATABASE_URL=postgres://postgres:KATA_SANDI@127.0.0.1:5432/cmms?sslmode=disable
```

Jika kata sandi mengandung karakter khusus, tulis dalam bentuk URL (misalnya `@` menjadi `%40`). Jangan pernah meng-commit file `.env`.

Kalau user `postgres` belum punya kata sandi (**belum diuji**):

```bash
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'KATA_SANDI';"
```

### 4. Buat database, tabel, dan data demo

```bash
createdb -h 127.0.0.1 -U postgres cmms
go run . migrate
go run . db:seed
```

Seeder mengisi akun, lokasi, aset, work order, jadwal PM, dan suku cadang contoh. Seeder menolak berjalan jika `APP_ENV=production`.

### 5. Jalankan aplikasi

```bash
npm run dev
```

Buka <http://localhost:8000>. Perintah ini menjalankan server Go, queue worker, dan Vite sekaligus. Hentikan dengan `Ctrl+C`. Saat pertama kali, perintah ini juga mengunduh alat auto-reload (`air`).

Tanpa auto-reload:

```bash
npm run build
go run .
```

## Akun demo

**Hanya untuk komputer lokal.** Jangan dipakai di server yang bisa diakses orang lain. Kata sandi semua akun: `password`.

| Email | Peran |
|---|---|
| `admin@cmms.test` | Admin |
| `technician@cmms.test` | Teknisi |
| `technician2@cmms.test` | Teknisi |
| `requester@cmms.test` | Requester |
| `requester2@cmms.test` | Requester |

## Membuat work order dari jadwal PM

`npm run dev` **tidak** menjalankan penjadwal. Jalankan generator secara manual:

```bash
go run . pm:generate
```

Hasilnya seperti `Dibuat: 2, Dinonaktifkan: 0, Gagal: 0`. Pada data demo yang baru dibuat, dua work order terbentuk. Menjalankannya lagi tidak membuat duplikat.

Agar berjalan otomatis setiap jam, biarkan perintah ini hidup di terminal lain (**belum diuji** dengan menunggu jadwal asli):

```bash
go run . schedule:work
```

Daftar jadwalnya bisa dilihat dengan `go run . schedule:list`.

## Update otomatis (opsional)

Secara default halaman tidak memperbarui diri. Untuk menyalakannya:

1. Di `.env`, aktifkan `BROADCAST_CONNECTION=reverb` dan beri tanda `#` pada `BROADCAST_CONNECTION=log`.
2. Jalankan `go run . reverb:start` di terminal terpisah.
3. Jalankan ulang `npm run dev`.

Sisi server sudah diuji (Reverb berjalan dan pesan terkirim). Pembaruan tampilan di browser **belum diuji**.

## Test dan pemeriksaan

```bash
go test ./...
go vet ./...
npm run check
npm run types:check
```

`go test` **tidak memakai database utama**. Test membuat database terpisah berdasarkan `DATABASE_URL`, misalnya `cmms_test_1`, sehingga user PostgreSQL harus boleh membuat database. Isi database test dihapus dan dibuat ulang oleh test, jadi jangan menyimpan data di sana.

Menjalankan sebagian test:

```bash
go test ./tests/feature -run Login
```

## Struktur folder

| Folder | Isi |
|---|---|
| `routes/` | Daftar URL |
| `handlers/` | Penerima request, dipisah per fitur |
| `policies/` | Aturan hak akses |
| `actions/` | Logika bisnis, transaksi, dan pencatatan aktivitas |
| `models/` | Struktur data, aturan status, dan perhitungan jadwal |
| `database/` | Migrasi, seeder, dan factory untuk test |
| `commands/` | Perintah console dan jadwal (`pm:generate`) |
| `events/` | Event untuk update otomatis |
| `bootstrap/` | Konfigurasi aplikasi dan middleware |
| `resources/js/` | Halaman dan komponen React |
| `tests/` | Test otomatis |
| `docs/` | Daftar pekerjaan |
| `storage/` | File unggahan dan log |

## Keterbatasan

Aplikasi ini belum siap dipakai di lingkungan produksi.

- Belum ada lupa atau reset password. Kalau pengguna lupa, Admin yang menggantinya.
- Belum ada notifikasi email atau WhatsApp.
- Belum ada ekspor PDF atau Excel. Ekspor hanya CSV.
- Zona waktu tetap WIB (Asia/Jakarta).
- Belum ada laporan kepatuhan PM, downtime, MTBF, atau biaya perawatan.
- Riwayat aktivitas hanya tampil di halaman work order, aset, dan jadwal PM. Belum ada halaman log tersendiri.
- Belum ada konfigurasi deployment, perintah membuat admin pertama, atau panduan backup.
- Framework masih beta, sehingga versi berikutnya bisa mengubah cara pakainya.
- `LICENSE.md` masih bawaan starter Laravel. Lisensi aplikasi ini belum ditentukan.

Rencana pengerjaan selanjutnya ada di [`docs/daftar-pekerjaan.md`](docs/daftar-pekerjaan.md).
