package workorders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/assets"
	"app/models"
	"app/policies"
)

const timelineLimit = 100

// WorkOrderAbilities are the per-ticket action flags. Each one asks the same
// ability as the handler the button posts to.
type WorkOrderAbilities struct {
	Update             bool `json:"update"`
	Assign             bool `json:"assign"`
	Start              bool `json:"start"`
	Hold               bool `json:"hold"`
	Resume             bool `json:"resume"`
	Complete           bool `json:"complete"`
	Cancel             bool `json:"cancel"`
	ChangeAssetStatus  bool `json:"change_asset_status"`
	AddProblemPhoto    bool `json:"add_problem_photo"`
	AddCompletionPhoto bool `json:"add_completion_photo"`
	RecordSparePart    bool `json:"record_spare_part"`
}

// SparePartUsageRow is one stock withdrawal on the work order.
type SparePartUsageRow struct {
	ID         int64     `json:"id"`
	PartNumber string    `json:"part_number"`
	Name       string    `json:"name"`
	Unit       string    `json:"unit"`
	Quantity   int       `json:"quantity"`
	UsedBy     *UserRef  `json:"used_by"`
	CreatedAt  time.Time `json:"created_at"`
	CanRemove  bool      `json:"can_remove"`
}

// SparePartOption is a part the user may pick when recording usage.
type SparePartOption struct {
	ID         int64  `json:"id"`
	PartNumber string `json:"part_number"`
	Name       string `json:"name"`
	Unit       string `json:"unit"`
	Stock      int    `json:"stock"`
	MinStock   int    `json:"min_stock"`
	LowStock   bool   `json:"low_stock"`
}

// AssetHold summarizes asset_status_before/applied, which never leave the
// server as raw columns.
type AssetHold struct {
	Before  models.AssetStatus `json:"before"`
	Applied models.AssetStatus `json:"applied"`
}

type AttachmentRow struct {
	ID           int64                 `json:"id"`
	Kind         models.AttachmentKind `json:"kind"`
	OriginalName string                `json:"original_name"`
	SizeBytes    int64                 `json:"size_bytes"`
	Uploader     *UserRef              `json:"uploader"`
	CreatedAt    time.Time             `json:"created_at"`
	URL          string                `json:"url"`
	CanDelete    bool                  `json:"can_delete"`
}

// ScheduleRef links a generated work order back to its PM schedule.
type ScheduleRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type WorkOrderDetail struct {
	WorkOrderRow
	Schedule        *ScheduleRef           `json:"schedule"`
	Description     string                 `json:"description"`
	ResolutionNotes *string                `json:"resolution_notes"`
	StartedAt       *time.Time             `json:"started_at"`
	CompletedAt     *time.Time             `json:"completed_at"`
	CancelledAt     *time.Time             `json:"cancelled_at"`
	Requester       UserRef                `json:"requester"`
	AssigneeActive  *bool                  `json:"assignee_active,omitzero"`
	LocationPath    []assets.LocationCrumb `json:"location_path"`
	AssetHold       *AssetHold             `json:"asset_hold"`
	AssetStatus     *models.AssetStatus    `json:"asset_status"`
	Attachments     []AttachmentRow        `json:"attachments"`

	// SpareParts and PartOptions are only sent to staff; requesters never see them.
	SpareParts  []SparePartUsageRow `json:"spare_parts,omitzero"`
	PartOptions []SparePartOption   `json:"part_options,omitzero"`

	Can WorkOrderAbilities `json:"can"`
}

type ShowPage struct {
	WorkOrder   *inertia.Prop `json:"work_order"`
	Timeline    *inertia.Prop `json:"timeline"`
	Technicians []UserRef     `json:"technicians,omitzero"`
}

func (ShowPage) Component() string { return "WorkOrders/Show" }

