package workorderassetstatuses

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/workorders"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// Input is the confirmed asset status change (A1).
type Input struct {
	AssetStatus    models.AssetStatus     `json:"asset_status"`
	ExpectedStatus models.WorkOrderStatus `json:"expected_status"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.AssetStatus, rule.Required, rule.In(models.AssetMaintenance, models.AssetDown)),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.In(models.WorkOrderStatuses...)),
	), nil
}

var successMessages = map[models.AssetStatus]string{
	models.AssetMaintenance: "Status aset diubah menjadi Dalam perawatan.",
	models.AssetDown:        "Status aset diubah menjadi Rusak.",
}

func Store(r *web.Request) *web.Response {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewWorkOrder(&wo)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	var asset *models.Asset
	if wo.AssetID != nil {
		a, err := model.Query[models.Asset]().WhereEq("id", *wo.AssetID).First(r)
		if err != nil {
			return web.Fail(err)
		}
		asset = &a
	}

	choice := form.AssetStatus
	ok, err := auth.Can(r, policies.ChangeWorkOrderAssetStatus(&wo, asset, choice, form.ExpectedStatus))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		// Same pure check as the policy, heldElsewhere false like the policy;
		// the action re-checks the hold under lock.
		rej := models.CheckAssetStatus(models.ActorOf(models.CurrentUser(r)), wo, asset, choice, form.ExpectedStatus, false)
		var now any
		if asset != nil {
			now = string(asset.Status)
		}
		extra := map[string]models.FieldChange{"asset_status": {Old: now, New: string(choice)}}
		return workorders.Rejected(r, &wo, actions.OpAssetStatus, rej, extra)
	}
	if err := actions.ApplyAssetStatus(r, &wo, choice, form.ExpectedStatus); err != nil {
		return workorders.Rejected(r, &wo, actions.OpAssetStatus, err, nil)
	}

	notify.Success(r, successMessages[choice])
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}
