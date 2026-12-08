package learning_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// Raising a level on the profile says the same thing as marking a step
// done, and has to leave the same record: the time that was logged goes with
// the step it was logged for, not to the next stretch of the skill.
func TestRaisingALevelFinishesItsSteps(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: 10 * hour}); err != nil {
		t.Fatal(err)
	}

	// One level up is still inside the first stretch. Nothing is finished,
	// and the hours stay where they are.
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: golang, Level: catalog.Beginner}); err != nil {
		t.Fatal(err)
	}
	first := w.step(id, "Golang")
	if first.From != catalog.Beginner || first.To != catalog.Intermediate || first.Spent != 10*hour {
		t.Fatalf("after beginner: the step is %v to %v with %v logged; want beginner to intermediate with 10h", first.From, first.To, first.Spent)
	}
	if done := w.view(id).Profile.Goal.Done; len(done) != 0 {
		t.Fatalf("after beginner: done = %+v, want nothing finished", done)
	}

	out, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: golang, Level: catalog.Intermediate, Years: 1})
	if err != nil {
		t.Fatalf("SetSkill() error: %v", err)
	}
	v := w.view(id)
	want := []learning.Completion{{
		Skill: golang, From: catalog.Beginner, To: catalog.Intermediate,
		Day: monday, Spent: 10 * hour, Planned: first.Effort,
	}}
	if got := v.Profile.Goal.Done; !slices.Equal(got, want) {
		t.Errorf("done = %+v\nwant   %+v", got, want)
	}
	if v.Plan.Finished != first.Effort {
		t.Errorf("finished = %v, want the %v of the step", v.Plan.Finished, first.Effort)
	}
	second := w.step(id, "Golang")
	if second.From != catalog.Intermediate || second.To != catalog.Advanced || second.Spent != 0 {
		t.Errorf("the next stretch of Go: %v to %v with %v logged; want intermediate to advanced, starting from nothing", second.From, second.To, second.Spent)
	}

	next := v.Plan.Steps[0]
	e := out.Event
	if e.Kind != learning.ProfileChanged || e.Summary != "Golang set to intermediate on the profile" || len(e.Details) < 3 ||
		e.Details[0] != "That finishes 1 step: Golang to intermediate." ||
		e.Details[len(e.Details)-1] != "Next: "+w.catalog.Name(next.Skill)+" to "+next.To.String()+", "+phrase.Hours(next.Left)+" to go." {
		t.Errorf("event = %+v", e)
	}
	if slices.ContainsFunc(e.Details, func(line string) bool { return strings.Contains(line, "removed") }) {
		t.Errorf("a finished step is reported as taken off the plan: %q", e.Details)
	}
	if !sameEvent(e, w.last(id)) {
		t.Errorf("the outcome says %+v\nthe history   %+v", e, w.last(id))
	}

	// A level that skips a stretch finishes every stretch below it.
	other := w.goBackend()
	plan := w.plan(other)
	if _, err := w.svc.SetSkill(ctx, other, learning.Known{Skill: golang, Level: catalog.Expert}); err != nil {
		t.Fatal(err)
	}
	v = w.view(other)
	if w.onPath(other, "Golang") || len(v.Profile.Goal.Done) != 2 || v.Plan.Finished != plan.Steps[0].Effort+plan.Steps[8].Effort {
		t.Errorf("after expert: done = %+v, finished %v", v.Profile.Goal.Done, v.Plan.Finished)
	}
	if e := w.last(other); e.Details[0] != "That finishes 2 steps: Golang to intermediate and Golang to advanced." {
		t.Errorf("event details = %q", e.Details)
	}
}

// A step whose time is all logged leaves the hours and the dates alone when
// it is finished. It is finished all the same, and the history says so.
func TestRaisingALevelOnACoveredStepIsPartOfTheHistory(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	docker := w.id("Docker")

	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: docker, Spent: 15 * hour}); err != nil {
		t.Fatal(err)
	}
	out, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: docker, Level: catalog.Intermediate, Years: 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"That finishes 1 step: Docker to intermediate.",
		"The rest of the plan stays as it was.",
		"Next: Golang to intermediate, 51h to go.",
	}
	if e := w.last(id); e.Kind != learning.ProfileChanged || !slices.Equal(e.Details, want) || !sameEvent(e, out.Event) {
		t.Errorf("the newest event = %+v\nthe outcome      = %+v\nwant details %q", e, out.Event, want)
	}
}

// Marking a step done changes the level and nothing else the profile says
// about the skill.
func TestFinishingAStepKeepsTheYears(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.goBackend()
	docker := w.id("Docker")

	if _, err := w.svc.Complete(t.Context(), id, w.key("Docker", catalog.Intermediate)); err != nil {
		t.Fatal(err)
	}
	skills := w.view(id).Profile.Skills
	i := slices.IndexFunc(skills, func(k learning.Known) bool { return k.Skill == docker })
	if want := (learning.Known{Skill: docker, Level: catalog.Intermediate, Years: 1}); i < 0 || skills[i] != want {
		t.Errorf("Docker on the profile = %+v, want %+v", skills, want)
	}
}

