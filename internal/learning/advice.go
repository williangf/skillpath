package learning

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// Advisor is the part of the service that reads free text and writes
// advice. A language model does that best. Because a model can be slow,
// unreachable or wrong, an implementation has to say which answers came
// from one, and the service checks every answer before it uses it.
//
// An implementation is asked by many requests at once, and has to return
// when the context it is given is done: nothing else ends a call that goes
// on for too long.
type Advisor interface {
	// Interpret turns a project described in a person's own words into
	// the skills it takes, chosen from the catalog.
	Interpret(ctx context.Context, project Project) (Interpretation, error)

	// Brief explains how to go about one step of a path.
	Brief(ctx context.Context, req BriefRequest) (Briefing, error)
}

// Source says what produced an answer.
type Source string

// The two things that can answer.
const (
	FromModel Source = "model" // a language model
	FromRules Source = "rules" // the catalog's own rules, without a model
)

// Provenance says where an answer came from, so that it can be shown next
// to the answer.
type Provenance struct {
	Source Source
	Model  string // the model that answered, when one did
	Notice string // why no model answered, in words for the person
}

// Project is something to build, in the words of the person who wants to
// build it.
type Project struct {
	Title       string // may be empty
	Description string
}

// Interpretation is what a project takes: the skills from the catalog, the
// level each is needed at, and why.
type Interpretation struct {
	Title   string // a short name for the project, when it came without one
	Targets []Target
	By      Provenance
}

// BriefRequest asks for advice on one step.
type BriefRequest struct {
	Goal string // what the person is working towards
	Step planner.Step
}

// basis writes down what a request tells an adviser beyond the stretch it
// is about: why the step is on the path, the study time it takes, what
// carries over from other skills, and what the person is working towards.
// Two requests about one stretch have the same basis when advice written
// for one reads right for the other.
func (r BriefRequest) basis() string {
	step := r.Step
	var b strings.Builder
	fmt.Fprintf(&b, "why=%s", step.Origin)
	if step.Origin == planner.Prerequisite {
		// What builds on a step is the reason for it only when nothing
		// else is: a step the goal asks for is there for the goal.
		for i, id := range step.NeededBy {
			sep := ","
			if i == 0 {
				sep = ":"
			}
			fmt.Fprintf(&b, "%s%d", sep, id)
		}
	}
	fmt.Fprintf(&b, " effort=%s carries-over=", step.Effort)
	for i, c := range step.Credits {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%d@%s", c.From, c.Level)
		if c.Planned {
			b.WriteString("+planned")
		}
	}
	b.WriteString(" goal=" + r.Goal)
	return b.String()
}

// Briefing is advice on one step: where to put the effort given what the
// person already knows, things to build, and how to tell the step is done.
type Briefing struct {
	Skill    catalog.SkillID
	From, To catalog.Level

	Focus    string   // what to concentrate on and what can be skimmed
	Practice []string // things to build or do
	DoneWhen []string // checks the person can run on themselves

	// Basis is what the adviser was told about the step when the advice
	// was written, apart from the stretch: why the step is on the path,
	// the study time it takes and what carries over from other skills.
	// Advice speaks of all of it ("you know TypeScript", "Docker builds on
	// this"), so it is shown only while the step would still be described
	// the same way.
	Basis string

	By Provenance
	At time.Time
}

// Empty reports whether the advice says nothing once it is brought into
// bounds: no focus, nothing to practise and nothing to check.
func (b Briefing) Empty() bool {
	return shorten(b.Focus) == "" && len(tidy(b.Practice)) == 0 && len(tidy(b.DoneWhen)) == 0
}
