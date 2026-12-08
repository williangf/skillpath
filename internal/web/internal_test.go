package web

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
)

// The tests in this file are inside the package because what they test has
// bounds no request reaches: the service does not write a note long enough
// to be cut. Everything else is tested from outside, through the server.

func TestPackKeepsNotesWithinACookie(t *testing.T) {
	t.Parallel()
	lines := func(n int, text string) []string { return slices.Repeat([]string{text}, n) }

	t.Run("what goes in comes out", func(t *testing.T) {
		t.Parallel()
		want := []note{
			{Title: "Goal set: Go backend developer", Details: []string{"8 steps, 215h of study.", "It ends on 25 Jun 2027."}},
			{Title: "Docker was not left out.", Error: true},
		}
		if got := unpack(pack(want)); !slices.EqualFunc(got, want, sameNote) {
			t.Errorf("unpack(pack()):\n got: %+v\nwant: %+v", got, want)
		}
	})

	t.Run("a note keeps six lines", func(t *testing.T) {
		t.Parallel()
		got := unpack(pack([]note{{Title: "Changed", Details: []string{"1", "2", "3", "4", "5", "6", "7", "8"}}}))
		want := []note{{Title: "Changed", Details: []string{"1", "2", "3", "4", "5", "6"}}}
		if !slices.EqualFunc(got, want, sameNote) {
			t.Errorf("unpack(pack()):\n got: %+v\nwant: %+v", got, want)
		}
	})

	t.Run("a long line is cut between characters", func(t *testing.T) {
		t.Parallel()
		long := strings.Repeat("é", 400) // two bytes each
		got := unpack(pack([]note{{Title: long, Details: []string{long}}}))
		if len(got) != 1 || len(got[0].Details) != 1 {
			t.Fatalf("unpack(pack()) = %+v, want one note with one line", got)
		}
		for _, text := range []string{got[0].Title, got[0].Details[0]} {
			if len(text) > maxNoteLine || !utf8.ValidString(text) || !strings.HasSuffix(text, "…") {
				t.Errorf("a line of %d bytes came out as %d bytes, valid: %t, ending %q; want at most %d, cut on a character and marked",
					len(long), len(text), utf8.ValidString(text), text[len(text)-3:], maxNoteLine)
			}
			if want := strings.Repeat("é", 158) + "…"; text != want {
				t.Errorf("the line was cut to %d bytes, want the 158 characters that fit and the mark", len(text))
			}
		}
	})

	t.Run("notes that do not fit lose their last lines, the longest note first", func(t *testing.T) {
		t.Parallel()
		line := strings.Repeat("x", maxNoteLine)
		value := pack([]note{
			{Title: "Short", Details: lines(2, line)},
			{Title: "Long", Details: lines(6, line)},
			{Title: "Bare"},
		})
		if value == "" || len(value) > maxNotes {
			t.Fatalf("pack() wrote %d bytes, want some, and at most %d", len(value), maxNotes)
		}
		got := unpack(value)
		if len(got) != 3 || got[0].Title != "Short" || got[1].Title != "Long" || got[2].Title != "Bare" {
			t.Fatalf("unpack(pack()) = %+v, want the three notes", got)
		}
		// Eight lines do not fit. The note with the most gives way, and
		// the other keeps both of its own. No more is dropped than has to
		// be: one line more would not have fitted.
		short, long := len(got[0].Details), len(got[1].Details)
		if short != 2 || long >= 6 || long < 2 {
			t.Errorf("the notes keep %d and %d lines, want the short one whole and the long one cut", short, long)
		}
		got[1].Details = append(got[1].Details, line)
		if again := pack(got); len(unpack(again)[1].Details) != long {
			t.Errorf("with one line more the long note keeps %d lines, want %d: the line that was dropped did fit",
				len(unpack(again)[1].Details), long)
		}
	})

	t.Run("notes that cannot fit at all are not sent", func(t *testing.T) {
		t.Parallel()
		many := slices.Repeat([]note{{Title: strings.Repeat("x", maxNoteLine), Details: []string{"One."}}}, 12)
		if value := pack(many); value != "" {
			t.Errorf("pack() wrote %d bytes for notes whose titles alone do not fit, want nothing", len(value))
		}
	})

	t.Run("no notes are no cookie", func(t *testing.T) {
		t.Parallel()
		if got := unpack(pack(nil)); len(got) != 0 {
			t.Errorf("unpack(pack(nil)) = %+v, want nothing", got)
		}
	})
}

