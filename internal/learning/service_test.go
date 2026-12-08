package learning_test

import (
	"errors"
	"math"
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

const hour = time.Hour

// wantInvalid checks that err tells the person what was wrong with their
// input, and that it says so in the expected words.
func wantInvalid(t *testing.T, err error, part string) {
	t.Helper()
	bad, ok := errors.AsType[*learning.InvalidError](err)
	if !ok {
		t.Fatalf("error = %v, want an InvalidError that explains the input", err)
	}
	if !strings.Contains(bad.Reason, part) {
		t.Errorf("reason = %q, want it to contain %q", bad.Reason, part)
	}
}

func TestCreateProfile(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()

	p, err := w.svc.CreateProfile(ctx, "  Sam   Field ", " Backend developer\n")
	if err != nil {
		t.Fatalf("CreateProfile() error: %v", err)
	}
	if p.Name != "Sam Field" || p.Headline != "Backend developer" || p.ID == uuid.Nil() || !p.Created.Equal(w.clock.now) {
		t.Errorf("CreateProfile() = %+v", p)
	}

	_, err = w.svc.CreateProfile(ctx, "   ", "")
	wantInvalid(t, err, "The name is required")
	_, err = w.svc.CreateProfile(ctx, strings.Repeat("x", 81), "")
	wantInvalid(t, err, "The name is too long")

	list, err := w.svc.Profiles(ctx)
	if err != nil || len(list) != 1 || list[0].ID != p.ID {
		t.Errorf("Profiles() = %+v, %v; want the one profile", list, err)
	}
	if err := w.svc.DeleteProfile(ctx, p.ID); err != nil {
		t.Fatalf("DeleteProfile() error: %v", err)
	}
	if _, err := w.svc.Profile(ctx, p.ID); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Profile() after the delete: error = %v, want ErrNotFound", err)
	}
}

func TestSkillsOnTheProfile(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	p, err := w.svc.CreateProfile(ctx, "Sam Field", "")
	if err != nil {
		t.Fatal(err)
	}
	python := w.id("Python")

	bad := []struct {
		name  string
		known learning.Known
		want  string
	}{
		{"a skill outside the catalog", learning.Known{Skill: 999999, Level: catalog.Beginner}, "not in the catalog"},
		{"no level", learning.Known{Skill: python}, "Pick a level"},
		{"a level that does not exist", learning.Known{Skill: python, Level: 42}, "Pick a level"},
		{"negative years", learning.Known{Skill: python, Level: catalog.Beginner, Years: -1}, "between 0 and 60"},
		{"years that are not a number", learning.Known{Skill: python, Level: catalog.Beginner, Years: math.NaN()}, "between 0 and 60"},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			wantInvalid(t, failure(w.svc.SetSkill(ctx, p.ID, tt.known)), tt.want)
		})
	}

	for _, k := range []learning.Known{
		{Skill: python, Level: catalog.Beginner, Years: 1},
		{Skill: w.id("SQL"), Level: catalog.Advanced, Years: 6},
		{Skill: python, Level: catalog.Intermediate, Years: 2}, // replaces the first
	} {
		if _, err := w.svc.SetSkill(ctx, p.ID, k); err != nil {
			t.Fatalf("SetSkill(%+v) error: %v", k, err)
		}
	}
	got := w.view(p.ID).Profile
	want := []learning.Known{
		{Skill: python, Level: catalog.Intermediate, Years: 2},
		{Skill: w.id("SQL"), Level: catalog.Advanced, Years: 6},
	}
	if !slices.Equal(got.Skills, want) {
		t.Errorf("skills = %+v\nwant     %+v", got.Skills, want)
	}
	if got.Level(python) != catalog.Intermediate || got.Level(w.id("Rust")) != catalog.None {
		t.Errorf("Level() = %v for Python and %v for Rust", got.Level(python), got.Level(w.id("Rust")))
	}

	if _, err := w.svc.RemoveSkill(ctx, p.ID, python); err != nil {
		t.Fatalf("RemoveSkill() error: %v", err)
	}
	wantInvalid(t, failure(w.svc.RemoveSkill(ctx, p.ID, python)), "Python is not on the profile")
	if got := w.view(p.ID); len(got.Profile.Skills) != 1 || got.Plan != nil {
		t.Errorf("after the removal: %d skills, plan %v", len(got.Profile.Skills), got.Plan)
	}
}

func TestSkillLookup(t *testing.T) {
	t.Parallel()
	w := newWorld(t)

	for text, want := range map[string]string{
		"go":      "Golang",
		" React ": "React.js",
		"k8s":     "Kubernetes",
	} {
		if got, err := w.svc.Skill(text); err != nil || got.Name != want {
			t.Errorf("Skill(%q) = %q, %v; want %q", text, got.Name, err, want)
		}
	}
	golang := w.id("Golang")
	if got, err := w.svc.Skill("  " + strconv.Itoa(int(golang)) + " "); err != nil || got.ID != golang {
		t.Errorf("Skill(the ID of Go) = %+v, %v", got, err)
	}

	_, err := w.svc.Skill("  ")
	wantInvalid(t, err, "Name a skill")
	_, err = w.svc.Skill("COBOL")
	wantInvalid(t, err, `"COBOL" is not a skill in the catalog`)
	_, err = w.svc.Skill("424242")
	wantInvalid(t, err, "is not a skill in the catalog")
}

