package learning

import (
	"context"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// moment is the time a use case runs at, read from the clock once so that
// everything the use case writes agrees on it.
type moment struct {
	at    time.Time
	today planner.Day
}

func (s *Service) moment() moment {
	now := s.now()
	return moment{at: now, today: planner.DayOf(now)}
}

// day returns the calendar day an instant fell on for the person. A store
// hands instants back in UTC; a day is counted where the clock is.
func (m moment) day(t time.Time) planner.Day {
	return planner.DayOf(t.In(m.at.Location()))
}

// work is a goal worked out against a profile on one day: the path, how far
// the person is on each step, and where the steps fall on the calendar.
type work struct {
	path     planner.Path
	spent    []time.Duration // study time logged for each step
	left     []time.Duration // study time each step still takes
	calendar planner.Calendar
	timeline planner.Timeline
}

func (w work) snapshot() planner.Snapshot { return planner.Snap(w.path, w.timeline) }

// step returns the position of the stretch of a skill that is open now, or
// -1 when the path has none.
func (w work) step(skill catalog.SkillID) int {
	return slices.IndexFunc(w.path.Steps, func(s planner.Step) bool { return s.Skill == skill })
}

// plan works out the goal of a profile for one day. The profile must have
// a goal.
func (s *Service) plan(p *Profile, today planner.Day) (work, error) {
	g := p.Goal
	path, err := planner.Plan(s.catalog, g.request(p.holdings()))
	if err != nil {
		return work{}, fmt.Errorf("learning: planning the goal of profile %s: %w", p.ID, err)
	}

	w := work{
		path:     path,
		spent:    make([]time.Duration, len(path.Steps)),
		left:     make([]time.Duration, len(path.Steps)),
		calendar: planner.Calendar{Pace: g.Pace, Start: today, Used: g.studied(today)},
	}
	seen := make(map[catalog.SkillID]bool)
	for i, step := range path.Steps {
		// Time is logged for a skill. It belongs to the first stretch of
		// that skill still open; a later stretch starts from nothing.
		if !seen[step.Skill] {
			seen[step.Skill] = true
			w.spent[i] = g.spent(step.Skill)
		}
		w.left[i] = max(step.Effort-w.spent[i], 0)
	}

	w.timeline, err = w.calendar.Schedule(w.left)
	if err != nil {
		return work{}, fmt.Errorf("learning: scheduling the goal of profile %s: %w", p.ID, err)
	}
	return w, nil
}

// Outcome tells the person who made a change what it did.
type Outcome struct {
	// Event is the change and what it did to the plan: the steps that came
	// or went, the hours, the finish date. A profile without a goal has no
	// plan to change, and the event is its summary alone.
	Event Event

	// Drift is set when study days had gone by unused since the plan was
	// last recorded. They moved the plan before this change did, and the
	// history keeps the two apart.
	Drift *Event
}

// note is what a use case has to say about the change it made.
type note struct {
	summary string
	details []string
	done    []planner.StepKey // steps that were finished, and so leave the plan
}

// change runs a use case that alters a profile, and writes down what the
// change did to the plan: steps that came or went, hours and the finish
// date. That record is how the service answers "what happens when the path
// changes".
func (s *Service) change(
	ctx context.Context, id uuid.UUID, kind EventKind,
	apply func(p *Profile, m moment) (note, error),
) (Outcome, error) {
	var out Outcome
	err := s.store.Update(ctx, id, func(p *Profile) error {
		// The clock is read here, once the wait for the store is over, so
		// that two changes of one profile are dated in the order they were
		// made.
		m := s.moment()
		goal := p.Goal
		// A goal that cannot be planned as it is stored must not lock the
		// profile: the change may be the one that repairs or replaces it.
		// If it is not, planning fails again below, and nothing is saved.
		before, drift, stuck := s.settle(p, m)

		n, err := apply(p, m)
		if err != nil {
			return err
		}
		p.Updated = m.at
		e := Event{At: m.at, Kind: kind, Summary: n.summary, Details: n.details}

		g := p.Goal
		if g == nil {
			out = Outcome{Event: e}
			return nil
		}
		w, err := s.plan(p, m.today)
		if err != nil {
			return err
		}
		after := w.snapshot()
		g.Plan, g.Planned = after, m.today

		if g != goal || stuck != nil {
			// There is no earlier plan to compare this one with.
			e.Details = append(e.Details, s.outline(w)...)
			g.log(e)
			out = Outcome{Event: e}
			return nil
		}

		finished := len(n.done) > 0
		if finished {
			// A step that was finished is not one the change took away.
			before.Steps = slices.DeleteFunc(slices.Clone(before.Steps), func(k planner.StepKey) bool {
				return slices.Contains(n.done, k)
			})
		}
		c := planner.Compare(before, after)
		switch lines := s.describe(c); {
		case len(lines) > 0:
			e.Details = append(e.Details, lines...)
		case finished:
			e.Details = append(e.Details, "The rest of the plan stays as it was.")
		default:
			e.Details = append(e.Details, "The plan stays as it was.")
		}
		if finished {
			e.Details = append(e.Details, s.next(w))
		}

		out = Outcome{Event: e, Drift: drift}
		if kind == ProfileChanged && !finished && c.Same() {
			return nil // an edit that leaves the plan alone is not part of its history
		}
		g.log(e)
		return nil
	})
	if err != nil {
		return Outcome{}, err
	}
	return out, nil
}

// settle brings the recorded plan up to today and returns it. Time moves a
// plan without anyone touching it: each study day that goes by unused
// pushes the finish out. settle writes that down as an event of its own, so
// that the change that follows is measured against the plan as it stands
// today and is not blamed for the days before it.
func (s *Service) settle(p *Profile, m moment) (planner.Snapshot, *Event, error) {
	g := p.Goal
	if g == nil {
		return planner.Snapshot{}, nil, nil
	}
	w, err := s.plan(p, m.today)
	if err != nil {
		return planner.Snapshot{}, nil, err
	}
	snap := w.snapshot()
	drift := s.drift(g, snap, m)
	if drift != nil {
		g.log(*drift)
	}
	g.Plan, g.Planned = snap, m.today
	return snap, drift, nil
}

// drift describes what the passing of time did to the plan since it was
// last recorded. It returns nil when time did nothing to it.
func (s *Service) drift(g *Goal, today planner.Snapshot, m moment) *Event {
	days := m.today.Sub(g.Planned)
	if g.Planned.IsZero() || days <= 0 {
		return nil
	}
	c := planner.Compare(g.Plan, today)
	if c.Same() {
		return nil
	}
	return &Event{
		At:      m.at,
		Kind:    CalendarMoved,
		Summary: phrase.Count(days, "day") + " went by since the plan was last touched",
		Details: s.describe(c),
	}
}

// describe says in plain sentences what a change did to a plan. It has
// nothing to say about a change that did nothing.
func (s *Service) describe(c planner.Change) []string {
	var lines []string
	if n := len(c.Added); n > 0 {
		lines = append(lines, fmt.Sprintf("%s added: %s.", phrase.Count(n, "step"), s.steps(c.Added)))
	}
	if n := len(c.Removed); n > 0 {
		lines = append(lines, fmt.Sprintf("%s removed: %s.", phrase.Count(n, "step"), s.steps(c.Removed)))
	}
	if c.Reordered {
		lines = append(lines, "The steps that stay come in a different order.")
	}

	switch more := c.LeftAfter - c.LeftBefore; {
	case more > 0:
		lines = append(lines, fmt.Sprintf("%s more to study: %s left, up from %s.",
			phrase.Hours(more), phrase.Hours(c.LeftAfter), phrase.Hours(c.LeftBefore)))
	case more < 0:
		lines = append(lines, fmt.Sprintf("%s less to study: %s left, down from %s.",
			phrase.Hours(-more), phrase.Hours(c.LeftAfter), phrase.Hours(c.LeftBefore)))
	}

	switch delay := c.Delay(); {
	case c.FinishAfter.IsZero() && !c.FinishBefore.IsZero():
		lines = append(lines, "Nothing is left to study.")
	case c.FinishBefore.IsZero() && !c.FinishAfter.IsZero():
		lines = append(lines, fmt.Sprintf("The plan now ends on %s.", phrase.Date(c.FinishAfter)))
	case delay > 0:
		lines = append(lines, fmt.Sprintf("The finish moves %s later, from %s to %s.",
			phrase.Count(delay, "day"), phrase.Date(c.FinishBefore), phrase.Date(c.FinishAfter)))
	case delay < 0:
		lines = append(lines, fmt.Sprintf("The finish moves %s earlier, from %s to %s.",
			phrase.Count(-delay, "day"), phrase.Date(c.FinishBefore), phrase.Date(c.FinishAfter)))
	}
	return lines
}

// outline sums up a plan that has just been made.
func (s *Service) outline(w work) []string {
	if len(w.path.Steps) == 0 {
		return []string{"Nothing to learn: the profile already meets this goal."}
	}
	lines := []string{fmt.Sprintf("%s, %s of study.", phrase.Count(len(w.path.Steps), "step"), phrase.Hours(w.timeline.Left))}
	if saved := w.path.Saved(); saved > 0 {
		lines = append(lines, fmt.Sprintf("%s shorter because of what is already known.", phrase.Hours(saved)))
	}
	return append(lines, fmt.Sprintf("At %s on %s it ends on %s.",
		phrase.Hours(w.calendar.Pace.PerDay), phrase.Days(w.calendar.Pace.Days), phrase.Date(w.timeline.Finish)))
}

// next names the step to take up now.
func (s *Service) next(w work) string {
	if len(w.path.Steps) == 0 {
		return "That was the last step: the goal is reached."
	}
	return fmt.Sprintf("Next: %s, %s to go.", s.stepName(w.path.Steps[0].Key()), phrase.Hours(w.left[0]))
}

// stepName writes a step as people read it: Golang to intermediate.
func (s *Service) stepName(k planner.StepKey) string {
	return fmt.Sprintf("%s to %s", s.catalog.Name(k.Skill), k.To)
}

func (s *Service) steps(keys []planner.StepKey) string {
	names := make([]string, len(keys))
	for i, k := range keys {
		names[i] = s.stepName(k)
	}
	return phrase.List(names)
}
