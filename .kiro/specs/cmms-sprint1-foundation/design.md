# Design Document: CMMS Sprint 1 — Fondasi, Autentikasi, RBAC, Lokasi, dan Aset

## Overview

Sprint 1 membangun fondasi aplikasi CMMS di atas skeleton Laravel Go yang sudah ada: login/logout berbasis sesi, tiga role (`admin`, `technician`, `requester`), manajemen pengguna oleh Admin, hierarki lokasi, manajemen aset dengan foto opsional, audit trail (`activity_logs`), shell UI berbahasa Indonesia, dan seeder demo. Semua modul berikutnya (work order, jadwal PM, suku cadang) akan memakai pola yang ditetapkan di sini: policy per modul, action yang menulis data bersama `activity_logs` dalam satu transaksi, dan halaman Inertia bertipe.

Dokumen ini ditulis dengan **Go** sebagai notasi kode, karena stack-nya Laravel Go. Nama tabel, kolom, route, dan kode memakai bahasa Inggris. Semua teks yang tampil di UI memakai Bahasa Indonesia.

### Hasil pemeriksaan workspace

| Temuan | Konsekuensi untuk desain |
| --- | --- |
| `go.mod`: module `app`, `go.laravel.com v0.3.0`, `go 1.27`. Cache modul juga berisi v0.4.0, tetapi yang dipakai proyek adalah v0.3.0. | Semua API di dokumen ini diambil dari docs v0.3.0 (`~/go/pkg/mod/go.laravel.com@v0.3.0/docs`). |
| `bootstrap/app.go` sudah memasang `auth.Session[models.User]{}`, `inertia.Middleware{Share, ErrorPage: "Error"}`, driver `postgres.Driver`, `migrations.All`, `seeders.All`. | Tidak perlu driver/middleware dasar baru. Perubahan: tambah `Users` provider, middleware telemetri, `EncryptHistory`, dan perluas `share`. |
| `.env` memakai `DATABASE_URL=postgres://...@localhost:5432/cmms`, `SESSION_DRIVER=database`. | PostgreSQL sudah terkonfigurasi. Test memakai salinan `cmms_test_N` secara otomatis (`laraveltest.RefreshDatabase`), jadi data dev aman. |
| `models/user.go` memiliki `User` tanpa role, plus `CurrentUser(ctx)`. Migrasi `0001_01_01_000000_create_users_table` sudah ada. | Role dan status aktif ditambahkan lewat migrasi `schema.Alter` baru (maju saja, tidak mengubah migrasi lama). |
| `routes/web.go` hanya berisi `/`, `/halo`, dan fallback 404. `handlers/welcome` + `Welcome.tsx` adalah starter. | `/halo`, `handlers/welcome`, `Welcome.tsx`, dan `welcome_test.go` dihapus. `/` mengarah ke `dashboard`. |
| `tests/tests.go` sudah menyetel `OTEL_SDK_DISABLED=true`, `SESSION_DRIVER=memory`, `BCRYPT_ROUNDS=4`. | Test login/RBAC tidak butuh konfigurasi tambahan. |
| `resources/js/pages/Error.tsx` ada dan menerima `error: {status, message}`. | Diperluas dengan pesan Indonesia dan tombol kembali. |
| Direktori `catatan-app/` adalah proyek terpisah di dalam repo. | Tidak disentuh. |
| Docs v0.3.0 hanya mendokumentasikan **tracing** OpenTelemetry, tanpa API metrik. | Observability sprint ini berbasis span. Metrik diturunkan dari span di collector, bukan dari kode aplikasi. |

### Keputusan desain utama

| # | Keputusan | Alasan | Alternatif yang ditolak |
| --- | --- | --- | --- |
| D1 | Role disimpan sebagai kolom `users.role` (enum teks). Otorisasi lewat policy `auth.Ability[models.User]`, bukan middleware per role. | Docs auth menyarankan menyimpan role di model dan memeriksanya di ability. Satu mekanisme untuk handler, form, dan shared props. | Middleware role per route (dua tempat untuk dipelihara, tidak bisa membedakan aksi pada record). |
| D2 | Akun nonaktif ditolak lewat `models.Users` (override `Find` dengan `WHERE is_active = true`) yang didaftarkan di `Options.Users`. Handler login memeriksa `IsActive` untuk memberi pesan yang jelas. | Sesi akun yang dinonaktifkan berakhir pada request berikutnya, sesuai perilaku yang didokumentasikan di "Finding users yourself". | Hanya memeriksa saat login (sesi lama tetap hidup). |
| D3 | Penulisan data + `activity_logs` dilakukan dalam fungsi di `actions/` yang membungkus `db.Transaction`. Bukan listener model event. | Listener event model berjalan setelah commit, sehingga log bisa hilang saat gagal. Transaksi yang sama menjamin "perubahan sukses ⇔ log ada". Pola yang sama dipakai ulang untuk transisi work order dan stok di sprint berikutnya. | `model.Created/Updated/Deleted` listener. |
| D4 | Foto aset disimpan di disk privat (`local`, `storage/app/private`) dan disajikan lewat `assetphotos.Show` setelah cek policy. | Foto fasilitas tidak boleh bisa diakses tanpa login. `web.DiskFile` mengizinkan otorisasi per request. | Disk `public` (URL bisa dibuka siapa saja). |
| D5 | Hierarki lokasi memakai `type` (`building` < `floor` < `area`) dan aturan `level(parent) < level(child)`. | Menjamin graf tanpa siklus tanpa query rekursif, dan memberi constraint CHECK di database. | Adjacency list bebas + deteksi siklus rekursif. |
| D6 | `category` aset adalah kolom string dengan daftar nilai tetap di Go (`models.AssetCategories`). | Spesifikasi tidak menyebut tabel kategori. Daftar tetap cukup untuk filter dan mudah dipindah ke tabel nanti. | Tabel `asset_categories` (di luar cakupan). |
| D7 | Filter lokasi pada daftar aset mencakup semua turunan lokasi tersebut. | Memilih "Gedung Produksi" harus menampilkan aset di lantai dan areanya. Turunan dihitung di memori dari daftar lokasi (jumlah kecil). | Hanya `location_id` persis sama. |
| D8 | Pengguna dengan riwayat aktivitas tidak bisa dihapus (FK `RESTRICT`). Admin menonaktifkan akun. | Audit trail tetap menunjuk pengguna yang valid. | `ON DELETE SET NULL` (menghilangkan atribusi). |
| D9 | Tidak ada dependency Go atau npm baru. | Semua kebutuhan tercakup di framework dan paket frontend yang sudah terpasang. | — |

### Di luar cakupan Sprint 1

Reset/ubah password, verifikasi email, halaman profil, work order, jadwal PM, suku cadang, analitik, Reverb/WebSocket, workflow durable, soft delete, optimistic locking, dan infrastruktur i18n. Topbar hanya menampilkan nama, role, dan tombol keluar.

### Asumsi dan hal yang diverifikasi saat implementasi

1. **Form multipart dengan `PUT`.** Docs routing menyatakan klien JavaScript seperti Inertia mengirim `PUT` asli. Test `TestAssetUpdateAcceptsMultipartPut` memastikan. Jika gagal, fallback: route `POST /assets/{asset}` dengan field `_method` di awal body.
2. **FK self-reference di `schema.Create`** (`locations.parent_id`). Jika blueprint menolak, pisahkan menjadi `Create` lalu `Alter` untuk menambah FK.
3. **Bentuk argumen `Ignore(...)`** pada `model.Unique` (lihat `validation.md#ignoring-a-row`) dan closure `WhereGroup` pada `model.Query` (lihat `queries.md`). Kode di bawah memakai bentuk yang paling umum.
4. **`table.Enum` + `Default` di `schema.Alter` pada PostgreSQL.** Diverifikasi dengan `laravel migrate` pada database kosong dan pada database yang sudah memiliki tabel `users`.
5. **Layout persisten Inertia v3.** Pola `Page.layout` mengikuti dokumentasi Inertia v3 (inertiajs.com/docs/v3). Cek bentuk API-nya sebelum menulis `AppLayout`.

## Architecture

```mermaid
graph TD
    Browser[Browser: React + Inertia] -->|HTTP / XHR Inertia| Global[Global middleware framework]
    Global --> WebGroup[Web group: Session, CSRF]
    WebGroup --> AuthSession["auth.Session[models.User]"]
    AuthSession --> Telemetry["telemetry.UserSpan (span cmms.request)"]
    Telemetry --> InertiaMW["inertia.Middleware (Share, ErrorPage)"]
    InertiaMW --> Guard{Route group}
    Guard -->|guest| Guest["auth.RedirectIfAuthenticated"]
    Guard -->|auth| Authn["auth.Authenticate"]
    Guest --> Handlers
    Authn --> Handlers["handlers/* (tipis)"]
    Handlers --> Forms["Form struct: r.Validate / r.QueryInto"]
    Handlers --> Policies["policies/*: auth.Authorize / auth.Can"]
    Handlers --> Actions["actions/*: db.Transaction"]
    Actions --> Models["models/* (model.Create/Save/Delete)"]
    Actions --> Activity["actions.RecordActivity"]
    Models --> PG[(PostgreSQL)]
    Activity --> PG
    Handlers --> Storage["storage (disk local)"]
    Handlers -->|inertia.Render / RenderPage| Pages["resources/js/pages/*.tsx"]
```

### Struktur file yang ditambah atau diubah

```text
bootstrap/app.go                      (ubah) Users provider, telemetry, EncryptHistory, share
routes/web.go                         (ubah) semua route Sprint 1
models/user.go                        (ubah) Role, IsActive, Users provider, Audit()
models/location.go                    (baru) Location, LocationType
models/asset.go                       (baru) Asset, AssetStatus, Criticality, AssetCategories
models/activity_log.go                (baru) ActivityLog, FieldChange, Diff
policies/roles.go                     (baru) helper allowRoles
policies/user.go, location.go, asset.go
policies/permissions.go               (baru) Permissions untuk shared props
actions/activity.go, users.go, locations.go, assets.go
handlers/sessions/                    Create, Store, Destroy
handlers/dashboard/                   Show
handlers/users/                       Index, Create, Store, Edit, Update, Destroy
handlers/useractivations/             Store, Destroy
handlers/locations/                   Index, Create, Store, Show, Edit, Update, Destroy
handlers/assets/                      Index, Create, Store, Show, Edit, Update, Destroy
handlers/assetphotos/                 Show, Destroy
support/notify/notify.go              (baru) flash toast helper
telemetry/telemetry.go                (baru) middleware UserSpan
database/migrations/                  4 migrasi baru + daftar di migrations.go
database/factories/                   user.go (ubah), location.go, asset.go (baru)
database/seeders/seeders.go           (ubah) seeder "cmms"
tests/feature/                        auth, rbac, users, locations, assets, activity_logs, telemetry
resources/js/...                      lihat bagian Struktur Halaman
```

