package seeders

import (
	"context"
	"errors"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "cmms", Run: cmms, WithoutEvents: true},
}

var ErrProduction = errors.New("seeder cmms tidak boleh dijalankan di production karena memuat kata sandi demo")

type demoUser struct {
	name  string
	email string
	role  models.Role
}

type demoLocation struct {
	code   string
	name   string
	kind   models.LocationType
	parent string
}

type demoAsset struct {
	code        string
	name        string
	category    string
	location    string
	status      models.AssetStatus
	criticality models.Criticality
}

// demoWorkOrder references assets, locations and users by their demo keys.
// An empty asset means the ticket has no asset and uses location instead; an
// empty technician means it is unassigned.
type demoWorkOrder struct {
	title       string
	description string
	asset       string
	location    string
	requester   string
	technician  string
	priority    models.Priority
	kind        models.WorkOrderType
	status      models.WorkOrderStatus
	dueInDays   *int
	assetHold   bool
	notes       string
}

// demoSchedule references an asset, location, and technician by demo key. An
// empty asset means the schedule targets location directly; for an asset the
// location is taken from the asset. An empty technician leaves it unassigned.
type demoSchedule struct {
	title      string
	checklist  string
	asset      string
	location   string
	technician string
	priority   models.Priority
	frequency  models.Frequency
	interval   int
	dueInDays  int
	inactive   bool
}

var demoUsers = []demoUser{
	{"Admin Demo", "admin@cmms.test", models.RoleAdmin},
	{"Teknisi Demo", "technician@cmms.test", models.RoleTechnician},
	{"Pelapor Demo", "requester@cmms.test", models.RoleRequester},
	{"Teknisi Dua", "technician2@cmms.test", models.RoleTechnician},
	{"Pelapor Dua", "requester2@cmms.test", models.RoleRequester},
}

const (
	admin      = "admin@cmms.test"
	technician = "technician@cmms.test"
	requester  = "requester@cmms.test"
	tech2      = "technician2@cmms.test"
	requester2 = "requester2@cmms.test"
)

var demoWorkOrders = []demoWorkOrder{
	{
		title: "AC ruang server mati total", asset: "AST-0007", requester: requester, technician: technician,
		description: "AC presisi di ruang server tidak menyala sama sekali dan suhu ruangan terus naik.",
		priority:    models.PriorityUrgent, kind: models.TypeCorrective, status: models.StatusInProgress, assetHold: true,
	},
	{
		title: "Mesin CNC Lathe bunyi kasar", asset: "AST-0002", requester: requester, technician: technician,
		description: "Spindle mengeluarkan bunyi kasar saat putaran tinggi. Menunggu bearing pengganti.",
		priority:    models.PriorityHigh, kind: models.TypeCorrective, status: models.StatusOnHold, dueInDays: new(-1),
	},
	{
		title: "Kebocoran oli kompresor", asset: "AST-0003", requester: requester2, technician: tech2,
		description: "Ada genangan oli di bawah kompresor udara utama sejak pagi.",
		priority:    models.PriorityMedium, kind: models.TypeCorrective, status: models.StatusAssigned, dueInDays: new(3),
	},
	{
		title: "Lampu area pengemasan redup", location: "GP-L2-PKG", requester: requester,
		description: "Beberapa lampu di area pengemasan redup dan berkedip sehingga label sulit dibaca.",
		priority:    models.PriorityLow, kind: models.TypeCorrective, status: models.StatusOpen,
	},
	{
		title: "Switch core sering putus", asset: "AST-0012", requester: requester2,
		description: "Koneksi jaringan kantor putus beberapa kali sehari, lampu port uplink switch core mati-nyala.",
		priority:    models.PriorityHigh, kind: models.TypeCorrective, status: models.StatusOpen,
	},
	{
		title: "Inspeksi genset bulanan", asset: "AST-0004", requester: admin, technician: tech2,
		description: "Inspeksi rutin bulanan: level oli, air radiator, aki, dan uji beban singkat.",
		priority:    models.PriorityMedium, kind: models.TypeInspection, status: models.StatusCompleted,
		notes: "Semua parameter normal. Air radiator ditambah 1 liter, uji beban 15 menit tanpa kendala.",
	},
	{
		title: "Forklift rem kurang pakem", asset: "AST-0010", requester: requester, technician: technician,
		description: "Rem forklift terasa dalam dan jarak pengereman lebih panjang dari biasanya.",
		priority:    models.PriorityHigh, kind: models.TypeCorrective, status: models.StatusCompleted,
		notes: "Kampas rem diganti dan minyak rem dikuras. Uji pengereman normal.",
	},
	{
		title: "Panel LV-1 dicek ulang", asset: "AST-0005", requester: requester2,
		description: "Mohon cek ulang panel LV-1 setelah pemadaman kemarin.",
		priority:    models.PriorityLow, kind: models.TypeCorrective, status: models.StatusCancelled,
	},
}

