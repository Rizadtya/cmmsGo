# Daftar pekerjaan menuju rilis

Status per 27 Desember 2026. Checkpoint mengikuti roadmap production readiness.

## Keputusan yang berlaku

- Satu instalasi per klien.
- Target dokumentasi server: VPS Linux. Belum ada penyewaan atau deploy.
- Email lewat SMTP generik (Resend bisa dipakai lewat SMTP).
- Notifikasi email untuk tugas baru dan WO baru, dikerjakan setelah test dan persiapan produksi beres.
- Framework tetap `go.laravel.com` v0.3.0 sampai disetujui. Sebelum upgrade: baca changelog sampai v0.7.0, catat breaking change, kerjakan di branch terpisah, jangan merge kalau ada test gagal.

## Selesai

- [x] CP0: baseline di-commit, diberi tag `baseline-audit`, dan di-push.
- [x] CP1: seluruh test lolos, format dan lint diperbaiki, workflow CI ditambahkan.
- [x] Batas login paralel dibuktikan dengan test lalu diperbaiki.
- [x] `golang.org/x/net` v0.64.0 (GO-2026-7051).

## Belum dikerjakan

- [ ] `ws` 8.22.2 (High, GHSA-37g9-w4hg-h9qr). Hanya dependensi development lewat `vite-plus`, tidak ikut ke produk. Job CI melaporkannya tanpa menggagalkan build.
- [ ] CP2: upgrade framework ke v0.7.0 (ditunda).
- [ ] CP3: konfigurasi produksi, trusted proxy, cookie `Secure`, perintah membuat admin pertama, paket deployment.
- [ ] CP4: scheduler Preventive Maintenance dan queue worker.
- [ ] CP5: backup dan uji restore.
- [ ] CP6: lupa/reset password dan ganti password sendiri.
- [ ] CP7: notifikasi email.
- [ ] CP8: pembersihan sisa starter, `/api/version`, isi paket rilis.
- [ ] CP9: lisensi, `THIRD_PARTY_NOTICES`, README produk, gerbang rilis.
