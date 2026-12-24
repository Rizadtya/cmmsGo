package workorderspareparts

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// Input withdraws Quantity units of one part for the work order.
type Input struct {
	SparePartID int64 `json:"spare_part_id"`
	Quantity    int   `json:"quantity"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.SparePartID, rule.Required, model.Exists[models.SparePart]()),
		rule.Field(&f.Quantity, rule.Required, rule.Between(1, 1000000)),
	), nil
}

func Store(r *web.Request) *web.Response {
	wo, err := visibleWorkOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.RecordSparePartUsage(&wo)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UseSparePart(r, &wo, form.SparePartID, form.Quantity)
	if errors.Is(err, actions.ErrInsufficientStock) {
		return web.Invalid("quantity", "Stok tidak mencukupi.")
	}
	if errors.Is(err, actions.ErrUsageNotAllowed) {
		notify.Error(r, "Pemakaian suku cadang hanya dapat diubah saat work order berjalan.")
		return web.RedirectRoute("work-orders.show", "work_order", &wo)
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pemakaian suku cadang dicatat.")
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// Destroy returns the quantity to stock and removes the usage entry.
func Destroy(r *web.Request) *web.Response {
	wo, err := visibleWorkOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	usage, err := model.FromRoute[models.WorkOrderSparePart](r, "usage")
	if err != nil {
		return web.Fail(err)
	}
	if usage.WorkOrderID != wo.ID {
		return web.Fail(auth.DenyAsNotFound())
	}
	if err := auth.Authorize(r, policies.RemoveSparePartUsage(&wo, &usage)); err != nil {
		return web.Fail(err)
	}

	err = actions.ReturnSparePart(r, &wo, usage.ID)
	if errors.Is(err, actions.ErrUsageNotAllowed) {
		notify.Error(r, "Pemakaian suku cadang tidak dapat dihapus.")
		return web.RedirectRoute("work-orders.show", "work_order", &wo)
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pemakaian dibatalkan dan stok dikembalikan.")
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

func visibleWorkOrder(r *web.Request) (models.WorkOrder, error) {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return wo, err
	}
	return wo, auth.Authorize(r, policies.ViewWorkOrder(&wo))
}
