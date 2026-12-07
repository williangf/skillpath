package planner

import (
	"time"
)

// Slot is the stretch of the calendar a step falls on.
type Slot struct {
	Start, End Day           // first and last day with time for the step
	Left       time.Duration // the study time placed between them
}

// Timeline is a path laid out on the calendar at a given pace.
type Timeline struct {
	Slots  []Slot        // one for each step, in the order of the path
	Left   time.Duration // the study time of all slots together
	Finish Day           // the day the last step ends; no date when nothing is left
}

// Schedule lays steps out on the calendar. It takes the study time still
// left for each step, in path order, and fills the study days from start
// on, one step after the other. A step that ends in the middle of a day
// leaves the rest of that day to the next step.
//
// Nothing in the result depends on the past: calling Schedule again on a
// later day, with the same time left, moves every date. That is how a
// skipped day shows up in a plan.
func Schedule(left []time.Duration, pace Pace, start Day) (Timeline, error) {
	if err := pace.Validate(); err != nil {
		return Timeline{}, err
	}

	t := Timeline{Slots: make([]Slot, len(left))}
	day := pace.next(start)
	room := pace.PerDay // study time still free on day

	for i, need := range left {
		need = max(need, 0)
		if need > 0 && room == 0 {
			day, room = pace.next(day+1), pace.PerDay
		}
		slot := Slot{Start: day, End: day, Left: need}
		for need > room {
			need -= room
			day, room = pace.next(day+1), pace.PerDay
		}
		room -= need
		slot.End = day

		t.Slots[i] = slot
		t.Left += slot.Left
		if slot.Left > 0 {
			t.Finish = slot.End
		}
	}
	return t, nil
}

// Budget compares a timeline with a deadline.
type Budget struct {
	Deadline  Day
	Available time.Duration // study time from the start to the deadline, at the pace
	Needed    time.Duration // study time the path still takes
	Short     time.Duration // the part of Needed that does not fit; zero when on track
	SpareDays int           // calendar days between the finish and the deadline, when on track

	// Required is the time per study day that would make the path fit by
	// the deadline. It is zero when the path already fits, or when no
	// study day is left before the deadline.
	Required time.Duration
}

// OnTrack reports whether the path fits before the deadline.
func (b Budget) OnTrack() bool { return b.Short == 0 }

// Late reports whether a slot ends after the deadline.
func (b Budget) Late(s Slot) bool {
	return s.Left > 0 && s.End > b.Deadline
}

// Fit measures a timeline against a deadline: how much study time the pace
// gives between start and the deadline, both included, and whether what is
// left of the path fits into it.
func Fit(t Timeline, pace Pace, start, deadline Day) Budget {
	b := Budget{Deadline: deadline, Needed: t.Left}

	days := studyDays(pace.Days, start, deadline)
	b.Available = pace.PerDay * time.Duration(days)

	if b.Needed <= b.Available {
		if !t.Finish.IsZero() {
			b.SpareDays = deadline.Sub(t.Finish)
		} else {
			b.SpareDays = max(deadline.Sub(start), 0)
		}
		return b
	}

	b.Short = b.Needed - b.Available
	if days > 0 {
		perDay := b.Needed / time.Duration(days)
		const step = 15 * time.Minute
		b.Required = (perDay + step - 1) / step * step // rounded up
	}
	return b
}

// studyDays counts the days of the set between two dates, both included.
func studyDays(set Weekdays, from, to Day) int {
	if to < from {
		return 0
	}
	total := to.Sub(from) + 1
	n := total / 7 * set.Count()
	for d := from.AddDays(total / 7 * 7); d <= to; d++ {
		if set.Has(d.Weekday()) {
			n++
		}
	}
	return n
}