// The plan the README and the demo show: a front-end developer who wants
// to become a Go backend developer.
func TestTheExamplePlan(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.goBackend()
	plan := w.plan(id)

	if len(plan.Steps) != 9 || plan.Effort != 266*hour || plan.Saved != 44*hour || plan.Left != plan.Effort {
		t.Fatalf("plan: %d steps, %v effort, %v saved, %v left; want 9, 266h, 44h, 266h",
			len(plan.Steps), plan.Effort, plan.Saved, plan.Left)
	}
	first := plan.Steps[0]
	if first.Key() != w.key("Golang", catalog.Intermediate) || first.Effort != 51*hour || !first.Ready() || first.Covered() {
		t.Errorf("first step = %+v", first)
	}
	if plan.Progress() != 0 || plan.Reached() || plan.Finish.IsZero() || plan.Budget != nil || plan.Drift != nil {
		t.Errorf("a fresh plan: progress %v, reached %t, finish %v, budget %v, drift %v",
			plan.Progress(), plan.Reached(), plan.Finish, plan.Budget, plan.Drift)
	}
	if plan.Count(planner.Missing) == 0 || plan.Count(planner.Partial) == 0 || plan.Count(planner.Met) == 0 {
		t.Errorf("the gap should hold missing, partial and met skills: %+v", plan.Needs)
	}
	for i, step := range plan.Steps {
		if step.Slot.Left != step.Left || step.Slot.End.IsZero() || step.Late || step.Brief != nil {
			t.Errorf("step %d: %+v", i, step)
		}
	}

	e := w.last(id)
	want := []string{
		"9 steps, 266h of study.",
		"44h shorter because of what is already known.",
		"At 1h 30m on weekdays it ends on " + phrase.Date(plan.Finish) + ".",
	}
	if e.Kind != learning.GoalSet || e.Summary != "Goal set: Go backend developer" || !slices.Equal(e.Details, want) {
		t.Errorf("event = %+v\nwant details %q", e, want)
	}
}

// Someone who studies exactly as planned sees the finish stay where it is.
// Someone who does more sees it come closer.
func TestStudyingAtThePaceKeepsTheFinish(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	planned := w.plan(id).Finish
	golang := w.id("Golang")

	session := learning.Session{Skill: golang, Spent: 90 * time.Minute, Note: "  Tour of   Go "}
	if _, err := w.svc.LogSession(ctx, id, session); err != nil {
		t.Fatalf("LogSession() error: %v", err)
	}
	plan := w.plan(id)
	if got := plan.Steps[0]; got.Spent != 90*time.Minute || got.Left != 49*hour+30*time.Minute {
		t.Errorf("first step: %v spent, %v left", got.Spent, got.Left)
	}
	if plan.Finish != planned || plan.Calendar.Used != 90*time.Minute || plan.Spent != 90*time.Minute {
		t.Errorf("after today's share: finish %v (was %v), %v used today, %v spent", plan.Finish, planned, plan.Calendar.Used, plan.Spent)
	}
	if got := plan.Progress(); got <= 0 || got >= 0.01 {
		t.Errorf("Progress() = %v, want a little above zero", got)
	}

	e := w.last(id)
	want := []string{
		"Golang to intermediate: 1h 30m of 51h done.",
		"Your note: Tour of Go",
		"1h 30m less to study: 264h 30m left, down from 266h.",
	}
	if e.Kind != learning.SessionLogged || e.Summary != "1h 30m logged for Golang" || !slices.Equal(e.Details, want) {
		t.Errorf("event = %+v\nwant details %q", e, want)
	}
	stored := w.view(id).Profile.Goal.Sessions
	if len(stored) != 1 || stored[0].Day != monday || stored[0].Note != "Tour of Go" {
		t.Errorf("sessions = %+v", stored)
	}

	if _, err := w.svc.LogSession(ctx, id, session); err != nil {
		t.Fatal(err)
	}
	if got := w.plan(id).Finish; got >= planned {
		t.Errorf("after a second session on the same day the finish is %v, want before %v", got, planned)
	}
	if e := w.last(id); !strings.HasPrefix(e.Details[len(e.Details)-1], "The finish moves 1 day earlier") {
		t.Errorf("event details = %q", e.Details)
	}
}

func TestLogSessionChecksItsInput(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	tests := []struct {
		name    string
		session learning.Session
		want    string
	}{
		{"no time", learning.Session{Skill: golang}, "between 1 minute and 16h"},
		{"more than a day holds", learning.Session{Skill: golang, Spent: 17 * hour}, "between 1 minute and 16h"},
		{"a skill outside the catalog", learning.Session{Skill: 999999, Spent: hour}, "not in the catalog"},
		{"a skill that is not on the path", learning.Session{Skill: w.id("Figma"), Spent: hour}, "Figma is not a step of the path"},
		{"a day that has not come", learning.Session{Skill: golang, Spent: hour, Day: monday.AddDays(1)}, "has not come yet"},
		{"a note that is too long", learning.Session{Skill: golang, Spent: hour, Note: strings.Repeat("x", 300)}, "The note is too long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantInvalid(t, failure(w.svc.LogSession(ctx, id, tt.session)), tt.want)
		})
	}
	if n := len(w.view(id).Profile.Goal.Sessions); n != 0 {
		t.Errorf("%d sessions were stored, want none", n)
	}

	// A session for an earlier day is filed where it belongs.
	w.clock.skipDays(2)
	for _, day := range []planner.Day{monday.AddDays(2), monday} {
		if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour, Day: day}); err != nil {
			t.Fatal(err)
		}
	}
	got := w.view(id).Profile.Goal.Sessions
	if len(got) != 2 || got[0].Day != monday || got[1].Day != monday.AddDays(2) {
		t.Errorf("sessions = %+v, want the older one first", got)
	}
}

// Nobody touches the plan, a study day goes by, and the finish has moved.
// Reading shows that; the next change writes it into the history.
func TestASkippedDayMovesTheFinish(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	planned := w.plan(id).Finish

	w.clock.skipDays(1)
	plan := w.plan(id)
	if plan.Drift == nil || plan.Finish <= planned {
		t.Fatalf("a day later: drift %v, finish %v (was %v)", plan.Drift, plan.Finish, planned)
	}
	if d := plan.Drift; d.Kind != learning.CalendarMoved || d.Summary != "1 day went by since the plan was last touched" ||
		len(d.Details) != 1 || !strings.HasPrefix(d.Details[0], "The finish moves 1 day later, from "+phrase.Date(planned)) {
		t.Errorf("drift = %+v", d)
	}
	if n := len(w.events(id)); n != 1 {
		t.Fatalf("looking at the plan wrote to its history: %d events", n)
	}

	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: w.id("Golang"), Spent: 90 * time.Minute}); err != nil {
		t.Fatal(err)
	}
	events := w.events(id)
	if len(events) != 3 || events[1].Kind != learning.CalendarMoved || events[2].Kind != learning.SessionLogged {
		t.Fatalf("history = %+v, want the goal, the day that went by and the session", events)
	}
	// The session is measured against today's plan: it is not blamed for
	// the day before.
	if last := events[2].Details; slices.ContainsFunc(last, func(line string) bool { return strings.Contains(line, "later") }) {
		t.Errorf("the session's event blames it for the delay: %q", last)
	}
	if got := w.plan(id); got.Drift != nil {
		t.Errorf("drift is still pending after a change: %+v", got.Drift)
	}

	// A weekend is no study time at this pace: the plan does not move.
	w.clock.now = time.Date(2026, time.December, 12, 9, 0, 0, 0, time.UTC) // Saturday
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: w.id("Figma"), Level: catalog.Beginner}); err != nil {
		t.Fatal(err)
	}
	w.clock.skipDays(1)
	if got := w.plan(id); got.Drift != nil {
		t.Errorf("a Sunday moved a weekday plan: %+v", got.Drift)
	}
}

