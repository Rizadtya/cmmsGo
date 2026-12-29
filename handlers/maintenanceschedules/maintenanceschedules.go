package maintenanceschedules

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/assets"
	"app/handlers/workorders"
	"app/models"
	"app/policies"
	"app/support/likes"
	"app/support/notify"
)

const (
	perPage         = 15
	recentWorkOrder = 10
	timelineLimit   = 50

	statusActive   = "active"
	statusInactive = "inactive"
	dueNext7Days   = "next_7_days"
)

// Input is the create and update form. created_by, is_active, next_due_at, and
// last_generated_at have no field here, so values sent by the browser are ignored.
type Input struct {
	Title        string           `json:"title"`
	Checklist    string           `json:"checklist"`
	AssetID      *int64           `json:"asset_id"`
	LocationID   *int64           `json:"location_id"`
	AssigneeID   *int64           `json:"assignee_id"`
	Priority     models.Priority  `json:"priority"`
	Frequency    models.Frequency `json:"frequency"`
	IntervalDays *int             `json:"interval_days"`
	StartDate    *date.Date       `json:"start_date"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	custom := f.Frequency == models.FreqCustom

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(140)),
		rule.Field(&f.Checklist, rule.Max(2000)),
		rule.Field(&f.AssetID, model.Exists[models.Asset]()),
		rule.Field(&f.LocationID, model.Exists[models.Location]()),
		rule.Field(&f.AssigneeID, model.Exists[models.User]()),
		rule.Field(&f.Priority, rule.Required, rule.In(models.Priorities...)),
		rule.Field(&f.Frequency, rule.Required, rule.In(models.Frequencies...)),
		rule.Field(&f.IntervalDays,
			rule.When(custom, rule.Required, rule.Between(1, 365)),
			rule.When(!custom, rule.Prohibited.Message("Interval hari hanya untuk frekuensi kustom.")),
		),
		rule.Field(&f.StartDate, rule.Required, rule.Date),
	), nil
}

// Filters are the list query parameters. Invalid values are dropped by
// r.QueryInto and fall back to their zero value.
type Filters struct {
	Q          string           `json:"q"`
	Due        string           `json:"due"`
	Status     string           `json:"status"`
	Frequency  models.Frequency `json:"frequency"`
	AssignedTo int64            `json:"assigned_to"`
	Page       int              `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.Q, rule.Max(100)),
		rule.Field(&f.Due, rule.In(dueNext7Days)),
		rule.Field(&f.Status, rule.In(statusActive, statusInactive)),
		rule.Field(&f.Frequency, rule.In(models.Frequencies...)),
		rule.Field(&f.AssignedTo, rule.Min(1)),
	)
}

type Options struct {
	Statuses    []string           `json:"statuses"`
	Frequencies []models.Frequency `json:"frequencies"`
	Priorities  []models.Priority  `json:"priorities"`
}

func newOptions() Options {
	return Options{
		Statuses:    []string{statusActive, statusInactive},
		Frequencies: models.Frequencies,
		Priorities:  models.Priorities,
	}
}

// ScheduleRow is the list representation. Its asset, location, and assignee
// are the same shapes the work order list uses.
type ScheduleRow struct {
	ID           int64                   `json:"id"`
	Title        string                  `json:"title"`
	Priority     models.Priority         `json:"priority"`
	Frequency    models.Frequency        `json:"frequency"`
	IntervalDays *int                    `json:"interval_days"`
	NextDueAt    date.Date               `json:"next_due_at"`
	IsActive     bool                    `json:"is_active"`
	IsDue        bool                    `json:"is_due"`
	Asset        *workorders.AssetRef    `json:"asset"`
	Location     *workorders.LocationRef `json:"location"`
	Assignee     *workorders.UserRef     `json:"assignee"`
}

