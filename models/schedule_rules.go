package models

import "go.laravel.com/date"

// Recurrence describes when a maintenance schedule falls due. IntervalDays is
// only used by FreqCustom; a value below 1 is treated as 1 so searches always
// terminate.
type Recurrence struct {
	Start        date.Date
	Frequency    Frequency
	IntervalDays int
}

// Plan is the outcome of catching a schedule up to today.
type Plan struct {
	ScheduledFor date.Date // last occurrence <= today: due date of the work order
	Next         date.Date // first occurrence > today
	Skipped      int       // occurrences in [stored, ScheduledFor) that get no work order
}

// stepDays returns the day step of day-based frequencies, or 0 for calendar
// based ones (monthly and yearly).
func (r Recurrence) stepDays() int {
	switch r.Frequency {
	case FreqDaily:
		return 1
	case FreqWeekly:
		return 7
	case FreqCustom:
		return max(r.IntervalDays, 1)
	}

	return 0
}

// Occurrence returns the k-th due date (k >= 0), always counted from Start.
// Month and year steps clamp to the last day of the target month without
// chaining, so 31 Jan becomes 28/29 Feb and then 31 Mar, not 28 Mar.
// date.Date.AddMonths clamps this way (verified in tests); an unknown
// frequency is treated as monthly.
func (r Recurrence) Occurrence(k int) date.Date {
	k = max(k, 0)

	if step := r.stepDays(); step > 0 {
		return r.Start.AddDays(k * step)
	}

	if r.Frequency == FreqYearly {
		return r.Start.AddYears(k)
	}

	return r.Start.AddMonths(k)
}

// index returns the smallest k >= 0 whose occurrence is on or after d.
func (r Recurrence) index(d date.Date) int {
	days := r.Start.DaysUntil(d)
	if days <= 0 {
		return 0
	}

	if step := r.stepDays(); step > 0 {
		return (days + step - 1) / step
	}

	months := (d.Year-r.Start.Year)*12 + int(d.Month) - int(r.Start.Month)
	unit := 1
	if r.Frequency == FreqYearly {
		unit = 12
	}

	// Occurrence k lies in month Start+k*unit, so any k below months/unit
	// ends before d's month. Start there and advance at most a couple of times.
	k := max(months/unit, 0)
	for r.Occurrence(k).Before(d) {
		k++
	}

	return k
}

// OnOrAfter returns the first occurrence on or after d. For d before Start it
// returns Start.
func (r Recurrence) OnOrAfter(d date.Date) date.Date {
	return r.Occurrence(r.index(d))
}

// Plan catches a schedule up to today. It expects stored to be an occurrence
// with stored <= today. If stored is not an occurrence, the first occurrence
// on or after it is used. If that is after today, nothing is due: ScheduledFor
// is the zero Date, Next is that occurrence, and Skipped is 0.
func (r Recurrence) Plan(stored, today date.Date) Plan {
	from := r.index(stored)
	next := r.index(today.AddDays(1))

	if next-1 < from {
		return Plan{Next: r.Occurrence(from)}
	}

	return Plan{
		ScheduledFor: r.Occurrence(next - 1),
		Next:         r.Occurrence(next),
		Skipped:      next - 1 - from,
	}
}
