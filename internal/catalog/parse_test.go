package catalog_test

import (
	"strings"
	"testing"
	"time"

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

	fourth, ok := c.Lookup("delta")
	if !ok || !fourth.Curated || fourth.ID != 10001 {
		t.Fatalf("Lookup(delta) = %+v, %t; want the curated skill 10001", fourth, ok)
	}
	if third, _ := c.Lookup("Gamma"); fourth.Parent != third.ID {
		t.Errorf("Delta has parent %d, want Gamma (%d)", fourth.Parent, third.ID)
	}
	if got, want := fourth.Effort, 5*time.Hour; got != want {
		t.Errorf("Delta takes %v, want %v", got, want)
	}

	first, _ := c.Lookup("a")
	shares := map[string]float64{}
	for _, tr := range c.Transfers(first.ID) {
		shares[c.Name(tr.From)] = tr.Share
	}
	// Gamma is set by name. Beta requires Alpha, and the family still lets
	// Beta shorten Alpha: only the other direction would count twice.
	if len(shares) != 2 || shares["Gamma"] != 0.5 || shares["Beta"] != 0.2 {
		t.Errorf("what shortens Alpha = %v, want Gamma 0.5 and Beta 0.2", shares)
	}
	second, _ := c.Lookup("Beta")
	for _, tr := range c.Transfers(second.ID) {
		if tr.From == first.ID {
			t.Error("Alpha is a prerequisite of Beta and must not shorten it as well")
		}
	}
}

// Two families can hold the same pair of skills. The stronger link wins,
// whichever family the file lists first.
func TestParseKeepsTheStrongerFamily(t *testing.T) {
	t.Parallel()

	const (
		weak   = `{"name": "weak", "share": 0.2, "note": "A little.", "members": ["Alpha", "Gamma"]}`
		strong = `{"name": "strong", "share": 0.5, "note": "A lot.", "members": ["Alpha", "Gamma"]}`
	)
	for _, families := range []string{weak + ", " + strong, strong + ", " + weak} {
		c, err := catalog.Parse([]byte(smallKit), []byte(overlay(
			[]string{alpha, beta, gamma}, `"families": [`+families+`]`,
		)))
		if err != nil {
			t.Fatalf("Parse() error: %v", err)
		}
		first, _ := c.Lookup("Alpha")
		got := c.Transfers(first.ID)
		if len(got) != 1 || got[0].Share != 0.5 || got[0].Note != "A lot." {
			t.Errorf("with families %s:\nwhat shortens Alpha = %+v, want one transfer of 0.5", families, got)
		}
	}
}