Dihapus: `handlers/welcome/`, `resources/js/pages/Welcome.tsx`, `resources/js/welcome/`, `tests/feature/welcome_test.go`, route `/halo`.

## Alur Request dan Autentikasi

### Login

```mermaid
sequenceDiagram
    actor U as Pengguna
    participant R as Router + middleware
    participant S as sessions.Store
    participant RL as rate (limiter)
    participant A as auth.Validate / auth.Login
    participant DB as PostgreSQL

    U->>R: GET /login
    R->>R: RedirectIfAuthenticated (guest lolos)
    R-->>U: Inertia "Auth/Login"
    U->>R: POST /login (email, password, remember)
    R->>S: r.Validate[Login]
    S->>RL: rate.Check(login:email|ip)
    alt terlalu banyak percobaan
        RL-->>S: TooManyAttemptsError
        S-->>U: 422 error di field email
    end
    S->>A: auth.Validate[models.User](email, password)
    A->>DB: SELECT user WHERE email
    alt user nil (kredensial salah)
        S->>RL: rate.Hit
        S-->>U: web.Invalid("email", "Email atau kata sandi salah.")
    else user.IsActive = false
        S-->>U: web.Invalid("email", "Akun dinonaktifkan. Hubungi admin.")
    else valid
        S->>A: auth.Login(user, remember)
        S->>RL: rate.Clear
        S-->>U: auth.RedirectIntendedRoute("dashboard")
    end
```

### Request terproteksi dengan RBAC

```mermaid
sequenceDiagram
    actor U as Pengguna
    participant MW as Session + UserSpan
    participant G as auth.Authenticate
    participant H as Handler
    participant P as policies
    participant X as actions
    participant DB as PostgreSQL

    U->>MW: request + cookie sesi
    MW->>DB: Users.Find(id) WHERE is_active = true
    alt sesi tidak valid / akun nonaktif
        MW-->>U: dianggap guest
    end
    MW->>G: lanjut
    alt guest
        G-->>U: 302 /login (atau 401 untuk JSON)
    end
    G->>H: handler
    H->>P: auth.Authorize(r, policies.XxxAbility)
    alt ditolak
        P-->>H: Deny (403)
        H-->>U: Inertia Error page 403
    end
    H->>H: r.Validate / r.QueryInto
    H->>X: actions.CreateAsset(r, ...)
    X->>DB: BEGIN; INSERT asset; INSERT activity_logs; COMMIT
    X-->>H: ok
    H-->>U: 302 + inertia.Flash(toast)
```

### Keputusan akses per request

```mermaid
flowchart TD
    A[Request masuk] --> B{Sesi valid dan akun aktif?}
    B -- tidak --> C{Route guest-only?}
    C -- ya --> D[Tampilkan login]
    C -- tidak --> E[302 /login, simpan intended URL]
    B -- ya --> F{Route guest-only?}
    F -- ya --> G[302 /dashboard]
    F -- tidak --> H{Policy mengizinkan?}
    H -- tidak --> I[403 Error.tsx]
    H -- ya --> J{Validasi lolos?}
    J -- tidak --> K[Redirect back + errors]
    J -- ya --> L[Aksi + activity_logs dalam satu transaksi]
    L --> M[Redirect + flash toast]
```

## Matriks RBAC

A = Admin, T = Technician, R = Requester. `✓` boleh, `—` ditolak (403), `basic` hanya field dasar.

| Kemampuan | A | T | R | Policy |
| --- | --- | --- | --- | --- |
| Lihat, buat, ubah, hapus pengguna; aktif/nonaktif akun | ✓ | — | — | `ViewAnyUser`, `CreateUser`, `UpdateUser`, `DeleteUser`, `ChangeUserActivation` |
| Lihat lokasi (daftar, detail) | ✓ | ✓ | ✓ | `ViewAnyLocation`, `ViewLocation` |
| Buat, ubah, hapus lokasi | ✓ | — | — | `CreateLocation`, `UpdateLocation`, `DeleteLocation` |
| Lihat daftar aset dan detail dasar | ✓ | ✓ | ✓ (basic) | `ViewAnyAsset`, `ViewAsset` |
| Lihat detail lengkap aset + riwayat aktivitas | ✓ | ✓ | — | `ViewAssetDetails` |
| Buat, ubah, hapus aset, hapus foto | ✓ | — | — | `CreateAsset`, `UpdateAsset`, `DeleteAsset` |
| Dashboard | ✓ | ✓ | ✓ | `auth.Authenticate` saja |

"Detail dasar" untuk Requester: `asset_code`, `name`, `category`, `status`, `criticality`, lokasi (jalur), foto. Field `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `notes`, dan riwayat tidak dikirim ke browser.

Technician hanya baca di Sprint 1. Hak ubah status/catatan work order ditambahkan di sprint work order.

## Data Models

### ER diagram

```mermaid
erDiagram
    users ||--o{ activity_logs : "user_id (RESTRICT)"
    locations ||--o{ locations : "parent_id (RESTRICT)"
    locations ||--o{ assets : "location_id (RESTRICT)"

    users {
        bigint id PK
        string name
        string email UK
        string password
        enum role "admin|technician|requester"
        bool is_active
        timestamp created_at
        timestamp updated_at
    }
    locations {
        bigint id PK
        string name
        string code UK
        enum type "building|floor|area"
        bigint parent_id FK "nullable"
        text description "nullable"
    }
    assets {
        bigint id PK
        string asset_code UK
        string name
        string category
        bigint location_id FK
        enum status
        enum criticality
        string brand "nullable"
        string model "nullable"
        string serial_number "nullable"
        date purchase_date "nullable"
        date warranty_until "nullable"
        string photo_path "nullable"
        text notes "nullable"
    }
    activity_logs {
        bigint id PK
        bigint user_id FK "nullable"
        string action
        string entity_type
        bigint entity_id
        jsonb changes "nullable"
        timestamp created_at
    }
```

`activity_logs.entity_id` tidak memakai FK (polimorfik), sehingga riwayat aset yang sudah dihapus tetap terbaca.

### Migrasi PostgreSQL

Semua migrasi maju saja (konvensi proyek). Didaftarkan di `database/migrations/migrations.go` setelah tiga migrasi bawaan. Nama diurutkan setelah `0001_01_01_*`.

```go
// database/migrations/migrations.go
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_01_01_000001_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_01_01_000002_create_locations_table", Run: createLocationsTable},
	{Name: "2026_01_01_000003_create_assets_table", Run: createAssetsTable},
	{Name: "2026_01_01_000004_create_activity_logs_table", Run: createActivityLogsTable},
}
```

```go
// database/migrations/2026_01_01_000001_add_role_to_users_table.go
func addRoleToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Enum("role", "admin", "technician", "requester").Default("requester").Index()
		table.Boolean("is_active").Default(true)
	})
}
```

```go
// database/migrations/2026_01_01_000002_create_locations_table.go
func createLocationsTable(ctx context.Context) error {
	return schema.Create(ctx, "locations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(150)
		table.String("code").Length(50).Unique()
		table.Enum("type", "building", "floor", "area")
		table.ForeignID("parent_id").Nullable().References("locations").RestrictOnDelete()
		table.Text("description").Nullable()
		table.Timestamps()

		table.Index("parent_id")
		table.Index("type")
		table.Check("locations_parent_not_self_check", "parent_id IS NULL OR parent_id <> id")
		table.Check("locations_type_parent_check",
			"(type = 'building' AND parent_id IS NULL) OR (type <> 'building' AND parent_id IS NOT NULL)")
	})
}
```

```go
// database/migrations/2026_01_01_000003_create_assets_table.go
func createAssetsTable(ctx context.Context) error {
	return schema.Create(ctx, "assets", func(table *schema.Blueprint) {
		table.ID()
		table.String("asset_code").Length(50).Unique()
		table.String("name").Length(150)
		table.String("category").Length(50)
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.Enum("status", "operational", "maintenance", "down", "retired").Default("operational")
		table.Enum("criticality", "low", "medium", "high", "critical").Default("medium")
		table.String("brand").Length(100).Nullable()
		table.String("model").Length(100).Nullable()
		table.String("serial_number").Length(100).Nullable()
		table.Date("purchase_date").Nullable()
		table.Date("warranty_until").Nullable()
		table.String("photo_path").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("location_id")
		table.Index("status")
		table.Index("category")
		table.Index("criticality")
		table.Check("assets_warranty_after_purchase_check",
			"warranty_until IS NULL OR purchase_date IS NULL OR warranty_until >= purchase_date")
	})
}
```

```go
// database/migrations/2026_01_01_000004_create_activity_logs_table.go
func createActivityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").RestrictOnDelete()
		table.String("action").Length(30)
		table.String("entity_type").Length(30)
		table.BigInteger("entity_id")
		table.JSONB("changes").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entity_type", "entity_id", "created_at")
		table.Index("user_id", "created_at")
		table.Index("created_at")
	})
}
```

Catatan indeks:

- `assets.asset_code` dan `locations.code` memakai unique index otomatis (`Unique()`), yang juga melayani pencarian persis.
- `(entity_type, entity_id, created_at)` melayani query riwayat aset (`WHERE entity_type = 'asset' AND entity_id = ? ORDER BY created_at DESC`).
- Pencarian teks memakai `ILIKE '%q%'` (`WhereLike(..., false)`), yang tidak memakai btree. Untuk ribuan aset ini cukup. Jika lambat, tambahkan indeks trigram di sprint berikutnya (butuh ekstensi `pg_trgm`).
- `user_id` nullable agar aksi sistem tetap bisa dicatat. Aksi dari request selalu mengisi `user_id`.

### Model Go

```go
// models/user.go (perubahan)
type Role string

