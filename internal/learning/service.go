package learning

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// Service is the application: every use case of the learning-path service
// is one of its methods. It is safe for concurrent use as long as its store
// and its advisor are.
//
// A use case that changes a profile returns an [Outcome]: what the change
// was and what it did to the plan.
type Service struct {
	catalog *catalog.Catalog
	store   Store
	advisor Advisor
	now     func() time.Time
}

// NewService returns a service that plans against c, keeps profiles in
// store and asks advisor to read free text. now is the clock; nil means the
// system's. The time zone of the clock decides which calendar day it is.
func NewService(c *catalog.Catalog, store Store, advisor Advisor, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{catalog: c, store: store, advisor: advisor, now: now}
}

// Catalog returns the skill graph the service plans against.
func (s *Service) Catalog() *catalog.Catalog { return s.catalog }

// Skill finds a skill by what a person typed: its name, another name it
// goes by, or its ID.
func (s *Service) Skill(text string) (catalog.Skill, error) {
	text = strings.TrimSpace(text)
	if skill, ok := s.catalog.Lookup(text); ok {
		return skill, nil
	}
	if id, err := strconv.Atoi(text); err == nil {
		if skill, ok := s.catalog.Skill(catalog.SkillID(id)); ok {
			return skill, nil
		}
	}
	if text == "" {
		return catalog.Skill{}, invalidf("Name a skill.")
	}
	return catalog.Skill{}, invalidf("%q is not a skill in the catalog.", cut(line(text), maxName))
}