// Going back one level reopens the step above it and leaves the ones below
// it finished.
func TestLoweringALevelKeepsWhatLiesBelowIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	for _, level := range []catalog.Level{catalog.Intermediate, catalog.Advanced} {
		if _, err := w.svc.Complete(ctx, id, w.key("Golang", level)); err != nil {
			t.Fatalf("Complete(Go to %v) error: %v", level, err)
		}
	}
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: golang, Level: catalog.Intermediate}); err != nil {
		t.Fatal(err)
	}

	done := w.view(id).Profile.Goal.Done
	if len(done) != 1 || done[0].To != catalog.Intermediate {
		t.Errorf("done = %+v, want the step to intermediate alone", done)
	}
	if step := w.step(id, "Golang"); step.From != catalog.Intermediate || step.To != catalog.Advanced {
		t.Errorf("the open stretch of Go is %v to %v, want intermediate to advanced", step.From, step.To)
	}
}

// Time over the estimate does not turn into negative hours, and the step is
// still the person's to close.
func TestLoggingMoreThanAStepWasPlannedFor(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	docker := w.id("Docker")

	out, err := w.svc.LogSession(ctx, id, learning.Session{Skill: docker, Spent: 16 * hour})
	if err != nil {
		t.Fatal(err)
	}
	wantLog := []string{
		"Docker to intermediate: 16h of 15h done.",
		"The planned time is in. Check yourself against the milestone, then mark the step done.",
		"15h less to study: 251h left, down from 266h.",
	}
	if got := out.Event.Details; len(got) < 3 || !slices.Equal(got[:3], wantLog) {
		t.Errorf("event details = %q\nwant them to start with %q", got, wantLog)
	}
	plan := w.plan(id)
	step := w.step(id, "Docker")
	if step.Spent != 16*hour || step.Left != 0 || !step.Covered() || plan.Left != 251*hour || plan.Spent != 16*hour {
		t.Errorf("step: %v spent, %v left; plan: %v left, %v spent", step.Spent, step.Left, plan.Left, plan.Spent)
	}
	if got := plan.Progress(); got <= 0 || got >= 1 {
		t.Errorf("Progress() = %v, want between 0 and 1", got)
	}

	out, err = w.svc.Complete(ctx, id, w.key("Docker", catalog.Intermediate))
	if err != nil {
		t.Fatal(err)
	}
	wantDone := []string{
		"16h logged, 15h planned.",
		"The rest of the plan stays as it was.",
		"Next: Golang to intermediate, 51h to go.",
	}
	if got := out.Event.Details; !slices.Equal(got, wantDone) {
		t.Errorf("event details = %q\nwant          %q", got, wantDone)
	}
	want := learning.Completion{
		Skill: docker, From: catalog.Beginner, To: catalog.Intermediate,
		Day: monday, Spent: 16 * hour, Planned: 15 * hour,
	}
	if done := w.view(id).Profile.Goal.Done; len(done) != 1 || done[0] != want {
		t.Errorf("done = %+v, want %+v", done, want)
	}
}

func TestADayHoldsTwentyFourHours(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	for _, spent := range []time.Duration{16 * hour, 8 * hour} {
		if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: spent}); err != nil {
			t.Fatalf("LogSession(%v) error: %v", spent, err)
		}
	}
	wantInvalid(t, failure(w.svc.LogSession(ctx, id, learning.Session{Skill: w.id("Docker"), Spent: time.Minute})),
		"more than 24h of study on 7 Dec 2026")

	// The next day starts from nothing, in the log and on the calendar.
	w.clock.skipDays(1)
	if got := w.plan(id).Calendar.Used; got != 0 {
		t.Errorf("study time used on Tuesday = %v, want none: Monday's does not count", got)
	}
	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour}); err != nil {
		t.Errorf("LogSession() on the next day: error = %v", err)
	}
	if got := w.plan(id).Calendar.Used; got != hour {
		t.Errorf("study time used on Tuesday = %v, want the hour just logged", got)
	}
}

// A session is kept in whole minutes.
func TestSessionsAreRoundedToTheMinute(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: 89*time.Minute + 40*time.Second}); err != nil {
		t.Fatal(err)
	}
	if got := w.view(id).Profile.Goal.Sessions; len(got) != 1 || got[0].Spent != 90*time.Minute {
		t.Errorf("sessions = %+v, want one of 1h 30m", got)
	}
	wantInvalid(t, failure(w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: 29 * time.Second})),
		"between 1 minute and 16h")
}

// A day is counted where the clock is. Late in the evening in São Paulo it
// is already tomorrow in UTC, which is how a store hands instants back.
func TestDaysAreCountedWhereTheClockIs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	w.clock.now = time.Date(2026, time.December, 7, 22, 30, 0, 0, time.FixedZone("UTC-3", -3*60*60))
	id := w.goBackend()
	golang := w.id("Golang")

	if got := w.view(id).Today; got != monday {
		t.Fatalf("today = %v, want %v", got, monday)
	}
	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour}); err != nil {
		t.Fatalf("LogSession() on the evening the goal was set: error = %v", err)
	}
	if got := w.view(id).Profile.Goal.Sessions; len(got) != 1 || got[0].Day != monday {
		t.Errorf("sessions = %+v, want one on %v", got, monday)
	}
	wantInvalid(t, failure(w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour, Day: monday.AddDays(-1)})),
		"This goal was set on 7 Dec 2026")
}

