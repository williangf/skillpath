// Package learning holds what the service is for: people, what they know,
// the goal they set, and their progress towards it.
//
// It stores facts only. The gap, the path and the calendar are worked out
// from those facts by package planner each time they are asked for, so a
// plan can never disagree with the profile it belongs to.
package learning

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// Errors a caller can test for.
var (
	ErrNotFound = errors.New("learning: no such profile")
	ErrNoGoal   = errors.New("learning: the profile has no goal yet")

	// ErrAdvisor reports that the advisor gave no answer the service could
	// use. Nothing was changed.
	ErrAdvisor = errors.New("learning: the advisor could not answer")
)

// InvalidError reports input that cannot be accepted. Its text is written
// for the person who sent the input and is safe to show to them.
type InvalidError struct {
	Reason string
}

// Error returns the reason, which is the whole message.
func (e *InvalidError) Error() string { return e.Reason }

func invalidf(format string, args ...any) error {
	return &InvalidError{Reason: fmt.Sprintf(format, args...)}
}

// Profile is a person: what they know and what they are working towards.
type Profile struct {
	ID       uuid.UUID
	Name     string
	Headline string  // a line about the person, such as their current role
	Skills   []Known // in the order they were added
	Goal     *Goal   // nil until one is set
	Created  time.Time
	Updated  time.Time
}

// Known is one skill a person has.
type Known struct {
	Skill catalog.SkillID
	Level catalog.Level
	Years float64 // of hands-on use; zero when not given
}

// Summary is a profile as it shows on a list.
type Summary struct {
	ID       uuid.UUID
	Name     string
	Headline string
	Skills   int
	Goal     string // the title of the goal, empty without one
	Updated  time.Time
}

// GoalKind says what a goal is about.
type GoalKind string

// The kinds of goal the brief asks for.
const (
	RoleGoal    GoalKind = "role"    // a job to grow into
	StackGoal   GoalKind = "stack"   // a new language and its tools
	ProjectGoal GoalKind = "project" // something to build, in the person's own words
)

// Goal is what a person is working towards and everything recorded on the
// way there.
type Goal struct {
	Kind        GoalKind
	Preset      string // the catalog preset a role or stack goal came from
	Title       string
	Description string // a project in the person's own words
	Set         time.Time

	Targets []Target          // what the goal asks for, most important first
	Dropped []catalog.SkillID // skills the person left out
	First   []catalog.SkillID // skills the person moved to the front, in order

	Pace     planner.Pace
	Deadline planner.Day // no date when the goal is open-ended

	// By says who turned a project description into targets. It is empty
	// for a ready-made goal, which nobody had to read.
	By Provenance

	Sessions []Session    // study time, oldest first
	Done     []Completion // finished steps, oldest first
	Briefs   []Briefing   // advice on steps, at most one for each stretch of a skill

	// The plan as it stood when it was last recorded, kept so that the
	// next plan can be compared with it.
	Plan    planner.Snapshot
	Planned planner.Day
	Events  []Event // what changed and what it did to the plan, oldest first
}

// Target is one skill a goal asks for.
type Target struct {
	Skill  catalog.SkillID
	Level  catalog.Level
	Added  bool   // put there by the person, not by the goal
	Reason string // why a project needs it
}

// Session is study time put into a skill on one day.
type Session struct {
	Day   planner.Day
	Skill catalog.SkillID
	Spent time.Duration
	Note  string
}

// Completion records a finished step.
type Completion struct {
	Skill    catalog.SkillID
	From, To catalog.Level
	Day      planner.Day
	Spent    time.Duration // the study time logged for the step
	Planned  time.Duration // what the plan estimated for it on that day
}

// EventKind says what sort of thing happened to a goal.
type EventKind string

