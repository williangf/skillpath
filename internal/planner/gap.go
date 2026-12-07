// Package planner turns what a person knows and what they want to reach
// into a gap, an ordered path with time estimates, and a calendar.
//
// Everything in it is a pure function of its arguments. It never reads a
// clock, a database or a network, so the same request always gives the same
// plan, and a plan can be recomputed whenever something changes.
package planner

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/williangf/skillpath/internal/catalog"
)

// Holding is what a person already has in one skill.
type Holding struct {
	Level catalog.Level
	Years float64 // of hands-on use; zero when unknown
}

// Target asks for a skill at a level.
type Target struct {
	Skill catalog.SkillID
	Level catalog.Level
}

// Request is everything a plan depends on.
type Request struct {
	Have    map[catalog.SkillID]Holding
	Targets []Target          // what the goal asks for, most important first
	Added   []Target          // what the person added on top of the goal
	Dropped []catalog.SkillID // what the person chose to leave out
	First   []catalog.SkillID // what the person wants to start with, in order
}

// Origin says why a skill is part of a plan.
type Origin string

// The reasons a skill can be part of a plan.
const (
	FromGoal     Origin = "goal"         // the goal asks for it
	FromPerson   Origin = "added"        // the person added it
	Prerequisite Origin = "prerequisite" // something else on the plan needs it first
)

// Status says where a person stands on one skill of the plan.
type Status string

// The states of a need.
const (
	Missing Status = "missing" // not known at all
	Partial Status = "partial" // known, but below the level wanted
	Met     Status = "met"     // already at the level wanted
	Dropped Status = "dropped" // left out on purpose
)

// Need is one skill the goal calls for, compared with what the person has.
type Need struct {
	Skill    catalog.SkillID
	Have     catalog.Level
	Want     catalog.Level
	Origin   Origin
	NeededBy []catalog.SkillID // for a prerequisite: the skills that need it
	Status   Status
}

// Open reports whether there is still something to learn for the need.
func (n Need) Open() bool { return n.Status == Missing || n.Status == Partial }

// Gap lists every need of a request: the skills of the goal in the goal's
// order, then the ones the person added, then prerequisites by name.
//
// Skills that are already met stay on the list when the goal or the person
// named them, so that the gap shows the whole goal. A prerequisite that is
// already met is left out: it asks nothing of the person.
type Gap struct {
	Needs []Need
}

// Open returns the needs that still take work.
func (g Gap) Open() []Need {
	var open []Need
	for _, n := range g.Needs {
		if n.Open() {
			open = append(open, n)
		}
	}
	return open
}

// Analyze compares a request with the catalog and returns the gap. It
// follows prerequisites as far as they lead: a skill the person lacks pulls
// in what it requires, and so on down.
func Analyze(c *catalog.Catalog, req Request) (Gap, error) {
	a := analysis{catalog: c, req: req, wants: make(map[catalog.SkillID]*Need)}

	for _, t := range req.Targets {
		if err := a.want(t, FromGoal, 0); err != nil {
			return Gap{}, err
		}
	}
	for _, t := range req.Added {
		if err := a.want(t, FromPerson, 0); err != nil {
			return Gap{}, err
		}
	}
	for _, id := range slices.Concat(req.Dropped, req.First) {
		if _, ok := c.Skill(id); !ok {
			return Gap{}, fmt.Errorf("planner: skill %d is not in the catalog", id)
		}
	}

	// Follow prerequisites. A skill goes back on the list whenever the
	// level wanted of it rises, because a higher level may no longer be met.
	for len(a.queue) > 0 {
		id := a.queue[0]
		a.queue = a.queue[1:]

		need := a.wants[id]
		if a.dropped(id) || need.Have >= need.Want {
			continue
		}
		skill, _ := c.Skill(id)
		for _, r := range skill.Requires {
			if req.Have[r.Skill].Level >= r.Level {
				continue
			}
			if err := a.want(Target(r), Prerequisite, id); err != nil {
				return Gap{}, err
			}
		}
	}

	needs := make([]Need, 0, len(a.order))
	for _, id := range a.order {
		need := *a.wants[id]
		switch {
		case a.dropped(id):
			need.Status = Dropped
		case need.Have >= need.Want:
			need.Status = Met
		case need.Have > catalog.None:
			need.Status = Partial
		default:
			need.Status = Missing
		}
		slices.SortFunc(need.NeededBy, func(x, y catalog.SkillID) int {
			return cmp.Compare(c.Name(x), c.Name(y))
		})
		needs = append(needs, need)
	}
	// Goal skills and added skills keep the order they were asked in;
	// prerequisites follow, by name.
	slices.SortStableFunc(needs, func(x, y Need) int {
		if x.Origin == Prerequisite && y.Origin == Prerequisite {
			return cmp.Compare(c.Name(x.Skill), c.Name(y.Skill))
		}
		return cmp.Compare(originRank(x.Origin), originRank(y.Origin))
	})
	return Gap{Needs: needs}, nil
}

// analysis is the working state of Analyze.
type analysis struct {
	catalog *catalog.Catalog
	req     Request
	wants   map[catalog.SkillID]*Need
	order   []catalog.SkillID // in the order skills were first wanted
	queue   []catalog.SkillID // skills whose prerequisites need a look
}

func (a *analysis) dropped(id catalog.SkillID) bool {
	return slices.Contains(a.req.Dropped, id)
}

// want records that a skill is needed at a level, by the goal, the person
// or another skill.
func (a *analysis) want(t Target, origin Origin, by catalog.SkillID) error {
	if _, ok := a.catalog.Skill(t.Skill); !ok {
		return fmt.Errorf("planner: skill %d is not in the catalog", t.Skill)
	}
	if t.Level < catalog.Beginner || !t.Level.Valid() {
		return fmt.Errorf("planner: %s is wanted at level %v, which is not a level to reach",
			a.catalog.Name(t.Skill), t.Level)
	}

	need, known := a.wants[t.Skill]
	if !known {
		need = &Need{Skill: t.Skill, Have: a.req.Have[t.Skill].Level, Origin: origin}
		a.wants[t.Skill] = need
		a.order = append(a.order, t.Skill)
	}
	if originRank(origin) < originRank(need.Origin) {
		need.Origin = origin
	}
	if by != 0 && !slices.Contains(need.NeededBy, by) {
		need.NeededBy = append(need.NeededBy, by)
	}
	if t.Level > need.Want {
		need.Want = t.Level
		a.queue = append(a.queue, t.Skill)
	}
	return nil
}

// originRank orders origins from the strongest claim to the weakest.
func originRank(o Origin) int {
	switch o {
	case FromGoal:
		return 0
	case FromPerson:
		return 1
	default:
		return 2
	}
}
