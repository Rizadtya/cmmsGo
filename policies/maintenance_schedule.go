package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewAnyMaintenanceSchedule() auth.Ability[models.User] { return staffOnly }

// ViewMaintenanceSchedule hides schedules a technician is not assigned to as 404.
func ViewMaintenanceSchedule(s *models.MaintenanceSchedule) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if u.Role == models.RoleAdmin {
			return nil
		}
		if u.Role == models.RoleTechnician && s.AssigneeID != nil && *s.AssigneeID == u.ID {
			return nil
		}
		return auth.DenyAsNotFound()
	}
}

func ManageMaintenanceSchedules() auth.Ability[models.User] { return adminOnly }
