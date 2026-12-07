package learning_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// kubernetes stores the example profile with a project goal that asks for
// Kubernetes alone. Kubernetes builds on Docker at intermediate, which the
// example profile has at beginner: Docker is on the path as a prerequisite.
func (w *world) kubernetes() uuid.UUID {
	w.t.Helper()
	w.advisor.reading = learning.Interpretation{
		Targets: []learning.Target{{Skill: w.id("Kubernetes"), Level: catalog.Intermediate}},
	}
	id := w.example()
	if _, err := w.svc.SetProjectGoal(w.t.Context(), id, "Cluster", "Run the shop on Kubernetes."); err != nil {
		w.t.Fatalf("SetProjectGoal() error: %v", err)
	}
	return id
}

// Leaving a skill out has to leave it out, also when the person had put it
// on the goal themselves and something else on the goal still builds on it.
func TestLeavingOutAnAddedSkillThatSomethingBuildsOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.kubernetes()
	docker := w.id("Docker")

	if n, ok := w.need(id, "Docker"); !ok || n.Origin != planner.Prerequisite || n.Want != catalog.Intermediate {
		t.Fatalf("Docker on the gap = %+v, %t; want a prerequisite at intermediate", n, ok)
	}
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: docker, Level: catalog.Advanced}); err != nil {
		t.Fatal(err)
	}
	if n, _ := w.need(id, "Docker"); n.Origin != planner.FromPerson || n.Want != catalog.Advanced {
		t.Fatalf("Docker after it was added = %+v, want the person's own at advanced", n)
	}

	out, err := w.svc.DropFromGoal(ctx, id, docker)
	if err != nil {
		t.Fatalf("DropFromGoal() error: %v", err)
	}
	if n, ok := w.need(id, "Docker"); !ok || n.Status != planner.Dropped || w.onPath(id, "Docker") {
		t.Errorf("Docker on the gap = %+v, %t; want it left out and off the path", n, ok)
	}
	if out.Event.Summary != "Docker left out of the plan" || !strings.Contains(out.Event.Details[0], "removed: Docker to ") {
		t.Errorf("event = %+v", out.Event)
	}
	if g := w.view(id).Profile.Goal; len(g.Targets) != 1 || !slices.Equal(g.Dropped, []catalog.SkillID{docker}) {
		t.Errorf("targets = %+v, dropped = %v; want Kubernetes alone, and Docker left out", g.Targets, g.Dropped)
	}
	// The step that builds on it says what it is missing.
	if unmet := w.step(id, "Kubernetes").Unmet; len(unmet) != 1 || unmet[0].Skill != docker {
		t.Errorf("Kubernetes is missing %+v, want Docker", unmet)
	}
	wantInvalid(t, failure(w.svc.DropFromGoal(ctx, id, docker)), "Docker is already left out")

	// Brought back, it is what Kubernetes needs again, no more.
	if _, err := w.svc.RestoreToGoal(ctx, id, docker); err != nil {
		t.Fatal(err)
	}
	if n, _ := w.need(id, "Docker"); n.Origin != planner.Prerequisite || n.Want != catalog.Intermediate || !w.onPath(id, "Docker") {
		t.Errorf("Docker after it was brought back = %+v", n)
	}
}