// CreateProfile starts a profile for a person.
func (s *Service) CreateProfile(ctx context.Context, name, headline string) (Profile, error) {
	name, err := clean("The name", name, maxName, true)
	if err != nil {
		return Profile{}, err
	}
	headline, err = clean("The headline", headline, maxHeadline, false)
	if err != nil {
		return Profile{}, err
	}

	now := s.now()
	p := Profile{ID: uuid.NewV7(), Name: name, Headline: headline, Created: now, Updated: now}
	if err := s.store.Create(ctx, p); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// Profiles lists every profile, the most recently changed first.
func (s *Service) Profiles(ctx context.Context) ([]Summary, error) {
	return s.store.Profiles(ctx)
}

// Profile returns a profile as it is stored.
func (s *Service) Profile(ctx context.Context, id uuid.UUID) (Profile, error) {
	return s.store.Profile(ctx, id)
}

// DeleteProfile removes a profile with its goal and its history.
func (s *Service) DeleteProfile(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

// SetSkill records that the person has a skill at a level, in place of
// whatever the profile said about that skill before.
//
// The path follows the profile. A level that goes up finishes the steps
// that led to it, just as marking them done would; a level that goes down
// opens them again, with the time that was logged for them.
func (s *Service) SetSkill(ctx context.Context, id uuid.UUID, k Known) (Outcome, error) {
	if err := s.checkKnown(k); err != nil {
		return Outcome{}, err
	}
	return s.change(ctx, id, ProfileChanged, func(p *Profile, m moment) (note, error) {
		n := note{summary: fmt.Sprintf("%s set to %s on the profile", s.catalog.Name(k.Skill), k.Level)}

		g, before := p.Goal, p.Level(k.Skill)
		switch {
		case g == nil:
		case k.Level > before:
			w, err := s.plan(p, m.today)
			if err != nil {
				return note{}, err
			}
			if done := g.finish(w, k.Skill, k.Level, m.today); len(done) > 0 {
				n.done = keys(done)
				n.details = append(n.details, fmt.Sprintf("That finishes %s: %s.",
					phrase.Count(len(done), "step"), s.steps(n.done)))
			}
		case k.Level < before:
			g.unfinish(k.Skill, k.Level)
		}
		p.know(k)
		return n, nil
	})
}

// RemoveSkill takes a skill off the profile.
func (s *Service) RemoveSkill(ctx context.Context, id uuid.UUID, skill catalog.SkillID) (Outcome, error) {
	return s.change(ctx, id, ProfileChanged, func(p *Profile, _ moment) (note, error) {
		if !p.forget(skill) {
			return note{}, invalidf("%s is not on the profile.", s.catalog.Name(skill))
		}
		if p.Goal != nil {
			p.Goal.unfinish(skill, catalog.None)
		}
		return note{summary: s.catalog.Name(skill) + " taken off the profile"}, nil
	})
}

// SetPresetGoal makes one of the catalog's ready-made goals the goal of the
// profile. Progress recorded for an earlier goal goes with that goal; what
// the person learned on the way stays on the profile.
func (s *Service) SetPresetGoal(ctx context.Context, id uuid.UUID, presetID string) (Outcome, error) {
	presetID = strings.TrimSpace(presetID)
	preset, ok := s.catalog.Preset(presetID)
	if !ok {
		return Outcome{}, invalidf("There is no ready-made goal called %q.", cut(line(presetID), maxName))
	}
	return s.change(ctx, id, GoalSet, func(p *Profile, m moment) (note, error) {
		// Setting a goal begins it: the sessions, the finished steps and
		// the history belong to the goal they were made for. The same
		// goal set a second time, as a form sent twice does, would throw
		// them away and leave everything looking the same.
		if g := p.Goal; g != nil && g.Preset == preset.ID {
			return note{}, invalidf("%s is the goal of this profile already.", preset.Title)
		}
		p.Goal = presetGoal(p, preset, m.at)
		return note{summary: "Goal set: " + preset.Title}, nil
	})
}

// SetProjectGoal makes a project, described in the person's own words, the
// goal of the profile. The advisor works out which skills the project
// takes. Its answer is treated as input from outside: only skills of the
// catalog at levels that exist are kept, and its text is brought into
// bounds. An advisor that fails is reported as [ErrAdvisor].
func (s *Service) SetProjectGoal(ctx context.Context, id uuid.UUID, title, description string) (Outcome, error) {
	title, err := clean("The title", title, maxTitle, false)
	if err != nil {
		return Outcome{}, err
	}
	description, err = cleanText("The description", description, maxDescription, true)
	if err != nil {
		return Outcome{}, err
	}
	// Look before asking: a model call for a profile that is not there
	// would be time and money spent on nothing.
	if _, err := s.store.Profile(ctx, id); err != nil {
		return Outcome{}, err
	}

	// The model is asked before the profile is opened for writing, so that
	// a slow answer never holds the store.
	reading, err := s.advisor.Interpret(ctx, Project{Title: title, Description: description})
	if err != nil {
		return Outcome{}, fmt.Errorf("%w: reading a project description: %w", ErrAdvisor, err)
	}
	targets := s.sound(reading.Targets)
	by := signed(reading.By)
	if len(targets) == 0 {
		// Who looked is part of the answer here as well: a description
		// the rules can place nothing in may be one a model reads well.
		return Outcome{}, invalidf("%s", strings.TrimSpace("Nothing in that description matches a skill in the catalog. "+
			"Name the languages and tools the project uses, or pick a ready-made goal. "+by.Notice))
	}
	title = cmp.Or(title, cut(line(reading.Title), maxTitle), "My project")

	return s.change(ctx, id, GoalSet, func(p *Profile, m moment) (note, error) {
		g := newGoal(p, ProjectGoal, title, m.at)
		g.Description = description
		g.Targets = targets
		g.By = by
		p.Goal = g

		n := note{summary: "Goal set: " + g.Title}
		if by.Source == FromModel {
			n.details = append(n.details, fmt.Sprintf("The description was read by %s.", cmp.Or(by.Model, "a language model")))
		} else {
			n.details = append(n.details, strings.TrimSpace("The description was matched against the catalog by rules. "+by.Notice))
		}
		return n, nil
	})
}

// AddToGoal puts a skill on the goal at a level, or changes the level the
// goal asks for. A skill the person had left out comes back. Asking for
// what the goal already says is refused: nothing would change.
func (s *Service) AddToGoal(ctx context.Context, id uuid.UUID, t planner.Target) (Outcome, error) {
	if err := s.checkTarget(t); err != nil {
		return Outcome{}, err
	}
	return s.change(ctx, id, SkillAdded, func(p *Profile, _ moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		name := s.catalog.Name(t.Skill)
		leftOut := slices.Contains(g.Dropped, t.Skill)
		g.Dropped = slices.DeleteFunc(g.Dropped, func(d catalog.SkillID) bool { return d == t.Skill })

		i, asked := g.target(t.Skill)
		switch {
		case !asked:
			if len(g.Targets) >= maxTargets {
				return note{}, invalidf("A goal holds up to %d skills.", maxTargets)
			}
			g.Targets = append(g.Targets, Target{Skill: t.Skill, Level: t.Level, Added: true})
			return note{summary: fmt.Sprintf("%s added to the goal at %s", name, t.Level)}, nil
		case g.Targets[i].Level != t.Level:
			was := g.Targets[i].Level
			g.Targets[i].Level = t.Level
			return note{summary: fmt.Sprintf("The goal now asks for %s at %s, not %s", name, t.Level, was)}, nil
		case leftOut:
			return note{summary: name + " back on the plan"}, nil
		}
		return note{}, invalidf("The goal already asks for %s at %s.", name, t.Level)
	})
}

// DropFromGoal leaves a skill out of the plan. What the person added
// themselves is taken off the goal again. What the goal or another skill
// asks for stays on the gap, marked as left out, so that it can be brought
// back.
func (s *Service) DropFromGoal(ctx context.Context, id uuid.UUID, skill catalog.SkillID) (Outcome, error) {
	return s.change(ctx, id, SkillDropped, func(p *Profile, _ moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		name := s.catalog.Name(skill)

		i, own := g.target(skill)
		if own = own && g.Targets[i].Added; own {
			g.Targets = slices.Delete(g.Targets, i, i+1)
		}
		// Look at the gap without the person's own entry: another skill
		// may still ask for this one, and then it has to be left out by
		// name or it would stay on the path.
		gap, err := planner.Analyze(s.catalog, g.request(p.holdings()))
		if err != nil {
			return note{}, fmt.Errorf("learning: analysing the goal of profile %s: %w", p.ID, err)
		}
		at := slices.IndexFunc(gap.Needs, func(need planner.Need) bool { return need.Skill == skill })
		switch {
		case at >= 0 && gap.Needs[at].Status != planner.Dropped:
			g.Dropped = append(g.Dropped, skill)
		case own:
			// Nothing else asked for it: it is gone with the entry.
		case at < 0:
			return note{}, invalidf("%s is not part of this goal.", name)
		default:
			return note{}, invalidf("%s is already left out.", name)
		}

		g.First = slices.DeleteFunc(g.First, func(f catalog.SkillID) bool { return f == skill })
		return note{summary: name + " left out of the plan"}, nil
	})
}

// RestoreToGoal brings back a skill the person had left out.
func (s *Service) RestoreToGoal(ctx context.Context, id uuid.UUID, skill catalog.SkillID) (Outcome, error) {
	return s.change(ctx, id, SkillRestored, func(p *Profile, _ moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		if !slices.Contains(g.Dropped, skill) {
			return note{}, invalidf("%s was not left out.", s.catalog.Name(skill))
		}
		g.Dropped = slices.DeleteFunc(g.Dropped, func(d catalog.SkillID) bool { return d == skill })
		return note{summary: s.catalog.Name(skill) + " back on the plan"}, nil
	})
}

// Pin moves a skill to the front of the path, as far as its prerequisites
// allow. The plan still puts what the skill needs before it.
func (s *Service) Pin(ctx context.Context, id uuid.UUID, skill catalog.SkillID) (Outcome, error) {
	return s.change(ctx, id, OrderChanged, func(p *Profile, m moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		w, err := s.plan(p, m.today)
		if err != nil {
			return note{}, err
		}
		if w.step(skill) < 0 {
			return note{}, invalidf("%s is not a step of the path.", s.catalog.Name(skill))
		}
		g.First = slices.DeleteFunc(g.First, func(f catalog.SkillID) bool { return f == skill })
		g.First = slices.Insert(g.First, 0, skill)
		return note{summary: s.catalog.Name(skill) + " moved to the front"}, nil
	})
}

// Unpin lets the plan decide again where a skill goes.
func (s *Service) Unpin(ctx context.Context, id uuid.UUID, skill catalog.SkillID) (Outcome, error) {
	return s.change(ctx, id, OrderChanged, func(p *Profile, _ moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		if !slices.Contains(g.First, skill) {
			return note{}, invalidf("%s was not moved to the front.", s.catalog.Name(skill))
		}
		g.First = slices.DeleteFunc(g.First, func(f catalog.SkillID) bool { return f == skill })
		return note{summary: s.catalog.Name(skill) + " back where the plan puts it"}, nil
	})
}

// SetPace sets how much time the person has for the goal, and the day it
// should be reached by. A zero deadline leaves the goal open-ended.
func (s *Service) SetPace(ctx context.Context, id uuid.UUID, pace planner.Pace, deadline planner.Day) (Outcome, error) {
	pace, err := checkPace(pace)
	if err != nil {
		return Outcome{}, err
	}
	return s.change(ctx, id, PaceChanged, func(p *Profile, m moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		if err := checkDeadline(deadline, m.today); err != nil {
			return note{}, err
		}
		g.Pace, g.Deadline = pace, deadline

		n := note{summary: fmt.Sprintf("Pace set to %s on %s", phrase.Hours(pace.PerDay), phrase.Days(pace.Days))}
		if !deadline.IsZero() {
			n.summary += ", to be done by " + phrase.Date(deadline)
		}
		return n, nil
	})
}

// presetGoal builds a goal from one of the catalog's ready-made ones.
func presetGoal(p *Profile, preset catalog.Preset, at time.Time) *Goal {
	kind := RoleGoal
	if preset.Kind == catalog.Stack {
		kind = StackGoal
	}
	g := newGoal(p, kind, preset.Title, at)
	g.Preset = preset.ID
	for _, r := range preset.Requires {
		g.Targets = append(g.Targets, Target{Skill: r.Skill, Level: r.Level})
	}
	return g
}

// newGoal starts a goal for a profile. The pace belongs to the person more
// than to the goal, so it carries over from the goal before.
func newGoal(p *Profile, kind GoalKind, title string, at time.Time) *Goal {
	g := &Goal{Kind: kind, Title: title, Set: at, Pace: planner.DefaultPace}
	if p.Goal != nil {
		g.Pace = p.Goal.Pace
	}
	return g
}

// checkKnown reports whether a skill can go on a profile as it is.
func (s *Service) checkKnown(k Known) error {
	skill, ok := s.catalog.Skill(k.Skill)
	switch {
	case !ok:
		return invalidf("Skill %d is not in the catalog.", k.Skill)
	case k.Level < catalog.Beginner || !k.Level.Valid():
		return invalidf("Pick a level from beginner to expert for %s.", skill.Name)
	case math.IsNaN(k.Years) || k.Years < 0 || k.Years > maxYears:
		return invalidf("Years of experience with %s must be between 0 and %d.", skill.Name, maxYears)
	}
	return nil
}

// checkTarget reports whether a goal can ask for a skill at a level.
func (s *Service) checkTarget(t planner.Target) error {
	skill, ok := s.catalog.Skill(t.Skill)
	switch {
	case !ok:
		return invalidf("Skill %d is not in the catalog.", t.Skill)
	case t.Level < catalog.Beginner || !t.Level.Valid():
		return invalidf("Pick a level from beginner to expert for %s.", skill.Name)
	}
	return nil
}

// checkPace returns a pace as it is kept, or says why it cannot be.
func checkPace(pace planner.Pace) (planner.Pace, error) {
	pace.PerDay = pace.PerDay.Round(time.Minute) // study time is kept in whole minutes
	if err := pace.Validate(); err != nil {
		return planner.Pace{}, invalidf("Pick at least one study day, and between %s and %s a day.",
			phrase.Hours(planner.MinPerDay), phrase.Hours(planner.MaxPerDay))
	}
	return pace, nil
}

// checkDeadline reports whether a goal can be due on a day, seen from the
// day its plan starts. No deadline is always fine.
func checkDeadline(deadline, start planner.Day) error {
	switch {
	case deadline.IsZero():
		return nil
	case deadline < start:
		return invalidf("A deadline of %s comes before the plan starts, on %s. Pick a later day, or none.",
			phrase.Date(deadline), phrase.Date(start))
	case deadline.Sub(start) > maxHorizon:
		return invalidf("A deadline of %s is more than ten years away. Pick a closer day, or none.", phrase.Date(deadline))
	}
	return nil
}

// sound keeps the targets of an advisor's answer that a goal can hold:
// skills of the catalog, at real levels, each once, and no more than a goal
// has room for. Whatever else the answer says is dropped without comment,
// because nothing downstream may depend on a model keeping to its brief.
func (s *Service) sound(answer []Target) []Target {
	var out []Target
	for _, t := range answer {
		if s.checkTarget(planner.Target{Skill: t.Skill, Level: t.Level}) != nil {
			continue
		}
		if slices.ContainsFunc(out, func(o Target) bool { return o.Skill == t.Skill }) {
			continue
		}
		out = append(out, Target{Skill: t.Skill, Level: t.Level, Reason: cut(line(t.Reason), maxNote)})
		if len(out) == maxTargets {
			break
		}
	}
	return out
}
