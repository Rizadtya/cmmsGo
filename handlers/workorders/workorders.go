package workorders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/policies"
	"app/support/likes"
	"app/support/notify"
)

const perPage = 15

// AttachmentDisk is the private disk that holds work order photos. Photos are
// only served after a policy check.
const (
	AttachmentDisk = "local"
	attachmentDir  = "work-orders"
)

// WIB is exported for the dashboard and reports, which use the same zone.
// Deadlines, overdue flags and date filters follow WIB, like ticket periods.
var WIB = mustLoadLocation("Asia/Jakarta")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load time zone %q: %v", name, err))
	}
	return loc
}

// Input is the create form. Server-owned fields such as ticket_number and
// status have no field here, so values sent by the browser are ignored.
type Input struct {
	Title       string               `json:"title"`
	Description string               `json:"description"`
	AssetID     *int64               `json:"asset_id"`
	LocationID  *int64               `json:"location_id"`
	Priority    models.Priority      `json:"priority"`
	Type        models.WorkOrderType `json:"type"`
	DueDate     *date.Date           `json:"due_date"`
	Photos      []*web.Upload        `json:"photos"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.AssetID, model.Exists[models.Asset]()),
		rule.Field(&f.LocationID, model.Exists[models.Location]()),
		rule.Field(&f.Priority, rule.Required, rule.In(models.Priorities...)),
		rule.Field(&f.Type, rule.In(models.WorkOrderTypes...)),
		rule.Field(&f.DueDate, rule.Date),
		rule.Field(&f.Photos,
			rule.Max(models.MaxAttachmentsPerKind).Message("Maksimal 5 foto per jenis."),
			rule.Each(
				rule.Image.Message("Foto harus berformat JPG, PNG, atau WEBP."),
				rule.Mimes("jpg", "jpeg", "png", "webp").Message("Foto harus berformat JPG, PNG, atau WEBP."),
				rule.Max(2048).Message("Ukuran foto maksimal 2 MB."),
			),
		),
	), nil
}

type CreateQuery struct {
	AssetID int64 `json:"asset_id"`
}

func (q *CreateQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.AssetID, rule.Min(1)),
	)
}

type WorkOrderView string

const (
	ViewActive             WorkOrderView = "active"
	ViewOverdue            WorkOrderView = "overdue"
	ViewCompletedThisMonth WorkOrderView = "completed_this_month"
	ViewMTTRThisMonth      WorkOrderView = "mttr_this_month"
	ViewAttention          WorkOrderView = "attention"
	ViewUnassigned         WorkOrderView = "unassigned"
)

var workOrderViews = []WorkOrderView{
	ViewActive,
	ViewOverdue,
	ViewCompletedThisMonth,
	ViewMTTRThisMonth,
	ViewAttention,
	ViewUnassigned,
}

type SortKey string
type SortDirection string

const (
	SortPriority     SortKey = "priority"
	SortStatus       SortKey = "status"
	SortDueDate      SortKey = "due_date"
	SortCreatedAt    SortKey = "created_at"
	SortTicketNumber SortKey = "ticket_number"

	DirectionAsc  SortDirection = "asc"
	DirectionDesc SortDirection = "desc"
)

var workOrderSortKeys = []SortKey{
	SortPriority,
	SortStatus,
	SortDueDate,
	SortCreatedAt,
	SortTicketNumber,
}

// Filters are the list query parameters. Invalid values are dropped by
// r.QueryInto and keep the starting value supplied by the handler.
type Filters struct {
	Q           string                 `json:"q"`
	View        WorkOrderView          `json:"view"`
	Status      models.WorkOrderStatus `json:"status"`
	Priority    models.Priority        `json:"priority"`
	Type        models.WorkOrderType   `json:"type"`
	AssignedTo  int64                  `json:"assigned_to"`
	CreatedFrom *date.Date             `json:"created_from"`
	CreatedTo   *date.Date             `json:"created_to"`
	Sort        SortKey                `json:"sort"`
	Direction   SortDirection          `json:"direction"`
	Page        int                    `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.Q, rule.Max(100)),
		rule.Field(&f.View, rule.In(workOrderViews...)),
		rule.Field(&f.Status, rule.In(models.WorkOrderStatuses...)),
		rule.Field(&f.Priority, rule.In(models.Priorities...)),
		rule.Field(&f.Type, rule.In(models.WorkOrderTypes...)),
		rule.Field(&f.AssignedTo, rule.Min(1)),
		rule.Field(&f.CreatedFrom, rule.Date),
		rule.Field(&f.CreatedTo, rule.Date),
		rule.Field(&f.Sort, rule.In(workOrderSortKeys...)),
		rule.Field(&f.Direction, rule.In(DirectionAsc, DirectionDesc)),
	)
}