func TestAGoalHoldsFortySkills(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()

	var all []catalog.SkillID
	for s := range w.catalog.Skills() {
		all = append(all, s.ID)
	}
	if len(all) < 50 {
		t.Fatalf("the catalog has %d skills, and this test needs fifty", len(all))
	}

	// An advisor that names more skills than a goal holds is cut short.
	for _, skill := range all[:50] {
		w.advisor.reading.Targets = append(w.advisor.reading.Targets, learning.Target{Skill: skill, Level: catalog.Beginner})
	}
	if _, err := w.svc.SetProjectGoal(ctx, id, "Everything", "All of it."); err != nil {
		t.Fatalf("SetProjectGoal() error: %v", err)
	}
	targets := w.view(id).Profile.Goal.Targets
	if len(targets) != 40 || targets[39].Skill != all[39] {
		t.Fatalf("the goal holds %d skills, want the first 40 of the answer", len(targets))
	}

	// A full goal takes no more skills. What is on it can still change.
	wantInvalid(t, failure(w.svc.AddToGoal(ctx, id, planner.Target{Skill: all[45], Level: catalog.Beginner})), "A goal holds up to 40 skills")
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: all[0], Level: catalog.Advanced}); err != nil {
		t.Errorf("AddToGoal() for a skill that is on the goal: error = %v", err)
	}
	if got := w.view(id).Profile.Goal.Targets; len(got) != 40 || got[0].Level != catalog.Advanced {
		t.Errorf("after the change: %d skills, the first at %v", len(got), got[0].Level)
	}

	// The same limit holds for a draft.
	draft := func(n int) learning.Draft {
		var d learning.Draft
		for _, skill := range all[:n] {
			d.Targets = append(d.Targets, planner.Target{Skill: skill, Level: catalog.Beginner})
		}
		return d
	}
	if _, err := w.svc.Preview(draft(40)); err != nil {
		t.Errorf("Preview() of 40 skills: error = %v", err)
	}
	_, err := w.svc.Preview(draft(41))
	wantInvalid(t, err, "A goal holds up to 40 skills")
}

// A stored goal can stop making sense: a database written by another
// version of the program may name a skill this one does not have. Such a
// goal must not lock the profile.
func TestAGoalThatCannotBePlanned(t *testing.T) {
	t.Parallel()

	t.Run("is replaced by a new goal", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		w.store.tamper(id, func(p *learning.Profile) { p.Goal.Targets[0].Skill = 999999 })

		if _, err := w.svc.View(ctx, id); err == nil {
			t.Fatal("View() of a goal with an unknown skill: no error")
		}
		// A change that keeps the goal fails as a whole.
		_, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: w.id("Figma"), Level: catalog.Beginner})
		if _, input := errors.AsType[*learning.InvalidError](err); err == nil || input {
			t.Errorf("SetSkill() error = %v, want a failure that is not the person's doing", err)
		}
		if p, err := w.svc.Profile(ctx, id); err != nil || p.Level(w.id("Figma")) != catalog.None {
			t.Errorf("the failed change was saved in part: Figma at %v, %v", p.Level(w.id("Figma")), err)
		}

		out, err := w.svc.SetPresetGoal(ctx, id, "stack-go")
		if err != nil {
			t.Fatalf("SetPresetGoal() error: %v", err)
		}
		if plan := w.plan(id); len(plan.Steps) == 0 || out.Event.Summary != "Goal set: "+w.view(id).Profile.Goal.Title {
			t.Errorf("after the new goal: %d steps, event %+v", len(plan.Steps), out.Event)
		}
	})

	t.Run("is repaired by the change that fixes it", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		w.store.tamper(id, func(p *learning.Profile) { p.Goal.Pace = planner.Pace{} })

		if _, err := w.svc.View(ctx, id); !errors.Is(err, planner.ErrPace) {
			t.Fatalf("View() of a goal without a pace: error = %v, want ErrPace", err)
		}
		out, err := w.svc.SetPace(ctx, id, planner.DefaultPace, 0)
		if err != nil {
			t.Fatalf("SetPace() error: %v", err)
		}
		// There was no plan to compare with, so the event sums up the new one.
		if got := out.Event.Details; len(got) != 3 || got[0] != "9 steps, 266h of study." {
			t.Errorf("event details = %q", got)
		}
		if plan := w.plan(id); len(plan.Steps) != 9 {
			t.Errorf("after the repair: %d steps, want 9", len(plan.Steps))
		}
	})
}

