package models

import (
	"slices"
	"strings"
)

// Actor is the minimal view of a user that the state machine needs.
type Actor struct {
	ID   int64
	Role Role
}

func ActorOf(u *User) Actor {
	if u == nil {
		return Actor{}
	}
	return Actor{ID: u.ID, Role: u.Role}
}

type Relation int

const (
	RelAdmin Relation = iota
	RelAssignee
	RelOwner
)

type TransitionRule struct {
	From []WorkOrderStatus
	To   WorkOrderStatus
	By   Relation
}

var TransitionRules = []TransitionRule{
	{From: []WorkOrderStatus{StatusAssigned}, To: StatusInProgress, By: RelAssignee},                                         // T3
	{From: []WorkOrderStatus{StatusInProgress}, To: StatusOnHold, By: RelAssignee},                                           // T4
	{From: []WorkOrderStatus{StatusOnHold}, To: StatusInProgress, By: RelAssignee},                                           // T5
	{From: []WorkOrderStatus{StatusInProgress}, To: StatusCompleted, By: RelAssignee},                                        // T6
	{From: []WorkOrderStatus{StatusInProgress, StatusOnHold}, To: StatusCompleted, By: RelAdmin},                             // T7
	{From: []WorkOrderStatus{StatusOpen}, To: StatusCancelled, By: RelOwner},                                                 // T8
	{From: []WorkOrderStatus{StatusOpen, StatusAssigned, StatusInProgress, StatusOnHold}, To: StatusCancelled, By: RelAdmin}, // T9
}

type RejectReason string

const (
	ReasonRoleNotAllowed         RejectReason = "role_not_allowed"
	ReasonNotAssignee            RejectReason = "not_assignee"
	ReasonNotRequester           RejectReason = "not_requester"
	ReasonInvalidTransition      RejectReason = "invalid_transition"
	ReasonTerminalStatus         RejectReason = "terminal_status"
	ReasonStaleStatus            RejectReason = "stale_status"
	ReasonMissingResolutionNotes RejectReason = "missing_resolution_notes"
	ReasonTechnicianInvalid      RejectReason = "technician_invalid"
	ReasonSameTechnician         RejectReason = "same_technician"
	ReasonAssetNotEligible       RejectReason = "asset_not_eligible"
	ReasonAssetStatusUnchanged   RejectReason = "asset_status_unchanged"
	ReasonAssetHeldByOther       RejectReason = "asset_held_by_other"
)

var rejectMessages = map[RejectReason]string{
	ReasonRoleNotAllowed:         "Anda tidak berhak mengubah status work order ini.",
	ReasonNotAssignee:            "Work order ini tidak ditugaskan kepada Anda.",
	ReasonNotRequester:           "Hanya pelapor yang dapat membatalkan laporan ini.",
	ReasonInvalidTransition:      "Perubahan status ini tidak diizinkan.",
	ReasonTerminalStatus:         "Work order sudah selesai atau dibatalkan.",
	ReasonStaleStatus:            "Status work order sudah berubah. Muat ulang halaman.",
	ReasonMissingResolutionNotes: "Catatan penyelesaian wajib diisi.",
	ReasonTechnicianInvalid:      "Pilih teknisi aktif.",
	ReasonSameTechnician:         "Work order sudah ditugaskan ke teknisi ini.",
	ReasonAssetNotEligible:       "Status aset hanya dapat diubah untuk WO perbaikan darurat yang sedang dikerjakan.",
	ReasonAssetStatusUnchanged:   "Aset sudah berstatus tersebut.",
	ReasonAssetHeldByOther:       "Status aset sedang ditahan oleh work order lain.",
}

type TransitionError struct {
	Reason RejectReason
	From   WorkOrderStatus
	To     WorkOrderStatus
}

func (e *TransitionError) Error() string { return string(e.Reason) }

// Forbidden reports reasons answered with 403; every other reason is a 422.
func (e *TransitionError) Forbidden() bool {
	switch e.Reason {
	case ReasonRoleNotAllowed, ReasonNotAssignee, ReasonNotRequester:
		return true
	}
	return false
}

func (e *TransitionError) Message() string { return rejectMessages[e.Reason] }

type TransitionRequest struct {
	To              WorkOrderStatus
	ExpectedStatus  WorkOrderStatus
	ResolutionNotes string
}