func TestFinishingAStep(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	// Forty hours over three days, written down on the third.
	w.clock.skipDays(2)
	wednesday := monday.AddDays(2)
	for i, spent := range []time.Duration{16 * hour, 16 * hour, 8 * hour} {
		if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: spent, Day: monday.AddDays(i)}); err != nil {
			t.Fatal(err)
		}
	}
	wantInvalid(t, failure(w.svc.Complete(ctx, id, w.key("Golang", catalog.Advanced))), "The path has changed")
	wantInvalid(t, failure(w.svc.Complete(ctx, id, w.key("Figma", catalog.Beginner))), "The path has changed")

	if _, err := w.svc.Complete(ctx, id, w.key("Golang", catalog.Intermediate)); err != nil {
		t.Fatalf("Complete() error: %v", err)
	}
	v := w.view(id)
	plan := v.Plan

	if v.Profile.Level(golang) != catalog.Intermediate {
		t.Errorf("the profile has Go at %v, want intermediate", v.Profile.Level(golang))
	}
	wantDone := learning.Completion{
		Skill: golang, From: catalog.None, To: catalog.Intermediate,
		Day: wednesday, Spent: 40 * hour, Planned: 51 * hour,
	}
	if done := v.Profile.Goal.Done; len(done) != 1 || done[0] != wantDone {
		t.Errorf("done = %+v, want %+v", done, wantDone)
	}
	if len(plan.Steps) != 8 || plan.Finished != 51*hour || plan.Left != 215*hour {
		t.Errorf("plan: %d steps, %v finished, %v left; want 8, 51h, 215h", len(plan.Steps), plan.Finished, plan.Left)
	}
	if got, want := plan.Progress(), 51.0/266.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("Progress() = %v, want %v", got, want)
	}
	// The second stretch of Go starts from nothing: the forty hours went
	// with the step they were logged for.
	at := slices.IndexFunc(plan.Steps, func(s learning.StepView) bool { return s.Skill == golang })
	if at < 0 || plan.Steps[at].To != catalog.Advanced || plan.Steps[at].Spent != 0 {
		t.Errorf("the second stretch of Go = %+v (at %d)", plan.Steps, at)
	}

	e := w.last(id)
	next := plan.Steps[0]
	want := []string{
		"40h logged, 51h planned.",
		"11h less to study: 215h left, down from 226h.",
	}
	if e.Kind != learning.StepFinished || e.Summary != "Finished Golang to intermediate" || len(e.Details) != 4 ||
		!slices.Equal(e.Details[:2], want) || !strings.HasPrefix(e.Details[2], "The finish moves ") ||
		e.Details[3] != "Next: "+w.catalog.Name(next.Skill)+" to "+next.To.String()+", "+phrase.Hours(next.Left)+" to go." {
		t.Errorf("event = %+v", e)
	}
}

func TestFinishingTheLastStep(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: w.id("Git"), Level: catalog.Advanced}); !errors.Is(err, learning.ErrNoGoal) {
		t.Fatalf("AddToGoal() without a goal: error = %v, want ErrNoGoal", err)
	}

	// A goal of one small step: Git is known at intermediate.
	if _, err := w.svc.Preview(learning.Draft{Targets: []planner.Target{{Skill: w.id("Git"), Level: catalog.Advanced}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.SetPresetGoal(ctx, id, "stack-typescript"); err != nil {
		t.Fatal(err)
	}
	// The example profile already has the whole TypeScript stack.
	plan := w.plan(id)
	if !plan.Reached() || plan.Progress() != 1 || !plan.Finish.IsZero() {
		t.Fatalf("plan = %d steps, progress %v, finish %v; want a goal that is already reached", len(plan.Steps), plan.Progress(), plan.Finish)
	}
	if e := w.last(id); !slices.Equal(e.Details, []string{"Nothing to learn: the profile already meets this goal."}) {
		t.Errorf("event details = %q", e.Details)
	}

	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: w.id("Git"), Level: catalog.Advanced}); err != nil {
		t.Fatal(err)
	}
	if e := w.last(id); len(e.Details) < 3 || e.Details[0] != "1 step added: Git to advanced." || !strings.HasPrefix(e.Details[2], "The plan now ends on ") {
		t.Errorf("event details = %q", e.Details)
	}
	if _, err := w.svc.Complete(ctx, id, w.key("Git", catalog.Advanced)); err != nil {
		t.Fatal(err)
	}
	e := w.last(id)
	if got := e.Details[len(e.Details)-1]; got != "That was the last step: the goal is reached." {
		t.Errorf("last detail = %q", got)
	}
	if !slices.Contains(e.Details, "Nothing is left to study.") {
		t.Errorf("event details = %q", e.Details)
	}
	if plan := w.plan(id); !plan.Reached() || plan.Progress() != 1 {
		t.Errorf("after the last step: %d steps, progress %v", len(plan.Steps), plan.Progress())
	}
}

