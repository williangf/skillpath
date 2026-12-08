package learning

import (
	"context"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// View is everything there is to show about a profile on one day.
type View struct {
	Profile Profile
	Today   planner.Day
	Plan    *PlanView // nil until the profile has a goal
}

// PlanView is a goal worked out for one day: the gap, the path with the
// progress on each step, and the calendar.
type PlanView struct {
	Needs    []planner.Need
	Steps    []StepView
	Calendar planner.Calendar

	Effort   time.Duration // what the open steps take in all
	Spent    time.Duration // study time logged for them so far
	Left     time.Duration // what is still to study
	Saved    time.Duration // what prior knowledge took off the open steps
	Finished time.Duration // the planned time of the steps already done
	Finish   planner.Day   // no date when nothing is left

	// Budget measures what is left to study against the deadline. It is
	// nil without a deadline, and once nothing is left to study: there is
	// then nothing to fit before any day.
	Budget *planner.Budget

	// Drift is what the passing of time did to the plan since it was last
	// recorded: nobody changed anything, and the finish moved all the
	// same. It becomes part of the history with the next change.
	Drift *Event
}

// StepView is a step of the path with the progress made on it.
type StepView struct {
	planner.Step
	Spent time.Duration // study time logged for the step
	Left  time.Duration // what it still takes
	Slot  planner.Slot  // where it falls on the calendar
	Late  bool          // it ends after the deadline
	Brief *Briefing     // advice kept for the step, when it was asked for
}

// Ready reports whether nothing has to be finished before the step.
func (s StepView) Ready() bool { return len(s.After) == 0 }

// Covered reports whether the time logged covers the estimate. The step is
// not done by that alone: the person says when they have reached the level.
func (s StepView) Covered() bool { return s.Left == 0 }

// Reached reports whether nothing is left to learn for the goal.
func (v PlanView) Reached() bool { return len(v.Steps) == 0 }

// Progress returns how much of the way is behind the person, from 0 to 1:
// the steps already done, and the time put into the open ones.
func (v PlanView) Progress() float64 {
	total := v.Finished + v.Effort
	if total <= 0 {
		return 1
	}
	return float64(v.Finished+v.Effort-v.Left) / float64(total)
}

// Percent returns Progress in whole percent, rounded down: 100 means there,
// and not nearly there. It is worked out in whole seconds and not from
// Progress, because a share such as 29 hours of 100 has no exact fraction
// and would come out as 28.
func (v PlanView) Percent() int {
	total := v.Finished + v.Effort
	if total <= 0 || v.Left <= 0 {
		return 100
	}
	behind, all := int64((total-v.Left)/time.Second), int64(total/time.Second)
	if all == 0 {
		return 0 // less than a second of study in all, and some of it is left
	}
	return int(min(behind*100/all, 99))
}

// Count returns how many needs of the gap have a status.
func (v PlanView) Count(status planner.Status) int {
	n := 0
	for _, need := range v.Needs {
		if need.Status == status {
			n++
		}
	}
	return n
}

// View returns a profile with its plan as it stands today.
func (s *Service) View(ctx context.Context, id uuid.UUID) (View, error) {
	p, err := s.store.Profile(ctx, id)
	if err != nil {
		return View{}, err
	}
	return s.view(p, s.moment())
}

// Draft is a profile and a goal that are planned without being stored: the
// whole service in one question.
type Draft struct {
	Skills []Known

	// The goal is a ready-made one, or a list of skills to reach.
	Preset  string
	Targets []planner.Target

	Pace     planner.Pace // zero means [planner.DefaultPace]
	Start    planner.Day  // zero means today
	Deadline planner.Day  // zero means none
}

// Preview plans a draft and returns the result. Nothing is stored.
func (s *Service) Preview(d Draft) (View, error) {
	m := s.moment()
	if !d.Start.IsZero() {
		if away := d.Start.Sub(m.today); away > maxHorizon || away < -maxHorizon {
			return View{}, invalidf("A plan that starts on %s is more than ten years away from today.", phrase.Date(d.Start))
		}
		m.today = d.Start
	}

	var p Profile
	for _, k := range d.Skills {
		if err := s.checkKnown(k); err != nil {
			return View{}, err
		}
		if p.Level(k.Skill) != catalog.None {
			return View{}, invalidf("%s is listed twice.", s.catalog.Name(k.Skill))
		}
		p.know(k)
	}

	switch {
	case d.Preset != "" && len(d.Targets) > 0:
		return View{}, invalidf("Give a ready-made goal or a list of skills to reach, not both.")
	case d.Preset != "":
		preset, ok := s.catalog.Preset(d.Preset)
		if !ok {
			return View{}, invalidf("There is no ready-made goal called %q.", cut(line(d.Preset), maxName))
		}
		p.Goal = presetGoal(&p, preset, m.at)
	case len(d.Targets) > 0:
		if len(d.Targets) > maxTargets {
			return View{}, invalidf("A goal holds up to %d skills.", maxTargets)
		}
		p.Goal = newGoal(&p, ProjectGoal, "Custom goal", m.at)
		for _, t := range d.Targets {
			if err := s.checkTarget(t); err != nil {
				return View{}, err
			}
			if _, twice := p.Goal.target(t.Skill); twice {
				return View{}, invalidf("%s is listed twice.", s.catalog.Name(t.Skill))
			}
			p.Goal.Targets = append(p.Goal.Targets, Target{Skill: t.Skill, Level: t.Level})
		}
	default:
		return View{}, invalidf("A plan needs a goal: a ready-made one, or a list of skills to reach.")
	}

	if d.Pace != (planner.Pace{}) {
		pace, err := checkPace(d.Pace)
		if err != nil {
			return View{}, err
		}
		p.Goal.Pace = pace
	}
	if err := checkDeadline(d.Deadline, m.today); err != nil {
		return View{}, err
	}
	p.Goal.Deadline = d.Deadline

	return s.view(p, m)
}

// view works a profile out as it stands at a moment.
func (s *Service) view(p Profile, m moment) (View, error) {
	v := View{Profile: p, Today: m.today}
	g := p.Goal
	if g == nil {
		return v, nil
	}
	w, err := s.plan(&p, m.today)
	if err != nil {
		return View{}, err
	}

	pv := &PlanView{
		Needs:    w.path.Gap.Needs,
		Steps:    make([]StepView, len(w.path.Steps)),
		Calendar: w.calendar,
		Effort:   w.path.Effort(),
		Left:     w.timeline.Left,
		Saved:    w.path.Saved(),
		Finish:   w.timeline.Finish,
		Drift:    s.drift(g, w.snapshot(), m),
	}
	if !g.Deadline.IsZero() && w.timeline.Left > 0 {
		budget := w.calendar.Fit(w.timeline, g.Deadline)
		pv.Budget = &budget
	}
	for i, step := range w.path.Steps {
		sv := StepView{Step: step, Spent: w.spent[i], Left: w.left[i], Slot: w.timeline.Slots[i]}
		sv.Late = pv.Budget != nil && pv.Budget.Late(sv.Slot)
		if b, ok := g.brief(step); ok {
			sv.Brief = &b
		}
		pv.Steps[i] = sv
		pv.Spent += sv.Spent
	}
	for _, d := range g.Done {
		pv.Finished += d.Planned
	}
	v.Plan = pv
	return v, nil
}
