package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

// filterPropTokens mix plain text with the characters that are special in LIKE
// patterns and SQL string literals.
var filterPropTokens = []string{
	"pump", "Pump", "PUMP", "motor", "xy", "a%b", "a_b", `a\b`, "it's", `say"x"`, "%", "_", `\`, "'", `"`, "-", "7",
}

var filterPropSpecial = []string{"%", "_", `\`, "'", `"`}

type filterPropRow struct {
	ID        int64  `json:"id"`
	AssetCode string `json:"asset_code"`
}

type filterPropFilter struct {
	q, status, category, criticality string
	locationID                       int64
}

func filterPropText(r interface{ IntN(int) int }, maxTokens int) string {
	n := 1 + r.IntN(maxTokens)
	var b strings.Builder
	for range n {
		b.WriteString(filterPropTokens[r.IntN(len(filterPropTokens))])
	}
	return b.String()
}

func filterPropOptional(r interface{ IntN(int) int }) *string {
	if r.IntN(4) == 0 {
		return nil
	}
	s := filterPropText(r, 3)
	return &s
}

// filterPropSetup seeds a random location tree and random assets, and returns
// the admin client with the stored assets and locations.
func filterPropSetup(t *testing.T, stream uint64) (*laraveltest.Client, []models.Asset, []models.Location) {
	t.Helper()
	client, _ := usersAdminClient(t)
	r := newRand(stream)

	var leaves []int64
	for b := range 3 {
		building := locMake(client, models.LocationBuilding, 0, fmt.Sprintf("FB%d", b))
		leaves = append(leaves, building.ID)
		for f := range 1 + r.IntN(2) {
			floor := locMake(client, models.LocationFloor, building.ID, fmt.Sprintf("FB%dF%d", b, f))
			leaves = append(leaves, floor.ID)
			for a := range r.IntN(3) {
				area := locMake(client, models.LocationArea, floor.ID, fmt.Sprintf("FB%dF%dA%d", b, f, a))
				leaves = append(leaves, area.ID)
			}
		}
	}

	statuses := []models.AssetStatus{models.AssetOperational, models.AssetMaintenance, models.AssetDown, models.AssetRetired}
	crits := []models.Criticality{models.CriticalityLow, models.CriticalityMedium, models.CriticalityHigh, models.CriticalityCritical}

	order := r.Perm(70)
	for _, n := range order {
		loc := leaves[r.IntN(len(leaves))]
		astMake(client, func(a *models.Asset) {
			a.AssetCode = fmt.Sprintf("FA-%03d", n)
			a.Name = filterPropText(r, 3)
			a.Category = models.AssetCategories[r.IntN(len(models.AssetCategories))]
			a.Status = statuses[r.IntN(len(statuses))]
			a.Criticality = crits[r.IntN(len(crits))]
			a.LocationID = loc
			a.Brand = filterPropOptional(r)
			a.Model = filterPropOptional(r)
			a.SerialNumber = filterPropOptional(r)
		})
	}

	assets, err := model.Query[models.Asset]().OrderBy("asset_code").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	locations, err := model.Query[models.Location]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client, assets, locations
}

func filterPropDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// filterPropWant computes the expected asset codes in memory.
func filterPropWant(assets []models.Asset, locations []models.Location, f filterPropFilter) []string {
	var locIDs []int64
	if f.locationID != 0 {
		locIDs = models.WithDescendants(locations, f.locationID)
	}
	needle := strings.ToLower(f.q)
	var want []string
	for _, a := range assets {
		if f.status != "" && string(a.Status) != f.status {
			continue
		}
		if f.category != "" && a.Category != f.category {
			continue
		}
		if f.criticality != "" && string(a.Criticality) != f.criticality {
			continue
		}
		if f.locationID != 0 && !slices.Contains(locIDs, a.LocationID) {
			continue
		}
		if needle != "" {
			hit := false
			for _, v := range []string{
				a.AssetCode, a.Name, filterPropDeref(a.SerialNumber), filterPropDeref(a.Brand), filterPropDeref(a.Model),
			} {
				if strings.Contains(strings.ToLower(v), needle) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		want = append(want, a.AssetCode)
	}
	slices.Sort(want)
	return want
}

// filterPropFetch collects every page of the list for the given filter.
func filterPropFetch(t *testing.T, client *laraveltest.Client, f filterPropFilter) (codes []string, total int) {
	t.Helper()
	values := url.Values{}
	for k, v := range map[string]string{"q": f.q, "status": f.status, "category": f.category, "criticality": f.criticality} {
		if v != "" {
			values.Set(k, v)
		}
	}
	if f.locationID != 0 {
		values.Set("location_id", strconv.FormatInt(f.locationID, 10))
	}

	last := 1
	for page := 1; page <= last; page++ {
		values.Set("page", strconv.Itoa(page))
		res := client.Get("/assets?" + values.Encode()).AssertOK()
		total = res.Prop[int]("assets.total")
		last = max(res.Prop[int]("assets.last_page"), 1)
		if got := res.Prop[int]("assets.current_page"); got != page {
			t.Fatalf("filter %+v: asked page %d, got %d", f, page, got)
		}
		for _, row := range res.Prop[[]filterPropRow]("assets.data") {
			codes = append(codes, row.AssetCode)
		}
	}
	return codes, total
}

func filterPropCheck(t *testing.T, client *laraveltest.Client, assets []models.Asset, locations []models.Location, f filterPropFilter) {
	t.Helper()
	got, total := filterPropFetch(t, client, f)
	want := filterPropWant(assets, locations, f)

	seen := map[string]bool{}
	for _, c := range got {
		if seen[c] {
			t.Fatalf("filter %+v: duplicate %s across pages", f, c)
		}
		seen[c] = true
	}
	if !slices.IsSorted(got) {
		t.Fatalf("filter %+v: not sorted by asset_code: %v", f, got)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("filter %+v:\n got  %v\n want %v", f, got, want)
	}
	if total != len(want) {
		t.Fatalf("filter %+v: total %d, want %d", f, total, len(want))
	}
}

// **Property 9: Kebenaran filter**
//
// **Validates: Requirements 13.1, 13.2, 13.4, 13.5, 13.6, 13.7**
func TestAssetListFilterMatchesInMemoryReference(t *testing.T) {
	client, assets, locations := filterPropSetup(t, 91)
	r := newRand(92)

	statuses := []string{"operational", "maintenance", "down", "retired"}
	crits := []string{"low", "medium", "high", "critical"}

	for i := range 60 {
		var f filterPropFilter
		if r.IntN(2) == 0 {
			// A substring of a real value, so the search usually has hits.
			a := assets[r.IntN(len(assets))]
			src := []string{a.AssetCode, a.Name, filterPropDeref(a.Brand), filterPropDeref(a.Model), filterPropDeref(a.SerialNumber)}[r.IntN(5)]
			if len(src) > 0 {
				start := r.IntN(len(src))
				end := start + 1 + r.IntN(min(4, len(src)-start))
				f.q = src[start:end]
				if strings.TrimSpace(f.q) != f.q {
					f.q = ""
				}
				if r.IntN(2) == 0 {
					f.q = strings.ToUpper(f.q)
				}
			}
		}
		if r.IntN(2) == 0 {
			f.status = statuses[r.IntN(len(statuses))]
		}
		if r.IntN(2) == 0 {
			f.category = models.AssetCategories[r.IntN(len(models.AssetCategories))]
		}
		if r.IntN(2) == 0 {
			f.criticality = crits[r.IntN(len(crits))]
		}
		if r.IntN(2) == 0 {
			f.locationID = locations[r.IntN(len(locations))].ID
		}
		if i == 0 {
			f = filterPropFilter{}
		}
		filterPropCheck(t, client, assets, locations, f)
	}
}

// **Property 10: Pencarian aman**
//
// **Validates: Requirements 13.3**
func TestAssetListSearchTreatsSpecialCharactersAsPlainText(t *testing.T) {
	client, assets, locations := filterPropSetup(t, 93)
	r := newRand(94)

	for _, c := range filterPropSpecial {
		filterPropCheck(t, client, assets, locations, filterPropFilter{q: c})
	}
	for range 50 {
		n := 1 + r.IntN(4)
		var b strings.Builder
		for range n {
			b.WriteString(filterPropSpecial[r.IntN(len(filterPropSpecial))])
		}
		q := b.String()
		if r.IntN(3) == 0 {
			q = "a" + q
		}
		filterPropCheck(t, client, assets, locations, filterPropFilter{q: q})
	}
}