func sameNote(a, b note) bool {
	return a.Title == b.Title && a.Error == b.Error && slices.Equal(a.Details, b.Details)
}

func TestClip(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		text  string
		limit int
		want  string
	}{
		{"shorter than the limit", "Golang", 10, "Golang"},
		{"as long as the limit", "Golang", 6, "Golang"},
		{"longer than the limit", "Golang and Kotlin", 10, "Golang …"},
		{"cut inside a character", "ééééé", 6, "é…"},
		{"cut between characters", "ééééé", 7, "éé…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := clip(tt.text, tt.limit)
			if got != tt.want || len(got) > max(tt.limit, len(tt.text)) {
				t.Errorf("clip(%q, %d) = %q (%d bytes), want %q", tt.text, tt.limit, got, len(got), tt.want)
			}
		})
	}
}

func TestMinutes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		d    time.Duration
		want int
	}{
		{"nothing", 0, 0},
		{"whole minutes", 90 * time.Minute, 90},
		{"just under half a minute over is rounded down", 89 * time.Second, 1},
		{"half a minute over is rounded up", 90 * time.Second, 2},
		{"time that was taken back", -90 * time.Minute, -90},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := minutes(tt.d); got != tt.want {
				t.Errorf("minutes(%s) = %d, want %d", tt.d, got, tt.want)
			}
		})
	}
}

func TestRingOf(t *testing.T) {
	t.Parallel()
	const h = time.Hour
	tests := []struct {
		name string
		plan learning.PlanView
		want ringView
	}{
		{"nothing studied yet", learning.PlanView{Effort: 100 * h, Left: 100 * h}, ringView{Percent: 0, Dash: "0.0 351.9"}},
		{"half of it", learning.PlanView{Effort: 100 * h, Left: 50 * h}, ringView{Percent: 50, Dash: "175.9 351.9"}},
		// 0.29 has no exact fraction: times a hundred it is a hair under 29.
		{"a share no fraction holds exactly", learning.PlanView{Effort: 100 * h, Left: 71 * h}, ringView{Percent: 29, Dash: "102.0 351.9"}},
		{"finished steps count as well", learning.PlanView{Finished: 40 * h, Effort: 60 * h, Left: 45 * h}, ringView{Percent: 55, Dash: "193.5 351.9"}},
		{"nearly there is not there", learning.PlanView{Effort: 1000 * h, Left: time.Minute}, ringView{Percent: 99, Dash: "351.9 351.9"}},
		{"there", learning.PlanView{Finished: 100 * h}, ringView{Percent: 100, Dash: "351.9 351.9"}},
		{"a goal that asked for nothing new", learning.PlanView{}, ringView{Percent: 100, Dash: "351.9 351.9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ringOf(&tt.plan); got != tt.want {
				t.Errorf("ringOf() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestBarOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		have, want catalog.Level
		bar        levelBar
	}{
		{"nothing yet", catalog.None, catalog.Intermediate,
			levelBar{Label: "Not known yet, intermediate wanted", Segments: []string{"want", "want", "", ""}}},
		{"part of the way", catalog.Beginner, catalog.Advanced,
			levelBar{Label: "Beginner now, advanced wanted", Segments: []string{"have", "want", "want", ""}}},
		{"there", catalog.Intermediate, catalog.Intermediate,
			levelBar{Label: "Intermediate", Segments: []string{"have", "have", "", ""}}},
		{"past it", catalog.Expert, catalog.Beginner,
			levelBar{Label: "Expert", Segments: []string{"have", "have", "have", "have"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := barOf(tt.have, tt.want)
			if got.Label != tt.bar.Label || !slices.Equal(got.Segments, tt.bar.Segments) {
				t.Errorf("barOf(%s, %s) = %+v, want %+v", tt.have, tt.want, got, tt.bar)
			}
		})
	}
}
