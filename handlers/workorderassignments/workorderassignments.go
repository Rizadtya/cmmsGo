package workorderassignments

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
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

// Input assigns (T1) or reassigns (T2) a technician. assigned_to is only
// checked for presence and type here: an id that is not an active technician
// is a state-machine rejection (technician_invalid), so it gets logged.
type Input struct {
	AssignedTo     int64                  `json:"assigned_to"`
	ExpectedStatus models.WorkOrderStatus `json:"expected_status"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.AssignedTo, rule.Required),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.In(models.WorkOrderStatuses...)),
	), nil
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

	technician, err := findTechnician(r, form.AssignedTo)
	if err != nil {
		return web.Fail(err)
	}
	ok, err := auth.Can(r, policies.AssignWorkOrder(&wo, technician, form.ExpectedStatus))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		rej := models.CheckAssignment(models.ActorOf(models.CurrentUser(r)), wo, technician, form.ExpectedStatus)
		extra := map[string]models.FieldChange{"assigned_to": {Old: assigneeOf(wo), New: form.AssignedTo}}
		return workorders.Rejected(r, &wo, actions.OpAssign, rej, extra)
	}
	if err := actions.AssignWorkOrder(r, &wo, form.AssignedTo, form.ExpectedStatus); err != nil {
		return workorders.Rejected(r, &wo, actions.OpAssign, err, nil)
	}

	// The action re-checks expected_status under lock, so a success from
	// "open" is always T1 and anything else is T2.
	if form.ExpectedStatus == models.StatusOpen {
		notify.Success(r, "Teknisi ditugaskan.")
	} else {
		notify.Success(r, "Teknisi diganti.")
	}
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// findTechnician returns nil without error for an unknown id so the policy
// rejects it as technician_invalid.
func findTechnician(r *web.Request, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func assigneeOf(wo models.WorkOrder) any {
	if wo.AssignedTo == nil {
		return nil
	}
	return *wo.AssignedTo
}