// Text is measured in characters, not bytes, and each limit is the last
// length that is accepted.
func TestTextStaysWithinItsLimits(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")
	w.advisor.reading = learning.Interpretation{Targets: []learning.Target{{Skill: golang, Level: catalog.Beginner}}}
	long := func(n int) string { return strings.Repeat("é", n) }

	tests := []struct {
		what  string
		limit int
		send  func(text string) error
	}{
		{"The name", 80, func(text string) error {
			_, err := w.svc.CreateProfile(ctx, text, "")
			return err
		}},
		{"The headline", 140, func(text string) error {
			_, err := w.svc.CreateProfile(ctx, "Sam Field", text)
			return err
		}},
		{"The title", 120, func(text string) error {
			return failure(w.svc.SetProjectGoal(ctx, id, text, "A service in Go."))
		}},
		{"The description", 2000, func(text string) error {
			return failure(w.svc.SetProjectGoal(ctx, id, "", text))
		}},
		{"The note", 280, func(text string) error {
			return failure(w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour, Note: text}))
		}},
	}
	for _, tt := range tests {
		// One after the other: they share a profile.
		if err := tt.send(long(tt.limit)); err != nil {
			t.Errorf("%s of %d characters: error = %v", tt.what, tt.limit, err)
		}
		wantInvalid(t, tt.send(long(tt.limit+1)), tt.what+" is too long")
	}
}

// What a person types is stored as text and nothing else: no bytes that are
// not characters, no control codes.
func TestTextIsCleaned(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()

	p, err := w.svc.CreateProfile(ctx, "  Sam\x00\tFie\xffld\x1b ", "Back\u0085end developer")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Sam Field" || p.Headline != "Back end developer" {
		t.Errorf("name = %q, headline = %q", p.Name, p.Headline)
	}

	w.advisor.reading = learning.Interpretation{Targets: []learning.Target{{Skill: w.id("Golang"), Level: catalog.Beginner}}}
	if _, err := w.svc.SetProjectGoal(ctx, p.ID, "", " A chat backend.\r\nIn Go.\rWith tests.\x07\n"); err != nil {
		t.Fatal(err)
	}
	if got, want := w.view(p.ID).Profile.Goal.Description, "A chat backend.\nIn Go.\nWith tests."; got != want {
		t.Errorf("description = %q, want %q", got, want)
	}
	_, err = w.svc.CreateProfile(ctx, "\x00\x1b", "")
	wantInvalid(t, err, "The name is required")
}

// The name and the source an advisor gives are input from outside too.
func TestProjectGoalChecksWhatTheAdvisorSaysAboutItself(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()
	golang := []learning.Target{{Skill: w.id("Golang"), Level: catalog.Beginner}}

	w.advisor.reading = learning.Interpretation{
		Title:   " " + strings.Repeat("t", 200),
		Targets: golang,
		By:      learning.Provenance{Source: learning.FromModel, Model: strings.Repeat("m", 200), Notice: "Cut\x00 short."},
	}
	out, err := w.svc.SetProjectGoal(ctx, id, "", "A service in Go.")
	if err != nil {
		t.Fatal(err)
	}
	g := w.view(id).Profile.Goal
	wantBy := learning.Provenance{Source: learning.FromModel, Model: strings.Repeat("m", 79) + "…", Notice: "Cut short."}
	if g.Title != strings.Repeat("t", 119)+"…" || g.By != wantBy {
		t.Errorf("title = %q\nby = %+v", g.Title, g.By)
	}
	if got, want := out.Event.Details[0], "The description was read by "+wantBy.Model+"."; got != want {
		t.Errorf("event detail = %q, want %q", got, want)
	}

	// An answer that does not say where it came from is not credited to a
	// model.
	w.advisor.reading = learning.Interpretation{Targets: golang, By: learning.Provenance{Source: "oracle", Model: "delphi"}}
	out, err = w.svc.SetProjectGoal(ctx, id, "", "A service in Go.")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := w.view(id).Profile.Goal.By, (learning.Provenance{Source: learning.FromRules}); got != want {
		t.Errorf("by = %+v, want %+v", got, want)
	}
	if got, want := out.Event.Details[0], "The description was matched against the catalog by rules."; got != want {
		t.Errorf("event detail = %q, want %q", got, want)
	}
}
