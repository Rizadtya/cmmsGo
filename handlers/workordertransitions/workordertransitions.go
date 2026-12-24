package workordertransitions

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

// Input is a status change (T3–T9). A missing restore_asset means true.
type Input struct {
	To              models.WorkOrderStatus `json:"to"`
	ExpectedStatus  models.WorkOrderStatus `json:"expected_status"`
	ResolutionNotes string                 `json:"resolution_notes"`
	Note            string                 `json:"note"`
	RestoreAsset    *bool                  `json:"restore_asset"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.To, rule.Required, rule.In(models.StatusInProgress, models.StatusOnHold,
			models.StatusCompleted, models.StatusCancelled)),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.In(models.WorkOrderStatuses...)),
		rule.Field(&f.ResolutionNotes, rule.Max(5000)),
		rule.Field(&f.Note, rule.Max(1000)),
	), nil
}

func (f *Input) request() models.TransitionRequest {
	return models.TransitionRequest{To: f.To, ExpectedStatus: f.ExpectedStatus, ResolutionNotes: f.ResolutionNotes}
}

func (f *Input) action() actions.TransitionInput {
	return actions.TransitionInput{
		To: f.To, ExpectedStatus: f.ExpectedStatus, ResolutionNotes: f.ResolutionNotes,
		Note: f.Note, RestoreAsset: f.RestoreAsset,
	}
}

var successMessages = map[models.WorkOrderStatus]string{
	models.StatusInProgress: "Work order sedang dikerjakan.",
	models.StatusOnHold:     "Work order ditunda.",
	models.StatusCompleted:  "Work order diselesaikan.",
	models.StatusCancelled:  "Work order dibatalkan.",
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

	req := form.request()
	ok, err := auth.Can(r, policies.TransitionWorkOrder(&wo, req))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		// The policy only carries the message; the reason for the log and the
		// form field comes from the same pure check it ran.
		rej := models.CheckTransition(models.ActorOf(models.CurrentUser(r)), wo, req)
		return workorders.Rejected(r, &wo, actions.OpTransition, rej, nil)
	}
	if err := actions.TransitionWorkOrder(r, &wo, form.action()); err != nil {
		return workorders.Rejected(r, &wo, actions.OpTransition, err, nil)
	}

	notify.Success(r, successMessages[wo.Status])
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}
