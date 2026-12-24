package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

func ViewAnyAsset() auth.Ability[models.User] { return anyRole }

func ViewAsset(*models.Asset) auth.Ability[models.User] { return anyRole }

func ViewAssetDetails(*models.Asset) auth.Ability[models.User] { return staffOnly }

func CreateAsset() auth.Ability[models.User] { return adminOnly }

func UpdateAsset(*models.Asset) auth.Ability[models.User] { return adminOnly }

func DeleteAsset(*models.Asset) auth.Ability[models.User] { return adminOnly }
