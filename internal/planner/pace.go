package planner

import (
	"errors"
	"math/bits"
	"time"
)

// Weekdays is a set of days of the week. Bit n is set when time.Weekday(n)
// is in the set, so Sunday is bit 0.
type Weekdays uint8

// Common sets of days.
const (
	Workdays Weekdays = 0b0111110 // Monday to Friday
	EveryDay Weekdays = 0b1111111
)

// WeekdaysOf returns the set holding the given days.
func WeekdaysOf(days ...time.Weekday) Weekdays {
	var w Weekdays
	for _, d := range days {
		w |= 1 << (uint(d) % 7)
	}
	return w
}

// Has reports whether d is in the set.
func (w Weekdays) Has(d time.Weekday) bool {
	return w&(1<<(uint(d)%7)) != 0
}

// Count returns how many days are in the set.
func (w Weekdays) Count() int {
	return bits.OnesCount8(uint8(w & EveryDay))
}

// List returns the days in the set, Monday first, the way a week is
// usually shown.
func (w Weekdays) List() []time.Weekday {
	var days []time.Weekday
	for i := range 7 {
		if d := time.Weekday((i + 1) % 7); w.Has(d) {
			days = append(days, d)
		}
	}
	return days
}

// Pace is how much time a person sets aside: so long a day, on these days
// of the week.
type Pace struct {
	PerDay time.Duration
	Days   Weekdays
}

// DefaultPace is an hour and a half on every working day.
var DefaultPace = Pace{PerDay: 90 * time.Minute, Days: Workdays}

// The bounds of a pace someone can keep.
const (
	MinPerDay = 15 * time.Minute
	MaxPerDay = 12 * time.Hour
)

// ErrPace reports a pace no plan can be made with.
var ErrPace = errors.New("planner: a pace needs at least one day a week and between 15 minutes and 12 hours a day")

// Validate reports whether a plan can be made with the pace.
func (p Pace) Validate() error {
	// A set with a bit above Saturday's names a day no week has.
	if p.Days == 0 || p.Days > EveryDay || p.PerDay < MinPerDay || p.PerDay > MaxPerDay {
		return ErrPace
	}
	return nil
}

// PerWeek returns the study time in a full week.
func (p Pace) PerWeek() time.Duration {
	return p.PerDay * time.Duration(p.Days.Count())
}

// next returns the first study day on or after d.
func (p Pace) next(d Day) Day {
	for !p.Days.Has(d.Weekday()) {
		d++
	}
	return d
}
