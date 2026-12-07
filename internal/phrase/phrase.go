// Package phrase writes quantities the way people say them: 1h 30m,
// 7 Dec 2026, 3 steps. The history of a goal, the advice on a step and the
// pages of the service all use the same words for them.
package phrase

import (
	"fmt"
	"strings"
	"time"

	"github.com/williangf/skillpath/internal/planner"
)

// Hours writes a study time: 51h, 1h 30m, 45m. Seconds are rounded away.
func Hours(d time.Duration) string {
	d = d.Round(time.Minute)
	h, m := int(d/time.Hour), int(d%time.Hour/time.Minute)
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

// Date writes a day the way it is read aloud: 7 Dec 2026.
func Date(d planner.Day) string {
	if d.IsZero() {
		return "no date"
	}
	return d.Time().Format("2 Jan 2006")
}

// Days names a set of weekdays: weekdays, every day, or Mon, Wed and Fri.
func Days(w planner.Weekdays) string {
	switch w {
	case planner.Workdays:
		return "weekdays"
	case planner.EveryDay:
		return "every day"
	}
	var names []string
	for _, d := range w.List() {
		names = append(names, d.String()[:3])
	}
	return List(names)
}

// Count writes a number with its noun: 1 step, 3 steps.
func Count(n int, noun string) string {
	if n == 1 || n == -1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// List joins words the way a sentence does: a, b and c.
func List(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}