// The things that can happen to a goal.
const (
	GoalSet        EventKind = "goal"
	SkillAdded     EventKind = "added"
	SkillDropped   EventKind = "dropped"
	SkillRestored  EventKind = "restored"
	OrderChanged   EventKind = "order"
	PaceChanged    EventKind = "pace"
	SessionLogged  EventKind = "session"
	StepFinished   EventKind = "done"
	ProfileChanged EventKind = "profile"
	CalendarMoved  EventKind = "calendar"
)

// Event is one entry of a goal's history: what happened, and what it did
// to the plan.
type Event struct {
	At      time.Time
	Kind    EventKind
	Summary string
	Details []string
}

// The most a goal keeps of its history. Older events are dropped first.
const maxEvents = 200

// Limits on what a person can enter.
const (
	maxName        = 80
	maxHeadline    = 140
	maxTitle       = 120
	maxDescription = 2000
	maxNote        = 280
	maxYears       = 60
	maxTargets     = 40
	maxSession     = 16 * time.Hour
	maxDay         = 24 * time.Hour // study time logged for one date
	maxHorizon     = 3660           // days between the start of a plan and its deadline: ten years
)

// Limits on what an advisor can say. An answer that goes over is cut, not
// refused: the person asked a question and gets what fits.
const (
	maxAdvice     = 6   // items in a list of advice
	maxAdviceText = 600 // characters in one piece of advice
	maxModel      = 80  // characters in the name of a model
)

// holdings returns the profile's skills in the form the planner reads.
func (p *Profile) holdings() map[catalog.SkillID]planner.Holding {
	have := make(map[catalog.SkillID]planner.Holding, len(p.Skills))
	for _, k := range p.Skills {
		have[k.Skill] = planner.Holding{Level: k.Level, Years: k.Years}
	}
	return have
}

// Level returns how well the person knows a skill.
func (p *Profile) Level(skill catalog.SkillID) catalog.Level {
	for _, k := range p.Skills {
		if k.Skill == skill {
			return k.Level
		}
	}
	return catalog.None
}

// know records a skill on the profile, replacing what was there for it.
func (p *Profile) know(k Known) {
	if i := slices.IndexFunc(p.Skills, func(o Known) bool { return o.Skill == k.Skill }); i >= 0 {
		p.Skills[i] = k
		return
	}
	p.Skills = append(p.Skills, k)
}

// reach moves a skill up to a level and keeps what else the profile says
// about it.
func (p *Profile) reach(skill catalog.SkillID, level catalog.Level) {
	if i := slices.IndexFunc(p.Skills, func(o Known) bool { return o.Skill == skill }); i >= 0 {
		p.Skills[i].Level = level
		return
	}
	p.Skills = append(p.Skills, Known{Skill: skill, Level: level})
}

// forget removes a skill from the profile and reports whether it was there.
func (p *Profile) forget(skill catalog.SkillID) bool {
	before := len(p.Skills)
	p.Skills = slices.DeleteFunc(p.Skills, func(k Known) bool { return k.Skill == skill })
	return len(p.Skills) < before
}

// request builds the planner's input from the goal and the person's skills.
func (g *Goal) request(have map[catalog.SkillID]planner.Holding) planner.Request {
	req := planner.Request{Have: have, Dropped: g.Dropped, First: g.First}
	for _, t := range g.Targets {
		target := planner.Target{Skill: t.Skill, Level: t.Level}
		if t.Added {
			req.Added = append(req.Added, target)
		} else {
			req.Targets = append(req.Targets, target)
		}
	}
	return req
}

// spent returns the study time logged for a skill that no finished step
// has accounted for yet. It belongs to the step of that skill the person is
// on now, whatever levels that step spans after the plan changed.
func (g *Goal) spent(skill catalog.SkillID) time.Duration {
	var total time.Duration
	for _, s := range g.Sessions {
		if s.Skill == skill {
			total += s.Spent
		}
	}
	for _, d := range g.Done {
		if d.Skill == skill {
			total -= d.Spent
		}
	}
	return max(total, 0)
}

