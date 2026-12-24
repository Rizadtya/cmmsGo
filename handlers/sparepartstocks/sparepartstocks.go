package sparepartstocks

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

// Input is a signed stock change: positive adds stock, negative removes it.
type Input struct {
	Change int `json:"change"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Change, rule.Between(-1000000, 1000000)),
	), nil
}

func Store(r *web.Request) *web.Response {
	part, err := model.FromRoute[models.SparePart](r, "spare_part")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.AdjustSparePartStock(&part)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Change == 0 {
		return web.Invalid("change", "Perubahan stok tidak boleh nol.")
	}

	err = actions.AdjustStock(r, &part, form.Change)
	if errors.Is(err, actions.ErrStockBelowZero) {
		return web.Invalid("change", "Stok tidak boleh kurang dari nol.")
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Stok berhasil disesuaikan.")
	return web.RedirectRoute("spare-parts.edit", "spare_part", &part)
}
