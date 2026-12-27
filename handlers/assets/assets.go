package assets

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/likes"
	"app/support/notify"
)

const (
	perPage           = 15
	workOrdersPerPage = 10
)

var (
	statuses = []models.AssetStatus{
		models.AssetOperational, models.AssetMaintenance, models.AssetDown, models.AssetRetired,
	}
	criticalities = []models.Criticality{
		models.CriticalityLow, models.CriticalityMedium, models.CriticalityHigh, models.CriticalityCritical,
	}
)

// PhotoDisk is the private disk that holds asset photos. Photos are only
// served through assetphotos.Show after a policy check.
const (
	PhotoDisk = "local"
	photoDir  = "assets"
)

// Input is the create and update form. toAction leaves AssetInput.PhotoPath
// nil, so the stored photo stays unless the handler sets a new path.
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

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Asset]("asset_code").IgnoreCase()
	if id := r.PathValue("asset"); id != "" {
		unique = unique.Ignore(id)
	}

	// The comparison needs a purchase date; without one the warranty date stands alone.
	warranty := []validation.Rule{rule.Date}
	if f.PurchaseDate != nil {
		warranty = append(warranty, rule.AfterOrEqual(&f.PurchaseDate))
	}

	return validation.For(f,
		rule.Field(&f.AssetCode, rule.Required, rule.Max(50), rule.ASCII, rule.AlphaDash, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Category, rule.Required, rule.In(models.AssetCategories...)),
		rule.Field(&f.LocationID, rule.Required, model.Exists[models.Location]()),
		rule.Field(&f.Status, rule.Required, rule.In(statuses...)),
		rule.Field(&f.Criticality, rule.Required, rule.In(criticalities...)),
		rule.Field(&f.Brand, rule.Max(100)),
		rule.Field(&f.Model, rule.Max(100)),
		rule.Field(&f.SerialNumber, rule.Max(100)),
		rule.Field(&f.PurchaseDate, rule.Date),
		rule.Field(&f.WarrantyUntil, warranty...),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.Photo, rule.Image, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(2048)),
	), nil
}

func (f *Input) toAction() actions.AssetInput {
	return actions.AssetInput{
		AssetCode: f.AssetCode, Name: f.Name, Category: f.Category,
		LocationID: f.LocationID, Status: f.Status, Criticality: f.Criticality,
		Brand: f.Brand, Model: f.Model, SerialNumber: f.SerialNumber,
		PurchaseDate: f.PurchaseDate, WarrantyUntil: f.WarrantyUntil, Notes: f.Notes,
	}
}

// Filters are the list query parameters. Invalid values are dropped by
// r.QueryInto and fall back to their zero value.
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
		rule.Field(&f.Status, rule.In(statuses...)),
		rule.Field(&f.Category, rule.In(models.AssetCategories...)),
		rule.Field(&f.LocationID, rule.Min(1)),
		rule.Field(&f.Criticality, rule.In(criticalities...)),
	)
}

type Options struct {
	Statuses      []models.AssetStatus `json:"statuses"`
	Categories    []string             `json:"categories"`
	Criticalities []models.Criticality `json:"criticalities"`
}

func newOptions() Options {
	return Options{Statuses: statuses, Categories: models.AssetCategories, Criticalities: criticalities}
}

type LocationRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// AssetRow is the list representation, safe for every role. It never carries
// the photo path.
type AssetRow struct {
	ID          int64              `json:"id"`
	AssetCode   string             `json:"asset_code"`
	Name        string             `json:"name"`
	Category    string             `json:"category"`
	Status      models.AssetStatus `json:"status"`
	Criticality models.Criticality `json:"criticality"`
	HasPhoto    bool               `json:"has_photo"`
	Location    *LocationRef       `json:"location"`
}

func toRow(a models.Asset) AssetRow {
	row := AssetRow{
		ID: a.ID, AssetCode: a.AssetCode, Name: a.Name, Category: a.Category,
		Status: a.Status, Criticality: a.Criticality, HasPhoto: a.PhotoPath != nil,
	}
	if a.Location != nil {
		row.Location = &LocationRef{ID: a.Location.ID, Code: a.Location.Code, Name: a.Location.Name}
	}
	return row
}

type IndexPage struct {
	Assets    any               `json:"assets"`
	Filters   Filters           `json:"filters"`
	Locations []models.Location `json:"locations"`
	Options   Options           `json:"options"`
}

func (IndexPage) Component() string { return "Assets/Index" }

