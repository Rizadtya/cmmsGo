package actions

import (
	"context"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/events"
	"app/models"
)

// AddAttachments stores files the handler already wrote to disk as attachments
// of kind on the work order, one attachment_added entry per file. The limit is
// counted under the work order row lock so two concurrent uploads cannot pass
// it together. On error nothing is stored and the handler deletes the files.
func AddAttachments(ctx context.Context, wo *models.WorkOrder, kind models.AttachmentKind, files []StoredFile) error {
	ctx, span := tracing.Start(ctx, "workorder.attachments.add", "work_order.id", wo.ID)
	defer span.End()

	actor := models.CurrentUser(ctx)
	if actor == nil {
		return errNoActor
	}
	if len(files) == 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		stored, err := model.Query[models.WorkOrderAttachment]().
			WhereEq("work_order_id", current.ID).WhereEq("kind", string(kind)).Count(ctx)
		if err != nil {
			return err
		}
		if stored+len(files) > models.MaxAttachmentsPerKind {
			return ErrTooManyAttachments
		}

		for _, file := range files {
			att := models.WorkOrderAttachment{
				WorkOrderID:  current.ID,
				Kind:         kind,
				Path:         file.Path,
				OriginalName: file.OriginalName,
				Mime:         file.Mime,
				SizeBytes:    file.SizeBytes,
				UploadedBy:   actor.ID,
			}
			if err := model.Create(ctx, &att); err != nil {
				return err
			}
			changes := map[string]models.FieldChange{"attachment": {New: attachmentRef(att)}}
			if err := RecordActivity(ctx, ActionAttachmentAdded, EntityWorkOrder, current.ID, changes); err != nil {
				return err
			}
		}
		*wo = current

		return dispatchAttachmentsChanged(ctx, current)
	})
}

// RemoveAttachment deletes the attachment row and logs it in one transaction.
// The caller deletes att.Path from disk only after this returns nil, so a
// rollback never leaves a row without its file.
func RemoveAttachment(ctx context.Context, wo *models.WorkOrder, att *models.WorkOrderAttachment) error {
	ctx, span := tracing.Start(ctx, "workorder.attachments.remove",
		"work_order.id", wo.ID, "attachment.id", att.ID)
	defer span.End()

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.WorkOrder]().WhereEq("id", wo.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		stored, err := model.Query[models.WorkOrderAttachment]().
			WhereEq("id", att.ID).WhereEq("work_order_id", current.ID).First(ctx)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &stored); err != nil {
			return err
		}
		changes := map[string]models.FieldChange{"attachment": {Old: attachmentRef(stored)}}
		if err := RecordActivity(ctx, ActionAttachmentRemoved, EntityWorkOrder, current.ID, changes); err != nil {
			return err
		}
		*wo, *att = current, stored

		return dispatchAttachmentsChanged(ctx, current)
	})
}

// attachmentRef is what the audit log keeps of an attachment: never its path
// or original file name.
func attachmentRef(att models.WorkOrderAttachment) map[string]any {
	return map[string]any{"id": att.ID, "kind": att.Kind}
}

func dispatchAttachmentsChanged(ctx context.Context, wo models.WorkOrder) error {
	return event.Dispatch(broadcast.ToOthers(ctx), events.WorkOrderUpdated{
		WorkOrderID: wo.ID, TicketNumber: wo.TicketNumber, Status: wo.Status,
		RequesterID: wo.RequesterID, AssigneeID: wo.AssignedTo,
	})
}
