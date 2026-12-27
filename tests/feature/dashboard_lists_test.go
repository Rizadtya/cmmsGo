package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

type dashListView struct {
	Items []struct {
		ID int64 `json:"id"`
	} `json:"items"`
	Total int `json:"total"`
}

var dashListProps = []string{"attention", "my_work", "recent_reports"}

// list loads the dashboard as u and returns the ids of the given list in order.
// The other two lists must not be sent to this user at all.
func (w *dashWorld) list(u models.User, prop string) ([]int64, int) {
	w.t.Helper()
	res := inertiaVisit(w.client, &u, "/dashboard").AssertDeferred(prop).LoadDeferredProps()
	for _, other := range dashListProps {
		if other != prop {
			res.AssertPropMissing(other)
		}
	}
	view := res.Prop[dashListView](prop)
	ids := []int64{}
	for _, item := range view.Items {
		ids = append(ids, item.ID)
	}
	return ids, view.Total
}

func (w *dashWorld) wantList(u models.User, prop string, total int, want ...models.WorkOrder) {
	w.t.Helper()
	ids := []int64{}
	for _, wo := range want {
		ids = append(ids, wo.ID)
	}
	got, gotTotal := w.list(u, prop)
	if !slices.Equal(got, ids) || gotTotal != total {
		w.t.Fatalf("%s for %s = %v (total %d), want %v (total %d)", prop, u.Role, got, gotTotal, ids, total)
	}
}

func withPriority(p models.Priority) func(*factory.Faker, *models.WorkOrder) {
	return func(_ *factory.Faker, w *models.WorkOrder) { w.Priority = p }
}

func TestDashboardAttentionListsOverdueAndUrgentActiveOrders(t *testing.T) {
	w := newDashWorld(t)
	yesterday := dueOn(w.today.AddDays(-1))

	urgentOnTime := w.wo(models.StatusOpen, factories.Urgent)
	overdueLow := w.wo(models.StatusAssigned, yesterday, withPriority(models.PriorityLow))
	overdueHigh := w.wo(models.StatusInProgress, yesterday, withPriority(models.PriorityHigh))
	// Neither overdue nor urgent, or already finished.
	w.wo(models.StatusOpen, dueOn(w.today), withPriority(models.PriorityHigh))
	w.wo(models.StatusOpen)
	w.wo(models.StatusCompleted, factories.Urgent, yesterday, finishedAt(w.now.Add(-time.Hour), time.Hour))
	w.wo(models.StatusCancelled, factories.Urgent, yesterday)

	w.wantList(w.admin, "attention", 3, urgentOnTime, overdueHigh, overdueLow)
}

func TestDashboardAttentionIsCappedButCountsEverything(t *testing.T) {
	w := newDashWorld(t)
	var made []models.WorkOrder
	for range 7 {
		made = append(made, w.wo(models.StatusOpen, factories.Urgent))
	}

	w.wantList(w.admin, "attention", 7, made[:5]...)
}

func TestDashboardMyWorkShowsOnlyOwnActiveOrdersByUrgency(t *testing.T) {
	w := newDashWorld(t)
	yesterday := dueOn(w.today.AddDays(-1))
	mine := factories.AssignedTo(w.tech)

	medium := w.wo(models.StatusAssigned, mine)
	urgent := w.wo(models.StatusInProgress, mine, factories.Urgent)
	overdue := w.wo(models.StatusAssigned, mine, yesterday, withPriority(models.PriorityLow))
	onHold := w.wo(models.StatusOnHold, mine, factories.Urgent, yesterday)
	w.wo(models.StatusCompleted, mine, finishedAt(w.now.Add(-time.Hour), time.Hour))
	w.wo(models.StatusCancelled, mine)
	// Someone else's urgent and overdue work, and unassigned work.
	theirs := w.wo(models.StatusAssigned, factories.AssignedTo(w.otherTech), factories.Urgent, yesterday)
	w.wo(models.StatusOpen, factories.Urgent, yesterday)

	w.wantList(w.tech, "my_work", 4, urgent, overdue, medium, onHold)
	w.wantList(w.otherTech, "my_work", 1, theirs)
}

func TestDashboardRecentReportsShowOnlyOwnReports(t *testing.T) {
	w := newDashWorld(t)
	var mine []models.WorkOrder
	for i := range 6 {
		wo := w.wo(models.StatusOpen, ownedBy(w.requester))
		w.backdate(wo, w.now.Add(time.Duration(i-10)*time.Hour))
		mine = append(mine, wo)
	}
	done := w.wo(models.StatusCompleted, ownedBy(w.requester), finishedAt(w.now.Add(-time.Hour), time.Hour))
	w.backdate(done, w.now)
	// Newer than everything above, but reported by someone else.
	theirs := w.wo(models.StatusOpen, ownedBy(w.otherReq), factories.Urgent)
	w.backdate(theirs, w.now.Add(time.Minute))

	w.wantList(w.requester, "recent_reports", 7, done, mine[5], mine[4], mine[3], mine[2])
	w.wantList(w.otherReq, "recent_reports", 1, theirs)
}

func TestDashboardListsAreEmptyWithoutWorkOrders(t *testing.T) {
	w := newDashWorld(t)

	w.wantList(w.admin, "attention", 0)
	w.wantList(w.tech, "my_work", 0)
	w.wantList(w.requester, "recent_reports", 0)
}
