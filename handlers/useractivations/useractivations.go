package useractivations

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

func Store(r *web.Request) *web.Response {
	return change(r, true, "Akun pengguna berhasil diaktifkan.")
}

func Destroy(r *web.Request) *web.Response {
	return change(r, false, "Akun pengguna berhasil dinonaktifkan.")
}

func change(r *web.Request, active bool, success string) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ChangeUserActivation(&target)); err != nil {
		// An Admin acting on their own account gets the policy message as a toast.
		if ok, _ := auth.Can(r, policies.ViewAnyUser()); ok {
			notify.Error(r, err.Error())
			return web.RedirectRoute("users.index")
		}
		return web.Fail(err)
	}

	err = actions.SetUserActive(r, &target, active)
	if errors.Is(err, actions.ErrLastAdmin) {
		notify.Error(r, err.Error())
		return web.RedirectRoute("users.index")
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, success)
	return web.RedirectRoute("users.index")
}
