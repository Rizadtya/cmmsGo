package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"app/models"
)

// The oracle below is written out row by row from the design's rule table
// (T1–T9, A1) on purpose. It must not reuse models.TransitionRules, otherwise
// the test would only compare the implementation with itself.

type smRel string

const (
	smRelAdmin    smRel = "admin"
	smRelAssignee smRel = "assignee"
	smRelOwner    smRel = "owner"
	smRelNone     smRel = "none"
)

var (
	smRels     = []smRel{smRelAdmin, smRelAssignee, smRelOwner, smRelNone}
	smRoles    = []models.Role{models.RoleAdmin, models.RoleTechnician, models.RoleRequester}
	smStatuses = []models.WorkOrderStatus{"open", "assigned", "in_progress", "on_hold", "completed", "cancelled"}
	smNotes    = []string{"", "  \t\n ", "Bearing diganti."}
)

const (
	smActorID        int64 = 10
	smOtherRequester int64 = 20
	smOtherAssignee  int64 = 30
)

type smTransitionRow struct {
	from, to models.WorkOrderStatus
	role     models.Role
	rel      smRel
}

var smTransitionTable = []smTransitionRow{
	{"assigned", "in_progress", models.RoleTechnician, smRelAssignee},  // T3
	{"in_progress", "on_hold", models.RoleTechnician, smRelAssignee},   // T4
	{"on_hold", "in_progress", models.RoleTechnician, smRelAssignee},   // T5
	{"in_progress", "completed", models.RoleTechnician, smRelAssignee}, // T6
	{"in_progress", "completed", models.RoleAdmin, smRelAdmin},         // T7
	{"on_hold", "completed", models.RoleAdmin, smRelAdmin},             // T7
	{"open", "cancelled", models.RoleRequester, smRelOwner},            // T8
	{"open", "cancelled", models.RoleAdmin, smRelAdmin},                // T9
	{"assigned", "cancelled", models.RoleAdmin, smRelAdmin},            // T9
	{"in_progress", "cancelled", models.RoleAdmin, smRelAdmin},         // T9
	{"on_hold", "cancelled", models.RoleAdmin, smRelAdmin},             // T9
}

// Expected messages copied from the design's Error Handling table.
var smMessages = map[models.RejectReason]string{
	"role_not_allowed":         "Anda tidak berhak mengubah status work order ini.",
	"not_assignee":             "Work order ini tidak ditugaskan kepada Anda.",
	"not_requester":            "Hanya pelapor yang dapat membatalkan laporan ini.",
	"invalid_transition":       "Perubahan status ini tidak diizinkan.",
	"terminal_status":          "Work order sudah selesai atau dibatalkan.",
	"stale_status":             "Status work order sudah berubah. Muat ulang halaman.",
	"missing_resolution_notes": "Catatan penyelesaian wajib diisi.",
	"technician_invalid":       "Pilih teknisi aktif.",
	"same_technician":          "Work order sudah ditugaskan ke teknisi ini.",
	"asset_not_eligible":       "Status aset hanya dapat diubah untuk WO perbaikan darurat yang sedang dikerjakan.",
	"asset_status_unchanged":   "Aset sudah berstatus tersebut.",
	"asset_held_by_other":      "Status aset sedang ditahan oleh work order lain.",
}

var smForbidden = map[models.RejectReason]bool{
	"role_not_allowed": true,
	"not_assignee":     true,
	"not_requester":    true,
}

func smPtr[T any](v T) *T { return &v }

func smTerminal(s models.WorkOrderStatus) bool { return s == "completed" || s == "cancelled" }

// smExpected covers "" (not supplied) and every status, so each case sees the
// stored status and every stale value.
var smExpected = append([]models.WorkOrderStatus{""}, smStatuses...)

func smStale(from, expected models.WorkOrderStatus) bool { return expected != "" && expected != from }

