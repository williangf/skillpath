package learning_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// memory is a store that lives in a map. It copies every profile on the
// way in and on the way out, as a database would, so that a test notices
// code that relies on sharing memory with the store.
type memory struct {
	mu       sync.Mutex
	profiles map[uuid.UUID]learning.Profile
}

func (m *memory) Create(_ context.Context, p learning.Profile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.profiles == nil {
		m.profiles = make(map[uuid.UUID]learning.Profile)
	}
	m.profiles[p.ID] = clone(p)
	return nil
}

func (m *memory) Profile(_ context.Context, id uuid.UUID) (learning.Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[id]
	if !ok {
		return learning.Profile{}, learning.ErrNotFound
	}
	return clone(p), nil
}

func (m *memory) Profiles(context.Context) ([]learning.Summary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []learning.Summary
	for _, p := range m.profiles {
		sum := learning.Summary{ID: p.ID, Name: p.Name, Headline: p.Headline, Skills: len(p.Skills), Updated: p.Updated}
		if p.Goal != nil {
			sum.Goal = p.Goal.Title
		}
		out = append(out, sum)
	}
	slices.SortFunc(out, func(a, b learning.Summary) int { return b.Updated.Compare(a.Updated) })
	return out, nil
}

func (m *memory) Update(_ context.Context, id uuid.UUID, change func(*learning.Profile) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	stored, ok := m.profiles[id]
	if !ok {
		return learning.ErrNotFound
	}
	p := clone(stored)
	if err := change(&p); err != nil {
		return err
	}
	m.profiles[id] = clone(p)
	return nil
}

func (m *memory) Delete(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.profiles[id]; !ok {
		return learning.ErrNotFound
	}
	delete(m.profiles, id)
	return nil
}

// tamper changes a stored profile behind the back of the service, the way
// a database tool or another version of the program could.
func (m *memory) tamper(id uuid.UUID, change func(*learning.Profile)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := clone(m.profiles[id])
	change(&p)
	m.profiles[id] = p
}

// clone copies a profile the way a round trip through a database does:
// nothing is shared with the original, and every instant comes back in UTC
// whatever zone it went in with.
func clone(p learning.Profile) learning.Profile {
	p.Created, p.Updated = p.Created.UTC(), p.Updated.UTC()
	p.Skills = slices.Clone(p.Skills)
	if p.Goal != nil {
		g := *p.Goal
		g.Set = g.Set.UTC()
		g.Targets = slices.Clone(g.Targets)
		g.Dropped = slices.Clone(g.Dropped)
		g.First = slices.Clone(g.First)
		g.Sessions = slices.Clone(g.Sessions)
		g.Done = slices.Clone(g.Done)
		g.Briefs = slices.Clone(g.Briefs)
		for i := range g.Briefs {
			g.Briefs[i].At = g.Briefs[i].At.UTC()
		}
		g.Plan.Steps = slices.Clone(g.Plan.Steps)
		g.Events = slices.Clone(g.Events)
		for i := range g.Events {
			g.Events[i].At = g.Events[i].At.UTC()
			g.Events[i].Details = slices.Clone(g.Events[i].Details)
		}
		p.Goal = &g
	}
	return p
}

// advisor answers with what a test put into it and counts the questions.
type advisor struct {
	reading  learning.Interpretation
	briefing learning.Briefing
	err      error

	// meanwhile, when set, runs once while the advisor is thinking: it is
	// how a test changes a profile between a question and its answer.
	meanwhile func()

	interpreted, briefed int
	lastBrief            learning.BriefRequest
}

func (a *advisor) Interpret(context.Context, learning.Project) (learning.Interpretation, error) {
	a.interpreted++
	a.think()
	return a.reading, a.err
}

func (a *advisor) Brief(_ context.Context, req learning.BriefRequest) (learning.Briefing, error) {
	a.briefed++
	a.lastBrief = req
	answer, err := a.briefing, a.err // what was asked for, whatever happens meanwhile
	a.think()
	return answer, err
}

func (a *advisor) think() {
	if do := a.meanwhile; do != nil {
		a.meanwhile = nil
		do()
	}
}

// failure returns the error of a use case and drops its outcome.
func failure(_ learning.Outcome, err error) error { return err }