// AssetDetail holds the basic fields for every role. The pointer fields are
// only filled for roles allowed to see asset details.
type AssetDetail struct {
	ID          int64              `json:"id"`
	AssetCode   string             `json:"asset_code"`
	Name        string             `json:"name"`
	Category    string             `json:"category"`
	Status      models.AssetStatus `json:"status"`
	Criticality models.Criticality `json:"criticality"`
	HasPhoto    bool               `json:"has_photo"`

	Brand         *string    `json:"brand,omitzero"`
	Model         *string    `json:"model,omitzero"`
	SerialNumber  *string    `json:"serial_number,omitzero"`
	PurchaseDate  *date.Date `json:"purchase_date,omitzero"`
	WarrantyUntil *date.Date `json:"warranty_until,omitzero"`
	Notes         *string    `json:"notes,omitzero"`
}

type LocationCrumb struct {
	ID   int64               `json:"id"`
	Code string              `json:"code"`
	Name string              `json:"name"`
	Type models.LocationType `json:"type"`
}

type ActivityUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ActivityRow struct {
	ID        int64                         `json:"id"`
	Action    string                        `json:"action"`
	Changes   map[string]models.FieldChange `json:"changes"`
	CreatedAt time.Time                     `json:"created_at"`
	User      *ActivityUser                 `json:"user"`
}

