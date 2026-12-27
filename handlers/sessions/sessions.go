package sessions

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Email is trimmed by the default TrimStrings middleware and lowercased here.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// auth.Validate allows five attempts a minute for each email and client
	// network. It counts an attempt before checking the password, so parallel
	// requests can't get past the limit.
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if throttled(err) {
		return web.Invalid("email", "Terlalu banyak percobaan. Coba lagi beberapa saat.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "Email atau kata sandi salah.")
	}
	if !user.IsActive {
		return web.Invalid("email", "Akun Anda dinonaktifkan. Hubungi administrator.")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// throttled reports whether err is the login limit's 429, which the page shows
// in Indonesian as a field error.
func throttled(err error) bool {
	refused, ok := errors.AsType[*web.Error](err)

	return ok && refused.Status == http.StatusTooManyRequests
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