// Three days without a change are three days, and the change that comes
// next is told about them.
func TestTheDaysThatWentByAreCounted(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()

	w.clock.skipDays(3) // Thursday
	const summary = "3 days went by since the plan was last touched"
	if d := w.plan(id).Drift; d == nil || d.Summary != summary {
		t.Fatalf("drift = %+v, want %q", d, summary)
	}

	out, err := w.svc.Pin(ctx, id, w.id("Docker"))
	if err != nil {
		t.Fatal(err)
	}
	events := w.events(id)
	if out.Drift == nil || out.Drift.Summary != summary || len(events) != 3 ||
		!sameEvent(*out.Drift, events[1]) || !sameEvent(out.Event, events[2]) {
		t.Errorf("outcome = %+v\nhistory = %+v", out, events)
	}
	if p := w.view(id).Profile; !p.Updated.Equal(w.clock.now) || !p.Created.Before(p.Updated) {
		t.Errorf("the profile was created at %v and last changed at %v; the change was made at %v", p.Created, p.Updated, w.clock.now)
	}

	// On the same day there is nothing more to tell.
	out, err = w.svc.Unpin(ctx, id, w.id("Docker"))
	if err != nil || out.Drift != nil {
		t.Errorf("a second change on the same day: drift %+v, error %v", out.Drift, err)
	}
}

// A profile without a goal has no plan to change. The outcome still says
// what was done.
func TestTheOutcomeWithoutAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.example()

	out, err := w.svc.SetSkill(t.Context(), id, learning.Known{Skill: w.id("Golang"), Level: catalog.Beginner})
	if err != nil {
		t.Fatal(err)
	}
	want := learning.Event{At: w.clock.now, Kind: learning.ProfileChanged, Summary: "Golang set to beginner on the profile"}
	if !sameEvent(out.Event, want) || out.Drift != nil {
		t.Errorf("outcome = %+v, want only %+v", out, want)
	}
}

// aModel signs an answer the way a language model's adapter does.
var aModel = learning.Provenance{Source: learning.FromModel, Model: "test-model"}