// Saying "I am not that far after all" puts the step back, with the time
// that had been logged for it.
func TestLoweringALevelReopensTheStep(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	golang := w.id("Golang")

	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: 10 * hour}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Complete(ctx, id, w.key("Golang", catalog.Intermediate)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: golang, Level: catalog.Beginner}); err != nil {
		t.Fatal(err)
	}

	v := w.view(id)
	if len(v.Profile.Goal.Done) != 0 {
		t.Errorf("done = %+v, want the finished step forgotten", v.Profile.Goal.Done)
	}
	first := v.Plan.Steps[0]
	if first.Key() != w.key("Golang", catalog.Intermediate) || first.From != catalog.Beginner || first.Spent != 10*hour {
		t.Errorf("first step = %+v, want Go from beginner to intermediate with 10h logged", first)
	}
	if e := w.last(id); e.Kind != learning.ProfileChanged || e.Summary != "Golang set to beginner on the profile" ||
		!strings.HasPrefix(e.Details[0], "1 step added: Golang to intermediate.") {
		t.Errorf("event = %+v", e)
	}

	// Taking the skill off the profile altogether does the same.
	if _, err := w.svc.Complete(ctx, id, w.key("Golang", catalog.Intermediate)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.RemoveSkill(ctx, id, golang); err != nil {
		t.Fatal(err)
	}
	if v := w.view(id); len(v.Profile.Goal.Done) != 0 || v.Plan.Steps[0].From != catalog.None {
		t.Errorf("after taking Go off: done %+v, first step %+v", v.Profile.Goal.Done, v.Plan.Steps[0])
	}

	// An edit that does not touch the plan stays out of its history.
	before := len(w.events(id))
	if _, err := w.svc.SetSkill(ctx, id, learning.Known{Skill: w.id("Figma"), Level: catalog.Expert}); err != nil {
		t.Fatal(err)
	}
	if after := len(w.events(id)); after != before {
		t.Errorf("an unrelated skill added %d events", after-before)
	}
}

func TestChangingTheGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	kubernetes, postgres := w.id("Kubernetes"), w.id("PostgreSQL")

	need := func(skill catalog.SkillID) (planner.Need, bool) {
		needs := w.plan(id).Needs
		i := slices.IndexFunc(needs, func(n planner.Need) bool { return n.Skill == skill })
		if i < 0 {
			return planner.Need{}, false
		}
		return needs[i], true
	}
	onPath := func(skill catalog.SkillID) bool {
		return slices.ContainsFunc(w.plan(id).Steps, func(s learning.StepView) bool { return s.Skill == skill })
	}

	// Add a skill, then change the level asked of it.
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: kubernetes, Level: catalog.Beginner}); err != nil {
		t.Fatalf("AddToGoal() error: %v", err)
	}
	if n, ok := need(kubernetes); !ok || n.Origin != planner.FromPerson || n.Want != catalog.Beginner || !onPath(kubernetes) {
		t.Errorf("Kubernetes on the gap = %+v, %t", n, ok)
	}
	if e := w.last(id); e.Kind != learning.SkillAdded || e.Summary != "Kubernetes added to the goal at beginner" ||
		e.Details[0] != "1 step added: Kubernetes to beginner." || !strings.Contains(e.Details[1], "more to study") {
		t.Errorf("event = %+v", e)
	}
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: kubernetes, Level: catalog.Intermediate}); err != nil {
		t.Fatal(err)
	}
	if n, _ := need(kubernetes); n.Want != catalog.Intermediate {
		t.Errorf("Kubernetes is wanted at %v, want intermediate", n.Want)
	}
	// The history says what happened: the skill was there, and the level
	// asked of it moved.
	if e := w.last(id); e.Kind != learning.SkillAdded || e.Summary != "The goal now asks for Kubernetes at intermediate, not beginner" {
		t.Errorf("event = %+v", e)
	}
	// Asking for what the goal says already changes nothing, and is not
	// written down as a change.
	before := len(w.events(id))
	wantInvalid(t, failure(w.svc.AddToGoal(ctx, id, planner.Target{Skill: kubernetes, Level: catalog.Intermediate})),
		"The goal already asks for Kubernetes at intermediate.")
	if got := len(w.events(id)); got != before {
		t.Errorf("the history has %d events after a change that was refused, want %d", got, before)
	}
	wantInvalid(t, failure(w.svc.AddToGoal(ctx, id, planner.Target{Skill: kubernetes})), "Pick a level")
	wantInvalid(t, failure(w.svc.AddToGoal(ctx, id, planner.Target{Skill: 999999, Level: catalog.Beginner})), "not in the catalog")

	// What the person added, the person takes away for good.
	if _, err := w.svc.DropFromGoal(ctx, id, kubernetes); err != nil {
		t.Fatalf("DropFromGoal() error: %v", err)
	}
	if _, ok := need(kubernetes); ok || onPath(kubernetes) {
		t.Error("Kubernetes is still part of the goal")
	}

	// What the goal asks for stays on the gap, marked as left out.
	if _, err := w.svc.DropFromGoal(ctx, id, postgres); err != nil {
		t.Fatal(err)
	}
	if n, ok := need(postgres); !ok || n.Status != planner.Dropped || onPath(postgres) {
		t.Errorf("PostgreSQL on the gap = %+v, %t", n, ok)
	}
	if e := w.last(id); e.Kind != learning.SkillDropped || e.Summary != "PostgreSQL left out of the plan" ||
		e.Details[0] != "1 step removed: PostgreSQL to intermediate." || !strings.Contains(e.Details[1], "less to study") {
		t.Errorf("event = %+v", e)
	}
	wantInvalid(t, failure(w.svc.DropFromGoal(ctx, id, postgres)), "PostgreSQL is already left out")
	wantInvalid(t, failure(w.svc.DropFromGoal(ctx, id, w.id("Figma"))), "Figma is not part of this goal")

	if _, err := w.svc.RestoreToGoal(ctx, id, postgres); err != nil {
		t.Fatalf("RestoreToGoal() error: %v", err)
	}
	if n, _ := need(postgres); n.Status == planner.Dropped || !onPath(postgres) {
		t.Errorf("PostgreSQL after it was brought back = %+v", n)
	}
	if e := w.last(id); e.Kind != learning.SkillRestored || e.Details[0] != "1 step added: PostgreSQL to intermediate." {
		t.Errorf("event = %+v", e)
	}
	wantInvalid(t, failure(w.svc.RestoreToGoal(ctx, id, postgres)), "PostgreSQL was not left out")

	// Adding a skill that was left out brings it back as well: at the
	// level the goal asked for all along...
	if _, err := w.svc.DropFromGoal(ctx, id, postgres); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: postgres, Level: catalog.Intermediate}); err != nil {
		t.Fatal(err)
	}
	if n, _ := need(postgres); n.Status == planner.Dropped || n.Want != catalog.Intermediate || !onPath(postgres) {
		t.Errorf("PostgreSQL after it was added again = %+v", n)
	}
	if e := w.last(id); e.Summary != "PostgreSQL back on the plan" || e.Details[0] != "1 step added: PostgreSQL to intermediate." {
		t.Errorf("event = %+v", e)
	}
	// ...or at another one.
	if _, err := w.svc.DropFromGoal(ctx, id, postgres); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: postgres, Level: catalog.Beginner}); err != nil {
		t.Fatal(err)
	}
	if n, _ := need(postgres); n.Status == planner.Dropped || n.Want != catalog.Beginner || n.Origin != planner.FromGoal {
		t.Errorf("PostgreSQL after it was added again = %+v", n)
	}
	if e := w.last(id); e.Summary != "The goal now asks for PostgreSQL at beginner, not intermediate" {
		t.Errorf("event = %+v", e)
	}
}