// clock is a clock a test can move.
type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func (c *clock) skipDays(n int) { c.now = c.now.AddDate(0, 0, n) }

// world is a service with everything around it under the test's control.
type world struct {
	t       *testing.T
	svc     *learning.Service
	catalog *catalog.Catalog
	store   *memory
	advisor *advisor
	clock   *clock
}

// 7 December 2026 is a Monday.
var monday = planner.Date(2026, time.December, 7)

func newWorld(t *testing.T) *world {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error: %v", err)
	}
	w := &world{
		t:       t,
		catalog: c,
		store:   &memory{},
		advisor: &advisor{},
		clock:   &clock{now: time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)},
	}
	w.svc = learning.NewService(c, w.store, w.advisor, w.clock.Now)
	return w
}

func (w *world) id(name string) catalog.SkillID {
	w.t.Helper()
	s, ok := w.catalog.Lookup(name)
	if !ok {
		w.t.Fatalf("the catalog has no skill called %q", name)
	}
	return s.ID
}

// example stores the example profile and returns its ID.
func (w *world) example() uuid.UUID {
	w.t.Helper()
	p, err := w.svc.CreateExample(w.t.Context())
	if err != nil {
		w.t.Fatalf("CreateExample() error: %v", err)
	}
	return p.ID
}

// goBackend stores the example profile with the Go backend role as its goal.
func (w *world) goBackend() uuid.UUID {
	w.t.Helper()
	id := w.example()
	if _, err := w.svc.SetPresetGoal(w.t.Context(), id, "go-backend-developer"); err != nil {
		w.t.Fatalf("SetPresetGoal() error: %v", err)
	}
	return id
}

func (w *world) view(id uuid.UUID) learning.View {
	w.t.Helper()
	v, err := w.svc.View(w.t.Context(), id)
	if err != nil {
		w.t.Fatalf("View() error: %v", err)
	}
	return v
}

// plan returns the plan of a profile that has a goal.
func (w *world) plan(id uuid.UUID) *learning.PlanView {
	w.t.Helper()
	v := w.view(id)
	if v.Plan == nil {
		w.t.Fatal("the profile has no plan")
	}
	return v.Plan
}

// events returns the history of the goal, oldest first.
func (w *world) events(id uuid.UUID) []learning.Event {
	w.t.Helper()
	g := w.view(id).Profile.Goal
	if g == nil {
		w.t.Fatal("the profile has no goal")
	}
	return g.Events
}

// last returns the newest event of the goal.
func (w *world) last(id uuid.UUID) learning.Event {
	w.t.Helper()
	events := w.events(id)
	if len(events) == 0 {
		w.t.Fatal("the goal has no history")
	}
	return events[len(events)-1]
}

func (w *world) key(skill string, to catalog.Level) planner.StepKey {
	return planner.StepKey{Skill: w.id(skill), To: to}
}

// step returns the open stretch of a skill on the path of a profile.
func (w *world) step(id uuid.UUID, skill string) learning.StepView {
	w.t.Helper()
	steps := w.plan(id).Steps
	i := slices.IndexFunc(steps, func(s learning.StepView) bool { return s.Skill == w.id(skill) })
	if i < 0 {
		w.t.Fatalf("the path has no step for %s", skill)
	}
	return steps[i]
}

// onPath reports whether the path of a profile has a step for a skill.
func (w *world) onPath(id uuid.UUID, skill string) bool {
	w.t.Helper()
	return slices.ContainsFunc(w.plan(id).Steps, func(s learning.StepView) bool { return s.Skill == w.id(skill) })
}

// need returns the entry of a skill on the gap of a profile.
func (w *world) need(id uuid.UUID, skill string) (planner.Need, bool) {
	w.t.Helper()
	needs := w.plan(id).Needs
	i := slices.IndexFunc(needs, func(n planner.Need) bool { return n.Skill == w.id(skill) })
	if i < 0 {
		return planner.Need{}, false
	}
	return needs[i], true
}

// sameEvent reports whether two events say the same thing at the same time.
func sameEvent(a, b learning.Event) bool {
	return a.At.Equal(b.At) && a.Kind == b.Kind && a.Summary == b.Summary && slices.Equal(a.Details, b.Details)
}
