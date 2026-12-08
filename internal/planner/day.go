package planner

import (
	"fmt"
	"time"
)

// Day is a calendar date, counted in days since 1 January 1970. A plan is
// made of days, not instants: a study session belongs to a date whatever
// the hour or the time zone, and counting days between two dates must not
// depend on daylight saving time.
//
// The zero Day means "no date".
type Day int

const dayLayout = time.DateOnly

// Date returns the Day for a year, month and day of the month.
func Date(year int, month time.Month, day int) Day {
	return Day(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / secondsPerDay)
}

// DayOf returns the calendar date t falls on in t's own location.
func DayOf(t time.Time) Day {
	return Date(t.Date())
}

// ParseDay reads a date written as 2006-01-02. It refuses the one date a
// Day cannot tell from no date at all, 1 January 1970: read as a Day, a
// deadline on it would be no deadline, and nobody would be told.
func ParseDay(s string) (Day, error) {
	t, err := time.Parse(dayLayout, s)
	if err != nil {
		return 0, fmt.Errorf("planner: %q is not a date like 2006-01-02", s)
	}
	d := DayOf(t)
	if d.IsZero() {
		return 0, fmt.Errorf("planner: %s is the day that dates are counted from, and cannot be used as one", s)
	}
	return d, nil
}

const secondsPerDay = 24 * 60 * 60

// IsZero reports whether d is the zero Day, which stands for no date.
func (d Day) IsZero() bool { return d == 0 }

// Time returns midnight UTC at the start of d.
func (d Day) Time() time.Time {
	return time.Unix(int64(d)*secondsPerDay, 0).UTC()
}

// Weekday returns the day of the week d falls on.
func (d Day) Weekday() time.Weekday { return d.Time().Weekday() }

// AddDays returns the day n days after d, or before it when n is negative.
func (d Day) AddDays(n int) Day { return d + Day(n) }

// Sub returns the number of days from other to d.
func (d Day) Sub(other Day) int { return int(d - other) }

// String returns the date as 2006-01-02, or an empty string for no date.
func (d Day) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Time().Format(dayLayout)
}

// MarshalText implements [encoding.TextMarshaler]. No date is written as
// an empty string.
func (d Day) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler].
func (d *Day) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*d = 0
		return nil
	}
	parsed, err := ParseDay(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
