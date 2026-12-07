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

// Calendar is the study time a person has ahead of them: a pace, counted
// from a day on.
type Calendar struct {
	Pace  Pace
	Start Day // the first day a plan may use, usually today

	// Used is the study time already spent on Start. A plan cannot count
	// on it a second time: someone who has done today's share starts the
	// rest tomorrow.
	Used time.Duration
}

// used returns the study time already spent on the start day, as far as it
// counts against that day's share. The start day has to be a study day.
func (c Calendar) used() time.Duration {
	return min(max(c.Used, 0), c.Pace.PerDay)
}

// Schedule lays steps out on the calendar. It takes the study time still
// left for each step, in path order, and fills the study days from the
// start on, one step after the other. A step that ends in the middle of a
// day leaves the rest of that day to the next step.
//
// The only thing the result knows about the past is Used. Calling Schedule
// again on a later day, with the same time left, moves every date: that is
// how a skipped day shows up in a plan.
func (c Calendar) Schedule(left []time.Duration) (Timeline, error) {
	pace := c.Pace
	if err := pace.Validate(); err != nil {
		return Timeline{}, err
	}

	t := Timeline{Slots: make([]Slot, len(left))}
	day := pace.next(c.Start)
	room := pace.PerDay // study time still free on day
	if day == c.Start {
		room -= c.used()
	}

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

// Fit measures a timeline against a deadline: how much study time the
// calendar gives up to the deadline, that day included, and whether what is
// left of the path fits into it.
func (c Calendar) Fit(t Timeline, deadline Day) Budget {
	b := Budget{Deadline: deadline, Needed: t.Left}

	days := studyDays(c.Pace.Days, c.Start, deadline)
	counted := days > 0 && c.Pace.Days.Has(c.Start.Weekday()) // the start day is one of them
	b.Available = c.Pace.PerDay * time.Duration(days)
	if counted {
		b.Available -= c.used()
	}

	if b.Needed <= b.Available {
		if !t.Finish.IsZero() {
			b.SpareDays = deadline.Sub(t.Finish)
		} else {
			b.SpareDays = max(deadline.Sub(c.Start), 0)
		}
		return b
	}

	b.Short = b.Needed - b.Available
	if days > 0 {
		var done time.Duration
		if counted {
			done = max(c.Used, 0)
		}
		const quarter = 15 * time.Minute
		b.Required = ceilDiv(required(b.Needed, done, days), quarter) * quarter
	}
	return b
}

// required returns the least study time a day that fits need into days
// study days, when done has already been studied on the first of them.
func required(need, done time.Duration, days int) time.Duration {
	// With a share no larger than what is done, the first day has nothing
	// more to give and the days after it carry everything.
	if days > 1 {
		if share := ceilDiv(need, time.Duration(days-1)); share <= done {
			return share
		}
	}
	// With a larger share the first day gives what is left of it.
	return ceilDiv(need+done, time.Duration(days))
}

// ceilDiv divides two positive durations and rounds the result up.
func ceilDiv(a, b time.Duration) time.Duration {
	return (a + b - 1) / b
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