type Options struct {
	Statuses   []models.WorkOrderStatus `json:"statuses"`
	Priorities []models.Priority        `json:"priorities"`
	Types      []models.WorkOrderType   `json:"types"`
}

func newOptions() Options {
	return Options{Statuses: models.WorkOrderStatuses, Priorities: models.Priorities, Types: models.WorkOrderTypes}
}

type AssetRef struct {
	ID        int64  `json:"id"`
	AssetCode string `json:"asset_code"`
	Name      string `json:"name"`
}

type LocationRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// WorkOrderRow is the list representation, safe for every role that can see
// the work order.
type WorkOrderRow struct {
	ID           int64                  `json:"id"`
	TicketNumber string                 `json:"ticket_number"`
	Title        string                 `json:"title"`
	Status       models.WorkOrderStatus `json:"status"`
	Priority     models.Priority        `json:"priority"`
	Type         models.WorkOrderType   `json:"type"`
	DueDate      *date.Date             `json:"due_date"`
	IsOverdue    bool                   `json:"is_overdue"`
	CreatedAt    time.Time              `json:"created_at"`
	Asset        *AssetRef              `json:"asset"`
	Location     *LocationRef           `json:"location"`
	Assignee     *UserRef               `json:"assignee"`
}

// ToRow is exported for the schedule detail page, which lists generated work orders.
func ToRow(wo models.WorkOrder, today date.Date) WorkOrderRow {
	row := WorkOrderRow{
		ID: wo.ID, TicketNumber: wo.TicketNumber, Title: wo.Title,
		Status: wo.Status, Priority: wo.Priority, Type: wo.Type,
		DueDate: wo.DueDate, CreatedAt: wo.CreatedAt,
		IsOverdue: wo.DueDate != nil && wo.DueDate.Before(today) && !wo.Status.Terminal(),
	}
	if wo.Asset != nil {
		row.Asset = &AssetRef{ID: wo.Asset.ID, AssetCode: wo.Asset.AssetCode, Name: wo.Asset.Name}
	}
	if wo.Location != nil {
		row.Location = &LocationRef{ID: wo.Location.ID, Code: wo.Location.Code, Name: wo.Location.Name}
	}
	if wo.Assignee != nil {
		row.Assignee = &UserRef{ID: wo.Assignee.ID, Name: wo.Assignee.Name}
	}
	return row
}

type IndexPage struct {
	WorkOrders   *inertia.Prop `json:"work_orders"`
	StatusCounts *inertia.Prop `json:"status_counts,omitzero"`
	Filters      Filters       `json:"filters"`
	Options      Options       `json:"options"`
	Technicians  []UserRef     `json:"technicians,omitzero"`
}

func (IndexPage) Component() string { return "WorkOrders/Index" }

// AssetOption is the safe asset shape shared by work order and maintenance schedule forms.
type AssetOption struct {
	ID          int64              `json:"id"`
	AssetCode   string             `json:"asset_code"`
	Name        string             `json:"name"`
	LocationID  int64              `json:"location_id"`
	Category    string             `json:"category"`
	Status      models.AssetStatus `json:"status"`
	Criticality models.Criticality `json:"criticality"`
	PhotoURL    *string            `json:"photo_url"`
}

// AssetOptions maps assets to a narrow form DTO and exposes only a policy-protected photo URL.
func AssetOptions(ctx context.Context, assets []models.Asset) ([]AssetOption, error) {
	options := make([]AssetOption, 0, len(assets))
	for _, asset := range assets {
		option := AssetOption{
			ID: asset.ID, AssetCode: asset.AssetCode, Name: asset.Name, LocationID: asset.LocationID,
			Category: asset.Category, Status: asset.Status, Criticality: asset.Criticality,
		}
		if asset.PhotoPath != nil && *asset.PhotoPath != "" {
			photoURL, err := urls.Route(ctx, "assets.photo.show", "asset", asset.ID)
			if err != nil {
				return nil, err
			}
			option.PhotoURL = &photoURL
		}
		options = append(options, option)
	}
	return options, nil
}

