package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ChangeOwnPassword lets every signed-in user change their own password.
func ChangeOwnPassword() auth.Ability[models.User] { return anyRole }

func ViewAnyUser() auth.Ability[models.User] { return adminOnly }

func CreateUser() auth.Ability[models.User] { return adminOnly }

func UpdateUser(*models.User) auth.Ability[models.User] { return adminOnly }

func DeleteUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := adminOnly(ctx, user); err != nil {
			return err
		}
		if user.ID == target.ID {
			return auth.Deny("Anda tidak dapat menghapus akun sendiri.")
		}
		return nil
	}
}

func ChangeUserActivation(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := adminOnly(ctx, user); err != nil {
			return err
		}
		if user.ID == target.ID {
			return auth.Deny("Anda tidak dapat menonaktifkan akun sendiri.")
		}
		return nil
	}
}