// WorkOrderItem is one work order in an asset's history.
type WorkOrderItem struct {
	ID           int64                  `json:"id"`
	TicketNumber string                 `json:"ticket_number"`
	Title        string                 `json:"title"`
	Status       models.WorkOrderStatus `json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
}

func toWorkOrderItem(wo models.WorkOrder) WorkOrderItem {
	return WorkOrderItem{
		ID: wo.ID, TicketNumber: wo.TicketNumber, Title: wo.Title,
		Status: wo.Status, CreatedAt: wo.CreatedAt,
	}
}

type ShowPage struct {
	Asset        AssetDetail                          `json:"asset"`
	LocationPath []LocationCrumb                      `json:"location_path"`
	WorkOrders   *pagination.Paginator[WorkOrderItem] `json:"work_orders"`
	Activity     *inertia.Prop                        `json:"activity,omitzero"`
}

func (ShowPage) Component() string { return "Assets/Show" }

type FormPage struct {
	Asset     *models.Asset     `json:"asset"`
	HasPhoto  bool              `json:"has_photo"`
	Locations []models.Location `json:"locations"`
	Options   Options           `json:"options"`
}

func (p FormPage) Component() string {
	if p.Asset == nil {
		return "Assets/Create"
	}
	return "Assets/Edit"
}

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
		pattern := "%" + likes.Escape(q) + "%"
		query = query.WhereGroup(func(g *model.Builder[models.Asset]) *model.Builder[models.Asset] {
			return g.WhereLike("asset_code", pattern, false).
				OrWhereLike("name", pattern, false).
				OrWhereLike("serial_number", pattern, false).
				OrWhereLike("brand", pattern, false).
				OrWhereLike("model", pattern, false)
		})
	}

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

	return inertia.RenderPage(IndexPage{
		Assets:    page.Map(toRow).WithQueryString(),
		Filters:   filters,
		Locations: locations,
		Options:   newOptions(),
	})
}

func Show(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAsset(&asset)); err != nil {
		return web.Fail(err)
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	history, err := workOrderHistory(r, asset.ID)
	if err != nil {
		return web.Fail(err)
	}

	page := ShowPage{
		Asset: AssetDetail{
			ID: asset.ID, AssetCode: asset.AssetCode, Name: asset.Name, Category: asset.Category,
			Status: asset.Status, Criticality: asset.Criticality, HasPhoto: asset.PhotoPath != nil,
		},
		LocationPath: LocationPath(locations, asset.LocationID),
		WorkOrders:   history,
	}

	if ok, _ := auth.Can(r, policies.ViewAssetDetails(&asset)); ok {
		page.Asset.Brand, page.Asset.Model, page.Asset.SerialNumber = asset.Brand, asset.Model, asset.SerialNumber
		page.Asset.PurchaseDate, page.Asset.WarrantyUntil, page.Asset.Notes = asset.PurchaseDate, asset.WarrantyUntil, asset.Notes
		// Rescue keeps the page up when the history query fails; the client shows its error state.
		page.Activity = inertia.Defer(func(ctx context.Context) ([]ActivityRow, error) {
			return recentActivity(ctx, asset.ID)
		}).Rescue()
	}

	return inertia.RenderPage(page)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAsset()); err != nil {
		return web.Fail(err)
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(FormPage{Locations: locations, Options: newOptions()})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAsset()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	input := form.toAction()
	photoPath, err := storePhoto(r, form.Photo)
	if err != nil {
		return web.Fail(err)
	}
	input.PhotoPath = photoPath

	var asset models.Asset
	if err := actions.CreateAsset(r, &asset, input); err != nil {
		cleanupPhoto(r, photoPath)
		return web.Fail(err)
	}

	notify.Success(r, "Aset berhasil dibuat.")
	return web.RedirectRoute("assets.show", "asset", &asset)
}

func Edit(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAsset(&asset)); err != nil {
		return web.Fail(err)
	}

	locations, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(FormPage{
		Asset: &asset, HasPhoto: asset.PhotoPath != nil, Locations: locations, Options: newOptions(),
	})
}

func Update(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAsset(&asset)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	input := form.toAction()
	photoPath, err := storePhoto(r, form.Photo)
	if err != nil {
		return web.Fail(err)
	}
	input.PhotoPath = photoPath

	oldPhoto, err := actions.UpdateAsset(r, &asset, input)
	if err != nil {
		cleanupPhoto(r, photoPath)
		return web.Fail(err)
	}
	cleanupPhoto(r, oldPhoto)

	notify.Success(r, "Aset berhasil diperbarui.")
	return web.RedirectRoute("assets.show", "asset", &asset)
}

func Destroy(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteAsset(&asset)); err != nil {
		return web.Fail(err)
	}

	photo, err := actions.DeleteAsset(r, &asset)
	if errors.Is(err, actions.ErrHasWorkOrders) {
		notify.Error(r, "Aset memiliki work order. Ubah status menjadi Tidak digunakan sebagai gantinya.")
		return web.RedirectRoute("assets.index")
	}
	if errors.Is(err, actions.ErrHasSchedules) {
		notify.Error(r, "Aset memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu.")
		return web.RedirectRoute("assets.index")
	}
	if err != nil {
		return web.Fail(err)
	}
	cleanupPhoto(r, photo)

	notify.Success(r, "Aset berhasil dihapus.")
	return web.RedirectRoute("assets.index")
}

// workOrderHistory pages through the asset's work orders that the current user
// may list, newest first. A page number past the end shows the last page.
func workOrderHistory(r *web.Request, assetID int64) (*pagination.Paginator[WorkOrderItem], error) {
	query := policies.ScopeWorkOrders(models.CurrentUser(r), model.Query[models.WorkOrder]()).
		WhereEq("asset_id", assetID).
		OrderByDesc("created_at").OrderByDesc("id")
	pg := r.Page(workOrdersPerPage)
	page, err := query.Paginate(r, pg)
	if err != nil {
		return nil, err
	}
	if last := page.LastPage(); pg.Number > last {
		pg.Number = last
		if page, err = query.Paginate(r, pg); err != nil {
			return nil, err
		}
	}
	return page.Map(toWorkOrderItem).WithQueryString(), nil
}

// storePhoto saves the upload under a random server-generated name. It returns
// nil when no file was sent.
func storePhoto(r *web.Request, upload *web.Upload) (*string, error) {
	if upload == nil {
		return nil, nil
	}
	path, err := upload.Store(r, storage.Use(PhotoDisk), photoDir)
	if err != nil {
		return nil, err
	}
	return &path, nil
}

// CleanupPhoto deletes a stored photo file. Call it only once the file is no
// longer referenced. A failed delete leaves an orphan file and must not fail
// the request.
func CleanupPhoto(r *web.Request, path *string) { cleanupPhoto(r, path) }

func cleanupPhoto(r *web.Request, path *string) {
	if path == nil || *path == "" {
		return
	}
	_ = storage.Use(PhotoDisk).Delete(r, *path)
}

func recentActivity(ctx context.Context, assetID int64) ([]ActivityRow, error) {
	logs, err := model.Query[models.ActivityLog]().
		With("user").
		WhereEq("entity_type", string(actions.EntityAsset)).
		WhereEq("entity_id", assetID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(50).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]ActivityRow, 0, len(logs))
	for _, l := range logs {
		row := ActivityRow{ID: l.ID, Action: l.Action, Changes: l.Changes.V, CreatedAt: l.CreatedAt}
		if l.User != nil {
			row.User = &ActivityUser{ID: l.User.ID, Name: l.User.Name}
		}
		// Logs written before Audit() switched to the boolean "photo" key may
		// still hold storage paths under "photo_path"; never send them.
		delete(row.Changes, "photo_path")
		rows = append(rows, row)
	}
	return rows, nil
}

// LocationPath returns the chain from the top-level location down to id.
func LocationPath(all []models.Location, id int64) []LocationCrumb {
	byID := make(map[int64]models.Location, len(all))
	for _, l := range all {
		byID[l.ID] = l
	}

	path := []LocationCrumb{}
	seen := map[int64]bool{}
	for cur := &id; cur != nil && !seen[*cur]; {
		l, ok := byID[*cur]
		if !ok {
			break
		}
		seen[l.ID] = true
		path = append([]LocationCrumb{{ID: l.ID, Code: l.Code, Name: l.Name, Type: l.Type}}, path...)
		cur = l.ParentID
	}
	return path
}
