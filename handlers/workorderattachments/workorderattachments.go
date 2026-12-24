package workorderattachments

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/workorders"
	"app/models"
	"app/policies"
	"app/support/notify"
)

const (
	invalidPhoto = "Foto harus berformat JPG, PNG, atau WEBP."
	tooMany      = "Maksimal 5 foto per jenis."
)

// Input adds photos of one kind to an existing work order.
type Input struct {
	Kind   models.AttachmentKind `json:"kind"`
	Photos []*web.Upload         `json:"photos"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.AttachmentProblem, models.AttachmentCompletion)),
		rule.Field(&f.Photos,
			rule.Required,
			rule.Max(models.MaxAttachmentsPerKind).Message(tooMany),
			rule.Each(
				rule.Image.Message(invalidPhoto),
				rule.Mimes("jpg", "jpeg", "png", "webp").Message(invalidPhoto),
				rule.Max(2048).Message("Ukuran foto maksimal 2 MB."),
			),
		),
	), nil
}

func Store(r *web.Request) *web.Response {
	wo, err := visibleWorkOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.AddWorkOrderAttachment(&wo, form.Kind)); err != nil {
		return web.Fail(err)
	}

	files, err := workorders.StorePhotos(r, form.Photos, fmt.Sprintf("work-orders/%d", wo.ID))
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AddAttachments(r, &wo, form.Kind, files); err != nil {
		workorders.CleanupPhotos(r, files)
		if errors.Is(err, actions.ErrTooManyAttachments) {
			return web.Invalid("photos", tooMany)
		}
		return web.Fail(err)
	}

	notify.Success(r, "Foto ditambahkan.")
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// Show streams the photo from the private disk to anyone who can see the work order.
func Show(r *web.Request) *web.Response {
	wo, err := visibleWorkOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	att, err := ownedAttachment(r, &wo)
	if err != nil {
		return web.Fail(err)
	}

	// DiskFile already answers 404 for a missing file, but only this check can log it.
	disk := storage.Use(workorders.AttachmentDisk)
	exists, err := disk.Exists(r, att.Path)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		slog.WarnContext(r, "work order attachment file is missing", "attachment.id", att.ID)
		return web.Abort(http.StatusNotFound)
	}
	return web.DiskFile(disk, att.Path)
}

// Destroy deletes the row and its log entry in one transaction, then the file.
func Destroy(r *web.Request) *web.Response {
	wo, err := visibleWorkOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	att, err := ownedAttachment(r, &wo)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteWorkOrderAttachment(&wo, &att)); err != nil {
		return web.Fail(err)
	}
	if err := actions.RemoveAttachment(r, &wo, &att); err != nil {
		return web.Fail(err)
	}

	// A failed delete leaves an orphan file; the row is already gone.
	if err := storage.Use(workorders.AttachmentDisk).Delete(r, att.Path); err != nil {
		slog.WarnContext(r, "work order attachment file was not deleted", "attachment.id", att.ID)
	}

	notify.Success(r, "Foto dihapus.")
	return web.RedirectRoute("work-orders.show", "work_order", &wo)
}

// visibleWorkOrder answers 404 when the work order does not exist or is not the actor's.
func visibleWorkOrder(r *web.Request) (models.WorkOrder, error) {
	wo, err := model.FromRoute[models.WorkOrder](r, "work_order")
	if err != nil {
		return wo, err
	}
	return wo, auth.Authorize(r, policies.ViewWorkOrder(&wo))
}

// ownedAttachment answers 404 for an attachment of another work order.
func ownedAttachment(r *web.Request, wo *models.WorkOrder) (models.WorkOrderAttachment, error) {
	att, err := model.FromRoute[models.WorkOrderAttachment](r, "attachment")
	if err != nil {
		return att, err
	}
	if att.WorkOrderID != wo.ID {
		return att, auth.DenyAsNotFound()
	}
	return att, nil
}
