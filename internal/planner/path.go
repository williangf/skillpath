package planner

import (
	"cmp"
	"slices"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
)

// StepKey names a step: a skill taken to a level.
type StepKey struct {
	Skill catalog.SkillID
	To    catalog.Level
}

// Step is one stretch of a path: one skill, from the level the person has
// when the step starts to a level something on the plan needs.
type Step struct {
	Skill    catalog.SkillID
	From, To catalog.Level
	Origin   Origin
	NeededBy []catalog.SkillID
	Pinned   bool // the person asked to start with this skill

	Base    time.Duration // the catalog's estimate for these levels
	Effort  time.Duration // what is left of it after Credits
	Credits []Credit      // why Effort is below Base, strongest first

	After []StepKey             // steps that have to be finished before this one
	Unmet []catalog.Requirement // prerequisites the person dropped and does not have
}

// Key returns the name of the step.
func (s Step) Key() StepKey { return StepKey{Skill: s.Skill, To: s.To} }

// Credit is a skill that shortens a step, because part of what the step
// teaches is already known from it.
type Credit struct {
	From    catalog.SkillID
	Level   catalog.Level // the level of From that is counted
	Planned bool          // that level is reached earlier on this path, not known today
	Share   float64       // the part of the way to intermediate it covers
	Note    string        // what carries over and what does not
}

// Path is a gap put in the order to work through it.
type Path struct {
	Gap   Gap
	Steps []Step
}

// Effort returns the study time of the whole path.
func (p Path) Effort() time.Duration {
	var total time.Duration
	for _, s := range p.Steps {
		total += s.Effort
	}
	return total
}

// Saved returns how much shorter the path is because of what the person
// already knows.
func (p Path) Saved() time.Duration {
	var saved time.Duration
	for _, s := range p.Steps {
		saved += s.Base - s.Effort
	}
	return saved
}

// MinSplit is the least a later stretch of a skill has to take for the
// skill to be visited twice. Go wanted at advanced, with other skills
// needing it at intermediate, becomes two steps with those skills in
// between. Docker wanted at intermediate and needed at beginner stays one
// step, because coming back for a few hours is not worth the detour.
const MinSplit = 20 * time.Hour

// Plan analyses a request and orders what is missing into a path.
//
// The order respects every prerequisite. Among the steps that are free to
// go next, it prefers what the person pinned, then getting every skill to
// the level others build on before taking any skill further, then the
// order of the goal itself. Each step's effort is estimated when its turn
// comes, so a skill learned earlier on the path can shorten a later one.
func Plan(c *catalog.Catalog, req Request) (Path, error) {
	gap, err := Analyze(c, req)
	if err != nil {
		return Path{}, err
	}

	stages := buildStages(c, req, gap)
	order := sortStages(c, stages)

	path := Path{Gap: gap, Steps: make([]Step, 0, len(order))}
	levels := make(map[catalog.SkillID]catalog.Level, len(req.Have))
	for id, h := range req.Have {
		levels[id] = h.Level
	}
	for _, i := range order {
		step := stages[i].step
		skill, _ := c.Skill(step.Skill)
		step.Base, step.Effort, step.Credits = estimate(c, skill, step.From, step.To, levels, req.Have)
		levels[step.Skill] = step.To
		path.Steps = append(path.Steps, step)
	}
	return path, nil
}

// stage is a step while the path is being ordered.
type stage struct {
	step  Step
	deps  []int // stages that have to come before this one
	own   rank
	place int // position among all stages, the last tie-breaker
}

// rank decides which of two free stages goes first; lower wins.
type rank struct {
	pin   int // position among the pinned skills, or their count when not pinned
	depth int // 0 for a stretch that starts below the first level the goal stops the skill at, 1 from there on
	goal  int // position of the skill in the gap
}

func (r rank) compare(o rank) int {
	return cmp.Or(cmp.Compare(r.pin, o.pin), cmp.Compare(r.depth, o.depth), cmp.Compare(r.goal, o.goal))
}

// buildStages cuts every open need into the stretches other skills force
// on it and links each stretch to what has to come before.
func buildStages(c *catalog.Catalog, req Request, gap Gap) []stage {
	open := make(map[catalog.SkillID]Need)
	for _, n := range gap.Needs {
		if n.Open() {
			open[n.Skill] = n
		}
	}

	// The levels at which each skill has to stop: where it is wanted, and
	// where another open skill needs it before it can start.
	stops := make(map[catalog.SkillID][]catalog.Level, len(open))
	for id, n := range open {
		stops[id] = append(stops[id], n.Want)
		skill, _ := c.Skill(id)
		for _, r := range skill.Requires {
			if dep, ok := open[r.Skill]; ok && r.Level > dep.Have {
				stops[r.Skill] = append(stops[r.Skill], r.Level)
			}
		}
	}

	firstStop := firstStops(c, req)
	var stages []stage
	first := make(map[catalog.SkillID]int) // where each skill's stages begin
	for goal, n := range gap.Needs {
		if !n.Open() {
			continue
		}
		skill, _ := c.Skill(n.Skill)
		pin := slices.Index(req.First, n.Skill)
		if pin < 0 {
			pin = len(req.First)
		}
		first[n.Skill] = len(stages)
		from := n.Have
		for _, to := range mergeStops(skill, stops[n.Skill]) {
			// Where the stretch starts decides, not where it ends: someone
			// who already has what builds on a skill takes that skill from
			// nothing to its target in one stretch, and that stretch is
			// still the skill's first.
			depth := 0
			if stop, ok := firstStop[n.Skill]; ok && from >= stop {
				depth = 1 // further than the rest of the plan needs
			}
			stages = append(stages, stage{
				step: Step{
					Skill: n.Skill, From: from, To: to,
					Origin: n.Origin, NeededBy: n.NeededBy,
					Pinned: pin < len(req.First),
				},
				own:   rank{pin: pin, depth: depth, goal: goal},
				place: len(stages),
			})
			from = to
		}
	}

	for i := range stages {
		s := &stages[i]
		if s.step.From != open[s.step.Skill].Have {
			// A later stretch of a skill follows the one before it.
			s.deps = append(s.deps, i-1)
			s.step.After = append(s.step.After, stages[i-1].step.Key())
			continue
		}
		skill, _ := c.Skill(s.step.Skill)
		for _, r := range skill.Requires {
			if req.Have[r.Skill].Level >= r.Level {
				continue
			}
			begin, planned := first[r.Skill]
			if !planned {
				s.step.Unmet = append(s.step.Unmet, r)
				continue
			}
			// The stretch of the prerequisite that reaches the level needed.
			for j := begin; j < len(stages) && stages[j].step.Skill == r.Skill; j++ {
				if stages[j].step.To >= r.Level {
					s.deps = append(s.deps, j)
					s.step.After = append(s.step.After, stages[j].step.Key())
					break
				}
			}
		}
	}
	return stages
}