// smWorkOrder builds the actor and work order for a role and relation.
// otherAssigned gives the work order a different technician when the actor is
// not the assignee.
func smWorkOrder(from models.WorkOrderStatus, role models.Role, rel smRel, otherAssigned bool) (models.Actor, models.WorkOrder) {
	wo := models.WorkOrder{ID: 1, Status: from, RequesterID: smOtherRequester}
	switch rel {
	case smRelOwner:
		wo.RequesterID = smActorID
	case smRelAssignee:
		wo.AssignedTo = smPtr(smActorID)
	}
	if rel != smRelAssignee && otherAssigned {
		wo.AssignedTo = smPtr(smOtherAssignee)
	}
	return models.Actor{ID: smActorID, Role: role}, wo
}

func smTransitionReason(from, to models.WorkOrderStatus, role models.Role, rel smRel, expected models.WorkOrderStatus, notes string) models.RejectReason {
	if smTerminal(from) {
		return "terminal_status"
	}
	if smStale(from, expected) {
		return "stale_status"
	}
	var pair, byRole []smTransitionRow
	for _, row := range smTransitionTable {
		if row.from == from && row.to == to {
			pair = append(pair, row)
		}
	}
	if len(pair) == 0 {
		return "invalid_transition"
	}
	for _, row := range pair {
		if row.role == role {
			byRole = append(byRole, row)
		}
	}
	if len(byRole) == 0 {
		return "role_not_allowed"
	}
	for _, row := range byRole {
		if row.rel == smRelAdmin || row.rel == rel {
			if to == "completed" && strings.TrimSpace(notes) == "" {
				return "missing_resolution_notes"
			}
			return ""
		}
	}
	for _, row := range byRole {
		if row.rel == smRelAssignee {
			return "not_assignee"
		}
	}
	return "not_requester"
}

// smTransitionAllowed states Property 1 directly: allowed iff some row matches
// every condition at once.
func smTransitionAllowed(from, to models.WorkOrderStatus, role models.Role, rel smRel, expected models.WorkOrderStatus, notes string) bool {
	for _, row := range smTransitionTable {
		if row.from == from && row.to == to && row.role == role &&
			(row.rel == smRelAdmin || row.rel == rel) &&
			(expected == "" || expected == from) &&
			(to != "completed" || strings.TrimSpace(notes) != "") {
			return true
		}
	}
	return false
}

func smAssert(t *testing.T, label string, got *models.TransitionError, want models.RejectReason, from, to models.WorkOrderStatus) {
	t.Helper()
	if want == "" {
		if got != nil {
			t.Fatalf("%s: want allowed, got %q", label, got.Reason)
		}
		return
	}
	if got == nil {
		t.Fatalf("%s: want %q, got allowed", label, want)
	}
	if got.Reason != want {
		t.Fatalf("%s: want %q, got %q", label, want, got.Reason)
	}
	if got.From != from || got.To != to {
		t.Fatalf("%s: want error %s→%s, got %s→%s", label, from, to, got.From, got.To)
	}
	if got.Forbidden() != smForbidden[want] {
		t.Fatalf("%s: Forbidden() = %v for %q", label, got.Forbidden(), want)
	}
	if got.Message() != smMessages[want] {
		t.Fatalf("%s: Message() = %q, want %q", label, got.Message(), smMessages[want])
	}
}