// A goal that is set begins: what was logged for the one before goes with
// it. The goal a profile already has is therefore not set a second time,
// which is what a form sent twice asks for.
func TestTheSameGoalIsNotSetTwice(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: w.id("Golang"), Spent: 2 * hour}); err != nil {
		t.Fatal(err)
	}
	before := w.view(id).Profile.Goal

	wantInvalid(t, failure(w.svc.SetPresetGoal(ctx, id, "go-backend-developer")), "Go backend developer is the goal of this profile already.")
	after := w.view(id).Profile.Goal
	if len(after.Sessions) != 1 || len(after.Events) != len(before.Events) || !after.Set.Equal(before.Set) {
		t.Errorf("the goal after it was set again: %d sessions, %d events, set at %v; want it as it was: 1, %d, %v",
			len(after.Sessions), len(after.Events), after.Set, len(before.Events), before.Set)
	}

	// Another goal in between, and the first one starts from nothing.
	if _, err := w.svc.SetPresetGoal(ctx, id, "stack-rust"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.SetPresetGoal(ctx, id, "go-backend-developer"); err != nil {
		t.Fatalf("SetPresetGoal() after another goal: %v", err)
	}
	if g := w.view(id).Profile.Goal; len(g.Sessions) != 0 || g.Preset != "go-backend-developer" {
		t.Errorf("the goal after it was chosen anew: %d sessions towards %q", len(g.Sessions), g.Preset)
	}
}

func TestPinningASkill(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	docker := w.id("Docker")

	if _, err := w.svc.Pin(ctx, id, docker); err != nil {
		t.Fatalf("Pin() error: %v", err)
	}
	if first := w.plan(id).Steps[0]; first.Skill != docker || !first.Pinned {
		t.Errorf("first step = %+v, want Docker, pinned", first)
	}
	if e := w.last(id); e.Kind != learning.OrderChanged || e.Summary != "Docker moved to the front" ||
		!slices.Equal(e.Details, []string{"The steps that stay come in a different order."}) {
		t.Errorf("event = %+v", e)
	}
	wantInvalid(t, failure(w.svc.Pin(ctx, id, w.id("Figma"))), "Figma is not a step of the path")

	// Leaving a pinned skill out unpins it.
	if _, err := w.svc.Pin(ctx, id, w.id("PostgreSQL")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.DropFromGoal(ctx, id, w.id("PostgreSQL")); err != nil {
		t.Fatal(err)
	}
	if got := w.view(id).Profile.Goal.First; !slices.Equal(got, []catalog.SkillID{docker}) {
		t.Errorf("pinned = %v, want Docker alone", got)
	}

	if _, err := w.svc.Unpin(ctx, id, docker); err != nil {
		t.Fatalf("Unpin() error: %v", err)
	}
	if first := w.plan(id).Steps[0]; first.Skill != w.id("Golang") || first.Pinned {
		t.Errorf("first step = %+v, want Go back in front", first)
	}
	wantInvalid(t, failure(w.svc.Unpin(ctx, id, docker)), "Docker was not moved to the front")
}

func TestPaceAndDeadline(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	before := w.plan(id).Finish

	fast := planner.Pace{PerDay: 3 * hour, Days: planner.EveryDay}
	deadline := monday.AddDays(30)
	if _, err := w.svc.SetPace(ctx, id, fast, deadline); err != nil {
		t.Fatalf("SetPace() error: %v", err)
	}
	plan := w.plan(id)
	if plan.Finish >= before || plan.Calendar.Pace != fast {
		t.Errorf("finish %v (was %v) at pace %+v", plan.Finish, before, plan.Calendar.Pace)
	}
	// Thirty-one days of three hours are 93 of the 266 hours.
	b := plan.Budget
	if b == nil || b.OnTrack() || b.Available != 93*hour || b.Short != 173*hour || b.Required <= fast.PerDay {
		t.Fatalf("budget = %+v", b)
	}
	if last := plan.Steps[len(plan.Steps)-1]; !last.Late || plan.Steps[0].Late {
		t.Errorf("late: first step %t, last step %t; want false and true", plan.Steps[0].Late, last.Late)
	}
	e := w.last(id)
	if e.Kind != learning.PaceChanged || e.Summary != "Pace set to 3h on every day, to be done by 6 Jan 2027" ||
		len(e.Details) != 1 || !strings.Contains(e.Details[0], "earlier") {
		t.Errorf("event = %+v", e)
	}

	wantInvalid(t, failure(w.svc.SetPace(ctx, id, planner.Pace{PerDay: 5 * time.Minute, Days: planner.Workdays}, 0)), "Pick at least one study day")
	wantInvalid(t, failure(w.svc.SetPace(ctx, id, fast, monday.AddDays(-1))), "A deadline of 6 Dec 2026 comes before the plan starts, on 7 Dec 2026")
	wantInvalid(t, failure(w.svc.SetPace(ctx, id, fast, monday.AddDays(3661))), "more than ten years away")
	// Today and ten years from today are the two ends of what is accepted.
	for _, day := range []planner.Day{monday.AddDays(3660), monday} {
		if _, err := w.svc.SetPace(ctx, id, fast, day); err != nil {
			t.Errorf("SetPace() with %v as the deadline: error = %v", day, err)
		}
	}
	if b := w.plan(id).Budget; b == nil || b.Deadline != monday || b.Available != 3*hour {
		t.Errorf("budget for a deadline of today = %+v, want the three hours of today", b)
	}
	// A pace is kept in whole minutes.
	if _, err := w.svc.SetPace(ctx, id, planner.Pace{PerDay: 3*hour + 20*time.Second, Days: planner.EveryDay}, deadline); err != nil {
		t.Fatal(err)
	}
	if got := w.view(id).Profile.Goal; got.Pace != fast || got.Deadline != deadline {
		t.Errorf("pace = %+v by %v, want %+v by %v", got.Pace, got.Deadline, fast, deadline)
	}

	// The pace is the person's: it carries over to the next goal. The
	// deadline belonged to the goal and does not.
	if _, err := w.svc.SetPresetGoal(ctx, id, "stack-rust"); err != nil {
		t.Fatal(err)
	}
	if g := w.view(id).Profile.Goal; g.Pace != fast || !g.Deadline.IsZero() || g.Kind != learning.StackGoal || g.Preset != "stack-rust" {
		t.Errorf("the next goal = %+v", g)
	}
	if plan := w.plan(id); plan.Budget != nil {
		t.Errorf("a goal without a deadline has budget %+v", plan.Budget)
	}
	wantInvalid(t, failure(w.svc.SetPresetGoal(ctx, id, "no-such-goal")), "There is no ready-made goal")
}

// A deadline is what the rest of the path is measured against. Once nothing
// is left to study there is nothing to measure, whenever the deadline was:
// a goal that is reached is not on track for a day that has gone by.
func TestADeadlineIsForWhatIsLeft(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()
	git := w.id("Git")
	// The example profile has the whole TypeScript stack, and Git at
	// intermediate: one step is left.
	if _, err := w.svc.SetPresetGoal(ctx, id, "stack-typescript"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.AddToGoal(ctx, id, planner.Target{Skill: git, Level: catalog.Advanced}); err != nil {
		t.Fatal(err)
	}
	deadline := monday.AddDays(60)
	if _, err := w.svc.SetPace(ctx, id, planner.DefaultPace, deadline); err != nil {
		t.Fatal(err)
	}
	plan := w.plan(id)
	if len(plan.Steps) != 1 || plan.Budget == nil || !plan.Budget.OnTrack() || plan.Budget.Deadline != deadline {
		t.Fatalf("plan = %d steps with budget %+v, want one step that fits before the deadline", len(plan.Steps), plan.Budget)
	}

	// The planned time goes in, a few hours a day. The step stays open
	// until the person says they are there, and nothing is left to fit.
	for left := plan.Left; left > 0; left -= min(left, 4*hour) {
		if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: git, Spent: min(left, 4*hour)}); err != nil {
			t.Fatal(err)
		}
		w.clock.skipDays(1)
	}
	if plan := w.plan(id); len(plan.Steps) != 1 || plan.Left != 0 || plan.Budget != nil {
		t.Errorf("with the time in: %d steps, %v left, budget %+v; want one open step, nothing left and no budget", len(plan.Steps), plan.Left, plan.Budget)
	}

	// The deadline goes by, and then the step is done.
	w.clock.skipDays(90)
	if _, err := w.svc.Complete(ctx, id, w.key("Git", catalog.Advanced)); err != nil {
		t.Fatal(err)
	}
	plan = w.plan(id)
	if !plan.Reached() || plan.Budget != nil {
		t.Errorf("after the last step: reached %t, budget %+v; want a reached goal with nothing measured", plan.Reached(), plan.Budget)
	}
	if got := w.view(id).Profile.Goal.Deadline; got != deadline {
		t.Errorf("the goal's deadline is %v, want it kept as %v", got, deadline)
	}
}

func TestProjectGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()
	golang, postgres := w.id("Golang"), w.id("PostgreSQL")
	const description = "A chat backend in Go.\r\nMessages are kept in PostgreSQL."

	// The answer of a model is input from outside. What does not hold up
	// is dropped: a skill named twice, one that does not exist, a level
	// that does not exist.
	w.advisor.reading = learning.Interpretation{
		Title: "Chat backend",
		Targets: []learning.Target{
			{Skill: golang, Level: catalog.Intermediate, Reason: " The service   is written in Go. "},
			{Skill: golang, Level: catalog.Expert},
			{Skill: 999999, Level: catalog.Beginner},
			{Skill: w.id("Redis"), Level: 42},
			{Skill: w.id("Docker")},
			{Skill: postgres, Level: catalog.Beginner, Reason: strings.Repeat("x", 500)},
		},
		By: learning.Provenance{Source: learning.FromModel, Model: "test-model"},
	}
	if _, err := w.svc.SetProjectGoal(ctx, id, "", description); err != nil {
		t.Fatalf("SetProjectGoal() error: %v", err)
	}
	g := w.view(id).Profile.Goal
	want := []learning.Target{
		{Skill: golang, Level: catalog.Intermediate, Reason: "The service is written in Go."},
		{Skill: postgres, Level: catalog.Beginner, Reason: strings.Repeat("x", 279) + "…"},
	}
	if g.Kind != learning.ProjectGoal || g.Title != "Chat backend" || !slices.Equal(g.Targets, want) ||
		g.Description != "A chat backend in Go.\nMessages are kept in PostgreSQL." || g.By != w.advisor.reading.By {
		t.Errorf("goal = %+v", g)
	}
	if e := w.last(id); e.Summary != "Goal set: Chat backend" || e.Details[0] != "The description was read by test-model." {
		t.Errorf("event = %+v", e)
	}

	// When the rules answered, the history says so, and why.
	w.advisor.reading.By = learning.Provenance{Source: learning.FromRules, Notice: "The model did not answer in time."}
	if _, err := w.svc.SetProjectGoal(ctx, id, "  Chat,   again ", description); err != nil {
		t.Fatal(err)
	}
	if g := w.view(id).Profile.Goal; g.Title != "Chat, again" || g.By.Source != learning.FromRules {
		t.Errorf("goal = %+v", g)
	}
	if e := w.last(id); e.Details[0] != "The description was matched against the catalog by rules. The model did not answer in time." {
		t.Errorf("event details = %q", e.Details)
	}

	asked := w.advisor.interpreted
	wantInvalid(t, failure(w.svc.SetProjectGoal(ctx, id, "", "  ")), "The description is required")
	wantInvalid(t, failure(w.svc.SetProjectGoal(ctx, id, strings.Repeat("x", 121), description)), "The title is too long")
	if _, err := w.svc.SetProjectGoal(ctx, uuid.New(), "", description); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("SetProjectGoal() for an unknown profile: error = %v, want ErrNotFound", err)
	}
	if w.advisor.interpreted != asked {
		t.Errorf("the advisor was asked %d times for input that was never going to be used", w.advisor.interpreted-asked)
	}

	// An answer without a usable skill changes nothing. The person is told
	// who looked, because a description the rules can place nothing in may
	// be one a model reads well.
	const nothing = "Nothing in that description matches a skill in the catalog. " +
		"Name the languages and tools the project uses, or pick a ready-made goal."
	for _, tt := range []struct {
		by   learning.Provenance
		want string
	}{
		{learning.Provenance{}, nothing},
		{learning.Provenance{Source: learning.FromModel, Model: "test-model"}, nothing},
		{learning.Provenance{Source: learning.FromRules, Notice: " The model did not\nanswer in time. "},
			nothing + " The model did not answer in time."},
	} {
		w.advisor.reading = learning.Interpretation{Targets: []learning.Target{{Skill: 999999, Level: catalog.Beginner}}, By: tt.by}
		err := failure(w.svc.SetProjectGoal(ctx, id, "", "Something with a blockchain."))
		if bad, ok := errors.AsType[*learning.InvalidError](err); !ok || bad.Reason != tt.want {
			t.Errorf("SetProjectGoal() with nothing usable from %+v: error = %v, want an InvalidError that says %q", tt.by, err, tt.want)
		}
	}
	down := errors.New("the advisor is down")
	w.advisor.err = down
	if _, err := w.svc.SetProjectGoal(ctx, id, "", description); !errors.Is(err, down) || !errors.Is(err, learning.ErrAdvisor) {
		t.Errorf("SetProjectGoal() error = %v, want ErrAdvisor around the advisor's own", err)
	}
	if g := w.view(id).Profile.Goal; g.Title != "Chat, again" {
		t.Errorf("a failed attempt replaced the goal: %+v", g)
	}

	// Without a title from anyone, the goal still has a name.
	w.advisor.err = nil
	w.advisor.reading = learning.Interpretation{Targets: []learning.Target{{Skill: golang, Level: catalog.Beginner}}}
	if _, err := w.svc.SetProjectGoal(ctx, id, "", description); err != nil {
		t.Fatal(err)
	}
	if g := w.view(id).Profile.Goal; g.Title != "My project" {
		t.Errorf("title = %q, want a default", g.Title)
	}
}