const (
	RoleAdmin      Role = "admin"
	RoleTechnician Role = "technician"
	RoleRequester  Role = "requester"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Role            Role       `json:"role"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) HasRole(roles ...Role) bool { return slices.Contains(roles, u.Role) }

// Users membuat akun nonaktif tidak bisa dimuat dari sesi.
type Users struct{ auth.ModelUsers[User] }

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)
	return auth.Found(&user, err)
}
```

`IsActive` dan `Role` tidak diberi tag `db:",default"`, sebab nilai nol `false`/`""` akan menimpa default. Action selalu mengisi keduanya secara eksplisit.

```go
// models/location.go
type LocationType string

const (
	LocationBuilding LocationType = "building"
	LocationFloor    LocationType = "floor"
	LocationArea     LocationType = "area"
)

func (t LocationType) Level() int { /* building=1, floor=2, area=3 */ }

type Location struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Code        string       `json:"code"`
	Type        LocationType `json:"type"`
	ParentID    *int64       `json:"parent_id"`
	Description *string      `json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
```

```go
// models/asset.go
type AssetStatus string
type Criticality string

const (
	AssetOperational AssetStatus = "operational"
	AssetMaintenance AssetStatus = "maintenance"
	AssetDown        AssetStatus = "down"
	AssetRetired     AssetStatus = "retired"

	CriticalityLow      Criticality = "low"
	CriticalityMedium   Criticality = "medium"
	CriticalityHigh     Criticality = "high"
	CriticalityCritical Criticality = "critical"
)

var AssetCategories = []string{
	"production_machine", "hvac", "electrical", "utility", "vehicle", "it_network", "other",
}

type Asset struct {
	ID            int64        `json:"id"`
	AssetCode     string       `json:"asset_code"`
	Name          string       `json:"name"`
	Category      string       `json:"category"`
	LocationID    int64        `json:"location_id"`
	Status        AssetStatus  `json:"status"`
	Criticality   Criticality  `json:"criticality"`
	Brand         *string      `json:"brand"`
	Model         *string      `json:"model"`
	SerialNumber  *string      `json:"serial_number"`
	PurchaseDate  *date.Date   `json:"purchase_date"`
	WarrantyUntil *date.Date   `json:"warranty_until"`
	PhotoPath     *string      `json:"-"`
	Notes         *string      `json:"notes"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`

	Location *Location `json:"location,omitzero" model:"belongs_to"`
}
```

`PhotoPath` bertag `json:"-"` supaya path internal tidak bocor. Frontend menerima `has_photo` dan memakai URL `assets.photo.show`.

```go
// models/activity_log.go
type FieldChange struct {
	Old any `json:"old"`
	New any `json:"new"`
}

type ActivityLog struct {
	ID         int64                          `json:"id"`
	UserID     *int64                         `json:"user_id"`
	Action     string                         `json:"action"`
	EntityType string                         `json:"entity_type"`
	EntityID   int64                          `json:"entity_id"`
	Changes    db.JSON[map[string]FieldChange] `json:"changes"`
	CreatedAt  time.Time                      `json:"created_at" db:",default"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// Diff membandingkan dua snapshot hasil Audit() dan mengembalikan field yang berbeda.
func Diff(before, after map[string]any) map[string]FieldChange
```

Setiap model yang diaudit memiliki `Audit() map[string]any` yang mengembalikan field bernilai primitif (tanggal sebagai `YYYY-MM-DD`). `User.Audit()` tidak memuat `password`, `remember_token`, atau timestamp. Perubahan password dicatat sebagai `{"password": {"old": "[redacted]", "new": "[redacted]"}}`. `Asset.Audit()` tidak memuat `photo_path`; sebagai gantinya kunci `photo` bernilai boolean (ada foto atau tidak). Tambah foto tercatat `{"photo": {"old": false, "new": true}}`, hapus foto `{"old": true, "new": false}`, dan penggantian foto `{"old": true, "new": "replaced"}`. `recentActivity` membuang kunci `photo_path` dari log lama sebelum dikirim ke browser.

Format `changes`:

| `action` | `changes` |
| --- | --- |
| `created` | `{"name": {"old": null, "new": "Pompa A"}, ...}` |
| `updated` | hanya field yang berbeda |
| `deleted` | `{"name": {"old": "Pompa A", "new": null}, ...}` |
| `activated`, `deactivated` | `{"is_active": {"old": false, "new": true}}` |

`entity_type` bernilai `user`, `location`, atau `asset`.

## Components and Interfaces

Bagian ini mencakup komponen backend dan antarmukanya: Route, Handler, Policy, Permission, shared props, form struct, dan Actions.

### Daftar route (`routes/web.go`)

Route memakai `route.Resource` untuk aksi CRUD standar, sesuai konvensi handler satu paket per resource. Operasi di luar tujuh aksi standar menjadi paket sub-resource (`useractivations`, `assetphotos`).

| Method | URI | Nama route | Handler | Guard | Policy |
| --- | --- | --- | --- | --- | --- |
| GET | `/login` | `login` | `sessions.Create` | `RedirectIfAuthenticated` | — |
| POST | `/login` | `login.store` | `sessions.Store` | `RedirectIfAuthenticated` | — |
| POST | `/logout` | `logout` | `sessions.Destroy` | `Authenticate` | — |
| GET | `/` | — | redirect ke `dashboard` | `Authenticate` | — |
| GET | `/dashboard` | `dashboard` | `dashboard.Show` | `Authenticate` | — |
| GET | `/users` | `users.index` | `users.Index` | `Authenticate` | `ViewAnyUser()` |
| GET | `/users/create` | `users.create` | `users.Create` | `Authenticate` | `CreateUser()` |
| POST | `/users` | `users.store` | `users.Store` | `Authenticate` | `CreateUser()` |
| GET | `/users/{user}/edit` | `users.edit` | `users.Edit` | `Authenticate` | `UpdateUser(&u)` |
| PUT/PATCH | `/users/{user}` | `users.update` | `users.Update` | `Authenticate` | `UpdateUser(&u)` |
| DELETE | `/users/{user}` | `users.destroy` | `users.Destroy` | `Authenticate` | `DeleteUser(&u)` |
| POST | `/users/{user}/activation` | `users.activation.store` | `useractivations.Store` | `Authenticate` | `ChangeUserActivation(&u)` |
| DELETE | `/users/{user}/activation` | `users.activation.destroy` | `useractivations.Destroy` | `Authenticate` | `ChangeUserActivation(&u)` |
| GET | `/locations` | `locations.index` | `locations.Index` | `Authenticate` | `ViewAnyLocation()` |
| GET | `/locations/create` | `locations.create` | `locations.Create` | `Authenticate` | `CreateLocation()` |
| POST | `/locations` | `locations.store` | `locations.Store` | `Authenticate` | `CreateLocation()` |
| GET | `/locations/{location}` | `locations.show` | `locations.Show` | `Authenticate` | `ViewLocation(&l)` |
| GET | `/locations/{location}/edit` | `locations.edit` | `locations.Edit` | `Authenticate` | `UpdateLocation(&l)` |
| PUT/PATCH | `/locations/{location}` | `locations.update` | `locations.Update` | `Authenticate` | `UpdateLocation(&l)` |
| DELETE | `/locations/{location}` | `locations.destroy` | `locations.Destroy` | `Authenticate` | `DeleteLocation(&l)` |
| GET | `/assets` | `assets.index` | `assets.Index` | `Authenticate` | `ViewAnyAsset()` |
| GET | `/assets/create` | `assets.create` | `assets.Create` | `Authenticate` | `CreateAsset()` |
| POST | `/assets` | `assets.store` | `assets.Store` | `Authenticate` | `CreateAsset()` |
| GET | `/assets/{asset}` | `assets.show` | `assets.Show` | `Authenticate` | `ViewAsset(&a)`, `ViewAssetDetails(&a)` untuk bagian lengkap |
| GET | `/assets/{asset}/edit` | `assets.edit` | `assets.Edit` | `Authenticate` | `UpdateAsset(&a)` |
| PUT/PATCH | `/assets/{asset}` | `assets.update` | `assets.Update` | `Authenticate` | `UpdateAsset(&a)` |
| DELETE | `/assets/{asset}` | `assets.destroy` | `assets.Destroy` | `Authenticate` | `DeleteAsset(&a)` |
| GET | `/assets/{asset}/photo` | `assets.photo.show` | `assetphotos.Show` | `Authenticate` | `ViewAsset(&a)` |
| DELETE | `/assets/{asset}/photo` | `assets.photo.destroy` | `assetphotos.Destroy` | `Authenticate` | `UpdateAsset(&a)` |

Route bernama `login` dan `dashboard` dipakai framework: `Authenticate` mengarahkan guest ke `login`, dan `RedirectIfAuthenticated` mengarahkan pengguna masuk ke `dashboard`.

```go
// routes/web.go
func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response { return web.RedirectRoute("dashboard") })
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Resource("users", routing.Resource{
			Index: users.Index, Create: users.Create, Store: users.Store,
			Edit: users.Edit, Update: users.Update, Destroy: users.Destroy,
		})
		route.Post("/users/{user}/activation", useractivations.Store).Name("users.activation.store")
		route.Delete("/users/{user}/activation", useractivations.Destroy).Name("users.activation.destroy")

		route.Resource("locations", routing.Resource{
			Index: locations.Index, Create: locations.Create, Store: locations.Store, Show: locations.Show,
			Edit: locations.Edit, Update: locations.Update, Destroy: locations.Destroy,
		})

		route.Resource("assets", routing.Resource{
			Index: assets.Index, Create: assets.Create, Store: assets.Store, Show: assets.Show,
			Edit: assets.Edit, Update: assets.Update, Destroy: assets.Destroy,
		})
		route.Get("/assets/{asset}/photo", assetphotos.Show).Name("assets.photo.show")
		route.Delete("/assets/{asset}/photo", assetphotos.Destroy).Name("assets.photo.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
```

Semua route tulis berada di grup `Authenticate`. Otorisasi per role dilakukan di handler lewat policy, sehingga satu-satunya tempat aturan akses adalah paket `policies/`.

### Policy (`policies/`)

Satu file per modul, mengikuti konvensi docs (`orAdmin`-style wrapper dan helper tak diekspor).

```go
// policies/roles.go
func allowRoles(roles ...models.Role) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.HasRole(roles...))
	}
}

var (
	adminOnly      = allowRoles(models.RoleAdmin)
	anyRole        = allowRoles(models.RoleAdmin, models.RoleTechnician, models.RoleRequester)
	staffOnly      = allowRoles(models.RoleAdmin, models.RoleTechnician)
)
```

```go
// policies/user.go
func ViewAnyUser() auth.Ability[models.User] { return adminOnly }
func CreateUser() auth.Ability[models.User]  { return adminOnly }

func UpdateUser(target *models.User) auth.Ability[models.User] { return adminOnly }

func DeleteUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := adminOnly(ctx, user); err != nil {
			return err
		}
		if user.ID == target.ID {
			return auth.Deny("Anda tidak dapat menghapus akun sendiri.")
		}
		return nil
	}
}

func ChangeUserActivation(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := adminOnly(ctx, user); err != nil {
			return err
		}
		if user.ID == target.ID {
			return auth.Deny("Anda tidak dapat menonaktifkan akun sendiri.")
		}
		return nil
	}
}
```

```go
// policies/location.go
func ViewAnyLocation() auth.Ability[models.User]                 { return anyRole }
func ViewLocation(*models.Location) auth.Ability[models.User]    { return anyRole }
func CreateLocation() auth.Ability[models.User]                  { return adminOnly }
func UpdateLocation(*models.Location) auth.Ability[models.User]  { return adminOnly }
func DeleteLocation(*models.Location) auth.Ability[models.User]  { return adminOnly }
```

```go
// policies/asset.go
func ViewAnyAsset() auth.Ability[models.User]                  { return anyRole }
func ViewAsset(*models.Asset) auth.Ability[models.User]        { return anyRole }
func ViewAssetDetails(*models.Asset) auth.Ability[models.User] { return staffOnly }
func CreateAsset() auth.Ability[models.User]                   { return adminOnly }
func UpdateAsset(*models.Asset) auth.Ability[models.User]      { return adminOnly }
func DeleteAsset(*models.Asset) auth.Ability[models.User]      { return adminOnly }
```

Kebijakan penolakan: pengguna yang sudah login tetapi tidak berhak menerima **403** dengan pesan default ("This action is unauthorized."), yang dilokalkan di `Error.tsx` berdasarkan `status`. `auth.DenyAsNotFound()` tidak dipakai, karena data lokasi dan aset memang boleh diketahui keberadaannya oleh semua role.

### Permission untuk frontend

```go
// policies/permissions.go
type Permissions struct {
	ManageUsers       bool `json:"manage_users"`
	ManageLocations   bool `json:"manage_locations"`
	ManageAssets      bool `json:"manage_assets"`
	ViewAssetDetails  bool `json:"view_asset_details"`
}

func For(ctx context.Context) (Permissions, error) {
	var p Permissions
	checks := []struct {
		dst     *bool
		ability auth.Ability[models.User]
	}{
		{&p.ManageUsers, ViewAnyUser()},
		{&p.ManageLocations, CreateLocation()},
		{&p.ManageAssets, CreateAsset()},
		{&p.ViewAssetDetails, ViewAssetDetails(nil)},
	}
	for _, c := range checks {
		ok, err := auth.Can(ctx, c.ability)
		if err != nil {
			return Permissions{}, err
		}
		*c.dst = ok
	}
	return p, nil
}
```

Flag ini hanya untuk menyembunyikan menu dan tombol. Keamanan tetap ditegakkan di server oleh policy. Untuk guest, `auth.Can` mengembalikan `false`, sehingga seluruh flag `false`.

### Shared props dan `bootstrap/app.go`

```go
// bootstrap/app.go (perubahan)
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(telemetry.UserSpan{})
	m.Web.Append(inertia.Middleware{
		Share:          share,
		ErrorPage:      "Error",
		EncryptHistory: true,
	})
},
Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

func share(r *web.Request) (inertia.Props, error) {
	can, err := policies.For(r)
	if err != nil {
		return nil, err
	}

	var user any
	if u := models.CurrentUser(r); u != nil {
		user = SharedUser{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role}
	}

	return inertia.Props{
		"name":      config.From(r).App.Name,
		"auth.user": user,
		"auth.can":  can,
	}, nil
}
```

`SharedUser` adalah struct kecil (`id`, `name`, `email`, `role`) agar props tidak membawa field lain. Pesan sukses/gagal memakai `inertia.Flash(r, "toast", notify.Toast{...})` dan dibaca frontend dari `usePage().flash.toast`. Prop `status` bawaan starter dipertahankan (dipakai untuk pesan halaman kedaluwarsa).

`models.CurrentUser` memakai `auth.User`, yang aman di request web. Fungsi `share` hanya berjalan di request web, sehingga tidak ada risiko panic seperti di job atau command.

### Form struct dan handler

Handler tipis: baca input, otorisasi, panggil action, balas. Berikut bentuk representatif. Handler lain mengikuti pola yang sama.

#### Sesi

```go
// handlers/sessions/sessions.go
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan. Coba lagi beberapa saat."))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		return web.Invalid("email", "Email atau kata sandi salah.")
	}
	if !user.IsActive {
		return web.Invalid("email", "Akun Anda dinonaktifkan. Hubungi administrator.")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
```

Pesan "akun dinonaktifkan" hanya muncul setelah password benar, sehingga tidak membocorkan status akun kepada pihak yang tidak tahu password.

#### Pengguna

```go
// handlers/users/users.go
type Input struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password *string     `json:"password"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.User]("email")
	if id := r.PathValue("user"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleTechnician, models.RoleRequester)),
		rule.Field(&f.Password, rule.Min(8), hash.Password, rule.Confirmed),
	), nil
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateUser()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Password == nil {
		return web.Invalid("password", "Kata sandi wajib diisi.")
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, IsActive: true}
	if err := actions.CreateUser(r, &user, *form.Password); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pengguna berhasil dibuat.")
	return web.RedirectRoute("users.index")
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateUser(&target)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateUser(r, &target, actions.UserChanges{
		Name: form.Name, Email: form.Email, Role: form.Role, Password: form.Password,
	})
	if errors.Is(err, actions.ErrLastAdmin) || errors.Is(err, actions.ErrOwnRole) {
		return web.Invalid("role", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pengguna berhasil diperbarui.")
	return web.RedirectRoute("users.index")
}
```

`Destroy` memakai `policies.DeleteUser`, lalu `actions.DeleteUser`. Jika pengguna punya baris `activity_logs`, action mengembalikan `ErrHasActivity` dan handler membalas toast error "Pengguna memiliki riwayat aktivitas. Nonaktifkan akun sebagai gantinya." tanpa mengubah data.

`useractivations.Store` memanggil `actions.SetUserActive(r, &target, true)`, dan `Destroy` memanggil `false`. Tindakan menonaktifkan admin terakhir ditolak oleh `ErrLastAdmin`.

#### Lokasi

```go
// handlers/locations/locations.go
type Input struct {
	Name        string              `json:"name"`
	Code        string              `json:"code" transform:"uppercase"`
	Type        models.LocationType `json:"type"`
	ParentID    *int64              `json:"parent_id"`
	Description *string             `json:"description"`
}
```

Validasi deklaratif: `Name` wajib, maks 150; `Code` wajib, maks 50, unik (dengan `Ignore` saat update); `Type` termasuk salah satu dari tiga nilai; `ParentID` opsional dan, bila ada, `model.Exists[models.Location]()`.

Aturan hierarki bergantung pada data, jadi diperiksa setelah validasi oleh `actions.CheckLocationParent(ctx, input, selfID)`, dan pelanggarannya dikembalikan sebagai `web.Invalid("parent_id", pesan)`:

| Aturan | Pesan |
| --- | --- |
| `type = building` ⇒ `parent_id` harus kosong | "Gedung tidak boleh memiliki induk." |
| `type = floor` ⇒ induk bertipe `building` | "Lantai harus berada di dalam gedung." |
| `type = area` ⇒ induk bertipe `floor` atau `building` | "Area harus berada di dalam lantai atau gedung." |
| Update: tipe tidak boleh berubah bila punya anak | "Tipe tidak dapat diubah karena lokasi memiliki sub-lokasi." |
| Update: induk tidak boleh diri sendiri | "Induk tidak valid." |

Invarian `level(induk) < level(anak)` membuat siklus mustahil: induk baru harus berlevel lebih rendah dari lokasi itu, sedangkan semua turunannya berlevel lebih tinggi.

`Index` mengirim seluruh lokasi (daftar kecil) dan frontend membentuk pohon. `Show` mengirim lokasi, jalur induk, sub-lokasi langsung, dan jumlah aset di lokasi tersebut.

`Destroy` menolak penghapusan lokasi yang masih memiliki sub-lokasi atau aset: toast error "Lokasi masih memiliki sub-lokasi atau aset." Pemeriksaan di action; FK `RESTRICT` adalah jaring pengaman terakhir.

#### Aset

```go
// handlers/assets/assets.go
type Filters struct {
	Q           string             `json:"q"`
	Status      models.AssetStatus `json:"status"`
	Category    string             `json:"category"`
	LocationID  int64              `json:"location_id"`
	Criticality models.Criticality `json:"criticality"`
	Page        int                `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.Q, rule.Max(100)),
		rule.Field(&f.Status, rule.In(models.AssetOperational, models.AssetMaintenance, models.AssetDown, models.AssetRetired)),
		rule.Field(&f.Criticality, rule.In(models.CriticalityLow, models.CriticalityMedium, models.CriticalityHigh, models.CriticalityCritical)),
	)
}
```

`r.QueryInto` bersifat lenient: nilai filter yang tidak valid dibuang dan field kembali ke nilai nol, sehingga bookmark lama tidak menghasilkan error.

```go
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyAsset()); err != nil {
		return web.Fail(err)
	}

	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Asset]().With("location").OrderBy("asset_code")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Criticality != "" {
		query = query.WhereEq("criticality", filters.Criticality)
	}
	if filters.Category != "" {
		query = query.WhereEq("category", filters.Category)
	}
	if filters.LocationID != 0 {
		query = query.WhereIn("location_id", models.WithDescendants(locations, filters.LocationID))
	}
	if q := strings.TrimSpace(filters.Q); q != "" {
		pattern := "%" + escapeLike(q) + "%"
		query = query.WhereGroup(func(g *db.Query) *db.Query {
			return g.WhereLike("asset_code", pattern, false).
				OrWhereLike("name", pattern, false).
				OrWhereLike("serial_number", pattern, false).
				OrWhereLike("brand", pattern, false).
				OrWhereLike("model", pattern, false)
		})
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(IndexPage{
		Assets:    page.Map(toRow).WithQueryString(),
		Filters:   filters,
		Locations: locations,
		Options:   newOptions(),
	})
}
```

- `escapeLike` meng-escape `\`, `%`, dan `_` dengan backslash, supaya karakter itu dicari apa adanya (default escape LIKE di PostgreSQL adalah backslash). Parameter selalu di-bind, tidak pernah digabung ke SQL mentah.
- Urutan tetap `asset_code` (unik), jadi pagination deterministik. Parameter sort dari pengguna tidak diterima di sprint ini.
- `toRow` memetakan ke `AssetRow` (`id`, `asset_code`, `name`, `category`, `status`, `criticality`, `has_photo`, `location {id, code, name}`), yang aman untuk semua role.
- `WithDescendants(locations, id)` menelusuri daftar lokasi di memori dan mengembalikan `id` beserta seluruh turunannya.

```go
type Input struct {
	AssetCode     string             `json:"asset_code" transform:"uppercase"`
	Name          string             `json:"name"`
	Category      string             `json:"category"`
	LocationID    int64              `json:"location_id"`
	Status        models.AssetStatus `json:"status"`
	Criticality   models.Criticality `json:"criticality"`
	Brand         *string            `json:"brand"`
	Model         *string            `json:"model"`
	SerialNumber  *string            `json:"serial_number"`
	PurchaseDate  *date.Date         `json:"purchase_date"`
	WarrantyUntil *date.Date         `json:"warranty_until"`
	Notes         *string            `json:"notes"`
	Photo         *web.Upload        `json:"photo"`
}
```

Aturan: `AssetCode` wajib, maks 50, `rule.AlphaDash`, unik (ignore saat update); `Name` wajib maks 150; `Category` wajib dan `rule.In(models.AssetCategories...)`; `LocationID` wajib dan `model.Exists[models.Location]()`; `Status`/`Criticality` wajib dan `rule.In(...)`; `Brand`/`Model`/`SerialNumber` maks 100; `WarrantyUntil` `rule.AfterOrEqual(&f.PurchaseDate)`; `Notes` maks 2000; `Photo` `rule.Image`, `rule.Mimes("jpg", "jpeg", "png", "webp")`, `rule.Max(2048)` (KB).

```go
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAsset()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	asset := form.toAsset()
	if form.Photo != nil {
		path, err := form.Photo.Store(r, storage.From(r), "assets")
		if err != nil {
			return web.Fail(err)
		}
		asset.PhotoPath = &path
	}

	if err := actions.CreateAsset(r, &asset); err != nil {
		cleanupPhoto(r, asset.PhotoPath)
		return web.Fail(err)
	}

	notify.Success(r, "Aset berhasil dibuat.")
	return web.RedirectRoute("assets.show", "asset", &asset)
}
```

`Update` menyimpan foto baru lebih dulu, memanggil `actions.UpdateAsset`, lalu menghapus foto lama hanya setelah commit berhasil. Jika action gagal, foto baru dihapus. `assetphotos.Destroy` mengosongkan `photo_path` lewat `actions.UpdateAsset` lalu menghapus filenya. `assetphotos.Show` mengotorisasi `ViewAsset` lalu mengembalikan `web.DiskFile(storage.From(r), *asset.PhotoPath)`, atau 404 bila tidak ada foto.

`Show` mengirim props bertipe lewat `inertia.RenderPage`:

```go
type ShowPage struct {
	Asset        AssetDetail     `json:"asset"`
	LocationPath []LocationCrumb `json:"location_path"`
	Activity     *inertia.Prop   `json:"activity,omitzero"`
}

func (ShowPage) Component() string { return "Assets/Show" }
```

`AssetDetail` memuat field dasar untuk semua role. Field lengkap (`brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `notes`) berupa pointer dengan `omitzero` dan hanya diisi bila `auth.Can(r, policies.ViewAssetDetails(&asset))` bernilai true. `Activity` hanya diisi untuk role tersebut:

```go
logs := model.Query[models.ActivityLog]().
	With("user").
	WhereEq("entity_type", "asset").
	WhereEq("entity_id", asset.ID).
	OrderByDesc("created_at").
	Limit(50)
page.Activity = inertia.Defer(logs.Get)
```

Riwayat dimuat sebagai deferred prop supaya detail aset tampil lebih dulu. Sprint ini menampilkan 50 entri terbaru. Pagination riwayat ditunda.

#### Dashboard

`dashboard.Show` merender `Dashboard` dengan nama pengguna. Untuk Admin dan Technician, ringkasan jumlah aset per status dikirim sebagai `inertia.Defer` (empat `Count` pada `assets`).

### Actions (`actions/`)

Action membungkus penulisan data dan log dalam satu transaksi. Action dipanggil hanya dari handler, karena `RecordActivity` membaca pengguna dari context request. Untuk command atau job, panggil dengan `auth.WithUser` (lihat docs autentikasi). Seeder tidak memanggil action, jadi data demo tidak menghasilkan log.

```go
// actions/activity.go
type Action string

const (
	ActionCreated     Action = "created"
	ActionUpdated     Action = "updated"
	ActionDeleted     Action = "deleted"
	ActionActivated   Action = "activated"
	ActionDeactivated Action = "deactivated"
)

type Entity string

const (
	EntityUser     Entity = "user"
	EntityLocation Entity = "location"
	EntityAsset    Entity = "asset"
)

func RecordActivity(ctx context.Context, action Action, entity Entity, entityID int64, changes map[string]models.FieldChange) error {
	ctx, span := tracing.Start(ctx, "activity.record",
		"activity.action", string(action), "activity.entity_type", string(entity), "activity.entity_id", entityID)
	defer span.End()

	entry := models.ActivityLog{
		Action:     string(action),
		EntityType: string(entity),
		EntityID:   entityID,
		Changes:    db.JSON[map[string]models.FieldChange]{V: changes},
	}
	if user := models.CurrentUser(ctx); user != nil {
		entry.UserID = &user.ID
	}

	return model.Create(ctx, &entry)
}
```