// Advice takes a while to write. What happened to the profile in the
// meantime decides what becomes of it.
func TestBriefWhileTheProfileMovesOn(t *testing.T) {
	t.Parallel()

	t.Run("someone else asked first", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "The slow answer.", By: aModel}
		w.advisor.meanwhile = func() {
			w.advisor.briefing.Focus = "The quick answer."
			if _, err := w.svc.Brief(ctx, id, key, false); err != nil {
				t.Errorf("the second Brief() error: %v", err)
			}
		}
		b, err := w.svc.Brief(ctx, id, key, false)
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		kept := w.view(id).Profile.Goal.Briefs
		if b.Focus != "The quick answer." || len(kept) != 1 || kept[0].Focus != b.Focus || w.advisor.briefed != 2 {
			t.Errorf("Brief() = %q, kept %+v after %d questions; want the answer that was kept first", b.Focus, kept, w.advisor.briefed)
		}

		// Someone who asks for a fresh answer gets their own.
		w.advisor.briefing.Focus = "The slow answer."
		w.advisor.meanwhile = func() {
			w.advisor.briefing.Focus = "The quick answer."
			if _, err := w.svc.Brief(ctx, id, key, true); err != nil {
				t.Errorf("the second Brief() error: %v", err)
			}
		}
		b, err = w.svc.Brief(ctx, id, key, true)
		kept = w.view(id).Profile.Goal.Briefs
		if err != nil || b.Focus != "The slow answer." || len(kept) != 1 || kept[0].Focus != b.Focus {
			t.Errorf("fresh Brief() = %q, %v, kept %+v; want the answer to this question", b.Focus, err, kept)
		}
	})

	// The rules write in a model's place when it fails. Their answer is
	// shown, and it does not stand in the way of asking the model again.
	t.Run("the rules answered first", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "What the rules say.", By: learning.Provenance{Source: learning.FromRules, Notice: "The model did not answer."}}
		if _, err := w.svc.Brief(ctx, id, key, false); err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 1 || kept[0].Focus != "What the rules say." {
			t.Fatalf("kept %+v, want the answer of the rules, to be shown", kept)
		}

		w.advisor.briefing = learning.Briefing{Focus: "What the model says.", By: aModel}
		b, err := w.svc.Brief(ctx, id, key, false)
		kept := w.view(id).Profile.Goal.Briefs
		if err != nil || b.Focus != "What the model says." || w.advisor.briefed != 2 || len(kept) != 1 || kept[0].Focus != b.Focus {
			t.Errorf("Brief() after the rules = %q, %v after %d questions, kept %+v; want the model asked again and its answer kept", b.Focus, err, w.advisor.briefed, kept)
		}

		// A fresh answer takes the place of what was there, whoever wrote
		// either: the person asked for it, and it says where it came from.
		w.advisor.briefing = learning.Briefing{Focus: "The rules, on a bad day."}
		b, err = w.svc.Brief(ctx, id, key, true)
		kept = w.view(id).Profile.Goal.Briefs
		if err != nil || b.By.Source != learning.FromRules || len(kept) != 1 || kept[0].Focus != "The rules, on a bad day." {
			t.Errorf("fresh Brief() = %q by %s, %v, kept %+v; want the new answer in place of the model's", b.Focus, b.By.Source, err, kept)
		}
	})

	// Two people ask while the model is failing for one of them: the
	// answer of the model is the one that stays.
	t.Run("the rules answered meanwhile", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "The model, slowly.", By: aModel}
		w.advisor.meanwhile = func() {
			w.advisor.briefing = learning.Briefing{Focus: "The rules, quickly."}
			if _, err := w.svc.Brief(ctx, id, key, false); err != nil {
				t.Errorf("the second Brief() error: %v", err)
			}
		}
		b, err := w.svc.Brief(ctx, id, key, false)
		kept := w.view(id).Profile.Goal.Briefs
		if err != nil || b.Focus != "The model, slowly." || len(kept) != 1 || kept[0].Focus != b.Focus {
			t.Errorf("Brief() = %q, %v, kept %+v; want the answer of the model", b.Focus, err, kept)
		}
	})

	t.Run("the step was finished", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "Advice for a step that is behind you.", By: aModel}
		w.advisor.meanwhile = func() {
			if _, err := w.svc.Complete(ctx, id, key); err != nil {
				t.Errorf("Complete() error: %v", err)
			}
		}
		_, err := w.svc.Brief(ctx, id, key, false)
		wantInvalid(t, err, "The path changed while the advice was being written")
		if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 0 {
			t.Errorf("advice was kept for a step that is no longer on the path: %+v", kept)
		}
	})

	t.Run("the step starts somewhere else", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "Advice from nothing.", By: aModel}
		w.advisor.meanwhile = func() {
			if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: w.id("Golang"), Level: catalog.Beginner}); err != nil {
				t.Errorf("SetSkill() error: %v", err)
			}
		}
		_, err := w.svc.Brief(ctx, id, key, false)
		wantInvalid(t, err, "The path changed while the advice was being written")
		if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 0 {
			t.Errorf("advice written from nothing was kept for a step that starts at beginner: %+v", kept)
		}
	})

	t.Run("what the person brings along changed", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "You know TypeScript, so skim the types.", By: aModel}
		w.advisor.meanwhile = func() {
			if _, err := w.svc.RemoveSkill(ctx, id, w.id("TypeScript")); err != nil {
				t.Errorf("RemoveSkill() error: %v", err)
			}
		}
		_, err := w.svc.Brief(ctx, id, key, false)
		wantInvalid(t, err, "The path changed while the advice was being written")
		if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 0 {
			t.Errorf("advice for someone who knows TypeScript was kept for someone who does not: %+v", kept)
		}
	})

	// The store is the only thing between a question and its answer, and
	// not everything that writes to it is this service.
	t.Run("the goal is gone", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		id := w.goBackend()

		w.advisor.briefing = learning.Briefing{Focus: "Advice for no goal.", By: aModel}
		w.advisor.meanwhile = func() {
			w.store.tamper(id, func(p *learning.Profile) { p.Goal = nil })
		}
		_, err := w.svc.Brief(t.Context(), id, w.key("Golang", catalog.Intermediate), false)
		wantInvalid(t, err, "The goal changed while the advice was being written")
	})

	t.Run("the goal cannot be planned any more", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()

		w.advisor.briefing = learning.Briefing{Focus: "Advice for a goal that broke.", By: aModel}
		w.advisor.meanwhile = func() {
			w.store.tamper(id, func(p *learning.Profile) { p.Goal.Targets[0].Skill = 999999 })
		}
		b, err := w.svc.Brief(ctx, id, w.key("Golang", catalog.Intermediate), false)
		if _, input := errors.AsType[*learning.InvalidError](err); err == nil || input || errors.Is(err, learning.ErrAdvisor) {
			t.Errorf("Brief() = %+v, %v; want a failure that is neither the person's doing nor the advisor's", b, err)
		}
		if p, err := w.svc.Profile(ctx, id); err != nil || len(p.Goal.Briefs) != 0 {
			t.Errorf("advice was kept on a goal that cannot be planned: %+v, %v", p.Goal.Briefs, err)
		}
	})

	t.Run("the goal could not be planned to begin with", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		id := w.goBackend()
		w.store.tamper(id, func(p *learning.Profile) { p.Goal.Targets[0].Skill = 999999 })

		w.advisor.briefing = learning.Briefing{Focus: "Advice on a step that is on no path.", By: aModel}
		b, err := w.svc.Brief(t.Context(), id, w.key("Golang", catalog.Intermediate), false)
		if _, input := errors.AsType[*learning.InvalidError](err); err == nil || input || errors.Is(err, learning.ErrAdvisor) {
			t.Errorf("Brief() = %+v, %v; want a failure that is neither the person's doing nor the advisor's", b, err)
		}
		if w.advisor.briefed != 0 {
			t.Errorf("the advisor was asked %d times about a path that could not be worked out", w.advisor.briefed)
		}
	})

	// A change that leaves the step where it was is no reason to throw the
	// answer away.
	t.Run("the rest of the path changed", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()
		key := w.key("Golang", catalog.Intermediate)

		w.advisor.briefing = learning.Briefing{Focus: "Still good.", By: aModel}
		w.advisor.meanwhile = func() {
			if _, err := w.svc.DropFromGoal(ctx, id, w.id("Microservices")); err != nil {
				t.Errorf("DropFromGoal() error: %v", err)
			}
		}
		b, err := w.svc.Brief(ctx, id, key, false)
		if kept := w.view(id).Profile.Goal.Briefs; err != nil || b.Focus != "Still good." || len(kept) != 1 {
			t.Errorf("Brief() = %q, %v, kept %+v; want the answer kept", b.Focus, err, kept)
		}
	})

	t.Run("the goal was replaced", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()

		w.advisor.briefing = learning.Briefing{Focus: "Advice for a goal that is gone."}
		w.advisor.meanwhile = func() {
			w.clock.now = w.clock.now.Add(time.Minute)
			if _, err := w.svc.SetPresetGoal(ctx, id, "stack-go"); err != nil {
				t.Errorf("SetPresetGoal() error: %v", err)
			}
		}
		_, err := w.svc.Brief(ctx, id, w.key("Golang", catalog.Intermediate), false)
		wantInvalid(t, err, "The goal changed while the advice was being written")
		if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 0 {
			t.Errorf("the new goal was given the advice of the old one: %+v", kept)
		}
	})

	t.Run("the profile was deleted", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		ctx := t.Context()
		id := w.goBackend()

		w.advisor.briefing = learning.Briefing{Focus: "Advice for nobody."}
		w.advisor.meanwhile = func() {
			if err := w.svc.DeleteProfile(ctx, id); err != nil {
				t.Errorf("DeleteProfile() error: %v", err)
			}
		}
		if _, err := w.svc.Brief(ctx, id, w.key("Golang", catalog.Intermediate), false); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("Brief() error = %v, want ErrNotFound", err)
		}
	})
}

