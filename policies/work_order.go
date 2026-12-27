package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

const cannotDeletePhoto = "Anda tidak dapat menghapus foto ini."

var actorOf = models.ActorOf

func isAssignee(u *models.User, wo *models.WorkOrder) bool {
	return u.Role == models.RoleTechnician && wo.AssignedTo != nil && *wo.AssignedTo == u.ID
}

func isOwner(u *models.User, wo *models.WorkOrder) bool {
	return u.Role == models.RoleRequester && wo.RequesterID == u.ID
}

// ScopeWorkOrders limits q to the work orders u may list: all of them for an
// admin, the assigned ones for a technician, and their own reports for anyone
// else. It is the single place that scopes rows per role (Property 4).
func ScopeWorkOrders(u *models.User, q *model.Builder[models.WorkOrder]) *model.Builder[models.WorkOrder] {
	switch u.Role {
	case models.RoleAdmin:
		return q
	case models.RoleTechnician:
		return q.WhereEq("assigned_to", u.ID)
	default:
		return q.WhereEq("requester_id", u.ID)
	}
}

func ViewAnyWorkOrder() auth.Ability[models.User] { return anyRole }

// ViewWorkOrder hides other people's work orders as 404 so their existence does not leak.
func ViewWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if u.Role == models.RoleAdmin || isAssignee(u, wo) || isOwner(u, wo) {
			return nil
		}
		return auth.DenyAsNotFound()
	}
}

func CreateWorkOrder() auth.Ability[models.User] {
	return allowRoles(models.RoleAdmin, models.RoleRequester)
}

// ManageWorkOrders gates the technician filter, the assignment panel and the
// choice of work order type.
func ManageWorkOrders() auth.Ability[models.User] { return adminOnly }

func UpdateWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] {
	return func(ctx context.Context, u *models.User) error {
		if err := adminOnly(ctx, u); err != nil {
			return err
		}
		if wo.Status.Terminal() {
			return auth.Deny("Work order sudah selesai atau dibatalkan.")
		}
		return nil
	}
}

func AssignWorkOrder(wo *models.WorkOrder, technician *models.User, expected models.WorkOrderStatus) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckAssignment(actorOf(u), *wo, technician, expected)
	})
}

func TransitionWorkOrder(wo *models.WorkOrder, req models.TransitionRequest) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckTransition(actorOf(u), *wo, req)
	})
}

// ChangeWorkOrderAssetStatus takes an empty expected status for snapshot checks
// (UI flags). heldElsewhere is re-checked under lock in the action, so the
// policy always passes false.
func ChangeWorkOrderAssetStatus(wo *models.WorkOrder, asset *models.Asset, choice models.AssetStatus, expected models.WorkOrderStatus) auth.Ability[models.User] {
	return transitionAbility(func(u *models.User) *models.TransitionError {
		return models.CheckAssetStatus(actorOf(u), *wo, asset, choice, expected, false)
	})
}

// transitionAbility turns a state-machine rejection into a real denial.
// Returning the *TransitionError itself would be a non-denial error, which
// auth.Authorize answers with a 500.
func transitionAbility(check func(*models.User) *models.TransitionError) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if rej := check(u); rej != nil {
			return auth.Deny(rej.Message())
		}
		return nil
	}
}

func AddWorkOrderAttachment(wo *models.WorkOrder, kind models.AttachmentKind) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if wo.Status.Terminal() {
			return auth.Allow(false)
		}
		if u.Role == models.RoleAdmin {
			return nil
		}
		switch kind {
		case models.AttachmentProblem:
			return auth.Allow(isOwner(u, wo) && (wo.Status == models.StatusOpen || wo.Status == models.StatusAssigned))
		case models.AttachmentCompletion:
			return auth.Allow(isAssignee(u, wo) && wo.Status == models.StatusInProgress)
		}
		return auth.Allow(false)
	}
}

func DeleteWorkOrderAttachment(wo *models.WorkOrder, att *models.WorkOrderAttachment) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if att.WorkOrderID != wo.ID || wo.Status.Terminal() {
			return auth.Deny(cannotDeletePhoto)
		}
		uploader := att.UploadedBy == u.ID
		switch {
		case u.Role == models.RoleAdmin:
			return nil
		case isAssignee(u, wo) && uploader:
			return nil
		case isOwner(u, wo) && uploader && wo.Status == models.StatusOpen:
			return nil
		}
		return auth.Deny(cannotDeletePhoto)
	}
}

func ListenAllWorkOrders() auth.Ability[models.User] { return adminOnly }

func ListenOwnWorkOrders(userID int64) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		return auth.Allow(u.ID == userID)
	}
}

func ListenWorkOrder(wo *models.WorkOrder) auth.Ability[models.User] { return ViewWorkOrder(wo) }
