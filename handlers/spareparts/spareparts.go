package spareparts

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

// Input is the create and update form. Stock is only read on create; later
// changes go through the stock adjustment endpoint so each one is logged.
type Input struct {
	PartNumber  string  `json:"part_number" transform:"uppercase"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	Stock       int     `json:"stock"`
	MinStock    int     `json:"min_stock"`
	Description *string `json:"description"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.SparePart]("part_number")
	if id := r.PathValue("spare_part"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.PartNumber, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Unit, rule.Required, rule.Max(20)),
		rule.Field(&f.Stock, rule.Between(0, 1000000)),
		rule.Field(&f.MinStock, rule.Between(0, 1000000)),
	), nil
}

func (f *Input) toAction() actions.SparePartInput {
	return actions.SparePartInput{
		PartNumber: f.PartNumber, Name: f.Name, Unit: f.Unit,
		Stock: f.Stock, MinStock: f.MinStock, Description: f.Description,
	}
}

type Row struct {
	models.SparePart
	LowStock bool `json:"low_stock"`
}

func toRow(p models.SparePart) Row { return Row{SparePart: p, LowStock: p.LowStock()} }

type IndexPage struct {
	SpareParts []Row `json:"spare_parts"`
	LowCount   int   `json:"low_count"`
}

func (IndexPage) Component() string { return "SpareParts/Index" }

type FormPage struct {
	SparePart *models.SparePart `json:"spare_part"`
}

func (p FormPage) Component() string {
	if p.SparePart == nil {
		return "SpareParts/Create"
	}
	return "SpareParts/Edit"
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnySparePart()); err != nil {
		return web.Fail(err)
	}

	parts, err := model.Query[models.SparePart]().OrderBy("part_number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := IndexPage{SpareParts: make([]Row, 0, len(parts))}
	for _, p := range parts {
		row := toRow(p)
		if row.LowStock {
			page.LowCount++
		}
		page.SpareParts = append(page.SpareParts, row)
	}

	return inertia.RenderPage(page)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateSparePart()); err != nil {
		return web.Fail(err)
	}
	return inertia.RenderPage(FormPage{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateSparePart()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	var part models.SparePart
	if err := actions.CreateSparePart(r, &part, form.toAction()); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Suku cadang berhasil dibuat.")
	return web.RedirectRoute("spare-parts.index")
}

func Edit(r *web.Request) *web.Response {
	part, err := model.FromRoute[models.SparePart](r, "spare_part")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateSparePart(&part)); err != nil {
		return web.Fail(err)
	}
	return inertia.RenderPage(FormPage{SparePart: &part})
}

func Update(r *web.Request) *web.Response {
	part, err := model.FromRoute[models.SparePart](r, "spare_part")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateSparePart(&part)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateSparePart(r, &part, form.toAction()); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Suku cadang berhasil diperbarui.")
	return web.RedirectRoute("spare-parts.index")
}

func Destroy(r *web.Request) *web.Response {
	part, err := model.FromRoute[models.SparePart](r, "spare_part")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteSparePart(&part)); err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteSparePart(r, &part)
	if errors.Is(err, actions.ErrSparePartInUse) {
		notify.Error(r, "Suku cadang sudah dipakai pada work order dan tidak dapat dihapus.")
		return web.RedirectRoute("spare-parts.index")
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Suku cadang berhasil dihapus.")
	return web.RedirectRoute("spare-parts.index")
}
