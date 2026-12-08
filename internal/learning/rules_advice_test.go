package learning_test

import (
	"slices"
	"testing"
	"time"

	answers "github.com/williangf/skillpath/internal/advisor" // these tests have an advisor of their own
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
)

// The rules write their advice from the catalog's own words, and the service
// keeps a piece of advice up to a length. Every step of every ready-made goal
// is asked about here, so that no note in the catalog grows long enough for
// the advice to be cut off in the middle of a sentence.
func TestAdviceFromTheRulesIsKeptWhole(t *testing.T) {
	t.Parallel()
	c, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error: %v", err)
	}
	rules := answers.NewRules(c)
	today := &clock{now: time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)}
	svc := learning.NewService(c, &memory{}, rules, today.Now)
	ctx := t.Context()

	var asked int
	for preset := range c.Presets() {
		p, err := svc.CreateExample(ctx)
		if err != nil {
			t.Fatalf("CreateExample() error: %v", err)
		}
		if _, err := svc.SetPresetGoal(ctx, p.ID, preset.ID); err != nil {
			t.Fatalf("SetPresetGoal(%q) error: %v", preset.ID, err)
		}
		v, err := svc.View(ctx, p.ID)
		if err != nil {
			t.Fatalf("View() with the goal %q: error: %v", preset.ID, err)
		}
		for _, step := range v.Plan.Steps {
			asked++
			kept, err := svc.Brief(ctx, p.ID, step.Key(), false)
			if err != nil {
				t.Errorf("%s, %s: Brief() error: %v", preset.ID, c.Name(step.Skill), err)
				continue
			}
			written, err := rules.Brief(ctx, learning.BriefRequest{Goal: v.Profile.Goal.Title, Step: step.Step})
			if err != nil {
				t.Fatalf("%s, %s: the rules' own Brief() error: %v", preset.ID, c.Name(step.Skill), err)
			}
			if kept.Focus != written.Focus || !slices.Equal(kept.Practice, written.Practice) || !slices.Equal(kept.DoneWhen, written.DoneWhen) {
				t.Errorf("%s, %s: the advice was not kept as the rules wrote it:\n got: %q %q %q\nwant: %q %q %q", preset.ID, c.Name(step.Skill),
					kept.Focus, kept.Practice, kept.DoneWhen, written.Focus, written.Practice, written.DoneWhen)
			}
		}
	}
	if asked < 80 {
		t.Errorf("only %d steps were asked about: the ready-made goals have more", asked)
	}
}
