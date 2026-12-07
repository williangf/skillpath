package catalog_test

import (
	"cmp"
	"encoding/json/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
)

func load(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	return c
}

func lookup(t *testing.T, c *catalog.Catalog, name string) catalog.Skill {
	t.Helper()
	s, ok := c.Lookup(name)
	if !ok {
		t.Fatalf("Lookup(%q) found nothing", name)
	}
	return s
}

// The hackathon file is the starting point: every skill in it must be in
// the catalog with the same ID, name and parent, and nothing may shadow it.
func TestLoadKeepsEverySkillOfTheHackathonFile(t *testing.T) {
	t.Parallel()
	c := load(t)

	raw, err := os.ReadFile("data/skills.json")
	if err != nil {
		t.Fatal(err)
	}
	var kit []struct {
		ID     catalog.SkillID `json:"id"`
		Name   string          `json:"name"`
		Parent catalog.SkillID `json:"parent_id"`
	}
	if err := json.Unmarshal(raw, &kit); err != nil {
		t.Fatal(err)
	}
	if len(kit) != 100 {
		t.Fatalf("the hackathon file has %d skills, want the 100 it was handed out with", len(kit))
	}

	for _, want := range kit {
		got, ok := c.Skill(want.ID)
		if !ok {
			t.Errorf("skill %d (%s) is missing from the catalog", want.ID, want.Name)
			continue
		}
		if got.Name != want.Name || got.Parent != want.Parent || got.Curated {
			t.Errorf("skill %d = {%q parent %d curated %t}, want {%q parent %d curated false}",
				want.ID, got.Name, got.Parent, got.Curated, want.Name, want.Parent)
		}
	}

	curated := 0
	for s := range c.Skills() {
		if s.Curated {
			curated++
		}
	}
	if got := c.Len() - curated; got != len(kit) {
		t.Errorf("catalog has %d skills that are not curated, want %d", got, len(kit))
	}
}

func TestEverySkillCanBePlanned(t *testing.T) {
	t.Parallel()
	c := load(t)

	for s := range c.Skills() {
		if s.Effort < time.Hour {
			t.Errorf("%s: effort %v, want at least an hour", s.Name, s.Effort)
		}
		if s.Curated && s.ID < catalog.FirstCuratedID {
			t.Errorf("%s: curated skill has ID %d, below %d", s.Name, s.ID, catalog.FirstCuratedID)
		}
		for _, r := range s.Requires {
			if _, ok := c.Skill(r.Skill); !ok {
				t.Errorf("%s requires unknown skill %d", s.Name, r.Skill)
			}
			if r.Level < catalog.Beginner {
				t.Errorf("%s requires %s at %v", s.Name, c.Name(r.Skill), r.Level)
			}
		}
	}
}

func TestSkillsAreInNameOrder(t *testing.T) {
	t.Parallel()
	c := load(t)

	var names []string
	for s := range c.Skills() {
		names = append(names, strings.ToLower(s.Name))
	}
	if !slices.IsSorted(names) {
		t.Errorf("Skills() is not sorted by name: %v", names)
	}
	if len(names) != c.Len() {
		t.Errorf("Skills() yielded %d skills, Len() = %d", len(names), c.Len())
	}
}

func TestLookup(t *testing.T) {
	t.Parallel()
	c := load(t)

	tests := []struct {
		query string
		want  string // empty when nothing should be found
	}{
		{"Golang", "Golang"},
		{"golang", "Golang"},
		{"Go", "Golang"},
		{"  react  ", "React.js"},
		{"Postgres", "PostgreSQL"},
		{"K8s", "Kubernetes"},
		{"go   http services", "Go HTTP Services"},
		{"C#", "C#"},
		{".net", ".NET"},
		{"", ""},
		{"COBOL", ""},
		{"goroutines", ""}, // a keyword, not a name
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			t.Parallel()
			got, ok := c.Lookup(tt.query)
			if ok != (tt.want != "") || got.Name != tt.want {
				t.Errorf("Lookup(%q) = %q, %t; want %q", tt.query, got.Name, ok, tt.want)
			}
		})
	}
}

// The parent in the hackathon file is a category. What has to be learned
// first is a separate, curated relation, and the two disagree.
func TestPrerequisitesAreNotTheTaxonomy(t *testing.T) {
	t.Parallel()
	c := load(t)

	kotlin, android := lookup(t, c, "Kotlin"), lookup(t, c, "Android")
	if kotlin.Parent != android.ID {
		t.Fatalf("the hackathon file should list Kotlin under Android; parent = %s", c.Name(kotlin.Parent))
	}
	if len(kotlin.Requires) != 0 {
		t.Errorf("Kotlin requires %v, want nothing: nobody learns Android first", kotlin.Requires)
	}
	want := catalog.Requirement{Skill: kotlin.ID, Level: catalog.Intermediate}
	if !slices.Contains(android.Requires, want) {
		t.Errorf("Android requires %v, want it to include Kotlin at intermediate", android.Requires)
	}

	// JSON is filed under JavaScript, and it does not need JavaScript.
	if js := lookup(t, c, "JSON"); len(js.Requires) != 0 {
		t.Errorf("JSON requires %v, want nothing", js.Requires)
	}
}