var demoSchedules = []demoSchedule{
	{
		title: "Inspeksi genset mingguan", asset: "AST-0004", technician: tech2,
		checklist: "Periksa level oli\nPeriksa air radiator\nPeriksa tegangan aki\nUji beban 15 menit",
		priority:  models.PriorityMedium, frequency: models.FreqWeekly, dueInDays: 0,
	},
	{
		title: "Servis kompresor bulanan", asset: "AST-0003", technician: technician,
		checklist: "Ganti filter udara\nPeriksa level oli\nKuras air tangki\nCek tekanan kerja",
		priority:  models.PriorityHigh, frequency: models.FreqMonthly, dueInDays: -2,
	},
	{
		title: "Pembersihan filter AC kantor", asset: "AST-0006",
		priority: models.PriorityLow, frequency: models.FreqCustom, interval: 14, dueInDays: 5,
	},
	{
		title: "Pengecekan APAR gedung produksi", location: "GP", technician: technician,
		checklist: "Periksa tekanan jarum indikator\nPeriksa segel dan pin\nPeriksa tanggal kedaluwarsa",
		priority:  models.PriorityMedium, frequency: models.FreqCustom, interval: 30, dueInDays: 20,
	},
	{
		title: "Kalibrasi CNC tahunan", asset: "AST-0001",
		priority: models.PriorityMedium, frequency: models.FreqYearly, dueInDays: 90, inactive: true,
	},
}

// Parents come before their children so each parent id is known when the child is created.
var demoLocations = []demoLocation{
	{"GP", "Gedung Produksi", models.LocationBuilding, ""},
	{"GP-L1", "Lantai 1", models.LocationFloor, "GP"},
	{"GP-L1-CNC", "Area Mesin CNC", models.LocationArea, "GP-L1"},
	{"GP-L2", "Lantai 2", models.LocationFloor, "GP"},
	{"GP-L2-PKG", "Area Pengemasan", models.LocationArea, "GP-L2"},
	{"GK", "Gedung Kantor", models.LocationBuilding, ""},
	{"GK-L1", "Lantai 1", models.LocationFloor, "GK"},
	{"GK-L1-SRV", "Ruang Server", models.LocationArea, "GK-L1"},
	{"GU", "Gedung Utilitas", models.LocationBuilding, ""},
	{"GU-UTL", "Area Utilitas", models.LocationArea, "GU"},
}

var demoAssets = []demoAsset{
	{"AST-0001", "Mesin CNC Milling 1", "production_machine", "GP-L1-CNC", models.AssetOperational, models.CriticalityCritical},
	{"AST-0002", "Mesin CNC Lathe 2", "production_machine", "GP-L1-CNC", models.AssetMaintenance, models.CriticalityHigh},
	{"AST-0003", "Kompresor Udara Utama", "utility", "GU-UTL", models.AssetOperational, models.CriticalityCritical},
	{"AST-0004", "Genset 500 kVA", "electrical", "GU-UTL", models.AssetOperational, models.CriticalityCritical},
	{"AST-0005", "Panel Distribusi LV-1", "electrical", "GU-UTL", models.AssetOperational, models.CriticalityHigh},
	{"AST-0006", "AC Sentral Lantai 1", "hvac", "GK-L1", models.AssetOperational, models.CriticalityMedium},
	{"AST-0007", "AC Presisi Ruang Server", "hvac", "GK-L1-SRV", models.AssetDown, models.CriticalityCritical},
	{"AST-0008", "Server Rack A", "it_network", "GK-L1-SRV", models.AssetOperational, models.CriticalityHigh},
	{"AST-0009", "Mesin Pengemas Otomatis", "production_machine", "GP-L2-PKG", models.AssetOperational, models.CriticalityMedium},
	{"AST-0010", "Forklift Listrik 1", "vehicle", "GP", models.AssetOperational, models.CriticalityMedium},
	{"AST-0011", "Pompa Air Cadangan", "utility", "GU-UTL", models.AssetRetired, models.CriticalityLow},
	{"AST-0012", "Switch Jaringan Core", "it_network", "GK-L1-SRV", models.AssetMaintenance, models.CriticalityHigh},
}