func toRow(s models.MaintenanceSchedule, today date.Date) ScheduleRow {
	row := ScheduleRow{
		ID: s.ID, Title: s.Title, Priority: s.Priority,
		Frequency: s.Frequency, IntervalDays: s.IntervalDays,
		NextDueAt: s.NextDueAt, IsActive: s.IsActive,
		IsDue: s.IsActive && !s.NextDueAt.After(today),
	}
	if s.Asset != nil {
		row.Asset = &workorders.AssetRef{ID: s.Asset.ID, AssetCode: s.Asset.AssetCode, Name: s.Asset.Name}
	}
	if s.Location != nil {
		row.Location = &workorders.LocationRef{ID: s.Location.ID, Code: s.Location.Code, Name: s.Location.Name}
	}
	if s.Assignee != nil {
		row.Assignee = &workorders.UserRef{ID: s.Assignee.ID, Name: s.Assignee.Name}
	}
	return row
}

type IndexPage struct {
	Schedules   *pagination.Paginator[ScheduleRow] `json:"schedules"`
	Filters     Filters                            `json:"filters"`
	Options     Options                            `json:"options"`
	Technicians []workorders.UserRef               `json:"technicians,omitzero"`
}

func (IndexPage) Component() string { return "PreventiveMaintenance/Index" }

// ScheduleAbilities are the per-schedule action flags. Every write on a
// schedule is an Admin action.
type ScheduleAbilities struct {
	Update bool `json:"update"`
	Delete bool `json:"delete"`
	Toggle bool `json:"toggle"`
}

type ScheduleDetail struct {
	ScheduleRow
	ChecklistItems  []string            `json:"checklist_items"`
	StartDate       date.Date           `json:"start_date"`
	LastGeneratedAt *time.Time          `json:"last_generated_at"`
	Creator         *workorders.UserRef `json:"creator"`
	Can             ScheduleAbilities   `json:"can"`
}

type ShowPage struct {
	Schedule            ScheduleDetail            `json:"schedule"`
	WorkOrders          []workorders.WorkOrderRow `json:"work_orders"`
	VisibleWorkOrderIDs []int64                   `json:"visible_work_order_ids"`
	Timeline            *inertia.Prop             `json:"timeline"`
}

func (ShowPage) Component() string { return "PreventiveMaintenance/Show" }

type FormPage struct {
	Schedule    *models.MaintenanceSchedule `json:"schedule"`
	Assets      []workorders.AssetOption    `json:"assets"`
	Locations   []models.Location           `json:"locations"`
	Technicians []workorders.UserRef        `json:"technicians"`
	Options     Options                     `json:"options"`
}

func (p FormPage) Component() string {
	if p.Schedule == nil {
		return "PreventiveMaintenance/Create"
	}
	return "PreventiveMaintenance/Edit"
}

