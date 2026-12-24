package workorders

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Rejected answers a workflow operation (transition, assign, asset status)
// that the state machine turned down, or that failed for another reason.
//
// err is one of:
//   - *models.TransitionError from a models.Check* call after the policy
//     denied the request; it has not been logged yet, so it is logged here
//     with extra (the same fields the action logs under lock).
//   - *actions.RejectedError from the action; logged here only when the
//     action has not already logged it.
//   - anything else, answered with web.Fail (500 for database errors).
//
// Role rejections are 403; the rest are 422 on the field the form shows.
func Rejected(r *web.Request, wo *models.WorkOrder, op actions.Operation, err error, extra map[string]models.FieldChange) *web.Response {
	rej, logged, ok := rejection(err)
	if !ok {
		return web.Fail(err)
	}
	if rej == nil {
		// The policy denied but the state machine found nothing to report;
		// the two share one check, so this only guards against a typed nil.
		return web.Fail(auth.Allow(false))
	}
	if !logged {
		if logErr := actions.RecordRejection(r, wo, op, rej, extra); logErr != nil {
			return web.Fail(logErr)
		}
	}
	if rej.Forbidden() {
		return web.Fail(auth.Deny(rej.Message()))
	}
	return web.Invalid(RejectionField(rej.Reason), rej.Message())
}

func rejection(err error) (rej *models.TransitionError, logged, ok bool) {
	if re, isRe := errors.AsType[*actions.RejectedError](err); isRe {
		if re == nil {
			return nil, false, true
		}
		return re.TransitionError, re.Logged, true
	}
	if te, isTe := errors.AsType[*models.TransitionError](err); isTe {
		return te, false, true
	}
	return nil, false, false
}

// RejectionField is the form field a 422 rejection is reported on.
func RejectionField(reason models.RejectReason) string {
	switch reason {
	case models.ReasonMissingResolutionNotes:
		return "resolution_notes"
	case models.ReasonTechnicianInvalid, models.ReasonSameTechnician:
		return "assigned_to"
	case models.ReasonAssetNotEligible, models.ReasonAssetStatusUnchanged, models.ReasonAssetHeldByOther:
		return "asset_status"
	}
	return "status"
}