// cmms writes demo data directly through models instead of actions, so it records no activity logs.
func cmms(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return ErrProduction
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		users, err := seedUsers(ctx)
		if err != nil {
			return err
		}
		locations, err := seedLocations(ctx)
		if err != nil {
			return err
		}
		assets, err := seedAssets(ctx, locations)
		if err != nil {
			return err
		}
		if err := seedWorkOrders(ctx, users, locations, assets); err != nil {
			return err
		}
		if err := seedSchedules(ctx, users, locations, assets); err != nil {
			return err
		}
		return seedSpareParts(ctx)
	})
}

var demoSpareParts = []models.SparePart{
	{PartNumber: "SP-BRG-6204", Name: "Bearing 6204", Unit: "pcs", Stock: 24, MinStock: 6},
	{PartNumber: "SP-FLT-AC01", Name: "Filter udara AC", Unit: "pcs", Stock: 12, MinStock: 4},
	{PartNumber: "SP-BLT-A42", Name: "V-belt A42", Unit: "pcs", Stock: 3, MinStock: 5},
	{PartNumber: "SP-OIL-HYD", Name: "Oli hidrolik", Unit: "liter", Stock: 40, MinStock: 10},
	{PartNumber: "SP-FUS-10A", Name: "Sekring 10A", Unit: "pcs", Stock: 100, MinStock: 20},
}

func seedSpareParts(ctx context.Context) error {
	for _, p := range demoSpareParts {
		if _, _, err := model.FirstOrCreate[models.SparePart](ctx,
			db.Values{"part_number": p.PartNumber},
			db.Values{"name": p.Name, "unit": p.Unit, "stock": p.Stock, "min_stock": p.MinStock},
		); err != nil {
			return fmt.Errorf("buat suku cadang demo %s: %w", p.PartNumber, err)
		}
	}
	return nil
}

// seedUsers returns the id of every demo user keyed by email.
func seedUsers(ctx context.Context) (map[string]int64, error) {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return nil, fmt.Errorf("hash kata sandi demo: %w", err)
	}
	ids := make(map[string]int64, len(demoUsers))
	for _, u := range demoUsers {
		user, _, err := model.FirstOrCreate[models.User](ctx,
			db.Values{"email": u.email},
			db.Values{
				"name":              u.name,
				"password":          password,
				"role":              string(u.role),
				"is_active":         true,
				"email_verified_at": time.Now(),
			},
		)
		if err != nil {
			return nil, fmt.Errorf("buat akun demo %s: %w", u.email, err)
		}
		ids[u.email] = user.ID
	}
	return ids, nil
}

// seedLocations returns the id of every demo location keyed by code.
func seedLocations(ctx context.Context) (map[string]int64, error) {
	ids := make(map[string]int64, len(demoLocations))
	for _, l := range demoLocations {
		values := db.Values{"name": l.name, "type": string(l.kind), "parent_id": nil}
		if l.parent != "" {
			values["parent_id"] = ids[l.parent]
		}
		location, _, err := model.FirstOrCreate[models.Location](ctx, db.Values{"code": l.code}, values)
		if err != nil {
			return nil, fmt.Errorf("buat lokasi demo %s: %w", l.code, err)
		}
		ids[l.code] = location.ID
	}
	return ids, nil
}

// seedAssets returns every demo asset keyed by asset code.
func seedAssets(ctx context.Context, locations map[string]int64) (map[string]models.Asset, error) {
	assets := make(map[string]models.Asset, len(demoAssets))
	for _, a := range demoAssets {
		asset, _, err := model.FirstOrCreate[models.Asset](ctx,
			db.Values{"asset_code": a.code},
			db.Values{
				"name":        a.name,
				"category":    a.category,
				"location_id": locations[a.location],
				"status":      string(a.status),
				"criticality": string(a.criticality),
			},
		)
		if err != nil {
			return nil, fmt.Errorf("buat aset demo %s: %w", a.code, err)
		}
		assets[a.code] = asset
	}
	return assets, nil
}

