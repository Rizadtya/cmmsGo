package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

func ViewAnyLocation() auth.Ability[models.User] { return anyRole }

func ViewLocation(*models.Location) auth.Ability[models.User] { return anyRole }

func CreateLocation() auth.Ability[models.User] { return adminOnly }

func UpdateLocation(*models.Location) auth.Ability[models.User] { return adminOnly }

func DeleteLocation(*models.Location) auth.Ability[models.User] { return adminOnly }
