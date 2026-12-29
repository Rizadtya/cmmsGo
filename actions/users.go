package actions

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var (
	ErrLastAdmin   = errors.New("Minimal satu Admin aktif harus tetap ada.")
	ErrOwnRole     = errors.New("Anda tidak dapat mengubah peran akun sendiri.")
	ErrHasActivity = errors.New("Pengguna memiliki riwayat aktivitas. Nonaktifkan akun sebagai gantinya.")
)

const redacted = "[redacted]"

// UserChanges holds the editable fields. A nil or empty Password keeps the stored hash.
type UserChanges struct {
	Name     string
	Email    string
	Role     models.Role
	Password *string
}

func CreateUser(ctx context.Context, user *models.User, password string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		user.Password = hashed
		if err := model.Create(ctx, user); err != nil {
			return err
		}

		return RecordActivity(ctx, ActionCreated, EntityUser, user.ID, models.Diff(nil, user.Audit()))
	})
}

func UpdateUser(ctx context.Context, target *models.User, changes UserChanges) error {
	var hashed string
	if changes.Password != nil && *changes.Password != "" {
		var err error
		if hashed, err = hash.Make(ctx, *changes.Password); err != nil {
			return err
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		admins, err := lockActiveAdmins(ctx)
		if err != nil {
			return err
		}

		current, err := model.Query[models.User]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		leavesAdmin := current.Role == models.RoleAdmin && changes.Role != models.RoleAdmin
		if leavesAdmin && current.IsActive && onlyAdmin(admins, current.ID) {
			return ErrLastAdmin
		}
		if actor := models.CurrentUser(ctx); actor != nil && actor.ID == current.ID && changes.Role != current.Role {
			return ErrOwnRole
		}

		before := current.Audit()
		next := current
		next.Name, next.Email, next.Role = changes.Name, changes.Email, changes.Role
		if hashed != "" {
			next.Password = hashed
		}

		if err := model.Save(ctx, &next); err != nil {
			return err
		}

		diff := models.Diff(before, next.Audit())
		if hashed != "" {
			diff["password"] = models.FieldChange{Old: redacted, New: redacted}
		}
		*target = next
		if len(diff) == 0 {
			return nil
		}

		return RecordActivity(ctx, ActionUpdated, EntityUser, next.ID, diff)
	})
}

func SetUserActive(ctx context.Context, target *models.User, active bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		admins, err := lockActiveAdmins(ctx)
		if err != nil {
			return err
		}

		current, err := model.Query[models.User]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}
		if current.IsActive == active {
			*target = current
			return nil
		}

		if !active && onlyAdmin(admins, current.ID) {
			return ErrLastAdmin
		}

		before := current.Audit()
		current.IsActive = active
		if err := model.Save(ctx, &current); err != nil {
			return err
		}
		*target = current

		action := ActionDeactivated
		if active {
			action = ActionActivated
		}

		return RecordActivity(ctx, action, EntityUser, current.ID, models.Diff(before, current.Audit()))
	})
}

func DeleteUser(ctx context.Context, target *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		admins, err := lockActiveAdmins(ctx)
		if err != nil {
			return err
		}

		current, err := model.Query[models.User]().WhereEq("id", target.ID).First(ctx)
		if err != nil {
			return err
		}

		if onlyAdmin(admins, current.ID) {
			return ErrLastAdmin
		}

		hasActivity, err := model.Query[models.ActivityLog]().WhereEq("user_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasActivity {
			return ErrHasActivity
		}

		requestedWorkOrders, err := model.Query[models.WorkOrder]().WhereEq("requester_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		assignedWorkOrders, err := model.Query[models.WorkOrder]().WhereEq("assigned_to", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		uploadedAttachments, err := model.Query[models.WorkOrderAttachment]().WhereEq("uploaded_by", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		usedSpareParts, err := model.Query[models.WorkOrderSparePart]().WhereEq("used_by", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if requestedWorkOrders || assignedWorkOrders || uploadedAttachments || usedSpareParts {
			return ErrHasActivity
		}

		createdSchedules, err := model.Query[models.MaintenanceSchedule]().WhereEq("created_by", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		assignedSchedules, err := model.Query[models.MaintenanceSchedule]().WhereEq("assignee_id", current.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if createdSchedules || assignedSchedules {
			return ErrHasActivity
		}

		if err := model.Delete(ctx, &current); err != nil {
			return err
		}

		return RecordActivity(ctx, ActionDeleted, EntityUser, current.ID, models.Diff(current.Audit(), nil))
	})
}

// ChangeOwnPassword stores the signed-in user's new password through the
// session guard, which signs out their other devices, and logs the change
// without any password value.
func ChangeOwnPassword(r *web.Request, password string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		if err := auth.UpdatePassword(r.WithContext(ctx), password); err != nil {
			return err
		}

		return RecordActivity(ctx, ActionUpdated, EntityUser, models.CurrentUser(ctx).ID,
			map[string]models.FieldChange{"password": {Old: redacted, New: redacted}})
	})
}

// lockActiveAdmins reads the active admin rows with FOR UPDATE, in id order so
// concurrent transactions lock them in the same sequence. Get is used because
// PostgreSQL does not allow FOR UPDATE on aggregates.
func lockActiveAdmins(ctx context.Context) ([]models.User, error) {
	return model.Query[models.User]().
		WhereEq("role", string(models.RoleAdmin)).
		WhereEq("is_active", true).
		OrderBy("id").
		LockForUpdate().
		Get(ctx)
}

// onlyAdmin reports whether id is the sole active admin.
func onlyAdmin(admins []models.User, id int64) bool {
	return len(admins) == 1 && admins[0].ID == id
}
