package phrase_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

func TestHours(t *testing.T) {
	t.Parallel()

	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0m"},
		{45 * time.Minute, "45m"},
		{time.Hour, "1h"},
		{51 * time.Hour, "51h"},
		{90 * time.Minute, "1h 30m"},
		{264*time.Hour + 30*time.Minute, "264h 30m"},
		{59*time.Minute + 40*time.Second, "1h"},     // rounded up to the minute
		{89*time.Minute + 20*time.Second, "1h 29m"}, // and down
	}
	for _, tt := range tests {
		if got := phrase.Hours(tt.d); got != tt.want {
			t.Errorf("Hours(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestDate(t *testing.T) {
	t.Parallel()

	if got, want := phrase.Date(planner.Date(2026, time.December, 7)), "7 Dec 2026"; got != want {
		t.Errorf("Date() = %q, want %q", got, want)
	}
	if got, want := phrase.Date(0), "no date"; got != want {
		t.Errorf("Date(0) = %q, want %q", got, want)
	}
}

func TestSpan(t *testing.T) {
	t.Parallel()

	day := planner.Date
	tests := []struct {
		name     string
		from, to planner.Day
		want     string
	}{
		{"one day", day(2026, time.December, 8), day(2026, time.December, 8), "8 Dec 2026"},
		{"days of one month", day(2026, time.December, 8), day(2026, time.December, 19), "8 to 19 Dec 2026"},
		{"two months of one year", day(2026, time.November, 30), day(2026, time.December, 19), "30 Nov to 19 Dec 2026"},
		{"two years", day(2026, time.December, 28), day(2027, time.January, 9), "28 Dec 2026 to 9 Jan 2027"},
		{"the same month of two years", day(2026, time.December, 28), day(2027, time.December, 9), "28 Dec 2026 to 9 Dec 2027"},
		{"no start", 0, day(2026, time.December, 8), ""},
		{"no end", day(2026, time.December, 8), 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := phrase.Span(tt.from, tt.to); got != tt.want {
				t.Errorf("Span(%s, %s) = %q, want %q", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestDays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		days planner.Weekdays
		want string
	}{
		{"the working week", planner.Workdays, "weekdays"},
		{"all seven", planner.EveryDay, "every day"},
		{"one day", planner.WeekdaysOf(time.Saturday), "Sat"},
		{"two days", planner.WeekdaysOf(time.Monday, time.Friday), "Mon and Fri"},
		{"Sunday comes last", planner.WeekdaysOf(time.Sunday, time.Monday, time.Wednesday), "Mon, Wed and Sun"},
		{"no day", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := phrase.Days(tt.days); got != tt.want {
				t.Errorf("Days(%07b) = %q, want %q", tt.days, got, tt.want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		n    int
		want string
	}{
		{0, "0 steps"},
		{1, "1 step"},
		{2, "2 steps"},
		{-1, "-1 step"},
		{-3, "-3 steps"},
	}
	for _, tt := range tests {
		if got := phrase.Count(tt.n, "step"); got != tt.want {
			t.Errorf("Count(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		words []string
		want  string
	}{
		{nil, ""},
		{[]string{"Go"}, "Go"},
		{[]string{"Go", "SQL"}, "Go and SQL"},
		{[]string{"Go", "SQL", "Docker"}, "Go, SQL and Docker"},
	}
	for _, tt := range tests {
		if got := phrase.List(tt.words); got != tt.want {
			t.Errorf("List(%q) = %q, want %q", tt.words, got, tt.want)
		}
	}
}

func ExampleHours() {
	fmt.Println(phrase.Hours(90 * time.Minute))
	// Output: 1h 30m
}
