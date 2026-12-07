package catalog_test

import (
	"encoding/json/v2"
	"slices"
	"testing"

	"github.com/williangf/skillpath/internal/catalog"
)

func TestParseLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in      string
		want    catalog.Level
		wantErr bool
	}{
		{in: "none", want: catalog.None},
		{in: "beginner", want: catalog.Beginner},
		{in: "intermediate", want: catalog.Intermediate},
		{in: "advanced", want: catalog.Advanced},
		{in: "expert", want: catalog.Expert},
		{in: "  Advanced ", want: catalog.Advanced},
		{in: "EXPERT", want: catalog.Expert},
		{in: "", wantErr: true},
		{in: "senior", wantErr: true},
		{in: "3", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()

			got, err := catalog.ParseLevel(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseLevel(%q) error = %v, wantErr %t", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseLevel(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestLevelsAreOrderedAndSkipNone(t *testing.T) {
	t.Parallel()

	levels := catalog.Levels()
	if !slices.IsSorted(levels) {
		t.Errorf("Levels() = %v, want ascending order", levels)
	}
	if slices.Contains(levels, catalog.None) {
		t.Errorf("Levels() = %v, want None left out", levels)
	}
}

func TestLevelTextRoundTrip(t *testing.T) {
	t.Parallel()

	for _, level := range append(catalog.Levels(), catalog.None) {
		text, err := level.MarshalText()
		if err != nil {
			t.Fatalf("%v.MarshalText() error = %v", level, err)
		}
		var got catalog.Level
		if err := got.UnmarshalText(text); err != nil {
			t.Fatalf("UnmarshalText(%q) error = %v", text, err)
		}
		if got != level {
			t.Errorf("round trip of %v gave %v", level, got)
		}
	}
}

func TestLevelString(t *testing.T) {
	t.Parallel()

	want := map[catalog.Level]string{
		catalog.None:         "none",
		catalog.Beginner:     "beginner",
		catalog.Intermediate: "intermediate",
		catalog.Advanced:     "advanced",
		catalog.Expert:       "expert",
	}
	for level, name := range want {
		if got := level.String(); got != name {
			t.Errorf("Level(%d).String() = %q, want %q", int(level), got, name)
		}
	}
}

func TestLevelIsItsNameInJSON(t *testing.T) {
	t.Parallel()

	type rating struct {
		Level catalog.Level `json:"level"`
	}
	got, err := json.Marshal(rating{Level: catalog.Advanced})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if want := `{"level":"advanced"}`; string(got) != want {
		t.Errorf("Marshal() = %s, want %s", got, want)
	}

	var back rating
	if err := json.Unmarshal([]byte(`{"level":"guru"}`), &back); err == nil {
		t.Errorf("Unmarshal() of an unknown level = %v, want an error", back.Level)
	}
}

func TestInvalidLevel(t *testing.T) {
	t.Parallel()

	bad := catalog.Level(42)
	if bad.Valid() {
		t.Errorf("Level(42).Valid() = true, want false")
	}
	if got, want := bad.String(), "Level(42)"; got != want {
		t.Errorf("Level(42).String() = %q, want %q", got, want)
	}
	if _, err := bad.MarshalText(); err == nil {
		t.Errorf("Level(42).MarshalText() error = nil, want an error")
	}
}