func TestBrief(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()
	key := w.key("Golang", catalog.Intermediate)

	w.advisor.briefing = learning.Briefing{
		Focus:    "  Start with   the tour. ",
		Practice: []string{"Build a command-line tool.", "  ", "Write a table-driven test.", "3", "4", "5", "6", "7"},
		DoneWhen: []string{strings.Repeat("x", 700)},
		By:       learning.Provenance{Source: learning.FromModel, Model: "test-model"},
	}
	b, err := w.svc.Brief(ctx, id, key, false)
	if err != nil {
		t.Fatalf("Brief() error: %v", err)
	}
	if b.Skill != key.Skill || b.From != catalog.None || b.To != catalog.Intermediate || !b.At.Equal(w.clock.now) {
		t.Errorf("briefing is filed under %+v", b)
	}
	if b.Focus != "Start with the tour." || len(b.Practice) != 6 || b.Practice[1] != "Write a table-driven test." {
		t.Errorf("briefing = %+v", b)
	}
	if got := []rune(b.DoneWhen[0]); len(got) != 600 || got[599] != '…' {
		t.Errorf("a long line was cut to %d characters ending in %q", len(got), string(got[len(got)-1:]))
	}
	if req := w.advisor.lastBrief; req.Goal != "Go backend developer" || req.Step.Key() != key || req.Step.Effort != 51*hour {
		t.Errorf("the advisor was asked about %+v", req)
	}

	// Advice is kept: a second look does not ask again, a fresh one does.
	if again, err := w.svc.Brief(ctx, id, key, false); err != nil || again.Focus != b.Focus || w.advisor.briefed != 1 {
		t.Errorf("second Brief() = %+v, %v after %d questions", again, err, w.advisor.briefed)
	}
	if got := w.plan(id).Steps[0].Brief; got == nil || got.Focus != b.Focus {
		t.Errorf("the step shows %+v", got)
	}
	w.advisor.briefing.Focus = "Read the specification."
	if fresh, err := w.svc.Brief(ctx, id, key, true); err != nil || fresh.Focus != "Read the specification." || w.advisor.briefed != 2 {
		t.Errorf("fresh Brief() = %+v, %v after %d questions", fresh, err, w.advisor.briefed)
	}
	if n := len(w.view(id).Profile.Goal.Briefs); n != 1 {
		t.Errorf("%d briefings are kept for one step", n)
	}

	_, err = w.svc.Brief(ctx, id, w.key("Figma", catalog.Beginner), false)
	wantInvalid(t, err, "Figma to beginner is not a step of the path")

	w.advisor.briefing = learning.Briefing{Focus: " "}
	if _, err := w.svc.Brief(ctx, id, key, true); !errors.Is(err, learning.ErrAdvisor) {
		t.Errorf("Brief() with an empty answer: error = %v, want ErrAdvisor", err)
	}
	down := errors.New("the advisor is down")
	w.advisor.err = down
	if _, err := w.svc.Brief(ctx, id, key, true); !errors.Is(err, down) || !errors.Is(err, learning.ErrAdvisor) {
		t.Errorf("Brief() error = %v, want ErrAdvisor around the advisor's own", err)
	}
	if got := w.plan(id).Steps[0].Brief; got == nil || got.Focus != "Read the specification." {
		t.Errorf("a failed question replaced the advice that was kept: %+v", got)
	}
}