// What an advisor says about itself is input from outside like the rest of
// its answer.
func TestBriefSignsTheAnswer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	key := w.key("Golang", catalog.Intermediate)

	tests := []struct {
		name string
		by   learning.Provenance
		want learning.Provenance
	}{
		{
			name: "a model",
			by:   learning.Provenance{Source: learning.FromModel, Model: " test-model\n"},
			want: learning.Provenance{Source: learning.FromModel, Model: "test-model"},
		},
		{
			name: "a model with a name that never ends",
			by:   learning.Provenance{Source: learning.FromModel, Model: strings.Repeat("m", 200)},
			want: learning.Provenance{Source: learning.FromModel, Model: strings.Repeat("m", 79) + "…"},
		},
		{
			name: "the rules, with the reason",
			by:   learning.Provenance{Source: learning.FromRules, Model: "not-asked", Notice: " The model\x00 did not answer.  "},
			want: learning.Provenance{Source: learning.FromRules, Notice: "The model did not answer."},
		},
		{
			name: "nobody",
			by:   learning.Provenance{},
			want: learning.Provenance{Source: learning.FromRules},
		},
		{
			name: "a source that does not exist",
			by:   learning.Provenance{Source: "oracle", Model: "delphi"},
			want: learning.Provenance{Source: learning.FromRules},
		},
	}
	for _, tt := range tests {
		// One after the other: they share a profile and an advisor.
		w.advisor.briefing = learning.Briefing{Focus: "Start with the tour.", By: tt.by}
		b, err := w.svc.Brief(ctx, id, key, true)
		if err != nil {
			t.Fatalf("%s: Brief() error: %v", tt.name, err)
		}
		if b.By != tt.want {
			t.Errorf("%s: signed %+v, want %+v", tt.name, b.By, tt.want)
		}
	}
}

func TestBriefCleansTheAnswer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.goBackend()

	w.advisor.briefing = learning.Briefing{
		Focus:    "Read\x00 the\ttour.\xff",
		Practice: []string{"\x1b[31mBuild\x1b[0m a tool.", "\n"},
	}
	b, err := w.svc.Brief(t.Context(), id, w.key("Golang", catalog.Intermediate), false)
	if err != nil {
		t.Fatal(err)
	}
	if b.Focus != "Read the tour." || !slices.Equal(b.Practice, []string{"[31mBuild[0m a tool."}) {
		t.Errorf("briefing = %q, %q", b.Focus, b.Practice)
	}
}