func applyFilters(q *model.Builder[models.MaintenanceSchedule], f Filters, today date.Date) *model.Builder[models.MaintenanceSchedule] {
	if f.Due == dueNext7Days {
		q = q.WhereLe("next_due_at", today.AddDays(7))
	}
	switch f.Status {
	case statusActive:
		q = q.WhereEq("is_active", true)
	case statusInactive:
		q = q.WhereEq("is_active", false)
	}
	if f.Frequency != "" {
		q = q.WhereEq("frequency", f.Frequency)
	}
	if f.AssignedTo != 0 {
		q = q.WhereEq("assignee_id", f.AssignedTo)
	}
	if s := strings.TrimSpace(f.Q); s != "" {
		q = q.WhereLike("title", "%"+likes.Escape(s)+"%", false)
	}
	return q
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyMaintenanceSchedule()); err != nil {
		return web.Fail(err)
	}

	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	manage, err := auth.Can(r, policies.ManageMaintenanceSchedules())
	if err != nil {
		return web.Fail(err)
	}
	if !manage {
		filters.AssignedTo = 0
	}

	today := date.TodayIn(r, workorders.WIB)
	query := applyFilters(policies.ScopeMaintenanceSchedules(user, model.Query[models.MaintenanceSchedule]()), filters, today).
		With("asset").With("location").With("assignee").
		OrderBy("next_due_at").OrderBy("id")
	pg := r.Page(perPage)
	page, err := query.Paginate(r, pg)
	if err != nil {
		return web.Fail(err)
	}
	if last := page.LastPage(); pg.Number > last {
		pg.Number = last
		if page, err = query.Paginate(r, pg); err != nil {
			return web.Fail(err)
		}
	}

	view := IndexPage{
		Schedules: page.Map(func(s models.MaintenanceSchedule) ScheduleRow { return toRow(s, today) }).WithQueryString(),
		Filters:   filters,
		Options:   newOptions(),
	}
	if manage {
		if view.Technicians, err = workorders.ActiveTechnicians(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.RenderPage(view)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageMaintenanceSchedules()); err != nil {
		return web.Fail(err)
	}
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageMaintenanceSchedules()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	input, invalid, err := resolveInput(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	if invalid != nil {
		return invalid
	}

	var schedule models.MaintenanceSchedule
	if err := actions.CreateMaintenanceSchedule(r, &schedule, input); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Jadwal PM berhasil dibuat.")
	return web.RedirectRoute("maintenance-schedules.show", "maintenance_schedule", &schedule)
}

func Show(r *web.Request) *web.Response {
	schedule, err := model.FromRoute[models.MaintenanceSchedule](r, "maintenance_schedule")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewMaintenanceSchedule(&schedule)); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	full, err := model.Query[models.MaintenanceSchedule]().
		With("asset").With("location").With("assignee").With("creator").
		WhereEq("id", schedule.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	manage, err := auth.Can(r, policies.ManageMaintenanceSchedules())
	if err != nil {
		return web.Fail(err)
	}
	today := date.TodayIn(r, workorders.WIB)
	detail := ScheduleDetail{
		ScheduleRow:     toRow(full, today),
		ChecklistItems:  checklistItems(full.Checklist),
		StartDate:       full.StartDate,
		LastGeneratedAt: full.LastGeneratedAt,
		Can:             ScheduleAbilities{Update: manage, Delete: manage, Toggle: manage},
	}
	if full.Creator != nil {
		detail.Creator = &workorders.UserRef{ID: full.Creator.ID, Name: full.Creator.Name}
	}

	orders, err := workorders.VisibleTo(user, model.Query[models.WorkOrder]()).
		WhereEq("maintenance_schedule_id", full.ID).
		With("asset").With("location").With("assignee").
		OrderByDesc("created_at").OrderByDesc("id").
		Limit(recentWorkOrder).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]workorders.WorkOrderRow, 0, len(orders))
	for _, wo := range orders {
		rows = append(rows, workorders.ToRow(wo, today))
	}

	visibleWorkOrderIDs, err := workorders.VisibleTo(user, model.Query[models.WorkOrder]()).
		WhereEq("maintenance_schedule_id", full.ID).
		OrderBy("id").
		Pluck[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(ShowPage{
		Schedule:            detail,
		WorkOrders:          rows,
		VisibleWorkOrderIDs: visibleWorkOrderIDs,
		Timeline: inertia.Defer(func(ctx context.Context) ([]assets.ActivityRow, error) {
			return timeline(ctx, full.ID)
		}),
	})
}

func Edit(r *web.Request) *web.Response {
	schedule, err := model.FromRoute[models.MaintenanceSchedule](r, "maintenance_schedule")
	if err != nil {
		return web.Fail(err)
	}
	if err := authorizeManage(r, &schedule); err != nil {
		return web.Fail(err)
	}
	return renderForm(r, &schedule)
}