```go
// actions/assets.go
func CreateAsset(ctx context.Context, asset *models.Asset) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, asset); err != nil {
			return err
		}
		return RecordActivity(ctx, ActionCreated, EntityAsset, asset.ID, models.Diff(nil, asset.Audit()))
	})
}

func UpdateAsset(ctx context.Context, asset *models.Asset, next models.Asset) error {
	before := asset.Audit()

	return db.Transaction(ctx, func(ctx context.Context) error {
		next.ID, next.CreatedAt = asset.ID, asset.CreatedAt
		if err := model.Save(ctx, &next); err != nil {
			return err
		}
		changes := models.Diff(before, next.Audit())
		if len(changes) == 0 {
			return nil
		}
		return RecordActivity(ctx, ActionUpdated, EntityAsset, asset.ID, changes)
	})
}

func DeleteAsset(ctx context.Context, asset *models.Asset) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, asset); err != nil {
			return err
		}
		return RecordActivity(ctx, ActionDeleted, EntityAsset, asset.ID, models.Diff(asset.Audit(), nil))
	})
}
```

Pemanggilan `model.Save` menulis semua kolom (lihat `models.md#saving-every-column`). Update tanpa perubahan tidak membuat log. Penyimpanan konkuren memakai aturan "tulis terakhir menang" di sprint ini.

`actions/users.go` menambah aturan berikut di dalam transaksi:

| Fungsi | Aturan tambahan |
| --- | --- |
| `CreateUser` | Hash password dengan `hash.Make`. Log tidak memuat password. |
| `UpdateUser` | `ErrOwnRole` bila admin mengubah role dirinya sendiri. `ErrLastAdmin` bila perubahan membuat jumlah admin aktif menjadi nol. Password hanya ditulis bila diisi, dan dicatat `[redacted]`. |
| `SetUserActive` | Mencatat `activated` atau `deactivated`. `ErrLastAdmin` bila menonaktifkan admin aktif terakhir. |
| `DeleteUser` | `ErrHasActivity` bila ada baris `activity_logs` untuk `user_id`. Menolak penghapusan admin aktif terakhir. |

Pemeriksaan admin terakhir membaca baris admin aktif dengan `LockForUpdate()` di dalam transaksi (via `Get`, bukan `Count`, karena `FOR UPDATE` tidak berlaku untuk agregat di PostgreSQL), sehingga dua request bersamaan tidak bisa sama-sama lolos.

`actions/locations.go`: `CreateLocation`, `UpdateLocation`, `DeleteLocation`, dan `CheckLocationParent`, dengan pola yang sama seperti aset.

### Notifikasi flash

```go
// support/notify/notify.go
type Toast struct {
	Type    string `json:"type"` // success | error
	Message string `json:"message"`
}

func Success(r *web.Request, message string) { inertia.Flash(r, "toast", Toast{"success", message}) }
func Error(r *web.Request, message string)   { inertia.Flash(r, "toast", Toast{"error", message}) }
```

## Struktur Halaman Frontend

