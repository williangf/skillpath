package learning

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// LogSession records study time for a step of the path. A zero day means
// today. A session belongs to the goal it was studied for: its day lies
// between the day that goal was set and today.
func (s *Service) LogSession(ctx context.Context, id uuid.UUID, in Session) (Outcome, error) {
	skill, ok := s.catalog.Skill(in.Skill)
	if !ok {
		return Outcome{}, invalidf("Skill %d is not in the catalog.", in.Skill)
	}
	in.Spent = in.Spent.Round(time.Minute)
	if in.Spent <= 0 || in.Spent > maxSession {
		return Outcome{}, invalidf("A session lasts between 1 minute and %s.", phrase.Hours(maxSession))
	}
	var err error
	if in.Note, err = clean("The note", in.Note, maxNote, false); err != nil {
		return Outcome{}, err
	}

	return s.change(ctx, id, SessionLogged, func(p *Profile, m moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		session := in
		if session.Day.IsZero() {
			session.Day = m.today
		}
		switch set := m.day(g.Set); {
		case session.Day > m.today:
			return note{}, invalidf("%s has not come yet. Log a session on the day it happens, or afterwards.",
				phrase.Date(session.Day))
		case session.Day < set:
			return note{}, invalidf("This goal was set on %s. What you learned before that belongs on the profile: raise the level there.",
				phrase.Date(set))
		case g.studied(session.Day)+session.Spent > maxDay:
			return note{}, invalidf("That would make more than %s of study on %s.",
				phrase.Hours(maxDay), phrase.Date(session.Day))
		}
		w, err := s.plan(p, m.today)
		if err != nil {
			return note{}, err
		}
		i := w.step(session.Skill)
		if i < 0 {
			return note{}, invalidf("%s is not a step of the path.", skill.Name)
		}

		g.Sessions = append(g.Sessions, session)
		slices.SortStableFunc(g.Sessions, func(a, b Session) int { return cmp.Compare(a.Day, b.Day) })

		step, done := w.path.Steps[i], w.spent[i]+session.Spent
		n := note{
			summary: fmt.Sprintf("%s logged for %s", phrase.Hours(session.Spent), skill.Name),
			details: []string{fmt.Sprintf("%s: %s of %s done.", s.stepName(step.Key()), phrase.Hours(done), phrase.Hours(step.Effort))},
		}
		if session.Note != "" {
			// What the person wrote about the session is theirs to read
			// again, and the history of the goal is where they will.
			n.details = append(n.details, "Your note: "+session.Note)
		}
		if done >= step.Effort {
			n.details = append(n.details, "The planned time is in. Check yourself against the milestone, then mark the step done.")
		}
		return n, nil
	})
}

// Complete marks a step as done: the person says they have reached its
// level. The profile moves up to that level, the step leaves the path, and
// the plan is worked out again from where the person now stands.
//
// The key says which step the person was looking at. When the plan has
// moved on since, and that step is no longer the open stretch of its skill,
// nothing is changed.
func (s *Service) Complete(ctx context.Context, id uuid.UUID, key planner.StepKey) (Outcome, error) {
	return s.change(ctx, id, StepFinished, func(p *Profile, m moment) (note, error) {
		g := p.Goal
		if g == nil {
			return note{}, ErrNoGoal
		}
		w, err := s.plan(p, m.today)
		if err != nil {
			return note{}, err
		}
		i := w.step(key.Skill)
		if i < 0 || w.path.Steps[i].To != key.To {
			return note{}, invalidf("The path has changed: %s is not its next stretch any more. Load the page again.", s.stepName(key))
		}

		done := g.finish(w, key.Skill, key.To, m.today)
		p.reach(key.Skill, key.To)
		return note{
			summary: "Finished " + s.stepName(key),
			details: []string{fmt.Sprintf("%s logged, %s planned.", phrase.Hours(w.spent[i]), phrase.Hours(w.path.Steps[i].Effort))},
			done:    keys(done),
		}, nil
	})
}

// finish records as done the open stretches of a skill that end at a level
// or below it, and returns what it recorded. The study time logged for the
// skill goes with the first of them, the one it was logged for.
func (g *Goal) finish(w work, skill catalog.SkillID, level catalog.Level, day planner.Day) []Completion {
	var done []Completion
	for i, step := range w.path.Steps {
		if step.Skill == skill && step.To <= level {
			done = append(done, Completion{
				Skill: step.Skill, From: step.From, To: step.To,
				Day: day, Spent: w.spent[i], Planned: step.Effort,
			})
		}
	}
	g.Done = append(g.Done, done...)
	return done
}

