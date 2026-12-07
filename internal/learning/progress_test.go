package learning_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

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

		w.advisor.briefing = learning.Briefing{Focus: "The slow answer."}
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
	w.advisor.briefing = learning.Briefing{Focus: "From nothing."}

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
	w.advisor.briefing = learning.Briefing{Focus: "From beginner."}
	b, err := w.svc.Brief(ctx, id, key, false)
	if err != nil || b.Focus != "From beginner." || b.From != catalog.Beginner || w.advisor.lastBrief.Step.From != catalog.Beginner {
		t.Errorf("Brief() = %+v, %v; the advisor was asked about a step from %v", b, err, w.advisor.lastBrief.Step.From)
	}
	if kept := w.view(id).Profile.Goal.Briefs; len(kept) != 1 {
		t.Errorf("%d briefings are kept for one step, want the newer one alone", len(kept))
	}
	if got := planner.DayOf(b.At); got != monday {
		t.Errorf("the briefing is dated %v, want %v", got, monday)
	}
}