```text
resources/js/
├── app.tsx                         (ada) entry Inertia
├── layouts/
│   ├── AppLayout.tsx               shell: sidebar + topbar + FlashToast + <main>
│   └── GuestLayout.tsx             layout halaman login
├── components/
│   ├── Sidebar.tsx                 menu berdasarkan `auth.can`; drawer di layar kecil
│   ├── Topbar.tsx                  tombol menu (mobile), nama + role, tombol Keluar
│   ├── FlashToast.tsx              baca usePage().flash.toast, tutup otomatis 5 detik
│   ├── Pagination.tsx              render `links` dari paginator
│   ├── Badge.tsx                   status, criticality, role
│   ├── ConfirmDialog.tsx           konfirmasi hapus/nonaktifkan
│   ├── FormField.tsx               label + input + pesan error
│   ├── users/UserForm.tsx
│   ├── locations/LocationForm.tsx
│   └── assets/AssetForm.tsx, AssetFilters.tsx
├── lib/labels.ts                   label Indonesia untuk enum (role, status, kritikalitas, kategori, tipe lokasi, aksi)
├── types/index.ts                  SharedProps, Paginated<T>, User, Location, Asset, ActivityLog
└── pages/
    ├── Error.tsx                   (ubah) pesan Indonesia per status
    ├── Auth/Login.tsx
    ├── Dashboard.tsx
    ├── Users/{Index,Create,Edit}.tsx
    ├── Locations/{Index,Show,Create,Edit}.tsx
    └── Assets/{Index,Show,Create,Edit}.tsx
```

Konvensi frontend (dari skill `inertia-frontend`): tipe props eksplisit per halaman, `<Link>` untuk navigasi internal, `<Form>` dari `@inertiajs/react` untuk formulir, Tailwind v4 lewat `resources/css/app.css`, dan penanganan `undefined` untuk deferred props (skeleton pada riwayat aset).

### Layout dan perilaku

- **Responsif:** sidebar tetap di layar ≥ `lg`, menjadi drawer di bawahnya (tombol menu di topbar). Tabel di layar kecil dapat digulir horizontal.
- **Menu sidebar:** Dashboard, Aset, Lokasi untuk semua role. Pengguna hanya jika `auth.can.manage_users`. Menu dipilih dari `auth.can`, bukan dari string role.
- **Topbar:** nama dan label role (`Admin`, `Teknisi`, `Pelapor`), tombol Keluar (`<Link method="post" href="/logout" as="button">`).
- **Flash:** `FlashToast` menampilkan `toast.message` bila `typeof toast === 'object'` dengan `type` dan `message` bertipe string, `role="status"` untuk sukses dan `role="alert"` untuk error.
- **Tombol aksi:** "Tambah", "Ubah", "Hapus" tampil hanya jika flag `can` terkait `true`. Server tetap menolak bila flag dilewati.
- **`Error.tsx`:** peta pesan berdasarkan `error.status`:

| Status | Judul | Pesan |
| --- | --- | --- |
| 403 | Akses ditolak | Anda tidak memiliki izin untuk membuka halaman ini. |
| 404 | Halaman tidak ditemukan | Halaman yang Anda cari tidak ada atau sudah dipindahkan. |
| 419 | Sesi berakhir | Sesi Anda sudah berakhir. Muat ulang halaman lalu coba lagi. |
| 429 | Terlalu banyak permintaan | Coba lagi beberapa saat. |
| 5xx | Terjadi kesalahan | Terjadi kesalahan pada server. Silakan coba lagi nanti. |

Halaman memuat tombol "Kembali ke dashboard" (`<Link href="/dashboard">`).

### Halaman dan props

| Halaman | Props utama (`inertia.RenderPage`) |
| --- | --- |
| `Auth/Login` | — (error validasi otomatis di `errors.email`) |
| `Dashboard` | `stats?: {operational, maintenance, down, retired}` (deferred, hanya Admin/Technician) |
| `Users/Index` | `users: Paginated<User>` (urut `name`, 15 per halaman) |
| `Users/Create`, `Users/Edit` | `roles: Role[]`, `user?: User` |
| `Locations/Index` | `locations: Location[]` (pohon dibentuk di frontend). Tombol kelola mengikuti `auth.can.manage_locations` |
| `Locations/Show` | `location`, `path: Crumb[]`, `children: Location[]`, `asset_count: number` |
| `Locations/Create`, `Edit` | `location?`, `locations: Location[]` (kandidat induk), `types: LocationType[]` |
| `Assets/Index` | `assets: Paginated<AssetRow>`, `filters`, `locations`, `options: {categories, statuses, criticalities}` |
| `Assets/Show` | `asset: AssetDetail`, `location_path`, `activity?` (deferred; tidak dikirim ke Requester) |
| `Assets/Create`, `Edit` | `asset?`, `locations`, `options` |

`Assets/Index` menjaga filter di query string (`q`, `status`, `category`, `location_id`, `criticality`, `page`). Perubahan filter memakai `router.get` dengan `preserveState` dan `replace`, dan pencarian teks ditunda (debounce) sekitar 300 ms. `WithQueryString()` pada paginator mempertahankan filter saat pindah halaman.

## Seeder dan Factory

`database/seeders/seeders.go` mengganti seeder `database` bawaan (yang membuat "Test User") dengan seeder `cmms` (`WithoutEvents: true`). Seeder menolak berjalan bila `cfg.App.Env == config.Production`, karena memuat kata sandi demo. Seluruh data dibuat lewat `model.FirstOrCreate` dengan kunci `email`, `code`, atau `asset_code`, sehingga aman dijalankan ulang.

| Akun | Email | Role | Password |
| --- | --- | --- | --- |
| Admin Demo | `admin@cmms.test` | `admin` | `password` |
| Teknisi Demo | `technician@cmms.test` | `technician` | `password` |
| Pelapor Demo | `requester@cmms.test` | `requester` | `password` |

Hash diperoleh dari `hash.Make`, atau `factory.Faker.Password()` (hash `"password"` yang dipakai ulang).

Lokasi demo:

| Kode | Nama | Tipe | Induk |
| --- | --- | --- | --- |
| `GP` | Gedung Produksi | building | — |
| `GP-L1` | Lantai 1 | floor | `GP` |
| `GP-L1-CNC` | Area Mesin CNC | area | `GP-L1` |
| `GP-L2` | Lantai 2 | floor | `GP` |
| `GP-L2-PKG` | Area Pengemasan | area | `GP-L2` |
| `GK` | Gedung Kantor | building | — |
| `GK-L1` | Lantai 1 | floor | `GK` |
| `GK-L1-SRV` | Ruang Server | area | `GK-L1` |
| `GU` | Gedung Utilitas | building | — |
| `GU-UTL` | Area Utilitas | area | `GU` |

Aset demo (12):

| Kode | Nama | Kategori | Lokasi | Status | Kritikalitas |
| --- | --- | --- | --- | --- | --- |
| `AST-0001` | Mesin CNC Milling 1 | production_machine | `GP-L1-CNC` | operational | critical |
| `AST-0002` | Mesin CNC Lathe 2 | production_machine | `GP-L1-CNC` | maintenance | high |
| `AST-0003` | Kompresor Udara Utama | utility | `GU-UTL` | operational | critical |
| `AST-0004` | Genset 500 kVA | electrical | `GU-UTL` | operational | critical |
| `AST-0005` | Panel Distribusi LV-1 | electrical | `GU-UTL` | operational | high |
| `AST-0006` | AC Sentral Lantai 1 | hvac | `GK-L1` | operational | medium |
| `AST-0007` | AC Presisi Ruang Server | hvac | `GK-L1-SRV` | down | critical |
| `AST-0008` | Server Rack A | it_network | `GK-L1-SRV` | operational | high |
| `AST-0009` | Mesin Pengemas Otomatis | production_machine | `GP-L2-PKG` | operational | medium |
| `AST-0010` | Forklift Listrik 1 | vehicle | `GP` | operational | medium |
| `AST-0011` | Pompa Air Cadangan | utility | `GU-UTL` | retired | low |
| `AST-0012` | Switch Jaringan Core | it_network | `GK-L1-SRV` | maintenance | high |

Set ini mencakup keempat status, keempat tingkat kritikalitas, dan enam dari tujuh kategori, sehingga semua filter dapat dicoba secara manual. Aset demo tidak memiliki foto.

Factory untuk test: `factories.User` diperluas dengan `Role: models.RoleRequester` dan `IsActive: true`, ditambah state `AsAdmin`, `AsTechnician`, `AsRequester`, dan `Inactive` (fungsi bertanda `(_ *factory.Faker, user *models.User)` seperti `Unverified`). `factories.Location` dan `factories.Asset` dibuat dengan `fake.Unique()` untuk `code` dan `asset_code`. Password factory adalah `"password"`.

## Observability (OpenTelemetry)

Framework sudah membuat span otomatis untuk setiap request HTTP, query database, transaksi, operasi cache, dan workflow (docs `tracing.md`). Konvensi default tidak diubah. Sprint ini hanya menambah dua hal:

1. **Middleware `telemetry.UserSpan`** di grup `web`, dipasang setelah `auth.Session`. Middleware membuka span anak `cmms.request` dengan atribut `user.id` dan `user.role`, lalu meneruskan context-nya, sehingga query dan span `activity.record` menjadi anak span ini. Email dan nama tidak dikirim, karena trace bisa keluar ke layanan pihak ketiga.
2. **Span `activity.record`** pada `actions.RecordActivity` dengan atribut `activity.action`, `activity.entity_type`, `activity.entity_id`.

```go
// telemetry/telemetry.go
package telemetry

type UserSpan struct{}

func (UserSpan) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	ctx, span := tracing.Start(r, "cmms.request", "user.id", user.ID, "user.role", string(user.Role))
	defer span.End()

	return next(r.WithContext(ctx))
}
```

Konfigurasi lewat environment (tidak ada kode tambahan, dan tanpa endpoint tidak ada span yang direkam):

```ini
OTEL_SERVICE_NAME=cmms
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
# OTEL_TRACES_SAMPLER=parentbased_traceidratio
# OTEL_TRACES_SAMPLER_ARG=0.1
```

Nilai contoh ditambahkan sebagai komentar ke `.env.example`. Untuk lokal, Jaeger dapat dijalankan dengan `docker run --rm -p 4318:4318 -p 16686:16686 jaegertracing/jaeger`. `tests/tests.go` sudah mematikan SDK (`OTEL_SDK_DISABLED=true`).