// studied returns the study time logged for one day, whatever the skill.
func (g *Goal) studied(day planner.Day) time.Duration {
	var total time.Duration
	for _, s := range g.Sessions {
		if s.Day == day {
			total += s.Spent
		}
	}
	return total
}

// unfinish forgets the finished steps of a skill that took it above a
// level, for when the person says they are not that far after all. The time
// those steps took goes back to the step that is open now.
func (g *Goal) unfinish(skill catalog.SkillID, level catalog.Level) {
	g.Done = slices.DeleteFunc(g.Done, func(d Completion) bool {
		return d.Skill == skill && d.To > level
	})
}

// asks returns the request for advice on a step of the goal.
func (g *Goal) asks(step planner.Step) BriefRequest {
	return BriefRequest{Goal: g.Title, Step: step}
}

// brief returns the advice kept for a step: what was written for the same
// stretch of the same skill, when the adviser was told about the step what
// it would be told today.
func (g *Goal) brief(step planner.Step) (Briefing, bool) {
	basis := g.asks(step).basis()
	i := slices.IndexFunc(g.Briefs, func(b Briefing) bool {
		return b.Skill == step.Skill && b.From == step.From && b.To == step.To && b.Basis == basis
	})
	if i < 0 {
		return Briefing{}, false
	}
	return g.Briefs[i], true
}

// keep stores the advice for a step in place of what was there for it.
// Advice for another stretch of the same skill stays: the person may be
// back where it starts.
func (g *Goal) keep(b Briefing) {
	g.Briefs = slices.DeleteFunc(g.Briefs, func(o Briefing) bool {
		return o.Skill == b.Skill && o.From == b.From && o.To == b.To
	})
	g.Briefs = append(g.Briefs, b)
}

// target returns the goal's entry for a skill.
func (g *Goal) target(skill catalog.SkillID) (int, bool) {
	i := slices.IndexFunc(g.Targets, func(t Target) bool { return t.Skill == skill })
	return i, i >= 0
}

// log appends an event and keeps the history within bounds.
func (g *Goal) log(e Event) {
	g.Events = append(g.Events, e)
	if extra := len(g.Events) - maxEvents; extra > 0 {
		g.Events = slices.Delete(g.Events, 0, extra)
	}
}

// clean brings a line a person typed into shape and checks its length.
func clean(what, text string, limit int, required bool) (string, error) {
	return bounded(what, line(text), limit, required)
}

// cleanText does what clean does and keeps the line breaks.
func cleanText(what, text string, limit int, required bool) (string, error) {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	return bounded(what, strings.TrimSpace(plain(text)), limit, required)
}

func bounded(what, text string, limit int, required bool) (string, error) {
	switch {
	case required && text == "":
		return "", invalidf("%s is required.", what)
	case utf8.RuneCountInString(text) > limit:
		return "", invalidf("%s is too long: keep it within %d characters.", what, limit)
	}
	return text, nil
}

// line returns text as one line, every run of white space a single space.
func line(text string) string {
	return strings.Join(strings.Fields(plain(text)), " ")
}

// plain returns text with nothing in it that is not text: bytes that are
// not valid UTF-8 and control characters are dropped. White space stays.
// What is kept can be stored, encoded and shown without a second look.
func plain(text string) string {
	return strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, text)
}

// cut shortens text to limit characters, the last of them an ellipsis.
func cut(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return strings.TrimSpace(string([]rune(text)[:limit-1])) + "…"
}

// signed returns what an advisor says about where its answer came from, in
// a form that can be kept and shown: one of the two sources, in short lines.
// An answer that does not say a model wrote it is taken to come from rules,
// so that nothing is ever credited to a model by default.
func signed(by Provenance) Provenance {
	out := Provenance{Source: FromRules, Notice: cut(line(by.Notice), maxNote)}
	if by.Source == FromModel {
		out.Source, out.Model = FromModel, cut(line(by.Model), maxModel)
	}
	return out
}