// A catalog is shared by every request. Appending to a slice it handed out
// must give the caller a copy, never write where the next caller reads.
func TestCatalogSlicesHaveNoRoomToAppendInto(t *testing.T) {
	t.Parallel()
	c := load(t)

	for s := range c.Skills() {
		if cap(s.Requires) != len(s.Requires) || cap(s.Aliases) != len(s.Aliases) || cap(s.Keywords) != len(s.Keywords) {
			t.Errorf("%s hands out a slice with spare capacity", s.Name)
		}
		if list := c.Transfers(s.ID); cap(list) != len(list) {
			t.Errorf("Transfers(%s) has spare capacity", s.Name)
		}
	}
	for p := range c.Presets() {
		if cap(p.Requires) != len(p.Requires) {
			t.Errorf("preset %q hands out a slice with spare capacity", p.ID)
		}
	}

	role, _ := c.Preset("go-backend-developer")
	mine := append(role.Requires, catalog.Requirement{Skill: 1, Level: catalog.Beginner})
	again, _ := c.Preset("go-backend-developer")
	_ = append(again.Requires, catalog.Requirement{Skill: 2, Level: catalog.Expert})
	if got := mine[len(mine)-1]; got.Skill != 1 {
		t.Errorf("a second caller overwrote what the first one appended: %+v", got)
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
			name:    "skill file has an ID outside its range",
			kit:     `[{"id": 0, "name": "Alpha", "parent_id": null}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    `"Alpha" has ID 0, outside 1 to 9999`,
		},
		{
			name:    "skill file has a skill without a name",
			kit:     `[{"id": 1, "name": " ", "parent_id": null}]`,
			overlay: overlay(nil, ""),
			want:    "skill 1 has no name",
		},
		{
			name:    "skill file repeats a name",
			kit:     `[{"id": 1, "name": "Alpha", "parent_id": null}, {"id": 2, "name": "alpha", "parent_id": null}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    `the name "alpha" is used by skills 1 and 2`,
		},
		{
			name:    "skill file has a skill that is its own parent",
			kit:     `[{"id": 1, "name": "Alpha", "parent_id": 1}]`,
			overlay: overlay([]string{alpha}, ""),
			want:    `categories form a loop through "Alpha"`,
		},
		{
			name: "skill file has categories in a loop",
			kit: `[{"id": 1, "name": "Alpha", "parent_id": 2}, {"id": 2, "name": "Beta", "parent_id": 1},
				{"id": 3, "name": "Gamma", "parent_id": null}]`,
			overlay: overlay(valid, ""),
			want:    `categories form a loop through "Alpha"`,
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
			name:    "hours that are not a whole number",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 4.5}`}, ""),
			want:    "reading the curated overlay",
		},
		{
			name:    "more hours than one skill can take",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 5000}`}, ""),
			want:    `"Gamma" needs hours above zero and up to 1000`,
		},
		{
			name:    "entry without a name",
			overlay: overlay(append(valid, `{"name": " ", "hours": 1}`), ""),
			want:    "skill entry 4 has no name",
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
			name: "two curated skills with one ID",
			overlay: overlay(append(valid,
				`{"id": 10001, "name": "Delta", "hours": 1}`, `{"id": 10001, "name": "Epsilon", "hours": 1}`), ""),
			want: `id 10001 is used by "Delta" and "Epsilon"`,
		},
		{
			name:    "curated skill that is its own parent",
			overlay: overlay(append(valid, `{"id": 10001, "name": "Delta", "parent": "Delta", "hours": 1}`), ""),
			want:    `categories form a loop through "Delta"`,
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
			name:    "empty alias",
			overlay: overlay([]string{alpha, beta, `{"name": "Gamma", "hours": 1, "aliases": [" "]}`}, ""),
			want:    `"Gamma" has an empty alias`,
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
			name: "requirement listed twice",
			overlay: overlay([]string{alpha, beta,
				`{"name": "Gamma", "hours": 1, "requires": [{"skill": "Alpha", "level": "beginner"}, {"skill": "Alpha", "level": "advanced"}]}`}, ""),
			want: `"Alpha" is listed twice`,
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
			name:    "transfer from a prerequisite of a prerequisite",
			overlay: overlay(append(valid, delta), `"transfers": [{"from": "Alpha", "to": "Delta", "share": 0.5, "note": "x"}]`),
			want:    `"Alpha" is a prerequisite of "Delta"`,
		},
		{
			name: "transfer listed twice",
			overlay: overlay(valid, `"transfers": [{"from": "Gamma", "to": "Alpha", "share": 0.5, "note": "x"},
				{"from": "Gamma", "to": "Alpha", "share": 0.4, "note": "y"}]`),
			want: `transfer from "Gamma" to "Alpha": listed twice`,
		},
		{
			name:    "family without a name",
			overlay: overlay(valid, `"families": [{"name": " ", "share": 0.5, "note": "x", "members": ["Alpha", "Gamma"]}]`),
			want:    "a family has no name",
		},
		{
			name:    "family share out of range",
			overlay: overlay(valid, `"families": [{"name": "letters", "share": 0, "note": "x", "members": ["Alpha", "Gamma"]}]`),
			want:    `family "letters": share 0 is outside 0 to 1`,
		},
		{
			name:    "family without a note",
			overlay: overlay(valid, `"families": [{"name": "letters", "share": 0.5, "note": "", "members": ["Alpha", "Gamma"]}]`),
			want:    `family "letters": needs a note`,
		},
		{
			name:    "family that lists a member twice",
			overlay: overlay(valid, `"families": [{"name": "letters", "share": 0.5, "note": "x", "members": ["Alpha", "Alpha", "Gamma"]}]`),
			want:    `family "letters": "Alpha" is listed twice`,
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
			name: "preset listed twice",
			overlay: overlay(valid, `"presets": [
				{"id": "letters", "kind": "role", "title": "t", "summary": "s", "requires": [{"skill": "Alpha", "level": "beginner"}]},
				{"id": "letters", "kind": "stack", "title": "u", "summary": "v", "requires": [{"skill": "Gamma", "level": "beginner"}]}]`),
			want: `preset "letters": listed twice`,
		},
		{
			name:    "preset without a summary",
			overlay: overlay(valid, `"presets": [{"id": "letters", "kind": "role", "title": "t", "summary": " ", "requires": [{"skill": "Alpha", "level": "beginner"}]}]`),
			want:    "needs a title and a summary",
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