// firstStops returns, for every skill of a goal, the first level the goal
// makes it stop at: the level other skills build on, when going on from
// there is worth a step of its own, and the level wanted otherwise. A
// stretch that starts at that level or above takes the skill further than
// the rest of the plan needs, and waits its turn.
//
// It works from the goal and the catalog alone, as if the person knew
// nothing. A rank that looked at what is still open would change as steps
// get done: with Go at intermediate, taking it to advanced would look like
// the first stretch of Go and jump the queue. What comes next must not
// depend on how far the person has come.
func firstStops(c *catalog.Catalog, req Request) map[catalog.SkillID]catalog.Level {
	levels := make(map[catalog.SkillID][]catalog.Level)
	seen := make(map[catalog.SkillID]bool)

	var walk func(id catalog.SkillID)
	walk = func(id catalog.SkillID) {
		if seen[id] || slices.Contains(req.Dropped, id) {
			return
		}
		seen[id] = true
		skill, _ := c.Skill(id)
		for _, r := range skill.Requires {
			levels[r.Skill] = append(levels[r.Skill], r.Level)
			walk(r.Skill)
		}
	}
	for _, t := range slices.Concat(req.Targets, req.Added) {
		levels[t.Skill] = append(levels[t.Skill], t.Level)
		walk(t.Skill)
	}

	first := make(map[catalog.SkillID]catalog.Level, len(levels))
	for id, stops := range levels {
		skill, _ := c.Skill(id)
		first[id] = mergeStops(skill, stops)[0]
	}
	return first
}

// mergeStops sorts the levels a skill has to stop at and drops the lower
// ones that are not worth a step of their own.
func mergeStops(skill catalog.Skill, levels []catalog.Level) []catalog.Level {
	slices.Sort(levels)
	levels = slices.Compact(levels)

	// Walk down from the top and keep a stop only when the stretch above
	// it, up to the next stop kept, is long enough to come back for.
	kept := []catalog.Level{levels[len(levels)-1]}
	for _, level := range slices.Backward(levels[:len(levels)-1]) {
		if span(skill, level, kept[len(kept)-1]) >= MinSplit {
			kept = append(kept, level)
		}
	}
	slices.Reverse(kept)
	return kept
}

// sortStages returns the stages in the order to work through them: a
// topological order in which the best-ranked free stage always goes next.
func sortStages(c *catalog.Catalog, stages []stage) []int {
	dependents := make([][]int, len(stages))
	waiting := make([]int, len(stages))
	for i, s := range stages {
		waiting[i] = len(s.deps)
		for _, d := range s.deps {
			dependents[d] = append(dependents[d], i)
		}
	}

	// A stage is as urgent as the most urgent thing that waits for it, so
	// that a prerequisite is not left behind while its dependant is wanted
	// early.
	urgency := make([]*rank, len(stages))
	var urgencyOf func(i int) rank
	urgencyOf = func(i int) rank {
		if urgency[i] != nil {
			return *urgency[i]
		}
		best := stages[i].own
		for _, d := range dependents[i] {
			if r := urgencyOf(d); r.compare(best) < 0 {
				best = r
			}
		}
		urgency[i] = &best
		return best
	}

	before := func(a, b int) int {
		return cmp.Or(
			urgencyOf(a).compare(urgencyOf(b)),
			stages[a].own.compare(stages[b].own),
			cmp.Compare(c.Name(stages[a].step.Skill), c.Name(stages[b].step.Skill)),
			cmp.Compare(stages[a].place, stages[b].place),
		)
	}

	var free []int
	for i, n := range waiting {
		if n == 0 {
			free = append(free, i)
		}
	}
	order := make([]int, 0, len(stages))
	for len(free) > 0 {
		next := slices.MinFunc(free, before)
		free = slices.DeleteFunc(free, func(i int) bool { return i == next })
		order = append(order, next)
		for _, d := range dependents[next] {
			if waiting[d]--; waiting[d] == 0 {
				free = append(free, d)
			}
		}
	}
	return order
}