// keys names the steps a list of completions is about.
func keys(done []Completion) []planner.StepKey {
	out := make([]planner.StepKey, len(done))
	for i, d := range done {
		out[i] = planner.StepKey{Skill: d.Skill, To: d.To}
	}
	return out
}

// Brief returns advice on one step of the path. What a model wrote is kept
// and served again, because asking a model twice costs time and money and
// gives a different text every time; fresh asks for a new answer anyway.
// What the rules wrote in a model's place is kept to be shown, and the next
// question goes to the advisor again: one failed call does not leave a step
// on rule advice. An advisor that fails is reported as [ErrAdvisor].
func (s *Service) Brief(ctx context.Context, id uuid.UUID, key planner.StepKey, fresh bool) (Briefing, error) {
	p, err := s.store.Profile(ctx, id)
	if err != nil {
		return Briefing{}, err
	}
	g := p.Goal
	if g == nil {
		return Briefing{}, ErrNoGoal
	}
	w, err := s.plan(&p, s.moment().today)
	if err != nil {
		return Briefing{}, err
	}
	i := slices.IndexFunc(w.path.Steps, func(st planner.Step) bool { return st.Key() == key })
	if i < 0 {
		return Briefing{}, invalidf("%s is not a step of the path.", s.stepName(key))
	}
	step := w.path.Steps[i]
	if kept, ok := g.brief(step); ok && !fresh && kept.By.Source == FromModel {
		return kept, nil
	}

	// As with a project description, the model answers before the profile
	// is opened for writing.
	asked := g.asks(step)
	answer, err := s.advisor.Brief(ctx, asked)
	if err != nil {
		return Briefing{}, fmt.Errorf("%w: explaining %s: %w", ErrAdvisor, s.stepName(key), err)
	}
	b := Briefing{
		Skill: step.Skill, From: step.From, To: step.To,
		Focus:    shorten(answer.Focus),
		Practice: tidy(answer.Practice),
		DoneWhen: tidy(answer.DoneWhen),
		Basis:    asked.basis(),
		By:       signed(answer.By),
		At:       s.now(),
	}
	if b.Empty() {
		return Briefing{}, fmt.Errorf("%w: it had nothing to say about %s", ErrAdvisor, s.stepName(key))
	}

	// The answer took its time, and the profile may have moved on.
	err = s.store.Update(ctx, id, func(stored *Profile) error {
		current := stored.Goal
		if current == nil || !current.Set.Equal(g.Set) {
			return invalidf("The goal changed while the advice was being written. Open the path again.")
		}
		// The same goal, and perhaps not the same path: the step may be
		// done by now, start from another level, or be on the path for
		// another reason and with other skills carrying over than the
		// adviser was told about.
		path, err := planner.Plan(s.catalog, current.request(stored.holdings()))
		if err != nil {
			return fmt.Errorf("learning: planning the goal of profile %s: %w", stored.ID, err)
		}
		same := func(st planner.Step) bool {
			return st.Key() == key && st.From == step.From && current.asks(st).basis() == b.Basis
		}
		if !slices.ContainsFunc(path.Steps, same) {
			return invalidf("The path changed while the advice was being written. Open the path again.")
		}
		if kept, ok := current.brief(step); ok && !fresh && kept.By.Source == FromModel {
			b = kept // someone else asked meanwhile: one answer from a model is enough
			return nil
		}
		current.keep(b)
		return nil
	})
	if err != nil {
		return Briefing{}, err
	}
	return b, nil
}

// tidy brings a list of advice into bounds: no empty lines, nothing longer
// than a paragraph, no more items than a person will read.
func tidy(items []string) []string {
	var out []string
	for _, item := range items {
		if item = shorten(item); item != "" {
			out = append(out, item)
		}
		if len(out) == maxAdvice {
			break
		}
	}
	return out
}

// shorten brings a piece of advice into bounds: one line of plain text,
// cut at maxAdviceText characters.
func shorten(text string) string {
	return cut(line(text), maxAdviceText)
}