// The planner is asked for the step as it is: the advice is written for
// where the person stands today.
func TestBriefAsksAboutTheStepAsItStandsToday(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	key := w.key("Golang", catalog.Intermediate)
	w.advisor.briefing = learning.Briefing{Focus: "From nothing.", By: aModel}

	if _, err := w.svc.Brief(ctx, id, key, false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: key.Skill, Level: catalog.Beginner}); err != nil {
		t.Fatal(err)
	}
	// The advice that was kept was written for someone starting from
	// nothing, so it is not shown for the shorter step, and it is asked for
	// again.
	if got := w.step(id, "Golang").Brief; got != nil {
		t.Errorf("the step from beginner shows advice written for a start from nothing: %+v", got)
	}
	w.advisor.briefing = learning.Briefing{Focus: "From beginner.", By: aModel}
	b, err := w.svc.Brief(ctx, id, key, false)
	if err != nil || b.Focus != "From beginner." || b.From != catalog.Beginner || w.advisor.lastBrief.Step.From != catalog.Beginner {
		t.Errorf("Brief() = %+v, %v; the advisor was asked about a step from %v", b, err, w.advisor.lastBrief.Step.From)
	}
	if got := planner.DayOf(b.At); got != monday {
		t.Errorf("the briefing is dated %v, want %v", got, monday)
	}

	// Both are kept, each for the stretch it was written for. Someone who
	// turns out to start from nothing after all finds the first one again,
	// and the model is not asked for what it has already written.
	if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 2 {
		t.Errorf("%d briefings are kept, want one for each stretch that was asked about", len(kept))
	}
	if _, err := w.svc.RemoveSkill(ctx, id, key.Skill); err != nil {
		t.Fatal(err)
	}
	if got := w.step(id, "Golang").Brief; got == nil || got.Focus != "From nothing." {
		t.Errorf("back at the start, the step shows %+v, want the advice written from nothing", got)
	}
	b, err = w.svc.Brief(ctx, id, key, false)
	if err != nil || b.Focus != "From nothing." || w.advisor.briefed != 2 {
		t.Errorf("Brief() = %q, %v after %d questions, want the advice that was kept and no third question", b.Focus, err, w.advisor.briefed)
	}

	// Asked again for the same stretch, the new answer takes the place of
	// the old one and leaves the other stretch alone.
	w.advisor.briefing = learning.Briefing{Focus: "From nothing, once more.", By: aModel}
	if _, err := w.svc.Brief(ctx, id, key, true); err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, b := range w.view(id).Profile.Goal.Briefs {
		kept = append(kept, b.From.String()+": "+b.Focus)
	}
	if want := []string{"beginner: From beginner.", "none: From nothing, once more."}; !slices.Equal(kept, want) {
		t.Errorf("kept %q, want %q", kept, want)
	}
}

// Advice is kept for one stretch of one skill. Asking about another skill,
// or about the same skill up to another level, leaves it where it is.
func TestBriefKeepsEachStretchApart(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	ask := func(skill string, to catalog.Level, focus string) {
		t.Helper()
		w.advisor.briefing = learning.Briefing{Focus: focus, By: aModel}
		if _, err := w.svc.Brief(ctx, id, w.key(skill, to), false); err != nil {
			t.Fatalf("Brief(%s to %v) error: %v", skill, to, err)
		}
	}
	shown := func(skill string) string {
		t.Helper()
		if b := w.step(id, skill).Brief; b != nil {
			return b.Focus
		}
		return ""
	}
	aim := func(skill string, level catalog.Level) {
		t.Helper()
		if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: w.id(skill), Level: level}); err != nil {
			t.Fatalf("AddToGoal(%s at %v) error: %v", skill, level, err)
		}
	}

	// Two skills, each from nothing to intermediate.
	for _, skill := range []string{"Go Testing", "PostgreSQL"} {
		if s := w.step(id, skill); s.From != catalog.None || s.To != catalog.Intermediate {
			t.Fatalf("%s goes from %v to %v: the test needs two steps over the same stretch", skill, s.From, s.To)
		}
	}
	ask("Go Testing", catalog.Intermediate, "Table tests.")
	ask("PostgreSQL", catalog.Intermediate, "Queries first.")
	if got := shown("Go Testing"); got != "Table tests." {
		t.Errorf("Go Testing shows %q after PostgreSQL was asked about, want its own advice", got)
	}

	// The same skill from the same start, up to a level further on.
	aim("PostgreSQL", catalog.Advanced)
	if s := w.step(id, "PostgreSQL"); s.From != catalog.None || s.To != catalog.Advanced {
		t.Fatalf("PostgreSQL goes from %v to %v: the test needs one step from nothing to advanced", s.From, s.To)
	}
	if got := shown("PostgreSQL"); got != "" {
		t.Errorf("the step to advanced shows advice written for intermediate: %q", got)
	}
	ask("PostgreSQL", catalog.Advanced, "Query plans.")
	aim("PostgreSQL", catalog.Intermediate)
	if got := shown("PostgreSQL"); got != "Queries first." {
		t.Errorf("back at intermediate, PostgreSQL shows %q, want the advice written for that stretch", got)
	}
	if got := w.advisor.briefed; got != 3 {
		t.Errorf("the advisor was asked %d times, want once for each stretch", got)
	}
}

