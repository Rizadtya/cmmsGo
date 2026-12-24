package locations

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// Input is the create and update form. Code is trimmed by the default
// middleware and uppercased before the uniqueness rule runs.
type Input struct {
	Name        string              `json:"name"`
	Code        string              `json:"code" transform:"uppercase"`
	Type        models.LocationType `json:"type"`
	ParentID    *int64              `json:"parent_id"`
	Description *string             `json:"description"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Location]("code")
	if id := r.PathValue("location"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Type, rule.Required, rule.In(models.LocationBuilding, models.LocationFloor, models.LocationArea)),
		rule.Field(&f.ParentID, model.Exists[models.Location]()),
	), nil
}

func (f *Input) toAction() actions.LocationInput {
	return actions.LocationInput{
		Name: f.Name, Code: f.Code, Type: f.Type,
		ParentID: f.ParentID, Description: f.Description,
	}
}

// Crumb is one ancestor in a location's path.
type Crumb struct {
	ID   int64               `json:"id"`
	Name string              `json:"name"`
	Code string              `json:"code"`
	Type models.LocationType `json:"type"`
}

type IndexPage struct {
	Locations []models.Location `json:"locations"`
}

func (IndexPage) Component() string { return "Locations/Index" }

type ShowPage struct {
	Location   models.Location   `json:"location"`
	Path       []Crumb           `json:"path"`
	Children   []models.Location `json:"children"`
	AssetCount int               `json:"asset_count"`
}

func (ShowPage) Component() string { return "Locations/Show" }

type FormPage struct {
	Location *models.Location  `json:"location"`
	Parents  []models.Location `json:"parents"`
}

func (p FormPage) Component() string {
	if p.Location == nil {
		return "Locations/Create"
	}
	return "Locations/Edit"
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyLocation()); err != nil {
		return web.Fail(err)
	}

	all, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(IndexPage{Locations: all})
}

func Show(r *web.Request) *web.Response {
	location, err := model.FromRoute[models.Location](r, "location")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewLocation(&location)); err != nil {
		return web.Fail(err)
	}

	all, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]models.Location, len(all))
	children := []models.Location{}
	for _, l := range all {
		byID[l.ID] = l
		if l.ParentID != nil && *l.ParentID == location.ID {
			children = append(children, l)
		}
	}

	path := []Crumb{}
	seen := map[int64]bool{location.ID: true}
	for p := location.ParentID; p != nil && !seen[*p]; {
		parent, ok := byID[*p]
		if !ok {
			break
		}
		seen[parent.ID] = true
		path = append([]Crumb{{ID: parent.ID, Name: parent.Name, Code: parent.Code, Type: parent.Type}}, path...)
		p = parent.ParentID
	}

	count, err := model.Query[models.Asset]().WhereEq("location_id", location.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(ShowPage{Location: location, Path: path, Children: children, AssetCount: count})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateLocation()); err != nil {
		return web.Fail(err)
	}

	parents, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(FormPage{Parents: parents})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateLocation()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	var location models.Location
	if err := actions.CreateLocation(r, &location, form.toAction()); err != nil {
		return failLocation(err)
	}

	notify.Success(r, "Lokasi berhasil dibuat.")
	return web.RedirectRoute("locations.index")
}

func Edit(r *web.Request) *web.Response {
	location, err := model.FromRoute[models.Location](r, "location")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateLocation(&location)); err != nil {
		return web.Fail(err)
	}

	parents, err := model.Query[models.Location]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(FormPage{Location: &location, Parents: parents})
}

func Update(r *web.Request) *web.Response {
	location, err := model.FromRoute[models.Location](r, "location")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateLocation(&location)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateLocation(r, &location, form.toAction()); err != nil {
		return failLocation(err)
	}

	notify.Success(r, "Lokasi berhasil diperbarui.")
	return web.RedirectRoute("locations.index")
}

func Destroy(r *web.Request) *web.Response {
	location, err := model.FromRoute[models.Location](r, "location")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteLocation(&location)); err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteLocation(r, &location)
	if errors.Is(err, actions.ErrHasWorkOrders) {
		notify.Error(r, "Lokasi memiliki work order. Hapus atau pindahkan work order terkait terlebih dahulu.")
		return web.RedirectRoute("locations.index")
	}
	if errors.Is(err, actions.ErrHasSchedules) {
		notify.Error(r, "Lokasi memiliki jadwal preventive maintenance. Hapus jadwalnya terlebih dahulu.")
		return web.RedirectRoute("locations.index")
	}
	if errors.Is(err, actions.ErrLocationInUse) {
		notify.Error(r, err.Error())
		return web.RedirectRoute("locations.index")
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Lokasi berhasil dihapus.")
	return web.RedirectRoute("locations.index")
}

func failLocation(err error) *web.Response {
	var invalid *actions.LocationError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	return web.Fail(err)
}