func Update(r *web.Request) *web.Response {
	schedule, err := model.FromRoute[models.MaintenanceSchedule](r, "maintenance_schedule")
	if err != nil {
		return web.Fail(err)
	}
	if err := authorizeManage(r, &schedule); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	input, invalid, err := resolveInput(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	if invalid != nil {
		return invalid
	}

	if err := actions.UpdateMaintenanceSchedule(r, &schedule, input); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Jadwal PM berhasil diperbarui.")
	return web.RedirectRoute("maintenance-schedules.show", "maintenance_schedule", &schedule)
}

func Destroy(r *web.Request) *web.Response {
	schedule, err := model.FromRoute[models.MaintenanceSchedule](r, "maintenance_schedule")
	if err != nil {
		return web.Fail(err)
	}
	if err := authorizeManage(r, &schedule); err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteMaintenanceSchedule(r, &schedule)
	if errors.Is(err, actions.ErrScheduleHasWorkOrders) {
		notify.Error(r, "Jadwal sudah menghasilkan work order. Nonaktifkan jadwal sebagai gantinya.")
		return web.RedirectRoute("maintenance-schedules.show", "maintenance_schedule", &schedule)
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Jadwal PM dihapus.")
	return web.RedirectRoute("maintenance-schedules.index")
}

// authorizeManage runs the checks every write on an existing schedule shares:
// 404 when the user cannot see it, then 403 when they cannot manage it.
func authorizeManage(r *web.Request, s *models.MaintenanceSchedule) error {
	if err := auth.Authorize(r, policies.ViewMaintenanceSchedule(s)); err != nil {
		return err
	}
	return auth.Authorize(r, policies.ManageMaintenanceSchedules())
}

func renderForm(r *web.Request, schedule *models.MaintenanceSchedule) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyAsset()); err != nil {
		return web.Fail(err)
	}

	assetList, err := model.Query[models.Asset]().
		WhereNotIn("status", []models.AssetStatus{models.AssetRetired}).
		OrderBy("asset_code").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	technicians, err := workorders.ActiveTechnicians(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := workorders.AssetOptions(r, assetList)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(FormPage{
		Schedule: schedule, Assets: options, Locations: locations,
		Technicians: technicians, Options: newOptions(),
	})
}

// resolveInput applies the rules that depend on stored data. It returns a 422
// response when the form breaks one of them.
func resolveInput(r *web.Request, f *Input) (actions.ScheduleInput, *web.Response, error) {
	in := actions.ScheduleInput{
		Title:        strings.TrimSpace(f.Title),
		Checklist:    strings.TrimSpace(f.Checklist),
		AssetID:      f.AssetID,
		AssigneeID:   f.AssigneeID,
		Priority:     f.Priority,
		Frequency:    f.Frequency,
		IntervalDays: f.IntervalDays,
	}
	if f.StartDate != nil {
		in.StartDate = *f.StartDate
	}

	switch {
	case f.AssetID != nil:
		asset, err := model.Query[models.Asset]().WhereEq("id", *f.AssetID).First(r)
		if err != nil {
			return in, nil, err
		}
		if asset.Status == models.AssetRetired {
			return in, web.Invalid("asset_id", "Aset sudah tidak digunakan."), nil
		}
		if f.LocationID != nil && *f.LocationID != asset.LocationID {
			return in, web.Invalid("location_id", "Lokasi harus sama dengan lokasi aset."), nil
		}
		in.LocationID = asset.LocationID
	case f.LocationID != nil:
		in.LocationID = *f.LocationID
	default:
		return in, web.Invalid("location_id", "Pilih aset atau lokasi."), nil
	}

	if f.AssigneeID != nil {
		technician, err := model.Query[models.User]().WhereEq("id", *f.AssigneeID).First(r)
		if db.IsNotFound(err) {
			return in, web.Invalid("assignee_id", "Pilih teknisi yang aktif."), nil
		}
		if err != nil {
			return in, nil, err
		}
		if technician.Role != models.RoleTechnician || !technician.IsActive {
			return in, web.Invalid("assignee_id", "Pilih teknisi yang aktif."), nil
		}
	}

	return in, nil, nil
}

// checklistItems splits the stored checklist into one item per non-blank line.
func checklistItems(checklist *string) []string {
	items := []string{}
	if checklist == nil {
		return items
	}
	for line := range strings.SplitSeq(*checklist, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			items = append(items, line)
		}
	}
	return items
}

// timeline returns the newest entries first. Entries written by the generator
// have no user, which the page shows as "Sistem".
func timeline(ctx context.Context, id int64) ([]assets.ActivityRow, error) {
	logs, err := model.Query[models.ActivityLog]().
		With("user").
		WhereEq("entity_type", string(actions.EntityMaintenanceSchedule)).
		WhereEq("entity_id", id).
		OrderByDesc("created_at").OrderByDesc("id").
		Limit(timelineLimit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]assets.ActivityRow, 0, len(logs))
	for _, l := range logs {
		row := assets.ActivityRow{ID: l.ID, Action: l.Action, Changes: l.Changes.V, CreatedAt: l.CreatedAt}
		if l.User != nil {
			row.User = &assets.ActivityUser{ID: l.User.ID, Name: l.User.Name}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