type CreatePage struct {
	Assets          []AssetOption     `json:"assets"`
	Locations       []models.Location `json:"locations"`
	Options         Options           `json:"options"`
	CanChooseType   bool              `json:"can_choose_type"`
	SelectedAssetID *int64            `json:"selected_asset_id"`
}

func (CreatePage) Component() string { return "WorkOrders/Create" }

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyWorkOrder()); err != nil {
		return web.Fail(err)
	}

	filters := Filters{Page: 1, Sort: SortCreatedAt, Direction: DirectionDesc}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	direction, err := db.ParseDirection(string(filters.Direction))
	if err != nil {
		return web.Fail(err)
	}
	filters.Direction = SortDirection(direction.String())

	user := models.CurrentUser(r)
	manage, err := auth.Can(r, policies.ManageWorkOrders())
	if err != nil {
		return web.Fail(err)
	}
	if !manage {
		filters.AssignedTo = 0
	}
	if filters.CreatedFrom != nil && filters.CreatedTo != nil && filters.CreatedTo.Before(*filters.CreatedFrom) {
		filters.CreatedFrom, filters.CreatedTo = filters.CreatedTo, filters.CreatedFrom
	}

	today := date.TodayIn(r, WIB)
	query := applyView(VisibleTo(user, model.Query[models.WorkOrder]()), filters.View, today)
	query = applyFilters(query, filters).With("asset").With("location").With("assignee")
	query = applySort(query, filters.Sort, direction)
	pg := r.Page(perPage)

	page := IndexPage{
		Filters: filters,
		Options: newOptions(),
		WorkOrders: inertia.Lazy(func(ctx context.Context) (*pagination.Paginator[WorkOrderRow], error) {
			return paginate(ctx, query, pg)
		}).LiveOn(ListChannel(user), events.WorkOrderCreated{}, events.WorkOrderAssigned{},
			events.WorkOrderStatusUpdated{}, events.WorkOrderUpdated{}).Throttle(2 * time.Second),
		// Rescue keeps the list and status controls available when the count query fails.
		StatusCounts: inertia.Defer(func(ctx context.Context) (map[models.WorkOrderStatus]int, error) {
			return statusCounts(ctx, VisibleTo(user, model.Query[models.WorkOrder]()))
		}).Rescue(),
	}
	if manage {
		if page.Technicians, err = ActiveTechnicians(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.RenderPage(page)
}

// VisibleTo is exported for the dashboard and reports, which scope rows the same way.
// The rule itself is policies.ScopeWorkOrders.
func VisibleTo(u *models.User, q *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
	return policies.ScopeWorkOrders(u, q)
}

// ListChannel is exported for the dashboard and reports, which reload on the same events.
// It is the channel whose events reload the list for u: admins see
// every work order, everyone else only their own.
func ListChannel(u *models.User) broadcast.Channel {
	if u.Role == models.RoleAdmin {
		return broadcast.Private("work-orders")
	}
	return broadcast.Private(fmt.Sprintf("users.%d.work-orders", u.ID))
}

func applyView(q *model.Builder[models.WorkOrder], view WorkOrderView, today date.Date) *model.Builder[models.WorkOrder] {
	nonterminal := []models.WorkOrderStatus{models.StatusCompleted, models.StatusCancelled}
	monthStart := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	monthEnd := monthStart.AddMonths(1)

	switch view {
	case ViewActive:
		return q.WhereNotIn("status", nonterminal)
	case ViewOverdue:
		return q.WhereNotIn("status", nonterminal).WhereLt("due_date", today)
	case ViewCompletedThisMonth:
		return q.WhereEq("status", models.StatusCompleted).
			WhereGe("completed_at", monthStart.In(WIB)).
			WhereLt("completed_at", monthEnd.In(WIB))
	case ViewMTTRThisMonth:
		return q.WhereEq("type", models.TypeCorrective).
			WhereEq("status", models.StatusCompleted).
			WhereNotNull("started_at").
			WhereGe("completed_at", monthStart.In(WIB)).
			WhereLt("completed_at", monthEnd.In(WIB))
	case ViewAttention:
		return q.WhereNotIn("status", nonterminal).
			WhereGroup(func(g *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
				return g.WhereLt("due_date", today).OrWhereEq("priority", models.PriorityUrgent)
			})
	case ViewUnassigned:
		return q.WhereNotIn("status", nonterminal).WhereNull("assigned_to")
	default:
		return q
	}
}

func applyFilters(q *model.Builder[models.WorkOrder], f Filters) *model.Builder[models.WorkOrder] {
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Priority != "" {
		q = q.WhereEq("priority", f.Priority)
	}
	if f.Type != "" {
		q = q.WhereEq("type", f.Type)
	}
	if f.AssignedTo != 0 {
		q = q.WhereEq("assigned_to", f.AssignedTo)
	}
	if f.CreatedFrom != nil {
		q = q.Where("created_at", ">=", f.CreatedFrom.In(WIB))
	}
	if f.CreatedTo != nil {
		q = q.Where("created_at", "<", f.CreatedTo.AddDays(1).In(WIB))
	}
	if s := strings.TrimSpace(f.Q); s != "" {
		pattern := "%" + likes.Escape(s) + "%"
		assets := model.Query[models.Asset]().WhereGroup(func(g *model.Builder[models.Asset]) *model.Builder[models.Asset] {
			return g.WhereLike("asset_code", pattern, false).OrWhereLike("name", pattern, false)
		}).Select("id")
		q = q.WhereGroup(func(g *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
			return g.WhereLike("ticket_number", pattern, false).
				OrWhereGroup(func(h *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
					return h.WhereIn("asset_id", assets)
				})
		})
	}
	return q
}

func applySort(q *model.Builder[models.WorkOrder], sort SortKey, direction db.Direction) *model.Builder[models.WorkOrder] {
	if direction == db.Desc {
		switch sort {
		case SortPriority:
			q = q.OrderByRaw("CASE priority WHEN 'low' THEN 0 WHEN 'medium' THEN 1 WHEN 'high' THEN 2 WHEN 'urgent' THEN 3 ELSE -1 END DESC")
		case SortStatus:
			q = q.OrderByRaw("CASE status WHEN 'open' THEN 0 WHEN 'assigned' THEN 1 WHEN 'in_progress' THEN 2 WHEN 'on_hold' THEN 3 WHEN 'completed' THEN 4 WHEN 'cancelled' THEN 5 ELSE -1 END DESC")
		case SortDueDate:
			q = q.OrderByRaw("due_date DESC NULLS LAST")
		case SortTicketNumber:
			q = q.OrderByRaw("substring(ticket_number from 4 for 6) DESC, substring(ticket_number from 11)::bigint DESC")
		default:
			q = q.OrderByDesc("created_at")
		}
		return q.OrderByDesc("id")
	}

	switch sort {
	case SortPriority:
		q = q.OrderByRaw("CASE priority WHEN 'low' THEN 0 WHEN 'medium' THEN 1 WHEN 'high' THEN 2 WHEN 'urgent' THEN 3 ELSE 4 END ASC")
	case SortStatus:
		q = q.OrderByRaw("CASE status WHEN 'open' THEN 0 WHEN 'assigned' THEN 1 WHEN 'in_progress' THEN 2 WHEN 'on_hold' THEN 3 WHEN 'completed' THEN 4 WHEN 'cancelled' THEN 5 ELSE 6 END ASC")
	case SortDueDate:
		q = q.OrderByRaw("due_date ASC NULLS LAST")
	case SortTicketNumber:
		q = q.OrderByRaw("substring(ticket_number from 4 for 6) ASC, substring(ticket_number from 11)::bigint ASC")
	default:
		q = q.OrderBy("created_at")
	}
	return q.OrderBy("id")
}

// paginate clamps a page number past the end to the last page.
func paginate(ctx context.Context, q *model.Builder[models.WorkOrder], pg pagination.Page) (*pagination.Paginator[WorkOrderRow], error) {
	page, err := q.Paginate(ctx, pg)
	if err != nil {
		return nil, err
	}
	if last := page.LastPage(); pg.Number > last {
		pg.Number = last
		if page, err = q.Paginate(ctx, pg); err != nil {
			return nil, err
		}
	}

	today := date.TodayIn(ctx, WIB)
	return page.Map(func(wo models.WorkOrder) WorkOrderRow { return ToRow(wo, today) }).WithQueryString(), nil
}

func statusCounts(ctx context.Context, q *model.Builder[models.WorkOrder]) (map[models.WorkOrderStatus]int, error) {
	type statusCount struct {
		Status models.WorkOrderStatus
		Total  int
	}
	rows, err := q.Select("status").SelectRaw("count(*) as total").GroupBy("status").Get[statusCount](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[models.WorkOrderStatus]int, len(models.WorkOrderStatuses))
	for _, s := range models.WorkOrderStatuses {
		counts[s] = 0
	}
	for _, row := range rows {
		counts[row.Status] = row.Total
	}
	return counts, nil
}

// ActiveTechnicians is exported for the schedule forms and filters.
func ActiveTechnicians(ctx context.Context) ([]UserRef, error) {
	users, err := model.Query[models.User]().
		WhereEq("role", models.RoleTechnician).
		WhereEq("is_active", true).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	refs := make([]UserRef, 0, len(users))
	for _, u := range users {
		refs = append(refs, UserRef{ID: u.ID, Name: u.Name})
	}
	return refs, nil
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateWorkOrder()); err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAnyAsset()); err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[CreateQuery]()
	if err != nil {
		return web.Fail(err)
	}

	assets, err := model.Query[models.Asset]().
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
	canChooseType, err := auth.Can(r, policies.ManageWorkOrders())
	if err != nil {
		return web.Fail(err)
	}

	options, err := AssetOptions(r, assets)
	if err != nil {
		return web.Fail(err)
	}
	var selectedAssetID *int64
	for _, asset := range options {
		if query.AssetID == asset.ID {
			id := asset.ID
			selectedAssetID = &id
			break
		}
	}

	return inertia.RenderPage(CreatePage{
		Assets: options, Locations: locations, Options: newOptions(), CanChooseType: canChooseType,
		SelectedAssetID: selectedAssetID,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateWorkOrder()); err != nil {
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

	photos, err := StorePhotos(r, form.Photos, attachmentDir)
	if err != nil {
		return web.Fail(err)
	}

	var wo models.WorkOrder
	if err := actions.CreateWorkOrder(r, &wo, input, photos); err != nil {
		CleanupPhotos(r, photos)
		if errors.Is(err, actions.ErrTooManyAttachments) {
			return web.Invalid("photos", "Maksimal 5 foto per jenis.")
		}
		return web.Fail(err)
	}

	notify.Success(r, fmt.Sprintf("Laporan %s berhasil dibuat.", wo.TicketNumber))
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// resolveInput applies the rules that depend on stored data and on the
// reporter's role. It returns a 422 response when the form breaks one of them.
func resolveInput(r *web.Request, f *Input) (actions.WorkOrderInput, *web.Response, error) {
	in := actions.WorkOrderInput{
		Title: f.Title, Description: f.Description, AssetID: f.AssetID,
		Priority: f.Priority, Type: f.Type, DueDate: f.DueDate,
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

	manage, err := auth.Can(r, policies.ManageWorkOrders())
	if err != nil {
		return in, nil, err
	}
	if !manage {
		// Requesters only report breakdowns; type and deadline are planning decisions.
		in.Type, in.DueDate = models.TypeCorrective, nil
		return in, nil, nil
	}
	if in.Type == "" {
		in.Type = models.TypeCorrective
	}
	if in.DueDate != nil && in.DueDate.Before(date.TodayIn(r, WIB)) {
		return in, web.Invalid("due_date", "Tenggat tidak boleh di masa lalu."), nil
	}
	return in, nil, nil
}

// StorePhotos saves each upload under dir with a random server-generated name. If one
// fails, the files already written by this request are deleted.
func StorePhotos(r *web.Request, uploads []*web.Upload, dir string) ([]actions.StoredFile, error) {
	disk := storage.Use(AttachmentDisk)
	stored := make([]actions.StoredFile, 0, len(uploads))
	for _, u := range uploads {
		if u == nil {
			continue
		}
		path, err := u.Store(r, disk, dir)
		if err != nil {
			CleanupPhotos(r, stored)
			return nil, err
		}
		stored = append(stored, actions.StoredFile{
			Path: path, OriginalName: truncate(u.Name, 255), Mime: u.ContentType(), SizeBytes: u.Size,
		})
	}
	return stored, nil
}

// CleanupPhotos deletes files that never became committed attachments. A
// failed delete leaves an orphan file and must not change the response.
func CleanupPhotos(r *web.Request, files []actions.StoredFile) {
	disk := storage.Use(AttachmentDisk)
	for _, f := range files {
		_ = disk.Delete(r, f.Path)
	}
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
