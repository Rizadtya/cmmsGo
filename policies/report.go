package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

func ViewReports() auth.Ability[models.User] { return adminOnly }
