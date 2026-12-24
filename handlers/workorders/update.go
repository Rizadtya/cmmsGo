package workorders

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// UpdateInput is the admin planning form. Title, description and status are
// not editable here, so values sent for them are ignored.
type UpdateInput struct {
	Priority       models.Priority        `json:"priority"`
	DueDate        *date.Date             `json:"due_date"`
	ExpectedStatus models.WorkOrderStatus `json:"expected_status"`
}

func (f *UpdateInput) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Priority, rule.Required, rule.In(models.Priorities...)),
		rule.Field(&f.DueDate, rule.Date),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.In(models.WorkOrderStatuses...)),
	), nil
}

func Update(r *web.Request) *web.Response {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewWorkOrder(&wo)); err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateWorkOrder(&wo)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.UpdateWorkOrder(r, &wo, actions.WorkOrderUpdate{
		Priority: form.Priority, DueDate: form.DueDate, ExpectedStatus: form.ExpectedStatus,
	})
	if errors.Is(err, actions.ErrPastDueDate) {
		return web.Invalid("due_date", "Tenggat tidak boleh di masa lalu.")
	}
	if rej, ok := errors.AsType[*models.TransitionError](err); ok {
		// A ticket that finished between the policy check and the lock gets
		// the same 403 as one that was already finished.
		if rej.Reason == models.ReasonTerminalStatus {
			return web.Fail(auth.Deny(rej.Message()))
		}
		return web.Invalid("status", rej.Message())
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Perencanaan work order disimpan.")
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}
