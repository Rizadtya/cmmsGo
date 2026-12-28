package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

func ViewAnyMaintenanceSchedule() auth.Ability[models.User] { return staffOnly }

// ScopeMaintenanceSchedules limits q to all schedules for an admin and the
// assigned schedules for a technician. Callers authorize list access first.
func ScopeMaintenanceSchedules(u *models.User, q *model.Builder[models.MaintenanceSchedule]) *model.Builder[models.MaintenanceSchedule] {
	if u.Role == models.RoleAdmin {
		return q
	}
	return q.WhereEq("assignee_id", u.ID)
}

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
