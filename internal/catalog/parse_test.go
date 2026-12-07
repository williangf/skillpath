package catalog_test

import (
	"strings"
	"testing"

	"github.com/williangf/skillpath/internal/catalog"
)

// A small skill file and an overlay that is valid for it. Each test case
// below breaks the overlay in one place.
const (
	smallKit = `[
		{"id": 1, "name": "Alpha", "parent_id": null},
		{"id": 2, "name": "Beta", "parent_id": 1},
		{"id": 3, "name": "Gamma", "parent_id": null}
	]`

	alpha = `{"name": "Alpha", "hours": 10, "aliases": ["A"]}`
	beta  = `{"name": "Beta", "hours": 20, "requires": [{"skill": "Alpha", "level": "beginner"}]}`
	gamma = `{"name": "Gamma", "hours": 30}`
	delta = `{"id": 10001, "name": "Delta", "parent": "Gamma", "hours": 5, "requires": [{"skill": "Beta", "level": "intermediate"}]}`
)

func overlay(skills []string, rest string) string {
	if rest != "" {
		rest = ", " + rest
	}
	return `{"skills": [` + strings.Join(skills, ", ") + `]` + rest + `}`
}

func TestParse(t *testing.T) {
	t.Parallel()

	c, err := catalog.Parse([]byte(smallKit), []byte(overlay(
		[]string{alpha, beta, gamma, delta},
		`"families": [{"name": "letters", "share": 0.2, "note": "Same alphabet.", "members": ["Alpha", "Beta", "Gamma"]}],
		 "transfers": [{"from": "Gamma", "to": "Alpha", "share": 0.5, "note": "Close relatives."}],
		 "presets": [{"id": "all-letters", "kind": "role", "title": "Letters", "summary": "Every letter.", "requires": [{"skill": "Delta", "level": "advanced"}]}]`,
	)))
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	if c.Len() != 4 {
		t.Errorf("Len() = %d, want 4", c.Len())
	}

	delta, ok := c.Lookup("delta")
	if !ok || !delta.Curated || delta.ID != 10001 {
		t.Fatalf("Lookup(delta) = %+v, %t; want the curated skill 10001", delta, ok)
	}
	if gamma, _ := c.Lookup("Gamma"); delta.Parent != gamma.ID {
		t.Errorf("Delta has parent %d, want Gamma (%d)", delta.Parent, gamma.ID)
	}

	alpha, _ := c.Lookup("a")
	shares := map[string]float64{}
	for _, tr := range c.Transfers(alpha.ID) {
		shares[c.Name(tr.From)] = tr.Share
	}
	// Gamma is set by name. Beta requires Alpha, and the family still lets
	// Beta shorten Alpha: only the other direction would count twice.
	if len(shares) != 2 || shares["Gamma"] != 0.5 || shares["Beta"] != 0.2 {
		t.Errorf("what shortens Alpha = %v, want Gamma 0.5 and Beta 0.2", shares)
	}
	beta, _ := c.Lookup("Beta")
	for _, tr := range c.Transfers(beta.ID) {
		if tr.From == alpha.ID {
			t.Error("Alpha is a prerequisite of Beta and must not shorten it as well")
		}
	}
}

