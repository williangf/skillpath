package learning

import (
	"context"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// Advisor is the part of the service that reads free text and writes
// advice. A language model does that best. Because a model can be slow,
// unreachable or wrong, an implementation has to say which answers came
// from one, and the service checks every answer before it uses it.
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

// Briefing is advice on one step: where to put the effort given what the
// person already knows, things to build, and how to tell the step is done.
type Briefing struct {
	Skill    catalog.SkillID
	From, To catalog.Level

	Focus    string   // what to concentrate on and what can be skimmed
	Practice []string // things to build or do
	DoneWhen []string // checks the person can run on themselves

	By Provenance
	At time.Time
}
