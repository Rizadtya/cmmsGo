package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

const cannotChangeParts = "Pemakaian suku cadang hanya dapat diubah saat work order berjalan."

func ViewAnySparePart() auth.Ability[models.User] { return staffOnly }

func ViewSparePart(*models.SparePart) auth.Ability[models.User] { return staffOnly }

func CreateSparePart() auth.Ability[models.User] { return adminOnly }

func UpdateSparePart(*models.SparePart) auth.Ability[models.User] { return adminOnly }

func DeleteSparePart(*models.SparePart) auth.Ability[models.User] { return adminOnly }

func AdjustSparePartStock(*models.SparePart) auth.Ability[models.User] { return adminOnly }

// RecordSparePartUsage allows an admin or the assigned technician, only while
// the work order is in progress.
func RecordSparePartUsage(wo *models.WorkOrder) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if wo.Status != models.StatusInProgress {
			return auth.Deny(cannotChangeParts)
		}
		return auth.Allow(u.Role == models.RoleAdmin || isAssignee(u, wo))
	}
}

// RemoveSparePartUsage lets an admin remove any entry and a technician only
// the entries they recorded.
func RemoveSparePartUsage(wo *models.WorkOrder, usage *models.WorkOrderSparePart) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if usage.WorkOrderID != wo.ID || wo.Status != models.StatusInProgress {
			return auth.Deny(cannotChangeParts)
		}
		return auth.Allow(u.Role == models.RoleAdmin || (isAssignee(u, wo) && usage.UsedBy == u.ID))
	}
}
