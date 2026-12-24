package feature_test

import (
	"fmt"
	"testing"
	"time"

	"app/models"

	"go.laravel.com/date"
)

func ruleDate(t *testing.T, s string) date.Date {
	t.Helper()

	v, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestRecurrenceOccurrenceTable(t *testing.T) {
	cases := []struct {
		name string
		r    models.Recurrence
		want []string
	}{
		{"monthly 31 Jan non-leap", models.Recurrence{Start: date.Date{Year: 2025, Month: 1, Day: 31}, Frequency: models.FreqMonthly},
			[]string{"2025-01-31", "2025-02-28", "2025-03-31", "2025-04-30", "2025-05-31"}},
		{"monthly 31 Jan leap", models.Recurrence{Start: date.Date{Year: 2024, Month: 1, Day: 31}, Frequency: models.FreqMonthly},
			[]string{"2024-01-31", "2024-02-29", "2024-03-31", "2024-04-30"}},
		{"monthly across year", models.Recurrence{Start: date.Date{Year: 2025, Month: 11, Day: 30}, Frequency: models.FreqMonthly},
			[]string{"2025-11-30", "2025-12-30", "2026-01-30", "2026-02-28"}},
		{"yearly 29 Feb", models.Recurrence{Start: date.Date{Year: 2024, Month: 2, Day: 29}, Frequency: models.FreqYearly},
			[]string{"2024-02-29", "2025-02-28", "2026-02-28", "2027-02-28", "2028-02-29"}},
		{"custom 14 days", models.Recurrence{Start: date.Date{Year: 2025, Month: 12, Day: 25}, Frequency: models.FreqCustom, IntervalDays: 14},
			[]string{"2025-12-25", "2026-01-08", "2026-01-22", "2026-02-05"}},
		{"weekly", models.Recurrence{Start: date.Date{Year: 2026, Month: 2, Day: 23}, Frequency: models.FreqWeekly},
			[]string{"2026-02-23", "2026-03-02", "2026-03-09"}},
		{"daily", models.Recurrence{Start: date.Date{Year: 2024, Month: 2, Day: 28}, Frequency: models.FreqDaily},
			[]string{"2024-02-28", "2024-02-29", "2024-03-01"}},
		{"custom interval 0 acts as 1", models.Recurrence{Start: date.Date{Year: 2026, Month: 1, Day: 1}, Frequency: models.FreqCustom},
			[]string{"2026-01-01", "2026-01-02"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, want := range c.want {
				if got := c.r.Occurrence(k).String(); got != want {
					t.Errorf("Occurrence(%d) = %s, want %s", k, got, want)
				}
			}
		})
	}
}

func TestRecurrenceOnOrAfterTable(t *testing.T) {
	monthly := models.Recurrence{Start: ruleDate(t, "2025-01-31"), Frequency: models.FreqMonthly}
	custom := models.Recurrence{Start: ruleDate(t, "2026-01-01"), Frequency: models.FreqCustom, IntervalDays: 14}
	yearly := models.Recurrence{Start: ruleDate(t, "2024-02-29"), Frequency: models.FreqYearly}

	cases := []struct {
		name string
		r    models.Recurrence
		in   string
		want string
	}{
		{"exact", monthly, "2025-02-28", "2025-02-28"},
		{"day before", monthly, "2025-02-27", "2025-02-28"},
		{"day after", monthly, "2025-03-01", "2025-03-31"},
		{"before start", monthly, "2020-01-01", "2025-01-31"},
		{"on start", monthly, "2025-01-31", "2025-01-31"},
		{"decades later", monthly, "2060-06-15", "2060-06-30"},
		{"custom exact", custom, "2026-01-15", "2026-01-15"},
		{"custom day before", custom, "2026-01-14", "2026-01-15"},
		{"custom day after", custom, "2026-01-16", "2026-01-29"},
		{"yearly after non-leap", yearly, "2025-03-01", "2026-02-28"},
		{"yearly leap return", yearly, "2028-02-29", "2028-02-29"},
		{"yearly day after leap", yearly, "2028-03-01", "2029-02-28"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.r.OnOrAfter(ruleDate(t, c.in)).String(); got != c.want {
				t.Errorf("OnOrAfter(%s) = %s, want %s", c.in, got, c.want)
			}
		})
	}
}

