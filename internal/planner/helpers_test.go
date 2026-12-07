package planner_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// world wraps a catalog so that tests can speak in skill names.
type world struct {
	t *testing.T
	c *catalog.Catalog
}

func realWorld(t *testing.T) world {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error: %v", err)
	}
	return world{t: t, c: c}
}

// smallWorld builds a catalog from a list of skills written as
// "Name hours" followed by requirements such as "Other:beginner".
func smallWorld(t *testing.T, skills ...string) world {
	t.Helper()
	var kit, entries []string
	for i, line := range skills {
		fields := strings.Fields(line)
		kit = append(kit, fmt.Sprintf(`{"id": %d, "name": %q, "parent_id": null}`, i+1, fields[0]))

		var requires []string
		for _, r := range fields[2:] {
			name, level, _ := strings.Cut(r, ":")
			requires = append(requires, fmt.Sprintf(`{"skill": %q, "level": %q}`, name, level))
		}
		entries = append(entries, fmt.Sprintf(`{"name": %q, "hours": %s, "requires": [%s]}`,
			fields[0], fields[1], strings.Join(requires, ", ")))
	}
	c, err := catalog.Parse(
		[]byte("["+strings.Join(kit, ", ")+"]"),
		[]byte(`{"skills": [`+strings.Join(entries, ", ")+`]}`),
	)
	if err != nil {
		t.Fatalf("catalog.Parse() error: %v", err)
	}
	return world{t: t, c: c}
}

// in returns the world for a subtest, so that a helper that fails stops the
// subtest it was called from and not its parent.
func (w world) in(t *testing.T) world {
	return world{t: t, c: w.c}
}

func (w world) id(name string) catalog.SkillID {
	w.t.Helper()
	s, ok := w.c.Lookup(name)
	if !ok {
		w.t.Fatalf("no skill called %q", name)
	}
	return s.ID
}

func (w world) ids(names ...string) []catalog.SkillID {
	w.t.Helper()
	var out []catalog.SkillID
	for _, n := range names {
		out = append(out, w.id(n))
	}
	return out
}

func level(t *testing.T, name string) catalog.Level {
	t.Helper()
	l, err := catalog.ParseLevel(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// targets reads entries such as "Golang:advanced".
func (w world) targets(entries ...string) []planner.Target {
	w.t.Helper()
	var out []planner.Target
	for _, e := range entries {
		name, lvl, _ := strings.Cut(e, ":")
		out = append(out, planner.Target{Skill: w.id(name), Level: level(w.t, lvl)})
	}
	return out
}

// have reads entries such as "TypeScript:advanced" or, with years of
// experience, "TypeScript:advanced:5".
func (w world) have(entries ...string) map[catalog.SkillID]planner.Holding {
	w.t.Helper()
	out := make(map[catalog.SkillID]planner.Holding)
	for _, e := range entries {
		parts := strings.Split(e, ":")
		h := planner.Holding{Level: level(w.t, parts[1])}
		if len(parts) > 2 {
			years, err := strconv.ParseFloat(parts[2], 64)
			if err != nil {
				w.t.Fatal(err)
			}
			h.Years = years
		}
		out[w.id(parts[0])] = h
	}
	return out
}

// steps writes a path as "Golang→intermediate" entries.
func (w world) steps(p planner.Path) []string {
	var out []string
	for _, s := range p.Steps {
		out = append(out, w.c.Name(s.Skill)+"→"+s.To.String())
	}
	return out
}

func (w world) names(ids []catalog.SkillID) []string {
	var out []string
	for _, id := range ids {
		out = append(out, w.c.Name(id))
	}
	return out
}

func (w world) plan(req planner.Request) planner.Path {
	w.t.Helper()
	p, err := planner.Plan(w.c, req)
	if err != nil {
		w.t.Fatalf("Plan() error: %v", err)
	}
	return p
}

// step returns the step of a path written as "Golang→intermediate".
func (w world) step(p planner.Path, name string) planner.Step {
	w.t.Helper()
	for i, s := range w.steps(p) {
		if s == name {
			return p.Steps[i]
		}
	}
	w.t.Fatalf("the path has no step %q; steps = %v", name, w.steps(p))
	return planner.Step{}
}

// A frontend developer with a little backend experience: the person the
// service was first built for.
func (w world) frontendDeveloper() map[catalog.SkillID]planner.Holding {
	return w.have(
		"JavaScript:advanced:8", "TypeScript:advanced:5", "React.js:advanced:5",
		"HTML:advanced:8", "CSS:advanced:8", "Node.js:intermediate:3",
		"Express.js:intermediate:3", "Jest:intermediate:4", "REST API:intermediate:5",
		"API:intermediate:5", "JSON:advanced:8", "Git:intermediate:8",
		"SQL:beginner:2", "Docker:beginner:1", "Linux:beginner:3",
	)
}

func (w world) goBackendRole() []planner.Target {
	w.t.Helper()
	preset, ok := w.c.Preset("go-backend-developer")
	if !ok {
		w.t.Fatal("the Go backend preset is missing")
	}
	var out []planner.Target
	for _, r := range preset.Requires {
		out = append(out, planner.Target(r))
	}
	return out
}
