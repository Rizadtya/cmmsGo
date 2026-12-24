---
inclusion: always
---

# Arsitektur & Konvensi Proyek CMMS (Laravel Go)

## Tech Stack
- **Backend:** Laravel Go (monolith, single binary deployment dengan `go build -o app .`)
- **Frontend:** Inertia.js (React + TypeScript) + Tailwind CSS + Vite (`resources/js/pages/*.tsx`)
- **Database:** PostgreSQL
- **Real-time:** Reverb WebSockets (`BROADCAST_CONNECTION=reverb`, `laravel reverb:start`)
- **Otomasi Background:** Durable Workflows (`workflows/workflows.go`, daftarkan di `var All = []any{...}`)
- **Konkurensi:** `task.Both` / `task.Run` dan `r.Background`
- **Observability:** OpenTelemetry (tracing & metrik dasar HTTP/DB/workflow)
- **Bahasa UI:** Bahasa Indonesia (nama tabel, kolom, route, dan kode tetap bahasa Inggris konvensional)

## Struktur Folder (Ikuti Konvensi Laravel Go)
- `bootstrap/app.go` — registrasi middleware (`auth.Session[models.User]`, Inertia) dan route (`routes.Web`, `routes.API`, `routes.Channels`)
- `routes/web.go` — definisi rute di dalam `func Web(route *routing.Router, cfg *config.Config)`
- `handlers/` — HTTP handler yang mengembalikan `inertia.Render` atau `inertia.RenderPage`
- `models/` — struct model Go dan relasi
- `policies/` — aturan otorisasi bertipe aman (`auth.Ability[models.User]`), dicek via `auth.Authorize` atau `auth.Can`
- `events/` — event broadcast dengan method `BroadcastOn() []broadcast.Channel`
- `workflows/` — workflow tahan restart (`workflow.Run` dengan `run.Step` / `run.Do`), didaftarkan di `workflows.All`
- `database/migrations/` — migrasi menggunakan `schema.Create` / `schema.Alter`
- `database/seeders/` — data awal untuk pengujian lokal
- `resources/js/pages/` — komponen halaman Inertia (`.tsx`) dan layout terpusat

## Role & Hak Akses (RBAC)
1. **Admin:** akses penuh ke pengguna, lokasi, aset, semua work order, jadwal PM, suku cadang, analitik, dan activity logs.
2. **Technician:** melihat aset & jadwal PM, memproses/update status dan catatan perbaikan work order yang ditugaskan kepadanya, mencatat pemakaian suku cadang pada work order tersebut, dan melihat histori terkait.
3. **Requester:** membuat laporan kerusakan (work order baru), melihat daftar dan progres status tiket yang ia buat sendiri, serta melihat detail aset/lokasi dasar untuk memilih target perbaikan.

## Entitas Database Utama
`users`, `locations`, `assets`, `work_orders`, `pm_schedules`, `spare_parts`, `activity_logs` (ditambah tabel relasi `work_order_spare_parts` untuk pencatatan pemakaian stok per tiket).

## Aturan Wajib Saat Menulis Kode
- Periksa `go.mod` dan kode existing di workspace sebelum menulis import baru; jangan mengarang path package.
- Gunakan `inertia.RenderPage` dengan struct bertipe (tag `json`) untuk halaman dengan data kompleks, dan `inertia.Defer` untuk kueri statistik berat.
- Semua aksi tulis dan akses data sensitif wajib melewati policy di `policies/` dan validasi deklaratif pada struct request.
- Gunakan transaksi database untuk setiap perubahan stok `spare_parts` agar tidak terjadi race condition atau stok minus.
- Catat setiap perubahan penting (status aset, transisi work order, penyesuaian stok) ke `activity_logs` lengkap dengan `user_id` dan timestamp.
- Jalankan pengecekan build dan route setelah implementasi (`go build .`, `laravel migrate`, `laravel route:list`).