func TestTransfers(t *testing.T) {
	t.Parallel()
	c := load(t)

	golang := lookup(t, c, "Golang")
	transfers := c.Transfers(golang.ID)

	share := func(from string) float64 {
		id := lookup(t, c, from).ID
		for _, tr := range transfers {
			if tr.From == id {
				return tr.Share
			}
		}
		return 0
	}

	// A pair set by name wins over the default of the family.
	if got := share("TypeScript"); got != 0.3 {
		t.Errorf("TypeScript shortens Go by %v, want the explicit 0.3", got)
	}
	// Another programming language gets the family default.
	if got := share("Python"); got != 0.2 {
		t.Errorf("Python shortens Go by %v, want the family default 0.2", got)
	}
	// Something unrelated gives nothing.
	if got := share("Figma"); got != 0 {
		t.Errorf("Figma shortens Go by %v, want 0", got)
	}

	for s := range c.Skills() {
		// Strongest first, and by name among equals: the order must be the
		// same on every start, whatever order the maps were walked in.
		if list := c.Transfers(s.ID); !slices.IsSortedFunc(list, func(a, b catalog.Transfer) int {
			return cmp.Or(cmp.Compare(b.Share, a.Share), cmp.Compare(c.Name(a.From), c.Name(b.From)))
		}) {
			t.Errorf("Transfers(%s) is not strongest first, then by name: %+v", s.Name, list)
		}
		for _, tr := range c.Transfers(s.ID) {
			if tr.To != s.ID || tr.From == s.ID {
				t.Errorf("Transfers(%s) holds a transfer from %s to %s", s.Name, c.Name(tr.From), c.Name(tr.To))
			}
			if tr.Share <= 0 || tr.Share > 1 || tr.Note == "" {
				t.Errorf("transfer from %s to %s: share %v, note %q", c.Name(tr.From), s.Name, tr.Share, tr.Note)
			}
			// The hours of a skill assume its prerequisites, so a
			// prerequisite must not shorten it a second time.
			if slices.ContainsFunc(s.Requires, func(r catalog.Requirement) bool { return r.Skill == tr.From }) {
				t.Errorf("%s is a prerequisite of %s and also shortens it", c.Name(tr.From), s.Name)
			}
		}
	}
}

func TestPresets(t *testing.T) {
	t.Parallel()
	c := load(t)

	var kinds []catalog.PresetKind
	for p := range c.Presets() {
		kinds = append(kinds, p.Kind)
		if len(p.Requires) == 0 || p.Title == "" || p.Summary == "" {
			t.Errorf("preset %q is incomplete: %+v", p.ID, p)
		}
		if got, ok := c.Preset(p.ID); !ok || got.Title != p.Title {
			t.Errorf("Preset(%q) = %q, %t", p.ID, got.Title, ok)
		}
	}
	if len(kinds) == 0 {
		t.Fatal("there are no presets")
	}
	firstStack := slices.Index(kinds, catalog.Stack)
	if firstStack < 1 || slices.Contains(kinds[firstStack:], catalog.Role) {
		t.Errorf("presets should list roles, then stacks; kinds = %v", kinds)
	}

	role, ok := c.Preset("go-backend-developer")
	if !ok {
		t.Fatal(`Preset("go-backend-developer") not found`)
	}
	want := catalog.Requirement{Skill: lookup(t, c, "Golang").ID, Level: catalog.Advanced}
	if role.Requires[0] != want {
		t.Errorf("the Go role starts with %+v, want Go at advanced", role.Requires[0])
	}
	if _, ok := c.Preset("no-such-preset"); ok {
		t.Error(`Preset("no-such-preset") found something`)
	}
}

func TestNameOfAnUnknownSkillStillIdentifiesIt(t *testing.T) {
	t.Parallel()
	c := load(t)

	if got, want := c.Name(424242), "skill 424242"; got != want {
		t.Errorf("Name(424242) = %q, want %q", got, want)
	}
}

func TestMilestones(t *testing.T) {
	t.Parallel()
	for _, l := range catalog.Levels() {
		if l.Milestone() == "" {
			t.Errorf("%v has no milestone", l)
		}
	}
	if got := catalog.Level(42).Milestone(); got != "" {
		t.Errorf("an invalid level has milestone %q", got)
	}
}
