# Daftar pekerjaan menuju rilis

Status per 27 Desember 2026. Checkpoint mengikuti roadmap production readiness.

## Keputusan yang berlaku

- Satu instalasi per klien.
- Target dokumentasi server: VPS Linux. Belum ada penyewaan atau deploy.
- Email lewat SMTP generik (Resend bisa dipakai lewat SMTP).
- Notifikasi email untuk tugas baru dan WO baru, dikerjakan setelah test dan persiapan produksi beres.
- Framework `go.laravel.com` v0.7.0. Masih beta, jadi upgrade berikutnya juga lewat branch terpisah dengan seluruh test.

## Selesai

- [x] **CP0, baseline:** di-commit, diberi tag `baseline-audit`, dan di-push.
- [x] **CP1, verifikasi:** build, vet, test, format, dan lint lolos. Workflow CI ditambahkan. `golang.org/x/net` dinaikkan ke v0.64.0 (GO-2026-7051).
- [x] **CP2, framework dan login:** upgrade v0.3.0 ke v0.7.0. Batas login paralel dibuktikan dengan test lalu diperbaiki, sekarang memakai limiter bawaan framework (5 per menit per email dan jaringan klien).
- [x] **Fitur PKL tahap pertama:** daftar work order yang dibatasi per peran pada detail aset, ganti kata sandi sendiri untuk semua peran, dan warna grafik status pada laporan.

## Belum dikerjakan, sesuai urutan

1. [ ] **CP3, produksi:** konfigurasi produksi, trusted proxy (`m.TrustedProxies`), cookie `Secure`, perintah membuat admin pertama, paket deployment dan panduan instalasi.
2. [ ] **CP4, proses latar:** scheduler Preventive Maintenance (`schedule:run` tiap menit), `queue:work`, dan peringatan kalau scheduler berhenti.
3. [ ] **CP5, backup:** backup database dan foto, lalu uji restore.
4. [ ] **CP6, pemulihan password:** lupa/reset password melalui email. Pastikan akun nonaktif ditangani, karena `FindByEmail` bawaan dipakai untuk reset. Ganti password sendiri sudah tersedia.
5. [ ] **CP7, notifikasi:** email untuk tugas baru dan WO baru.
6. [ ] **CP8, pembersihan:** sisa starter, `/api/version`, isi paket rilis.
7. [ ] **CP9, lisensi dan rilis:** `LICENSE`, `THIRD_PARTY_NOTICES` (termasuk `go-qrcode`, MIT), README produk, gerbang rilis.

## Susulan

- [ ] `ws` 8.22.2 (High, GHSA-37g9-w4hg-h9qr). Hanya dependensi development lewat `vite-plus`, tidak ikut ke produk. Job CI melaporkannya tanpa menggagalkan build.
- [ ] Opsional: perbarui `.agents/skills` mengikuti v0.7.0.
