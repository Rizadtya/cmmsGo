package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func allowRoles(roles ...models.Role) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.HasRole(roles...))
	}
}

var (
	adminOnly = allowRoles(models.RoleAdmin)
	anyRole   = allowRoles(models.RoleAdmin, models.RoleTechnician, models.RoleRequester)
	staffOnly = allowRoles(models.RoleAdmin, models.RoleTechnician)
)