func TestParseReportsWhatIsWrong(t *testing.T) {
	t.Parallel()

	valid := []string{alpha, beta, gamma}
	tests := []struct {
		name    string
		kit     string
		overlay string
		want    string // text the error must contain
	}{
		{
			name:    "skill file is not JSON",
			kit:     `[`,
			overlay: overlay(valid, ""),
			want:    "reading the skill file",
		},
		{
			name:    "skill file has an unknown field",
			kit:     `[{"id": 1, "name": "Alpha", "parent_id": null, "weight": 3}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    "reading the skill file",
		},
		{
			name:    "skill file repeats an ID",
			kit:     `[{"id": 1, "name": "Alpha", "parent_id": null}, {"id": 1, "name": "Beta", "parent_id": null}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    `ID 1 is used by "Alpha" and "Beta"`,
		},
		{
			name:    "skill file points at a missing parent",
			kit:     `[{"id": 1, "name": "Alpha", "parent_id": 9}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    "parent 9, which is not in the file",
		},
		{
			name:    "overlay has an unknown field",
			overlay: `{"skills": [], "bonus": true}`,
			want:    "reading the curated overlay",
		},
		{
			name:    "overlay has an unknown level",
			overlay: overlay([]string{alpha, `{"name": "Beta", "hours": 1, "requires": [{"skill": "Alpha", "level": "guru"}]}`, gamma}, ""),
			want:    `unknown level "guru"`,
		},
		{
			name:    "skill of the file has no entry",
			overlay: overlay([]string{alpha, beta}, ""),
			want:    `"Gamma" has no entry`,
		},
		{
			name:    "entry without hours",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma"}`}, ""),
			want:    `"Gamma" needs hours above zero`,
		},
		{
			name:    "entry for a skill that does not exist",
			overlay: overlay(append(valid, `{"name": "Omega", "hours": 1}`), ""),
			want:    `"Omega" is not in the skill file`,
		},
		{
			name:    "two entries for one skill",
			overlay: overlay(append(valid, gamma), ""),
			want:    `"Gamma" has more than one entry`,
		},
		{
			name:    "curated ID inside the range of the file",
			overlay: overlay(append(valid, `{"id": 7, "name": "Delta", "hours": 1}`), ""),
			want:    "curated skills start at 10000",
		},
		{
			name:    "curated skill repeats a name",
			overlay: overlay(append(valid, `{"id": 10001, "name": "alpha", "hours": 1}`), ""),
			want:    `"alpha" defines a skill that already exists`,
		},
		{
			name:    "parent set for a skill of the file",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "parent": "Alpha"}`}, ""),
			want:    "already decides its parent",
		},
		{
			name:    "alias taken by another skill",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "aliases": ["a"]}`}, ""),
			want:    `alias "a" of "Gamma" already means "Alpha"`,
		},
		{
			name:    "keyword in upper case",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "keywords": ["Third Letter"]}`}, ""),
			want:    "must be lower case",
		},
		{
			name:    "requirement on an unknown skill",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "requires": [{"skill": "Omega", "level": "beginner"}]}`}, ""),
			want:    `there is no skill called "Omega"`,
		},
		{
			name:    "requirement without a level",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "requires": [{"skill": "Alpha", "level": "none"}]}`}, ""),
			want:    "from beginner to expert",
		},
		{
			name:    "skill requires itself",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "requires": [{"skill": "Gamma", "level": "beginner"}]}`}, ""),
			want:    `"Gamma" requires itself`,
		},
		{
			name: "prerequisites form a cycle",
			overlay: overlay([]string{
				`{"name": "Alpha", "hours": 1, "requires": [{"skill": "Gamma", "level": "beginner"}]}`,
				beta,
				`{"name": "Gamma", "hours": 1, "requires": [{"skill": "Beta", "level": "beginner"}]}`,
			}, ""),
			want: "Alpha requires Gamma requires Beta requires Alpha",
		},
		{
			name:    "transfer share out of range",
			overlay: overlay(valid, `"transfers": [{"from": "Gamma", "to": "Alpha", "share": 1.5, "note": "x"}]`),
			want:    "share 1.5 is outside 0 to 1",
		},
		{
			name:    "transfer without a note",
			overlay: overlay(valid, `"transfers": [{"from": "Gamma", "to": "Alpha", "share": 0.5, "note": " "}]`),
			want:    "needs a note",
		},
		{
			name:    "transfer from a prerequisite",
			overlay: overlay(valid, `"transfers": [{"from": "Alpha", "to": "Beta", "share": 0.5, "note": "x"}]`),
			want:    `"Alpha" is a prerequisite of "Beta"`,
		},
		{
			name:    "family with one member",
			overlay: overlay(valid, `"families": [{"name": "solo", "share": 0.5, "note": "x", "members": ["Alpha"]}]`),
			want:    "needs at least two members",
		},
		{
			name:    "preset with a bad ID",
			overlay: overlay(valid, `"presets": [{"id": "All Letters", "kind": "role", "title": "t", "summary": "s", "requires": [{"skill": "Alpha", "level": "beginner"}]}]`),
			want:    "lower-case words joined by hyphens",
		},
		{
			name:    "preset of an unknown kind",
			overlay: overlay(valid, `"presets": [{"id": "letters", "kind": "hobby", "title": "t", "summary": "s", "requires": [{"skill": "Alpha", "level": "beginner"}]}]`),
			want:    `kind "hobby"`,
		},
		{
			name:    "preset that requires nothing",
			overlay: overlay(valid, `"presets": [{"id": "letters", "kind": "stack", "title": "t", "summary": "s", "requires": []}]`),
			want:    "requires no skills",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			kit := tt.kit
			if kit == "" {
				kit = smallKit
			}
			_, err := catalog.Parse([]byte(kit), []byte(tt.overlay))
			if err == nil {
				t.Fatalf("Parse() succeeded, want an error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse() error:\n%v\nwant it to contain %q", err, tt.want)
			}
		})
	}
}

// Someone editing the overlay should see everything that is wrong in one
// run, not fix one problem only to meet the next.
func TestParseReportsEveryProblemAtOnce(t *testing.T) {
	t.Parallel()

	_, err := catalog.Parse([]byte(smallKit), []byte(overlay(
		[]string{alpha, `{"name": "Beta"}`, `{"name": "Omega", "hours": 1}`},
		`"transfers": [{"from": "Alpha", "to": "Alpha", "share": 0.5, "note": "x"}]`,
	)))
	if err == nil {
		t.Fatal("Parse() succeeded, want an error")
	}
	for _, want := range []string{
		`"Beta" needs hours above zero`,
		`"Omega" is not in the skill file`,
		`"Gamma" has no entry`,
		"a skill cannot shorten itself",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Parse() error is missing %q:\n%v", want, err)
		}
	}
}
