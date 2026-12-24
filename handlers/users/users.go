package users

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// Input is the create and update form. Password is nil when left blank.
type Input struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password *string     `json:"password"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.User]("email")
	if id := r.PathValue("user"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleTechnician, models.RoleRequester)),
		rule.Field(&f.Password, rule.Min(8), hash.Password, rule.Confirmed),
	), nil
}

// UserRow is the list representation. It never carries credentials.
type UserRow struct {
	ID       int64       `json:"id"`
	Name     string      `json:"name"`
	Email    string      `json:"email"`
	Role     models.Role `json:"role"`
	IsActive bool        `json:"is_active"`
}

func toRow(u models.User) UserRow {
	return UserRow{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, IsActive: u.IsActive}
}

type IndexPage struct {
	Users any `json:"users"`
}

func (IndexPage) Component() string { return "Users/Index" }

type FormPage struct {
	User *UserRow `json:"user"`
}

func (p FormPage) Component() string {
	if p.User == nil {
		return "Users/Create"
	}
	return "Users/Edit"
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyUser()); err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.User]().OrderBy("name").OrderBy("id").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(IndexPage{Users: page.Map(toRow)})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateUser()); err != nil {
		return web.Fail(err)
	}
	return inertia.RenderPage(FormPage{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateUser()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Password == nil || *form.Password == "" {
		return web.Invalid("password", "Kata sandi wajib diisi.")
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, IsActive: true}
	if err := actions.CreateUser(r, &user, *form.Password); err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pengguna berhasil dibuat.")
	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateUser(&target)); err != nil {
		return web.Fail(err)
	}
	row := toRow(target)
	return inertia.RenderPage(FormPage{User: &row})
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateUser(&target)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateUser(r, &target, actions.UserChanges{
		Name: form.Name, Email: form.Email, Role: form.Role, Password: form.Password,
	})
	if errors.Is(err, actions.ErrLastAdmin) || errors.Is(err, actions.ErrOwnRole) {
		return web.Invalid("role", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pengguna berhasil diperbarui.")
	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteUser(&target)); err != nil {
		return rejectSelfAction(r, err)
	}

	err = actions.DeleteUser(r, &target)
	if errors.Is(err, actions.ErrHasActivity) || errors.Is(err, actions.ErrLastAdmin) {
		notify.Error(r, err.Error())
		return web.RedirectRoute("users.index")
	}
	if err != nil {
		return web.Fail(err)
	}

	notify.Success(r, "Pengguna berhasil dihapus.")
	return web.RedirectRoute("users.index")
}

// rejectSelfAction turns the policy's self-action denial for an Admin into an
// error toast. Any other denial stays a 403.
func rejectSelfAction(r *web.Request, err error) *web.Response {
	if ok, _ := auth.Can(r, policies.ViewAnyUser()); !ok {
		return web.Fail(err)
	}
	notify.Error(r, err.Error())
	return web.RedirectRoute("users.index")
}