func Show(r *web.Request) *web.Response {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewWorkOrder(&wo)); err != nil {
		return web.Fail(err)
	}
	manage, err := auth.Can(r, policies.ManageWorkOrders())
	if err != nil {
		return web.Fail(err)
	}

	channel := broadcast.Private(fmt.Sprintf("work-orders.%d", wo.ID))
	page := ShowPage{
		// The closure reads the row again and repeats the visibility check, so
		// a reload triggered after a reassign answers the old technician with 404.
		WorkOrder: inertia.Lazy(func(ctx context.Context) (WorkOrderDetail, error) {
			return detail(r, ctx, wo.ID, manage)
		}).LiveOn(channel, events.WorkOrderAssigned{}, events.WorkOrderStatusUpdated{}, events.WorkOrderUpdated{}),
		Timeline: inertia.Defer(func(ctx context.Context) ([]assets.ActivityRow, error) {
			return timeline(ctx, wo.ID, manage)
		}).LiveOn(channel, events.WorkOrderAssigned{}, events.WorkOrderStatusUpdated{}, events.WorkOrderUpdated{}),
	}
	if manage {
		if page.Technicians, err = ActiveTechnicians(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.RenderPage(page)
}

func detail(r *web.Request, ctx context.Context, id int64, manage bool) (WorkOrderDetail, error) {
	wo, err := model.Query[models.WorkOrder]().
		With("asset").With("location").With("requester").With("assignee").
		WhereEq("id", id).
		First(ctx)
	if err != nil {
		return WorkOrderDetail{}, err
	}
	if err := auth.Authorize(r, policies.ViewWorkOrder(&wo)); err != nil {
		return WorkOrderDetail{}, err
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(ctx)
	if err != nil {
		return WorkOrderDetail{}, err
	}
	attachments, err := attachmentRows(r, ctx, &wo)
	if err != nil {
		return WorkOrderDetail{}, err
	}
	can, err := abilities(r, &wo)
	if err != nil {
		return WorkOrderDetail{}, err
	}

	d := WorkOrderDetail{
		WorkOrderRow: ToRow(wo, date.TodayIn(ctx, WIB)),
		Description:  wo.Description, ResolutionNotes: wo.ResolutionNotes,
		StartedAt: wo.StartedAt, CompletedAt: wo.CompletedAt, CancelledAt: wo.CancelledAt,
		LocationPath: assets.LocationPath(locations, wo.LocationID),
		Attachments:  attachments,
		Can:          can,
	}
	if d.Schedule, err = scheduleRef(r, ctx, &wo); err != nil {
		return WorkOrderDetail{}, err
	}
	if d.SpareParts, d.PartOptions, err = sparePartData(r, ctx, &wo, can.RecordSparePart); err != nil {
		return WorkOrderDetail{}, err
	}
	if wo.Requester != nil {
		d.Requester = UserRef{ID: wo.Requester.ID, Name: wo.Requester.Name}
	}
	if manage && wo.Assignee != nil {
		d.AssigneeActive = new(wo.Assignee.IsActive)
	}
	if wo.Asset != nil {
		d.AssetStatus = new(wo.Asset.Status)
	}
	if wo.AssetStatusBefore != nil && wo.AssetStatusApplied != nil {
		d.AssetHold = &AssetHold{Before: *wo.AssetStatusBefore, Applied: *wo.AssetStatusApplied}
	}
	return d, nil
}

// sparePartData lists the parts used on the work order for staff, plus the
// parts that can still be picked when the user may record usage.
func sparePartData(r *web.Request, ctx context.Context, wo *models.WorkOrder, canRecord bool) ([]SparePartUsageRow, []SparePartOption, error) {
	staff, err := auth.Can(r, policies.ViewAnySparePart())
	if err != nil || !staff {
		return nil, nil, err
	}

	usages, err := model.Query[models.WorkOrderSparePart]().
		With("spare_part").With("user").
		WhereEq("work_order_id", wo.ID).
		OrderBy("created_at").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	rows := make([]SparePartUsageRow, 0, len(usages))
	for _, u := range usages {
		canRemove, err := auth.Can(r, policies.RemoveSparePartUsage(wo, &u))
		if err != nil {
			return nil, nil, err
		}
		row := SparePartUsageRow{ID: u.ID, Quantity: u.Quantity, CreatedAt: u.CreatedAt, CanRemove: canRemove}
		if u.SparePart != nil {
			row.PartNumber, row.Name, row.Unit = u.SparePart.PartNumber, u.SparePart.Name, u.SparePart.Unit
		}
		if u.User != nil {
			row.UsedBy = &UserRef{ID: u.User.ID, Name: u.User.Name}
		}
		rows = append(rows, row)
	}
	if !canRecord {
		return rows, nil, nil
	}

	parts, err := model.Query[models.SparePart]().Where("stock", ">", 0).OrderBy("part_number").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	options := make([]SparePartOption, 0, len(parts))
	for _, p := range parts {
		options = append(options, SparePartOption{
			ID: p.ID, PartNumber: p.PartNumber, Name: p.Name, Unit: p.Unit,
			Stock: p.Stock, MinStock: p.MinStock, LowStock: p.LowStock(),
		})
	}
	return rows, options, nil
}

// scheduleRef returns the originating schedule only when the user may view it;
// otherwise the link stays hidden and the raw column never leaves the server.
func scheduleRef(r *web.Request, ctx context.Context, wo *models.WorkOrder) (*ScheduleRef, error) {
	if wo.MaintenanceScheduleID == nil {
		return nil, nil
	}
	schedule, err := model.Query[models.MaintenanceSchedule]().WhereEq("id", *wo.MaintenanceScheduleID).First(ctx)
	if err != nil {
		return nil, err
	}
	ok, err := auth.Can(r, policies.ViewMaintenanceSchedule(&schedule))
	if err != nil || !ok {
		return nil, err
	}
	return &ScheduleRef{ID: schedule.ID, Title: schedule.Title}, nil
}

func attachmentRows(r *web.Request, ctx context.Context, wo *models.WorkOrder) ([]AttachmentRow, error) {
	atts, err := model.Query[models.WorkOrderAttachment]().
		With("uploader").
		WhereEq("work_order_id", wo.ID).
		OrderBy("created_at").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]AttachmentRow, 0, len(atts))
	for _, a := range atts {
		link, err := attachmentURL(r, wo.ID, a.ID)
		if err != nil {
			return nil, err
		}
		canDelete, err := auth.Can(r, policies.DeleteWorkOrderAttachment(wo, &a))
		if err != nil {
			return nil, err
		}
		row := AttachmentRow{
			ID: a.ID, Kind: a.Kind, OriginalName: a.OriginalName, SizeBytes: a.SizeBytes,
			CreatedAt: a.CreatedAt, URL: link, CanDelete: canDelete,
		}
		if a.Uploader != nil {
			row.Uploader = &UserRef{ID: a.Uploader.ID, Name: a.Uploader.Name}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// attachmentURL names the work-orders.attachments.show route. Until that
// route is registered it builds the same path by hand, so the browser never
// sees a storage path either way.
func attachmentURL(ctx context.Context, workOrderID, attachmentID int64) (string, error) {
	if urls.Has(ctx, "work-orders.attachments.show") {
		return urls.Route(ctx, "work-orders.attachments.show", "work_order", workOrderID, "attachment", attachmentID)
	}
	return urls.To(ctx, fmt.Sprintf("/work-orders/%d/attachments/%d", workOrderID, attachmentID)), nil
}

// abilities asks each action's own ability with the current status as the
// expected status. Inputs the user types later (resolution notes, the chosen
// technician) get placeholders, so a flag depends only on role and state.
func abilities(r *web.Request, wo *models.WorkOrder) (WorkOrderAbilities, error) {
	var (
		can WorkOrderAbilities
		err error
	)
	check := func(dst *bool, ability auth.Ability[models.User]) {
		if err == nil {
			*dst, err = auth.Can(r, ability)
		}
	}
	transition := func(to models.WorkOrderStatus, notes string) auth.Ability[models.User] {
		return policies.TransitionWorkOrder(wo, models.TransitionRequest{To: to, ExpectedStatus: wo.Status, ResolutionNotes: notes})
	}
	anyTechnician := &models.User{Role: models.RoleTechnician, IsActive: true}

	check(&can.Update, policies.UpdateWorkOrder(wo))
	check(&can.Assign, policies.AssignWorkOrder(wo, anyTechnician, wo.Status))
	if wo.Status == models.StatusAssigned {
		check(&can.Start, transition(models.StatusInProgress, ""))
	}
	if wo.Status == models.StatusOnHold {
		check(&can.Resume, transition(models.StatusInProgress, ""))
	}
	check(&can.Hold, transition(models.StatusOnHold, ""))
	check(&can.Complete, transition(models.StatusCompleted, "x"))
	check(&can.Cancel, transition(models.StatusCancelled, ""))
	for _, choice := range []models.AssetStatus{models.AssetMaintenance, models.AssetDown} {
		if !can.ChangeAssetStatus {
			check(&can.ChangeAssetStatus, policies.ChangeWorkOrderAssetStatus(wo, wo.Asset, choice, ""))
		}
	}
	check(&can.AddProblemPhoto, policies.AddWorkOrderAttachment(wo, models.AttachmentProblem))
	check(&can.AddCompletionPhoto, policies.AddWorkOrderAttachment(wo, models.AttachmentCompletion))
	check(&can.RecordSparePart, policies.RecordSparePartUsage(wo))
	return can, err
}

// timeline returns the newest entries first. Rejected attempts are an admin
// audit aid and stay hidden from everyone else.
func timeline(ctx context.Context, id int64, manage bool) ([]assets.ActivityRow, error) {
	q := model.Query[models.ActivityLog]().
		With("user").
		WhereEq("entity_type", string(actions.EntityWorkOrder)).
		WhereEq("entity_id", id)
	if !manage {
		q = q.Where("action", "<>", string(actions.ActionRejectedTransition))
	}
	logs, err := q.OrderByDesc("created_at").OrderByDesc("id").Limit(timelineLimit).Get(ctx)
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