Metrik HTTP/DB dasar (latensi, jumlah error) diturunkan dari span di sisi collector (misalnya span-metrics), karena docs v0.3.0 tidak menyediakan API metrik aplikasi. Penambahan provider kustom lewat `options.TracerProvider` di `main.go` tidak diperlukan.

## Error Handling

| Skenario | Kondisi | Respons | Pemulihan |
| --- | --- | --- | --- |
| Guest membuka halaman terproteksi | Tidak ada sesi | 302 ke `/login`, URL tujuan disimpan | Setelah login, `RedirectIntendedRoute` mengembalikan ke URL tersebut |
| Kredensial salah | `auth.Validate` mengembalikan nil | 422 / redirect back, error di `email` | Pengguna mencoba lagi |
| Terlalu banyak percobaan login | > 5 gagal per menit per email+IP | Error di `email` | Tunggu hingga jendela berakhir |
| Akun nonaktif | `is_active = false` | Saat login: error di `email`. Sesi berjalan: dianggap guest pada request berikutnya | Admin mengaktifkan kembali |
| Role tidak berhak | Policy menolak | 403, `Error.tsx` | Gunakan menu yang sesuai role |
| Record tidak ada | `model.FromRoute` gagal | 404, `Error.tsx` | — |
| Validasi gagal | Rule tidak lolos | Redirect back dengan `errors` dan input lama | Perbaiki isian |
| Aturan bisnis dilanggar | `ErrLastAdmin`, `ErrOwnRole`, hierarki lokasi | `web.Invalid(field, pesan)` | Ubah data sesuai pesan |
| Hapus ditolak karena relasi | Lokasi punya anak/aset, pengguna punya riwayat | Toast error, data tidak berubah | Pindahkan/hapus relasi, atau nonaktifkan akun |
| Unggah foto tidak valid | Bukan gambar, > 2 MB | Error di `photo` | Pilih file lain |
| Transaksi gagal | Error DB di tengah action | Rollback penuh (data dan log), 500 | Foto yang sudah diunggah dihapus oleh handler |
| Sesi kedaluwarsa (CSRF) | Token tidak cocok | Halaman kedaluwarsa (lihat `inertia.md#expired-pages`) / 419 | Muat ulang |
| Kegagalan tak terduga | Panic atau error non-validasi | 500, `Error.tsx`, span ditandai gagal | Telusuri lewat log dan trace |

## Testing Strategy

Test memakai `tests.New(t)` (database `cmms_test_N`, setiap test dalam transaksi yang di-rollback), factory untuk data, `client.ActingAs(&user)` untuk request terautentikasi, dan `laraveltest.FakeDisk()` untuk file. Setiap file test mengikuti `package feature_test` seperti test yang sudah ada. Tidak ada library baru: properti ditulis sebagai test tabel dengan generator sederhana ber-seed (`math/rand/v2` dengan seed tetap), bukan framework property-based.

### Pembagian file

| File | Fokus |
| --- | --- |
| `auth_test.go` | Login, logout, throttle, akun nonaktif, shared props |
| `rbac_test.go` | Matriks role × route (isolasi akses antar role) |
| `users_test.go` | CRUD pengguna, aktivasi, aturan admin terakhir |
| `locations_test.go` | CRUD lokasi, aturan hierarki, hapus ditolak |
| `assets_test.go` | CRUD aset, filter, pencarian, pagination, foto, tampilan Requester |
| `activity_logs_test.go` | Atomisitas dan isi audit trail (termasuk panggilan langsung ke action) |
| `telemetry_test.go` | Middleware `UserSpan` tidak mengubah respons |

### Login

```go
func TestUsersCanLogInWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsAdmin))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestLoginFailsWithWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"salah"}}).
		AssertInvalid("email").
		AssertGuest()
}
```

Kasus lain di `auth_test.go`:

- `TestGuestsAreRedirectedToLoginFromProtectedPages`: tabel path (`/dashboard`, `/users`, `/locations`, `/assets`, `/assets/1`) mengarah ke `/login`.
- `TestAuthenticatedUsersAreRedirectedAwayFromLogin`: `GET /login` sebagai pengguna masuk mengarah ke `/dashboard`.
- `TestInactiveUsersCannotLogIn`: password benar, akun nonaktif, error di `email`, tetap guest.
- `TestDeactivatedUsersLoseTheirSession`: login lewat `POST /login`, nonaktifkan akun di database, `GET /dashboard` mengarah ke `/login`.
- `TestLoginIsThrottledAfterFiveFailures`: lima kegagalan, percobaan keenam dengan password benar tetap ditolak.
- `TestLogoutEndsTheSession`: `POST /logout` mengarah ke `/login` dan `AssertGuest`.
- `TestSharedPropsExposeUserAndPermissions`: per role, `AssertProp("auth.user.role", ...)`, `AssertProp("auth.can.manage_users", ...)`, dan `AssertPropMissing("auth.user.password")`. Untuk guest, `auth.user` bernilai null.

### Isolasi akses RBAC

```go
func TestRolesAreIsolatedByRoute(t *testing.T) {
	client := tests.New(t)
	loc := client.Create(factories.Location)
	asset := client.Create(factories.Asset.For("location", loc))
	other := client.Create(factories.User)

	users := map[string]models.User{
		"admin":      client.Create(factories.User.State(factories.AsAdmin)),
		"technician": client.Create(factories.User.State(factories.AsTechnician)),
		"requester":  client.Create(factories.User.State(factories.AsRequester)),
	}

	cases := []struct {
		method, path string
		want         map[string]int // admin, technician, requester
	}{
		{"GET", "/users", map[string]int{"admin": 200, "technician": 403, "requester": 403}},
		{"GET", "/users/create", ...},
		{"GET", fmt.Sprintf("/users/%d/edit", other.ID), ...},
		{"GET", "/locations", map[string]int{"admin": 200, "technician": 200, "requester": 200}},
		{"GET", "/locations/create", map[string]int{"admin": 200, "technician": 403, "requester": 403}},
		{"GET", "/assets", map[string]int{"admin": 200, "technician": 200, "requester": 200}},
		{"GET", "/assets/create", map[string]int{"admin": 200, "technician": 403, "requester": 403}},
		{"GET", fmt.Sprintf("/assets/%d/edit", asset.ID), ...},
	}
	// jalankan tiap (kasus, role) dan bandingkan status
}
```

Tes tulis (`POST`/`PUT`/`DELETE`) untuk Technician dan Requester memastikan dua hal: status 403 **dan** tabel tidak berubah (`AssertDatabaseMissing`, `AssertDatabaseCount`, `AssertModelMissing` terbalik). Kasus tambahan:

- `TestRequesterAssetDetailHidesInternalFields`: `AssertPropMissing("asset.serial_number")`, `AssertPropMissing("asset.notes")`, dan tidak ada prop `activity`.
- `TestTechnicianSeesAssetDetailsAndHistory`: field lengkap ada dan `activity` ter-defer (`AssertDeferred("activity")`).
- `TestOnlyAuthorizedRolesCanFetchAssetPhoto`: guest diarahkan ke login, semua role masuk dapat 200, aset tanpa foto mendapat 404.
- `TestAdminCannotDeleteOrDeactivateSelf`.

### CRUD aset

```go
func TestAdminCanCreateAnAsset(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	admin := client.Create(factories.User.State(factories.AsAdmin))
	loc := client.Create(factories.Location)

	res := client.ActingAs(&admin).Post("/assets", url.Values{
		"asset_code": {"ast-1000"}, "name": {"Pompa A"}, "category": {"utility"},
		"location_id": {strconv.FormatInt(loc.ID, 10)},
		"status": {"operational"}, "criticality": {"high"},
	})

	created, err := model.Query[models.Asset]().WhereEq("asset_code", "AST-1000").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/assets/%d", created.ID))

	client.AssertDatabaseHas("activity_logs", db.Values{
		"user_id": admin.ID, "action": "created", "entity_type": "asset", "entity_id": created.ID,
	})
}
```

Kasus di `assets_test.go`:

| Test | Memastikan |
| --- | --- |
| `TestAssetCodeMustBeUniqueAfterNormalization` | `ast-1000` dan `AST-1000` bentrok; update dengan kode sendiri lolos |
| `TestAssetRequiresValidEnumsAndLocation` | status/kritikalitas/kategori di luar daftar dan `location_id` tidak ada ditolak (`AssertInvalid`) |
| `TestWarrantyCannotPrecedePurchaseDate` | validasi form dan constraint CHECK |
| `TestAdminCanUpdateAnAsset` | perubahan tersimpan, log `updated` hanya memuat field yang berubah |
| `TestUpdateWithoutChangesWritesNoLog` | tidak ada baris `activity_logs` baru |
| `TestAdminCanDeleteAnAsset` | baris hilang, log `deleted` berisi snapshot lama, foto terhapus dari disk |
| `TestAssetPhotoUpload` | `webtest.FakeImage` tersimpan di disk privat dan `photo_path` terisi |
| `TestAssetPhotoRejectsNonImagesAndOversizeFiles` | `webtest.FakeFile` (berisi nol, bukan gambar) dan file > 2 MB memberi `AssertInvalid("photo")` |
| `TestAssetUpdateAcceptsMultipartPut` | verifikasi asumsi 1 |
| `TestReplacingPhotoDeletesTheOldFile` | `Disk().AssertMissing(lama)` dan `AssertExists(baru)` |
| `TestAssetIndexFilters` | satu test tabel per filter (`status`, `category`, `location_id`, `criticality`) dan kombinasinya |
| `TestLocationFilterIncludesDescendants` | filter gedung menampilkan aset di lantai dan area di bawahnya |
| `TestAssetSearchMatchesCodeNameSerialBrandModel` | pencarian tidak peka huruf besar/kecil |
| `TestAssetSearchTreatsWildcardsLiterally` | `q=%` dan `q=_` tidak mencocokkan semua baris |
| `TestAssetIndexPaginatesDeterministically` | 40 aset, halaman 1-3 tidak tumpang tindih, gabungannya sama dengan seluruh aset, urutan `asset_code` |
| `TestInvalidFilterValuesAreIgnored` | `?status=foo&page=abc` tetap 200 |
| `TestAssetShowIncludesActivityHistory` | riwayat terurut terbaru dahulu, memuat nama pengguna |