// Feature: cmms-sprint2-work-orders, Property 1: Transisi status hanya lewat tabel aturan
// **Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**
func TestPropertyStateMachineTransitionsFollowRuleTable(t *testing.T) {
	cases, allowed := 0, 0
	for _, from := range smStatuses {
		for _, to := range smStatuses {
			for _, role := range smRoles {
				for _, rel := range smRels {
					for _, otherAssigned := range []bool{false, true} {
						for _, expected := range smExpected {
							for _, notes := range smNotes {
								actor, wo := smWorkOrder(from, role, rel, otherAssigned)
								req := models.TransitionRequest{To: to, ExpectedStatus: expected, ResolutionNotes: notes}
								label := fmt.Sprintf("%s→%s role=%s rel=%s other=%v expected=%q notes=%q", from, to, role, rel, otherAssigned, expected, notes)

								got := models.CheckTransition(actor, wo, req)
								want := smTransitionReason(from, to, role, rel, expected, notes)
								if (want == "") != smTransitionAllowed(from, to, role, rel, expected, notes) {
									t.Fatalf("%s: oracle disagrees with itself", label)
								}
								smAssert(t, label, got, want, from, to)

								cases++
								if got == nil {
									allowed++
								}
							}
						}
					}
				}
			}
		}
	}
	if allowed == 0 || allowed == cases {
		t.Fatalf("degenerate enumeration: %d allowed of %d", allowed, cases)
	}
}

type smTarget struct {
	name string
	user *models.User
}

type smActorCase struct {
	name string
	role models.Role
	rel  smRel
}

func smAssignmentTargets() []smTarget {
	return []smTarget{
		{"teknisi aktif", &models.User{ID: 40, Role: models.RoleTechnician, IsActive: true}},
		{"teknisi nonaktif", &models.User{ID: 41, Role: models.RoleTechnician, IsActive: false}},
		{"admin", &models.User{ID: 42, Role: models.RoleAdmin, IsActive: true}},
		{"requester", &models.User{ID: 43, Role: models.RoleRequester, IsActive: true}},
		{"nil", nil},
		{"sama dengan assignee", &models.User{ID: smOtherAssignee, Role: models.RoleTechnician, IsActive: true}},
	}
}

var smWorkflowActors = []smActorCase{
	{"admin", models.RoleAdmin, smRelAdmin},
	{"admin pemilik", models.RoleAdmin, smRelOwner},
	{"teknisi assignee", models.RoleTechnician, smRelAssignee},
	{"teknisi lain", models.RoleTechnician, smRelNone},
	{"requester pemilik", models.RoleRequester, smRelOwner},
	{"requester lain", models.RoleRequester, smRelNone},
}

// smWorkflowWorkOrder gives every non-open work order a current assignee: the
// actor for the assignee relation, otherwise smOtherAssignee.
func smWorkflowWorkOrder(from models.WorkOrderStatus, a smActorCase) (models.Actor, models.WorkOrder) {
	actor, wo := smWorkOrder(from, a.role, a.rel, from != "open")
	if from == "open" {
		wo.AssignedTo = nil
	}
	return actor, wo
}

func smAssignmentReason(actor models.Actor, wo models.WorkOrder, target *models.User, expected models.WorkOrderStatus) models.RejectReason {
	switch {
	case smTerminal(wo.Status):
		return "terminal_status"
	case smStale(wo.Status, expected):
		return "stale_status"
	case actor.Role != models.RoleAdmin:
		return "role_not_allowed"
	case target == nil || target.Role != models.RoleTechnician || !target.IsActive:
		return "technician_invalid"
	case wo.AssignedTo != nil && *wo.AssignedTo == target.ID:
		return "same_technician"
	}
	return ""
}