func TestRecurrencePlanTable(t *testing.T) {
	monthly := models.Recurrence{Start: ruleDate(t, "2025-01-31"), Frequency: models.FreqMonthly}
	daily := models.Recurrence{Start: ruleDate(t, "2026-03-01"), Frequency: models.FreqDaily}

	cases := []struct {
		name          string
		r             models.Recurrence
		stored, today string
		want          models.Plan
	}{
		{"single occurrence", daily, "2026-03-10", "2026-03-10",
			models.Plan{ScheduledFor: ruleDate(t, "2026-03-10"), Next: ruleDate(t, "2026-03-11")}},
		{"stored equals today monthly", monthly, "2025-03-31", "2025-03-31",
			models.Plan{ScheduledFor: ruleDate(t, "2025-03-31"), Next: ruleDate(t, "2025-04-30")}},
		{"many missed", daily, "2026-03-01", "2026-03-10",
			models.Plan{ScheduledFor: ruleDate(t, "2026-03-10"), Next: ruleDate(t, "2026-03-11"), Skipped: 9}},
		{"today between occurrences", monthly, "2025-01-31", "2025-03-15",
			models.Plan{ScheduledFor: ruleDate(t, "2025-02-28"), Next: ruleDate(t, "2025-03-31"), Skipped: 1}},
		{"month end boundary", monthly, "2025-02-28", "2025-03-30",
			models.Plan{ScheduledFor: ruleDate(t, "2025-02-28"), Next: ruleDate(t, "2025-03-31")}},
		{"day before month end occurrence", monthly, "2025-01-31", "2025-04-29",
			models.Plan{ScheduledFor: ruleDate(t, "2025-03-31"), Next: ruleDate(t, "2025-04-30"), Skipped: 2}},
		{"stored after today", monthly, "2025-03-31", "2025-03-01",
			models.Plan{Next: ruleDate(t, "2025-03-31")}},
		{"stored not an occurrence", daily, "2026-02-01", "2026-03-02",
			models.Plan{ScheduledFor: ruleDate(t, "2026-03-02"), Next: ruleDate(t, "2026-03-03"), Skipped: 1}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.r.Plan(ruleDate(t, c.stored), ruleDate(t, c.today)); got != c.want {
				t.Errorf("Plan(%s, %s) = %+v, want %+v", c.stored, c.today, got, c.want)
			}
		})
	}
}

// Property 1: Kemunculan jadwal benar dan tanpa drift.
// Validates: Requirements 2.1–2.5, 2.7.
func TestRecurrenceOccurrenceProperty(t *testing.T) {
	freqs := models.Frequencies
	base := date.Date{Year: 2020, Month: 1, Day: 1}

	for stream := uint64(1); stream <= 300; stream++ {
		rng := newRand(stream)
		r := models.Recurrence{
			Start:     base.AddDays(rng.IntN(3000)),
			Frequency: freqs[rng.IntN(len(freqs))],
		}
		if r.Frequency == models.FreqCustom {
			r.IntervalDays = 1 + rng.IntN(90)
		}

		fail := func(format string, args ...any) {
			t.Helper()
			t.Errorf("seed 20260101/stream %d, %+v: %s", stream, r, fmt.Sprintf(format, args...))
		}

		// Brute-force list of occurrences covering the test window.
		var occ []date.Date
		limit := r.Start.AddDays(366 * 12)
		for k := 0; ; k++ {
			o := r.Occurrence(k)
			if k > 0 && !o.After(occ[k-1]) {
				fail("Occurrence(%d)=%s not after %s", k, o, occ[k-1])
				break
			}
			occ = append(occ, o)
			if o.After(limit) {
				break
			}
		}

		// No drift: day of month is min(Start.Day, last day of target month).
		if r.Frequency == models.FreqMonthly || r.Frequency == models.FreqYearly {
			for k, o := range occ {
				months := k
				if r.Frequency == models.FreqYearly {
					months = 12 * k
				}
				idx := r.Start.Year*12 + int(r.Start.Month) - 1 + months
				y, m := idx/12, idx%12+1
				days := time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
				want := date.Date{Year: y, Month: time.Month(m), Day: min(r.Start.Day, days)}
				if o != want {
					fail("Occurrence(%d)=%s want %s", k, o, want)
					break
				}
			}
		}

		isOcc := func(x date.Date) bool {
			for _, o := range occ {
				if o == x {
					return true
				}
			}

			return false
		}

		for range 20 {
			probe := r.Start.AddDays(rng.IntN(366*10) - 100)

			got := r.OnOrAfter(probe)
			if got.Before(probe) || !isOcc(got) {
				fail("OnOrAfter(%s)=%s", probe, got)
				continue
			}
			for _, o := range occ {
				if !o.Before(probe) {
					if o != got {
						fail("OnOrAfter(%s)=%s, brute force %s", probe, got, o)
					}

					break
				}
			}

			// Plan with a random stored occurrence <= today.
			si := rng.IntN(len(occ) / 2)
			stored := occ[si]
			today := stored.AddDays(rng.IntN(366 * 5))
			p := r.Plan(stored, today)

			if p.ScheduledFor.After(today) || !today.Before(p.Next) {
				fail("Plan(%s,%s)=%+v violates ScheduledFor<=today<Next", stored, today, p)
				continue
			}
			if !isOcc(p.ScheduledFor) || !isOcc(p.Next) {
				fail("Plan(%s,%s)=%+v not occurrences", stored, today, p)
				continue
			}

			wantSkipped, wantSched := 0, stored
			for _, o := range occ[si:] {
				if o.After(today) {
					break
				}
				wantSched = o
			}
			for _, o := range occ[si:] {
				if !o.Before(wantSched) {
					break
				}
				wantSkipped++
			}
			if p.Skipped != wantSkipped || p.ScheduledFor != wantSched || p.Skipped < 0 {
				fail("Plan(%s,%s)=%+v, brute force skipped=%d scheduled=%s", stored, today, p, wantSkipped, wantSched)
			}
		}
	}
}
