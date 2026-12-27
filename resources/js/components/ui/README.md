# Komponen UI dasar

Primitif tampilan CMMS. Tema tetap netral `gray`: latar `gray-50`, permukaan putih, border `gray-200`, satu aksen teal `brand-700` (`#0f766e`) untuk tombol utama, menu aktif, pilihan, dan fokus. Semua komponen menerima `className` dan bisa diimpor satu per satu (`@/components/ui/Button`) atau dari `@/components/ui`.

## Aturan

- Pakai primitif ini. Jangan menyalin string kelas tombol, input, atau kartu ke halaman. Bila butuh gaya yang sama pada elemen lain, pakai `buttonClass()`, `controlClass`, atau `focusRing` dari `classes.ts`.
- Format tanggal, angka, jam, dan ukuran berkas lewat `@/lib/format` (`formatDate`, `formatDateLong`, `formatDateTime`, `formatNumber`, `formatHours`, `formatFileSize`). Jangan membuat `Intl.DateTimeFormat` baru di halaman.
- Teks bermakna minimal `text-gray-600`. `text-gray-400` hanya untuk ikon dekoratif atau garis.
- Semua kontrol memakai fokus `ring-2 ring-brand-600 ring-offset-2`. Jangan menghapus `outline` tanpa pengganti.
- Ikon selalu `aria-hidden`. Tombol yang hanya berisi ikon wajib punya `aria-label`.
- Jangan membuat elemen yang tampak bisa diklik tetapi tidak melakukan apa-apa.

## Gerak

- Durasi 150–250 ms tanpa pantulan. Hanya Tailwind/CSS, tanpa library animasi. Selalu pakai `motion-safe:` / `motion-reduce:`; `app.css` juga mematikan semuanya saat `prefers-reduced-motion`.
- Semua yang mengirim data memakai `Button loading={processing}`. Jangan mengganti label saat proses (lebar tombol jadi berubah).
- Gaya bersama di `classes.ts`: `pressable` (efek ditekan), `fadeIn`, `overlayMotion` (dialog), `iconButtonClass`, `rowActionClass()`.
- `fadeIn` hanya untuk elemen yang tetap terpasang saat data dimuat ulang. Untuk data `Deferred` yang dimuat ulang setelah simpan, pakai `KeptDeferred` supaya skeleton tidak muncul lagi.
- `usePresence` (`motion.ts`) menahan elemen sebentar agar bisa menutup dengan animasi.

## Komponen

| Komponen | Varian / props utama | Contoh |
| --- | --- | --- |
| `Button` | `variant`: `primary` \| `secondary` \| `danger` \| `dangerOutline` \| `ghost`; `size`: `sm` \| `md`; `loading` (nonaktif + spinner di atas label, lebar tetap); `leadingIcon`; `type` default `button` | `<Button type="submit" loading={processing}>Simpan</Button>` |
| `LinkButton` | gaya sama dengan `Button`; `href`, `method`, `as`, `data`, `preserveScroll`; `external` untuk `<a>` biasa | `<LinkButton href="/assets/create" leadingIcon={<Icon name="plus" />}>Tambah aset</LinkButton>` |
| `Input`, `Select`, `Textarea` | atribut HTML biasa; `aria-invalid` membuat border merah; `disabled` abu-abu | `<Input id="name" value={data.name} aria-invalid={invalid('name')} />` |
| `Checkbox` | `label`, `description` opsional | `<Checkbox label="Hanya yang aktif" checked={x} onChange={…} />` |
| `Card` | `title`, `description`, `actions`, `titleAs` (`h2`/`h3`), `padding`: `none` \| `sm` \| `md` | `<Card title="Detail aset">…</Card>` |
| `PageHeader` | `title` (h1), `description`, `actions`, `back: { href, label }` | `<PageHeader title="Aset" back={{ href: '/assets', label: 'Kembali' }} />` |
| `EmptyState` | `title`, `description`, `icon`, `action` | `<EmptyState title="Belum ada aset." />` |
| `Skeleton`, `SkeletonText`, `SkeletonCards`, `SkeletonTable` | `lines`, `count`, `rows`, `columns`, `label` (teks pembaca layar) | `{stats === undefined ? <SkeletonCards /> : …}` |
| `Spinner` | `size`: `sm` \| `md`; `label` membuatnya `role="status"` | `<Spinner label="Memuat…" />` |
| `Alert` | `tone`: `info` \| `success` \| `warning` \| `error` (`role="alert"`); `title` | `<Alert tone="error">{uploadError}</Alert>` |
| `StatCard` | `label`, `value`, `description`, `tone`, `href` | `<StatCard label="Terbuka" value={12} href="/work-orders?status=open" />` |
| `DescriptionList`, `DescriptionItem` | `label`, `full` (2 kolom); nilai kosong jadi "—" | `<DescriptionItem label="Merek">{asset.brand}</DescriptionItem>` |
| `Icon` | `name` (union `IconName`), `size`: `sm` 16 \| `md` 20 \| `lg` 24 | `<Icon name="wrench" />` |

Komponen lama tetap dipakai dengan API yang sama: `FormField` (+ `errorId`, `hintId`, `inputClass`), `Badge` (+ `dot`), `ConfirmDialog`, `Pagination`, `TableWrapper` (+ `caption`).