// Feature: cmms-sprint2-work-orders, Property 1: Transisi status hanya lewat tabel aturan
// **Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**
func TestPropertyStateMachineAssignmentRules(t *testing.T) {
	allowed := 0
	for _, from := range smStatuses {
		for _, a := range smWorkflowActors {
			for _, target := range smAssignmentTargets() {
				for _, expected := range smExpected {
					actor, wo := smWorkflowWorkOrder(from, a)
					label := fmt.Sprintf("assign from=%s actor=%s target=%s expected=%q", from, a.name, target.name, expected)

					to := from
					if from == "open" {
						to = "assigned"
					}
					got := models.CheckAssignment(actor, wo, target.user, expected)
					want := smAssignmentReason(actor, wo, target.user, expected)
					smAssert(t, label, got, want, from, to)

					// T1/T2 stated directly: allowed iff admin, active non-terminal
					// with fresh status, a valid technician, and a change of assignee.
					direct := !smTerminal(from) && !smStale(from, expected) && a.role == models.RoleAdmin &&
						target.user != nil && target.user.Role == models.RoleTechnician && target.user.IsActive &&
						(wo.AssignedTo == nil || *wo.AssignedTo != target.user.ID)
					if (got == nil) != direct {
						t.Fatalf("%s: allowed=%v, rule table says %v", label, got == nil, direct)
					}
					if got == nil {
						allowed++
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no assignment was allowed")
	}
}

type smAssetPresence string

const (
	smAssetNone    smAssetPresence = "tanpa aset"
	smAssetMissing smAssetPresence = "aset tidak ditemukan"
	smAssetPresent smAssetPresence = "aset ada"
)

var smAssetStatuses = []models.AssetStatus{models.AssetOperational, models.AssetMaintenance, models.AssetDown, models.AssetRetired}

func smAssetReason(actor models.Actor, wo models.WorkOrder, asset *models.Asset, choice models.AssetStatus, expected models.WorkOrderStatus, held bool) models.RejectReason {
	if smTerminal(wo.Status) {
		return "terminal_status"
	}
	if smStale(wo.Status, expected) {
		return "stale_status"
	}
	if actor.Role == models.RoleRequester {
		return "role_not_allowed"
	}
	if actor.Role == models.RoleTechnician && (wo.AssignedTo == nil || *wo.AssignedTo != actor.ID) {
		return "not_assignee"
	}
	emergency := wo.Type == "corrective" && wo.Priority == "urgent" && wo.Status == "in_progress"
	if !emergency || wo.AssetID == nil || asset == nil || asset.Status == "retired" || wo.AssetStatusApplied != nil {
		return "asset_not_eligible"
	}
	if held {
		return "asset_held_by_other"
	}
	if choice == asset.Status {
		return "asset_status_unchanged"
	}
	return ""
}

// Feature: cmms-sprint2-work-orders, Property 1: Transisi status hanya lewat tabel aturan
// **Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**
func TestPropertyStateMachineAssetStatusRules(t *testing.T) {
	allowed := 0
	for _, typ := range []models.WorkOrderType{"corrective", "preventive", "inspection"} {
		for _, priority := range []models.Priority{"low", "medium", "high", "urgent"} {
			for _, from := range smStatuses {
				for _, presence := range []smAssetPresence{smAssetNone, smAssetMissing, smAssetPresent} {
					for _, assetStatus := range smAssetStatuses {
						if presence != smAssetPresent && assetStatus != models.AssetOperational {
							continue
						}
						for _, applied := range []bool{false, true} {
							for _, held := range []bool{false, true} {
								for _, choice := range []models.AssetStatus{models.AssetMaintenance, models.AssetDown} {
									for _, a := range smWorkflowActors {
										for _, expected := range smExpected {
											actor, wo := smWorkflowWorkOrder(from, a)
											wo.Type, wo.Priority = typ, priority
											var asset *models.Asset
											if presence != smAssetNone {
												wo.AssetID = smPtr(int64(7))
											}
											if presence == smAssetPresent {
												asset = &models.Asset{ID: 7, Status: assetStatus}
											}
											if applied {
												wo.AssetStatusBefore = smPtr(models.AssetOperational)
												wo.AssetStatusApplied = smPtr(models.AssetDown)
											}
											label := fmt.Sprintf("asset type=%s priority=%s from=%s %s(%s) applied=%v held=%v choice=%s actor=%s expected=%q",
												typ, priority, from, presence, assetStatus, applied, held, choice, a.name, expected)

											got := models.CheckAssetStatus(actor, wo, asset, choice, expected, held)
											want := smAssetReason(actor, wo, asset, choice, expected, held)
											smAssert(t, label, got, want, from, from)

											// A1 stated directly.
											direct := typ == "corrective" && priority == "urgent" && from == "in_progress" &&
												!smStale(from, expected) && presence == smAssetPresent && assetStatus != "retired" &&
												!applied && !held && choice != assetStatus &&
												(a.role == models.RoleAdmin || a.rel == smRelAssignee && a.role == models.RoleTechnician)
											if (got == nil) != direct {
												t.Fatalf("%s: allowed=%v, A1 says %v", label, got == nil, direct)
											}
											if got == nil {
												allowed++
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no asset status change was allowed")
	}
}

// Feature: cmms-sprint2-work-orders, Property 1: Transisi status hanya lewat tabel aturan
// **Validates: Requirements 6.7, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9, 7.11, 7.12, 7.17, 8.3, 10.1, 10.2, 10.3, 10.4, 10.5, 10.9, 11.4, 12.1, 12.3, 12.4, 12.6, 12.12, 14.6, 14.7**
func TestPropertyStateMachineRejectionReasonOrder(t *testing.T) {
	transitions := []struct {
		name     string
		from, to models.WorkOrderStatus
		role     models.Role
		rel      smRel
		expected models.WorkOrderStatus
		notes    string
		want     models.RejectReason
	}{
		{"terminal mengalahkan basi, invalid, dan role", "completed", "on_hold", models.RoleRequester, smRelNone, "open", "", "terminal_status"},
		{"cancelled tetap terminal untuk admin", "cancelled", "cancelled", models.RoleAdmin, smRelAdmin, "cancelled", "x", "terminal_status"},
		{"basi mengalahkan invalid", "open", "on_hold", models.RoleRequester, smRelNone, "assigned", "", "stale_status"},
		{"basi mengalahkan catatan kosong", "in_progress", "completed", models.RoleTechnician, smRelAssignee, "on_hold", "", "stale_status"},
		{"invalid mengalahkan role", "open", "completed", models.RoleRequester, smRelNone, "open", "", "invalid_transition"},
		{"role mengalahkan catatan kosong", "in_progress", "completed", models.RoleRequester, smRelOwner, "in_progress", "", "role_not_allowed"},
		{"relasi mengalahkan catatan kosong", "in_progress", "completed", models.RoleTechnician, smRelNone, "in_progress", " ", "not_assignee"},
		{"requester bukan pemilik", "open", "cancelled", models.RoleRequester, smRelNone, "open", "", "not_requester"},
		{"teknisi pemilik tidak boleh membatalkan", "open", "cancelled", models.RoleTechnician, smRelOwner, "open", "", "role_not_allowed"},
		{"catatan hanya spasi", "on_hold", "completed", models.RoleAdmin, smRelAdmin, "on_hold", " \t ", "missing_resolution_notes"},
		{"admin pemilik dinilai dengan T9", "assigned", "cancelled", models.RoleAdmin, smRelOwner, "assigned", "", ""},
		{"admin pemilik tanpa expected", "on_hold", "cancelled", models.RoleAdmin, smRelOwner, "", "", ""},
	}
	for _, c := range transitions {
		actor, wo := smWorkOrder(c.from, c.role, c.rel, true)
		got := models.CheckTransition(actor, wo, models.TransitionRequest{To: c.to, ExpectedStatus: c.expected, ResolutionNotes: c.notes})
		smAssert(t, c.name, got, c.want, c.from, c.to)
	}

	inactiveSame := &models.User{ID: smOtherAssignee, Role: models.RoleTechnician, IsActive: false}
	assignments := []struct {
		name     string
		from     models.WorkOrderStatus
		actor    smActorCase
		target   *models.User
		expected models.WorkOrderStatus
		want     models.RejectReason
	}{
		{"terminal mengalahkan role dan teknisi", "completed", smWorkflowActors[4], nil, "open", "terminal_status"},
		{"basi mengalahkan role", "assigned", smWorkflowActors[3], nil, "open", "stale_status"},
		{"role mengalahkan teknisi tidak valid", "open", smWorkflowActors[2], nil, "open", "role_not_allowed"},
		{"teknisi nonaktif mengalahkan sama", "in_progress", smWorkflowActors[0], inactiveSame, "in_progress", "technician_invalid"},
		{"teknisi sama", "on_hold", smWorkflowActors[0], &models.User{ID: smOtherAssignee, Role: models.RoleTechnician, IsActive: true}, "on_hold", "same_technician"},
	}
	for _, c := range assignments {
		actor, wo := smWorkflowWorkOrder(c.from, c.actor)
		to := c.from
		if c.from == "open" {
			to = "assigned"
		}
		smAssert(t, c.name, models.CheckAssignment(actor, wo, c.target, c.expected), c.want, c.from, to)
	}

	retired := &models.Asset{ID: 7, Status: models.AssetRetired}
	down := &models.Asset{ID: 7, Status: models.AssetDown}
	assets := []struct {
		name     string
		from     models.WorkOrderStatus
		actor    smActorCase
		priority models.Priority
		asset    *models.Asset
		expected models.WorkOrderStatus
		held     bool
		want     models.RejectReason
	}{
		{"terminal mengalahkan role dan kelayakan", "cancelled", smWorkflowActors[4], "low", retired, "open", true, "terminal_status"},
		{"basi mengalahkan kelayakan", "on_hold", smWorkflowActors[0], "low", retired, "in_progress", true, "stale_status"},
		{"requester pemilik ditolak role", "in_progress", smWorkflowActors[4], "low", retired, "in_progress", true, "role_not_allowed"},
		{"teknisi lain ditolak relasi", "in_progress", smWorkflowActors[3], "low", retired, "in_progress", true, "not_assignee"},
		{"tidak layak mengalahkan held dan sama", "in_progress", smWorkflowActors[2], "high", down, "in_progress", true, "asset_not_eligible"},
		{"aset retired", "in_progress", smWorkflowActors[0], "urgent", retired, "in_progress", false, "asset_not_eligible"},
		{"held mengalahkan pilihan sama", "in_progress", smWorkflowActors[2], "urgent", down, "in_progress", true, "asset_held_by_other"},
		{"pilihan sama", "in_progress", smWorkflowActors[0], "urgent", down, "in_progress", false, "asset_status_unchanged"},
	}
	for _, c := range assets {
		actor, wo := smWorkflowWorkOrder(c.from, c.actor)
		wo.Type, wo.Priority, wo.AssetID = "corrective", c.priority, smPtr(int64(7))
		smAssert(t, c.name, models.CheckAssetStatus(actor, wo, c.asset, models.AssetDown, c.expected, c.held), c.want, c.from, c.from)
	}
}

func TestStateMachineEveryReasonHasMessage(t *testing.T) {
	reasons := []models.RejectReason{
		models.ReasonRoleNotAllowed, models.ReasonNotAssignee, models.ReasonNotRequester,
		models.ReasonInvalidTransition, models.ReasonTerminalStatus, models.ReasonStaleStatus,
		models.ReasonMissingResolutionNotes, models.ReasonTechnicianInvalid, models.ReasonSameTechnician,
		models.ReasonAssetNotEligible, models.ReasonAssetStatusUnchanged, models.ReasonAssetHeldByOther,
	}
	if len(reasons) != len(smMessages) {
		t.Fatalf("design lists %d reasons, test covers %d", len(smMessages), len(reasons))
	}
	for _, reason := range reasons {
		err := &models.TransitionError{Reason: reason}
		want, ok := smMessages[reason]
		if !ok {
			t.Fatalf("reason %q is not in the design", reason)
		}
		if err.Message() == "" || err.Message() != want {
			t.Errorf("%s: Message() = %q, want %q", reason, err.Message(), want)
		}
		if err.Forbidden() != smForbidden[reason] {
			t.Errorf("%s: Forbidden() = %v, want %v", reason, err.Forbidden(), smForbidden[reason])
		}
		if err.Error() != string(reason) {
			t.Errorf("%s: Error() = %q", reason, err.Error())
		}
	}
}