// Advice says what the person brings along: "you know TypeScript, which
// covers part of the way". Once they say they do not know it, the advice is
// not theirs any more.
func TestBriefIsForWhatThePersonBringsAlong(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	key := w.key("Golang", catalog.Intermediate)
	javascript, typescript := w.id("JavaScript"), w.id("TypeScript")

	step := w.step(id, "Golang")
	if len(step.Credits) != 2 {
		t.Fatalf("%d skills make the step shorter: the test needs one that JavaScript and TypeScript both do", len(step.Credits))
	}
	// What the adviser was told is written down by the service, from the
	// step, and not taken from what the adviser says about itself.
	w.advisor.briefing = learning.Briefing{Focus: "You know TypeScript.", By: aModel, Basis: "whatever the adviser says"}
	b, err := w.svc.Brief(ctx, id, key, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := described("Go backend developer", step.Step); b.Basis != want {
		t.Errorf("the advice is kept for\n got: %s\nwant: %s", b.Basis, want)
	}
	if got := w.step(id, "Golang").Brief; got == nil || got.Focus != "You know TypeScript." {
		t.Fatalf("the step shows %+v, want the advice that was just written", got)
	}

	if _, err := w.svc.RemoveSkill(ctx, id, typescript); err != nil {
		t.Fatal(err)
	}
	if got := w.step(id, "Golang").Brief; got != nil {
		t.Errorf("the step shows advice written for someone who knows TypeScript: %+v", got)
	}
	// A model wrote it, and still the next question is a new one.
	w.advisor.briefing = learning.Briefing{Focus: "You know JavaScript.", By: aModel}
	b, err = w.svc.Brief(ctx, id, key, false)
	kept := w.view(id).Profile.Goal.Briefs
	if err != nil || b.Focus != "You know JavaScript." || w.advisor.briefed != 2 {
		t.Errorf("Brief() = %+v, %v after %d questions; want new advice from a second question", b, err, w.advisor.briefed)
	}
	if want := described("Go backend developer", w.step(id, "Golang").Step); b.Basis != want || strings.Contains(want, strconv.Itoa(int(typescript))+"@") {
		t.Errorf("the new advice is kept for\n got: %s\nwant: %s, with JavaScript alone carrying over", b.Basis, want)
	}
	if len(kept) != 1 || kept[0].Focus != "You know JavaScript." {
		t.Errorf("kept %+v, want the new advice in place of the old", kept)
	}

	// A step nothing makes shorter gets advice of its own as well.
	if _, err := w.svc.RemoveSkill(ctx, id, javascript); err != nil {
		t.Fatal(err)
	}
	w.advisor.briefing = learning.Briefing{Focus: "From scratch.", By: aModel}
	if b, err = w.svc.Brief(ctx, id, key, false); err != nil || len(w.step(id, "Golang").Credits) != 0 {
		t.Errorf("Brief() = %+v, %v; want advice for a step that nothing makes shorter", b, err)
	}
	if got := w.step(id, "Golang").Brief; got == nil || got.Focus != "From scratch." {
		t.Errorf("the step shows %+v, want the advice written for someone who brings nothing along", got)
	}
}

// described writes down a step the way the service does beside the advice
// it keeps. The line is stored, so its shape is part of the format of the
// file: advice an earlier version kept is found again only while the shape
// stays what it is here.
func described(goal string, step planner.Step) string {
	why := string(step.Origin)
	if step.Origin == planner.Prerequisite {
		for i, id := range step.NeededBy {
			sep := ","
			if i == 0 {
				sep = ":"
			}
			why += sep + strconv.Itoa(int(id))
		}
	}
	var credits []string
	for _, c := range step.Credits {
		credit := fmt.Sprintf("%d@%s", c.From, c.Level)
		if c.Planned {
			credit += "+planned"
		}
		credits = append(credits, credit)
	}
	return fmt.Sprintf("why=%s effort=%s carries-over=%s goal=%s", why, step.Effort, strings.Join(credits, ","), goal)
}

// Advice says why a step is on the path, "Kubernetes builds on this", and
// what will carry over by the time it is reached. When either changes, the
// advice is about a step that is no longer there, and the stretch it covers
// is asked about again.
func TestBriefIsForTheStepAsItWasDescribed(t *testing.T) {
	t.Parallel()

	// advise asks for advice on the open stretch of a skill and checks
	// that the step shows it.
	advise := func(t *testing.T, w *world, id uuid.UUID, skill, focus string) learning.StepView {
		t.Helper()
		step := w.step(id, skill)
		w.advisor.briefing = learning.Briefing{Focus: focus, By: aModel}
		b, err := w.svc.Brief(t.Context(), id, step.Key(), false)
		if err != nil {
			t.Fatalf("Brief(%s) error: %v", skill, err)
		}
		if want := described(w.view(id).Profile.Goal.Title, step.Step); b.Basis != want {
			t.Errorf("the advice on %s is kept for\n got: %s\nwant: %s", skill, b.Basis, want)
		}
		if got := w.step(id, skill).Brief; got == nil || got.Focus != focus {
			t.Fatalf("the step shows %+v, want the advice that was just written", got)
		}
		return step
	}
	// again checks that the stretch gets advice of its own when asked.
	again := func(t *testing.T, w *world, id uuid.UUID, skill string) {
		t.Helper()
		asked := w.advisor.briefed
		advise(t, w, id, skill, "Written for the step as it is now.")
		if w.advisor.briefed != asked+1 {
			t.Errorf("the adviser was asked %d times more, want once", w.advisor.briefed-asked)
		}
	}

	t.Run("a step that something builds on becomes an aim of its own", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		id := w.kubernetes()
		if step := advise(t, w, id, "Docker", "Kubernetes builds on this."); step.Origin != planner.Prerequisite {
			t.Fatalf("Docker is on the path as %q: the test needs it there for Kubernetes", step.Origin)
		}

		if _, err := w.svc.AddToGoal(t.Context(), id, planner.Target{Skill: w.id("Docker"), Level: catalog.Intermediate}); err != nil {
			t.Fatal(err)
		}
		step := w.step(id, "Docker")
		if step.Origin != planner.FromPerson {
			t.Fatalf("Docker is on the path as %q: the test needs it there because the person put it there", step.Origin)
		}
		if step.Brief != nil {
			t.Errorf("the step shows advice written for what Kubernetes builds on: %+v", step.Brief)
		}
		again(t, w, id, "Docker")
	})

	t.Run("one of two skills that build on a step is left out", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		django, fastAPI := w.id("Django"), w.id("FastAPI")
		w.advisor.reading = learning.Interpretation{Targets: []learning.Target{
			{Skill: django, Level: catalog.Beginner},
			{Skill: fastAPI, Level: catalog.Beginner},
		}}
		id := w.example()
		if _, err := w.svc.SetProjectGoal(t.Context(), id, "Two services", "One in Django and one in FastAPI."); err != nil {
			t.Fatal(err)
		}
		step := advise(t, w, id, "Python", "Django and FastAPI build on this.")
		if step.Origin != planner.Prerequisite || len(step.NeededBy) != 2 {
			t.Fatalf("Python is on the path as %q for %v: the test needs it there for both frameworks", step.Origin, step.NeededBy)
		}

		if _, err := w.svc.DropFromGoal(t.Context(), id, fastAPI); err != nil {
			t.Fatal(err)
		}
		step = w.step(id, "Python")
		if !slices.Equal(step.NeededBy, []catalog.SkillID{django}) {
			t.Fatalf("Python is there for %v: the test needs Django alone to build on it now", step.NeededBy)
		}
		if step.Brief != nil {
			t.Errorf("the step shows advice that speaks of FastAPI: %+v", step.Brief)
		}
		again(t, w, id, "Python")
	})

	// What builds on a step is the reason for it only when nothing else
	// is. A step the goal asks for keeps its advice when something that
	// builds on it is left out.
	t.Run("a skill that builds on an aim of the goal is left out", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		id := w.goBackend()
		step := advise(t, w, id, "Golang", "Interfaces first.")
		goTesting := w.id("Go Testing")
		if step.Origin != planner.FromGoal || !slices.Contains(step.NeededBy, goTesting) {
			t.Fatalf("Golang is on the path as %q for %v: the test needs the goal to ask for it and Go Testing to build on it", step.Origin, step.NeededBy)
		}

		if _, err := w.svc.DropFromGoal(t.Context(), id, goTesting); err != nil {
			t.Fatal(err)
		}
		step = w.step(id, "Golang")
		if slices.Contains(step.NeededBy, goTesting) {
			t.Fatalf("Go Testing still builds on Golang: %v", step.NeededBy)
		}
		if step.Brief == nil || step.Brief.Focus != "Interfaces first." {
			t.Errorf("the step shows %+v, want the advice it had", step.Brief)
		}
	})

	t.Run("a skill that was to carry over is known by now", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		id := w.example()
		if _, err := w.svc.SetPresetGoal(t.Context(), id, "devops-engineer"); err != nil {
			t.Fatal(err)
		}
		pipelines := w.id("CI/CD")
		step := advise(t, w, id, "GitHub Actions", "By then you will know CI/CD.")
		if len(step.Credits) != 1 || step.Credits[0].From != pipelines || !step.Credits[0].Planned {
			t.Fatalf("what carries over to GitHub Actions: %+v; the test needs CI/CD alone, learned earlier on the path", step.Credits)
		}
		level := step.Credits[0].Level

		if _, err := w.svc.SetSkill(t.Context(), id, learning.Known{Skill: pipelines, Level: level}); err != nil {
			t.Fatal(err)
		}
		step = w.step(id, "GitHub Actions")
		if len(step.Credits) != 1 || step.Credits[0].From != pipelines || step.Credits[0].Level != level || step.Credits[0].Planned {
			t.Fatalf("what carries over to GitHub Actions: %+v; the test needs CI/CD alone, at the same level and known today", step.Credits)
		}
		if step.Brief != nil {
			t.Errorf("the step shows advice written before CI/CD was known: %+v", step.Brief)
		}
		again(t, w, id, "GitHub Actions")
	})
}

func TestBriefingEmpty(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		b    learning.Briefing
		want bool
	}{
		{"nothing", learning.Briefing{}, true},
		{"who wrote it and nothing else", learning.Briefing{Skill: 5, To: catalog.Beginner, By: aModel}, true},
		{"white space", learning.Briefing{Focus: " \n\t"}, true},
		{"bytes that are no text", learning.Briefing{Focus: "\x00\xff"}, true},
		{"empty lines of practice", learning.Briefing{Practice: []string{"", " "}}, true},
		{"empty checks", learning.Briefing{DoneWhen: []string{"\n"}}, true},
		{"a focus", learning.Briefing{Focus: "Interfaces."}, false},
		{"one thing to do", learning.Briefing{Practice: []string{"", "Build a tool."}}, false},
		{"one check", learning.Briefing{DoneWhen: []string{"Your tests pass."}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.b.Empty(); got != tt.want {
				t.Errorf("Empty() = %t, want %t", got, tt.want)
			}
		})
	}
}