// seedWorkOrders creates each demo ticket that is not there yet. Only new rows
// draw a ticket number, so reruns leave work_order_counters untouched.
func seedWorkOrders(ctx context.Context, users, locations map[string]int64, assets map[string]models.Asset) error {
	wib, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return fmt.Errorf("muat zona waktu WIB: %w", err)
	}
	now := date.Now(ctx)
	today := date.TodayIn(ctx, wib)

	for _, d := range demoWorkOrders {
		requesterID := users[d.requester]
		exists, err := model.Query[models.WorkOrder]().
			WhereEq("title", d.title).
			WhereEq("requester_id", requesterID).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("cari work order demo %q: %w", d.title, err)
		}
		if exists {
			continue
		}

		ticket, err := actions.NextTicketNumber(ctx, now)
		if err != nil {
			return fmt.Errorf("nomor tiket work order demo %q: %w", d.title, err)
		}
		wo := models.WorkOrder{
			TicketNumber: ticket,
			Title:        d.title,
			Description:  d.description,
			LocationID:   locations[d.location],
			RequesterID:  requesterID,
			Priority:     d.priority,
			Type:         d.kind,
			Status:       d.status,
		}
		var asset models.Asset
		if d.asset != "" {
			asset = assets[d.asset]
			wo.AssetID = &asset.ID
			wo.LocationID = asset.LocationID
		}
		if d.technician != "" {
			wo.AssignedTo = new(users[d.technician])
		}
		if d.dueInDays != nil {
			wo.DueDate = new(today.AddDays(*d.dueInDays))
		}
		setTimestamps(&wo, now, d.notes)
		if d.assetHold {
			wo.AssetStatusBefore = new(models.AssetOperational)
			wo.AssetStatusApplied = new(models.AssetDown)
		}

		if err := model.Create(ctx, &wo); err != nil {
			return fmt.Errorf("buat work order demo %q: %w", d.title, err)
		}
		if d.assetHold && asset.Status != models.AssetDown {
			if err := model.Update(ctx, &asset, db.Values{"status": string(models.AssetDown)}); err != nil {
				return fmt.Errorf("tahan status aset %s: %w", d.asset, err)
			}
		}
	}
	return nil
}

// setTimestamps fills the columns the work_orders CHECK constraints require
// for the ticket's status.
func setTimestamps(wo *models.WorkOrder, now time.Time, notes string) {
	switch wo.Status {
	case models.StatusInProgress:
		wo.StartedAt = new(now.Add(-3 * time.Hour))
	case models.StatusOnHold:
		wo.StartedAt = new(now.Add(-48 * time.Hour))
	case models.StatusCompleted:
		wo.StartedAt = new(now.Add(-26 * time.Hour))
		wo.CompletedAt = new(now.Add(-24 * time.Hour))
		wo.ResolutionNotes = &notes
	case models.StatusCancelled:
		wo.CancelledAt = new(now.Add(-24 * time.Hour))
	}
}

// seedSchedules creates each demo PM schedule that is not there yet. It makes
// no work orders; pm:generate does that. start_date equals next_due_at, so
// next_due_at is always a valid occurrence of the recurrence (occurrence 0)
// and no monthly or yearly day clamping can drift it.
func seedSchedules(ctx context.Context, users, locations map[string]int64, assets map[string]models.Asset) error {
	wib, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return fmt.Errorf("muat zona waktu WIB: %w", err)
	}
	today := date.TodayIn(ctx, wib)

	for _, d := range demoSchedules {
		exists, err := model.Query[models.MaintenanceSchedule]().
			WhereEq("title", d.title).
			WhereEq("created_by", users[admin]).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("cari jadwal PM demo %q: %w", d.title, err)
		}
		if exists {
			continue
		}

		due := today.AddDays(d.dueInDays)
		s := models.MaintenanceSchedule{
			Title:      d.title,
			LocationID: locations[d.location],
			CreatedBy:  users[admin],
			Priority:   d.priority,
			Frequency:  d.frequency,
			StartDate:  due,
			NextDueAt:  due,
			IsActive:   !d.inactive,
		}
		if d.checklist != "" {
			s.Checklist = &d.checklist
		}
		if d.interval > 0 {
			s.IntervalDays = &d.interval
		}
		if d.asset != "" {
			asset := assets[d.asset]
			s.AssetID = &asset.ID
			s.LocationID = asset.LocationID
		}
		if d.technician != "" {
			s.AssigneeID = new(users[d.technician])
		}
		if err := model.Create(ctx, &s); err != nil {
			return fmt.Errorf("buat jadwal PM demo %q: %w", d.title, err)
		}
	}
	return nil
}