### Pengguna dan lokasi

- `TestAdminCreatesUserWithHashedPassword`: password tersimpan sebagai hash dan bisa dipakai login, dan `changes` log tidak memuat password.
- `TestEmailMustBeUnique`, `TestPasswordMustBeConfirmedAndAtLeast8Characters`.
- `TestUpdatingPasswordOnlyWhenProvided`.
- `TestCannotDemoteOrDeactivateTheLastActiveAdmin`.
- `TestDeactivateAndReactivateUser`: log `deactivated` dan `activated`.
- `TestUserWithActivityCannotBeDeleted`: data tetap, toast error.
- `TestLocationHierarchyRules`: tabel kombinasi (tipe, induk) valid dan tidak valid, termasuk induk bertipe sama atau lebih rendah.
- `TestLocationTypeCannotChangeWhenItHasChildren`.
- `TestLocationWithChildrenOrAssetsCannotBeDeleted`.
- `TestLocationCodeIsUnique`.

### Audit trail

```go
func TestFailedActionLeavesNoActivityLog(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	ctx := auth.WithUser(client.Context(), &admin)

	asset := models.Asset{AssetCode: "AST-X", LocationID: 999_999 /* FK tidak ada */, /* ... */}
	err := actions.CreateAsset(ctx, &asset)

	if err == nil {
		t.Fatal("expected a foreign key error")
	}
	client.AssertDatabaseEmpty("activity_logs")
	client.AssertDatabaseMissing("assets", db.Values{"asset_code": "AST-X"})
}
```

Kasus lain: `TestEveryMutationWritesExactlyOneLog` (tabel user/location/asset × create/update/delete, plus activate/deactivate), `TestActivityLogRecordsActorAndTimestamp`, `TestAuditSnapshotsNeverContainSecrets` (memeriksa `password`, `remember_token`, hash bcrypt tidak muncul di JSON `changes`).

### Telemetri

`TestUserSpanPassesThroughForGuestsAndUsers`: respons dan status sama untuk guest dan pengguna masuk, tanpa panic saat SDK dimatikan.

### Perintah verifikasi

Sesuai steering, setelah implementasi:

```sh
gofmt -l .                  # harus kosong
go build .
go vet ./...
laravel migrate             # atau: go run . migrate
laravel route:list          # periksa semua route di tabel di atas dan nama route
go test ./...
npm run types:check
npm run check
npm run build
```

Catatan lingkungan: shell non-login di WSL tidak memiliki `go` di `PATH` (binary ada di `/usr/local/go/bin`). Jalankan dari terminal WSL biasa atau tambahkan ke `PATH`.

## Correctness Properties

Untuk semua keadaan basis data dan input yang valid secara struktural:

### Property 1: Isolasi guest

Untuk setiap route di grup `Authenticate`, request tanpa sesi valid tidak pernah mencapai handler. Hasilnya 302 ke `/login` (atau 401 untuk klien JSON).

**Validates: Requirements 3.1, 3.2, 3.3, 12.7**

### Property 2: Matriks role

Untuk setiap pasangan (role, route) status respons sama dengan matriks RBAC. Untuk setiap route tulis yang ditolak, tidak ada baris di `users`, `locations`, `assets`, atau `activity_logs` yang berubah.

**Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.11, 4.12, 4.13, 4.14**

### Property 3: Akun nonaktif

Jika `is_active = false` maka `auth.Attempt/Login` tidak pernah menghasilkan sesi baru, dan sesi lama berhenti valid pada request berikutnya.

**Validates: Requirements 1.5, 1.12, 7.7, 7.8**

### Property 4: Kelengkapan audit

Setiap create/update/delete/activate/deactivate terhadap `user`, `location`, `asset` yang berhasil menghasilkan tepat satu baris `activity_logs` dengan `user_id` = pelaku dan `entity_id` = id record, di transaksi yang sama. Aksi yang gagal tidak menghasilkan baris log maupun perubahan data.

**Validates: Requirements 7.1, 7.2, 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8, 15.10**

### Property 5: Tanpa kebocoran rahasia

Untuk setiap log, prop Inertia, dan respons JSON, nilai `password`, `remember_token`, dan hash tidak pernah muncul.

**Validates: Requirements 5.2, 6.13, 15.9, 16.1, 16.2, 16.3, 16.5**

### Property 6: Hierarki lokasi

Untuk setiap lokasi `l` dengan induk `p`: `level(p) < level(l)`; gedung tidak memiliki induk; graf `parent_id` tidak memiliki siklus.

**Validates: Requirements 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 9.10**

### Property 7: Admin aktif tidak pernah nol

Setelah operasi pengguna apa pun, jumlah pengguna `admin` yang aktif ≥ 1.

**Validates: Requirements 6.10, 8.1, 8.2, 8.3, 8.4**

### Property 8: Integritas referensial

Lokasi yang masih memiliki sub-lokasi atau aset tidak bisa dihapus. Pengguna yang memiliki log tidak bisa dihapus. `asset_code` dan `locations.code` unik setelah dinormalisasi ke huruf besar.

**Validates: Requirements 6.12, 10.6, 10.7, 10.9, 10.10, 10.12, 11.4, 11.5, 15.13, 22.2, 22.3**

### Property 9: Kebenaran filter

Hasil daftar aset = himpunan aset yang memenuhi semua filter aktif (filter lokasi mencakup turunan). Gabungan semua halaman = hasil lengkap, tanpa duplikat, terurut menurut `asset_code`.

**Validates: Requirements 13.1, 13.2, 13.4, 13.5, 13.6, 13.7**

### Property 10: Pencarian aman

Teks pencarian yang berisi `%`, `_`, `\`, atau tanda kutip diperlakukan sebagai teks biasa dan tidak mengubah struktur query.

**Validates: Requirements 13.3**

### Property 11: Konsistensi foto

Setelah operasi aset apa pun, `photo_path` tidak null ⇔ file ada di disk. Foto lama dihapus saat diganti atau dihapus, dan foto baru dihapus jika transaksi gagal.

**Validates: Requirements 12.1, 12.8, 12.9, 12.10, 12.12**

### Property 12: Minimisasi data Requester

Respons halaman aset untuk Requester tidak memuat `brand`, `model`, `serial_number`, `purchase_date`, `warranty_until`, `notes`, `activity`, maupun `photo_path`.

**Validates: Requirements 4.7, 4.9, 12.13, 14.7, 16.4**


## Security Considerations

- **Autentikasi:** bcrypt (`BCRYPT_ROUNDS`), rotasi ID sesi saat login (`auth.Attempt/Login`), `EncryptHistory` + `inertia.ClearHistory` saat logout agar tombol back tidak menampilkan halaman lama, throttle login per email+IP.
- **Otorisasi:** autentikasi bukan otorisasi. Setiap handler tulis dan setiap handler data sensitif memanggil `auth.Authorize`. Validasi form tidak menggantikan policy.
- **Input:** semua query memakai parameter terikat. `LIKE` di-escape. Parameter urutan tidak diterima dari pengguna. Field `Role` divalidasi dengan `rule.In`, sehingga pengguna tidak bisa menaikkan role lewat payload yang dibuat sendiri (hanya Admin yang lolos policy).
- **Unggahan:** hanya `jpg/jpeg/png/webp` (`rule.Image` + `rule.Mimes`), maks 2 MB, nama file acak dari `Upload.Store` (bukan nama dari klien), disimpan di disk privat dan disajikan melalui handler terotorisasi. SVG tidak diterima.
- **Data demo:** seeder menolak berjalan di `production`. Kata sandi `password` hanya untuk lingkungan dev/test.
- **PII di telemetri:** hanya `user.id` dan `user.role` yang dikirim sebagai atribut span. Framework sudah menyamarkan nilai literal di teks SQL.
- **Rahasia:** `.env` tidak di-commit. `APP_KEY` wajib di environment non-lokal.

## Performance Considerations

- Daftar aset memakai `With("location")` (tanpa N+1) dan paginasi 15 baris dengan hitung total. Daftar lokasi dimuat sekali per request (jumlah kecil) untuk membentuk filter dan turunan.
- Indeks: `assets(location_id, status, category, criticality)`, `locations(parent_id, type)`, `activity_logs(entity_type, entity_id, created_at)`. Pencarian `ILIKE` tanpa indeks diterima untuk skala sprint ini, dengan opsi trigram nanti.
- Riwayat aset dan statistik dashboard dimuat lewat `inertia.Defer`, sehingga tidak menunda render awal.
- Pemeriksaan admin terakhir mengunci hanya baris admin aktif dan hanya pada operasi pengguna yang relevan.

## Dependencies

| Dependensi | Status |
| --- | --- |
| `go.laravel.com v0.3.0` (auth, model, db, schema, validation, inertia, storage, rate, tracing, factory, laraveltest, webtest) | Sudah terpasang |
| PostgreSQL (`DATABASE_URL`) | Sudah dikonfigurasi di `.env` |
| `@inertiajs/react`, React 19, Tailwind v4, Vite Plus | Sudah terpasang |
| OpenTelemetry (lewat `go.laravel.com/tracing`) | Sudah ada di modul framework. Hanya `tracing.Start` yang dipakai, tanpa import langsung `go.opentelemetry.io` |
| Collector OTLP (opsional, mis. Jaeger) | Opsional, hanya jika `OTEL_EXPORTER_OTLP_ENDPOINT` diisi |

Tidak ada paket Go atau npm baru.

## Urutan Implementasi yang Disarankan

1. Migrasi, model, factory, dan test migrasi (`laravel migrate` pada database kosong dan database yang sudah berisi `users`).
2. `models.Users`, `sessions`, route guest/auth, `Auth/Login`, `AppLayout`, `Error.tsx`, shared props, dan test auth.
3. Policy, `Permissions`, `rbac_test.go`.
4. `activity_logs` (`RecordActivity`, `Diff`, `Audit()`), lalu modul pengguna, lokasi, dan aset berurutan, masing-masing dengan test CRUD dan audit.
5. Foto aset, filter dan pagination, halaman detail dengan riwayat.
6. Seeder, telemetri, `.env.example`, penghapusan starter (`welcome`, `/halo`), dan verifikasi penuh dengan perintah di atas.