func TestGoalUseCasesNeedAGoalAndAProfile(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.example()
	golang := w.id("Golang")

	calls := map[string]func(uuid.UUID) error{
		"AddToGoal": func(id uuid.UUID) error {
			return failure(w.svc.AddToGoal(ctx, id, planner.Target{Skill: golang, Level: catalog.Beginner}))
		},
		"DropFromGoal":  func(id uuid.UUID) error { return failure(w.svc.DropFromGoal(ctx, id, golang)) },
		"RestoreToGoal": func(id uuid.UUID) error { return failure(w.svc.RestoreToGoal(ctx, id, golang)) },
		"Pin":           func(id uuid.UUID) error { return failure(w.svc.Pin(ctx, id, golang)) },
		"Unpin":         func(id uuid.UUID) error { return failure(w.svc.Unpin(ctx, id, golang)) },
		"SetPace":       func(id uuid.UUID) error { return failure(w.svc.SetPace(ctx, id, planner.DefaultPace, 0)) },
		"LogSession": func(id uuid.UUID) error {
			return failure(w.svc.LogSession(ctx, id, learning.Session{Skill: golang, Spent: hour}))
		},
		"Complete": func(id uuid.UUID) error { return failure(w.svc.Complete(ctx, id, w.key("Golang", catalog.Beginner))) },
		"Brief": func(id uuid.UUID) error {
			_, err := w.svc.Brief(ctx, id, w.key("Golang", catalog.Beginner), false)
			return err
		},
	}
	for name, call := range calls {
		if err := call(id); !errors.Is(err, learning.ErrNoGoal) {
			t.Errorf("%s() without a goal: error = %v, want ErrNoGoal", name, err)
		}
		if err := call(uuid.New()); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("%s() for an unknown profile: error = %v, want ErrNotFound", name, err)
		}
	}
	if _, err := w.svc.View(ctx, uuid.New()); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("View() for an unknown profile: error = %v, want ErrNotFound", err)
	}
}

// A draft is the whole service in one question: skills and a goal in, a
// plan out, nothing stored.
func TestPreview(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	stored := w.plan(w.goBackend())
	skills := w.view(w.example()).Profile.Skills

	v, err := w.svc.Preview(learning.Draft{Skills: skills, Preset: "go-backend-developer"})
	if err != nil {
		t.Fatalf("Preview() error: %v", err)
	}
	if v.Plan == nil || len(v.Plan.Steps) != len(stored.Steps) || v.Plan.Effort != stored.Effort || v.Plan.Finish != stored.Finish || v.Today != monday {
		t.Errorf("Preview() = %+v, want the plan the stored profile has", v.Plan)
	}

	start, deadline := monday.AddDays(7), monday.AddDays(14)
	v, err = w.svc.Preview(learning.Draft{
		Targets:  []planner.Target{{Skill: w.id("Redis"), Level: catalog.Beginner}},
		Pace:     planner.Pace{PerDay: 2 * hour, Days: planner.EveryDay},
		Start:    start,
		Deadline: deadline,
	})
	if err != nil {
		t.Fatalf("Preview() error: %v", err)
	}
	// Redis takes 15h to intermediate, so 6h to beginner: three days.
	if p := v.Plan; v.Today != start || len(p.Steps) != 1 || p.Effort != 6*hour || p.Finish != start.AddDays(2) ||
		p.Budget == nil || !p.Budget.OnTrack() || p.Budget.SpareDays != 5 {
		t.Errorf("Preview() = today %v, plan %+v, budget %+v", v.Today, p, p.Budget)
	}
	if list, err := w.svc.Profiles(t.Context()); err != nil || len(list) != 2 {
		t.Errorf("Profiles() = %d, %v; a preview must not store anything", len(list), err)
	}

	redis := planner.Target{Skill: w.id("Redis"), Level: catalog.Beginner}
	bad := []struct {
		name  string
		draft learning.Draft
		want  string
	}{
		{"no goal", learning.Draft{Skills: skills}, "A plan needs a goal"},
		{"two goals", learning.Draft{Preset: "stack-go", Targets: []planner.Target{redis}}, "not both"},
		{"an unknown preset", learning.Draft{Preset: "stack-cobol"}, "There is no ready-made goal"},
		{"a skill listed twice", learning.Draft{Targets: []planner.Target{redis, redis}}, "Redis is listed twice"},
		{"a skill known twice", learning.Draft{Preset: "stack-go", Skills: []learning.Known{
			{Skill: redis.Skill, Level: catalog.Expert}, {Skill: redis.Skill, Level: catalog.Beginner},
		}}, "Redis is listed twice"},
		{"a target without a level", learning.Draft{Targets: []planner.Target{{Skill: redis.Skill}}}, "Pick a level"},
		{"too many targets", learning.Draft{Targets: slices.Repeat([]planner.Target{redis}, 41)}, "up to 40 skills"},
		{"a skill without a level", learning.Draft{Skills: []learning.Known{{Skill: redis.Skill}}, Preset: "stack-go"}, "Pick a level"},
		{"a pace nobody keeps", learning.Draft{Preset: "stack-go", Pace: planner.Pace{PerDay: 20 * hour, Days: planner.EveryDay}}, "Pick at least one study day"},
		{"a deadline before the start", learning.Draft{Preset: "stack-go", Start: start, Deadline: monday}, "comes before the plan starts, on 14 Dec 2026"},
		{"a deadline too far away", learning.Draft{Preset: "stack-go", Deadline: monday.AddDays(3661)}, "more than ten years away"},
		{"a start too far ahead", learning.Draft{Preset: "stack-go", Start: monday.AddDays(3661)}, "more than ten years away from today"},
		{"a start too far back", learning.Draft{Preset: "stack-go", Start: monday.AddDays(-3661)}, "more than ten years away from today"},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			_, err := w.svc.Preview(tt.draft)
			wantInvalid(t, err, tt.want)
		})
	}
}

func TestHistoryIsBounded(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	id := w.goBackend()

	for range 210 {
		if _, err := w.svc.LogSession(ctx, id, learning.Session{Skill: w.id("Golang"), Spent: time.Minute}); err != nil {
			t.Fatal(err)
		}
	}
	events := w.events(id)
	if len(events) != 200 || events[0].Kind != learning.SessionLogged {
		t.Errorf("history holds %d events starting with %q; want the newest 200", len(events), events[0].Kind)
	}
}