// CheckTransition returns nil when actor may move wo to req.To. It reads no
// database state, so policies, actions, UI flags and tests share it.
func CheckTransition(actor Actor, wo WorkOrder, req TransitionRequest) *TransitionError {
	reject := func(reason RejectReason) *TransitionError {
		return &TransitionError{Reason: reason, From: wo.Status, To: req.To}
	}

	if wo.Status.Terminal() {
		return reject(ReasonTerminalStatus)
	}
	if isStale(wo, req.ExpectedStatus) {
		return reject(ReasonStaleStatus)
	}

	var candidates []TransitionRule
	for _, r := range TransitionRules {
		if r.To == req.To && slices.Contains(r.From, wo.Status) {
			candidates = append(candidates, r)
		}
	}
	if len(candidates) == 0 {
		return reject(ReasonInvalidTransition)
	}

	var matches []TransitionRule
	for _, r := range candidates {
		if roleFits(r.By, actor.Role) {
			matches = append(matches, r)
		}
	}
	if len(matches) == 0 {
		return reject(ReasonRoleNotAllowed)
	}

	needsAssignee := false
	for _, r := range matches {
		if r.By == RelAssignee {
			needsAssignee = true
		}
		if !related(actor, wo, r.By) {
			continue
		}
		if req.To == StatusCompleted && strings.TrimSpace(req.ResolutionNotes) == "" {
			return reject(ReasonMissingResolutionNotes)
		}
		return nil
	}
	if needsAssignee {
		return reject(ReasonNotAssignee)
	}
	return reject(ReasonNotRequester)
}

// CheckAssignment covers T1 and T2. technician is the target user as loaded
// inside the transaction (nil when the id does not exist).
func CheckAssignment(actor Actor, wo WorkOrder, technician *User, expected WorkOrderStatus) *TransitionError {
	to := wo.Status
	if wo.Status == StatusOpen {
		to = StatusAssigned
	}
	reject := func(reason RejectReason) *TransitionError {
		return &TransitionError{Reason: reason, From: wo.Status, To: to}
	}

	switch {
	case wo.Status.Terminal():
		return reject(ReasonTerminalStatus)
	case isStale(wo, expected):
		return reject(ReasonStaleStatus)
	case actor.Role != RoleAdmin:
		return reject(ReasonRoleNotAllowed)
	case technician == nil || technician.Role != RoleTechnician || !technician.IsActive:
		return reject(ReasonTechnicianInvalid)
	case wo.AssignedTo != nil && *wo.AssignedTo == technician.ID:
		return reject(ReasonSameTechnician)
	}
	return nil
}

// CheckAssetStatus covers A1. heldElsewhere reports another active work order
// holding a status on the same asset.
//
// expected is not in the design's signature; it is added so the stale check
// sits in the same fixed order as the other workflow operations.
func CheckAssetStatus(actor Actor, wo WorkOrder, asset *Asset, choice AssetStatus, expected WorkOrderStatus, heldElsewhere bool) *TransitionError {
	reject := func(reason RejectReason) *TransitionError {
		return &TransitionError{Reason: reason, From: wo.Status, To: wo.Status}
	}

	switch {
	case wo.Status.Terminal():
		return reject(ReasonTerminalStatus)
	case isStale(wo, expected):
		return reject(ReasonStaleStatus)
	case actor.Role != RoleAdmin && actor.Role != RoleTechnician:
		return reject(ReasonRoleNotAllowed)
	case actor.Role == RoleTechnician && !related(actor, wo, RelAssignee):
		return reject(ReasonNotAssignee)
	case wo.Type != TypeCorrective || wo.Priority != PriorityUrgent || wo.Status != StatusInProgress,
		wo.AssetID == nil || asset == nil,
		asset.Status == AssetRetired,
		wo.AssetStatusApplied != nil:
		return reject(ReasonAssetNotEligible)
	case heldElsewhere:
		return reject(ReasonAssetHeldByOther)
	case choice == asset.Status:
		return reject(ReasonAssetStatusUnchanged)
	}
	return nil
}

// An empty expected status means the caller did not supply one (UI flags);
// handlers always validate it as required before calling.
func isStale(wo WorkOrder, expected WorkOrderStatus) bool {
	return expected != "" && expected != wo.Status
}

func roleFits(by Relation, role Role) bool {
	switch by {
	case RelAdmin:
		return role == RoleAdmin
	case RelAssignee:
		return role == RoleTechnician
	case RelOwner:
		return role == RoleRequester
	}
	return false
}

func related(actor Actor, wo WorkOrder, by Relation) bool {
	switch by {
	case RelAdmin:
		return actor.Role == RoleAdmin
	case RelAssignee:
		return actor.Role == RoleTechnician && wo.AssignedTo != nil && *wo.AssignedTo == actor.ID
	case RelOwner:
		return wo.RequesterID == actor.ID
	}
	return false
}
