package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/tracing"
	"go.opentelemetry.io/otel/codes"

	"app/models"
)

type Action string

const (
	ActionCreated     Action = "created"
	ActionUpdated     Action = "updated"
	ActionDeleted     Action = "deleted"
	ActionActivated   Action = "activated"
	ActionDeactivated Action = "deactivated"

	ActionAssigned           Action = "assigned"
	ActionStatusChanged      Action = "status_changed"
	ActionAssetStatusChanged Action = "asset_status_changed"
	ActionAttachmentAdded    Action = "attachment_added"
	ActionAttachmentRemoved  Action = "attachment_removed"
	ActionRejectedTransition Action = "rejected_transition"
	ActionGenerated          Action = "generated"
	ActionPartUsed           Action = "part_used"
	ActionPartReturned       Action = "part_returned"
	ActionStockAdjusted      Action = "stock_adjusted"
)

type Entity string

const (
	EntityUser      Entity = "user"
	EntityLocation  Entity = "location"
	EntityAsset     Entity = "asset"
	EntityWorkOrder Entity = "work_order"
	EntitySparePart Entity = "spare_part"

	EntityMaintenanceSchedule Entity = "maintenance_schedule"
)

// RecordActivity appends one audit row. Call it inside the same transaction
// as the change it describes. The span carries no email or name.
func RecordActivity(ctx context.Context, action Action, entity Entity, entityID int64, changes map[string]models.FieldChange) error {
	ctx, span := tracing.Start(ctx, "activity.record",
		"activity.action", string(action),
		"activity.entity_type", string(entity),
		"activity.entity_id", entityID,
	)
	defer span.End()

	entry := models.ActivityLog{
		Action:     string(action),
		EntityType: string(entity),
		EntityID:   entityID,
		Changes:    db.JSON[map[string]models.FieldChange]{V: changes},
	}
	if user := models.CurrentUser(ctx); user != nil {
		entry.UserID = &user.ID
	}

	if err := model.Create(ctx, &entry); err != nil {
		span.SetStatus(codes.Error, "activity log write failed")
		return err
	}

	return nil
}
