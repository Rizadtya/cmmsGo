package models

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleAdmin      Role = "admin"
	RoleTechnician Role = "technician"
	RoleRequester  Role = "requester"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Role            Role       `json:"role"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasRole(roles ...Role) bool {
	return slices.Contains(roles, u.Role)
}

// Audit returns the fields recorded in activity logs. Credentials and timestamps are excluded.
func (u User) Audit() map[string]any {
	return map[string]any{
		"name":      u.Name,
		"email":     u.Email,
		"role":      string(u.Role),
		"is_active": u.IsActive,
	}
}

// Users keeps deactivated accounts from loading from a session.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Where("is_active", "=", true).Find(ctx, id)

	return auth.Found(&user, err)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
