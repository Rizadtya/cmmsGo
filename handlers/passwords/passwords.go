// Package passwords lets a signed-in user change their own password.
package passwords

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

const currentPassword = "current_password"

// Input is the change form. The confirmation field is checked by rule.Confirmed.
type Input struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword,
			rule.Required.Message("Kata sandi saat ini wajib diisi."),
			auth.CurrentPassword.Message("Kata sandi saat ini salah."),
		),
		rule.Field(&f.Password,
			rule.Required.Message("Kata sandi baru wajib diisi."),
			rule.Min(8).Message("Kata sandi baru minimal 8 karakter."),
			hash.Password.Message("Kata sandi baru terlalu panjang."),
			rule.Confirmed.Message("Konfirmasi kata sandi tidak sama."),
		),
	)
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ChangeOwnPassword()); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Password/Edit")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ChangeOwnPassword()); err != nil {
		return web.Fail(err)
	}

	// Count the attempt before the current password is checked, so parallel
	// requests can't guess past the limit.
	key := "password:" + models.CurrentUser(r).AuthIdentifier()
	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); tooMany {
			return web.Invalid(currentPassword, "Terlalu banyak percobaan. Coba lagi beberapa saat.")
		}
		return web.Fail(err)
	}

	form, err := r.Validate[Input]()
	// Only a wrong current password keeps its attempt counted.
	if !rejected(err, currentPassword) {
		if clearErr := rate.Clear(r, key); clearErr != nil {
			return web.Fail(clearErr)
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ChangeOwnPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Kata sandi berhasil diganti.")
	return web.RedirectRoute("password.edit")
}

// rejected reports whether err is a validation error on field.
func rejected(err error, field string) bool {
	invalid, ok := errors.AsType[*web.InputError](err)
	return ok && len(invalid.Fields.Messages(field)) > 0
}
