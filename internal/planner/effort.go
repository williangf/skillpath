package planner

import (
	"cmp"
	"slices"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
)

// How far each level is from knowing nothing, in tenths of the way to
// intermediate. The catalog states the effort to reach intermediate;
// advanced takes as much again, and expert as much as everything before it.
var reach = [...]int{
	catalog.None:         0,
	catalog.Beginner:     4,
	catalog.Intermediate: 10,
	catalog.Advanced:     20,
	catalog.Expert:       40,
}

// How much of a transfer counts at each level of the skill it comes from.
var counts = [...]float64{
	catalog.None:         0,
	catalog.Beginner:     0.25,
	catalog.Intermediate: 0.6,
	catalog.Advanced:     0.9,
	catalog.Expert:       1,
}

const (
	// MaxCredit is the most that prior knowledge can take off the way into
	// a skill. However much carries over, some of it has to be learned.
	MaxCredit = 0.7

	maxSources = 3    // skills counted towards one step
	minShare   = 0.02 // below this a credit is noise and is not shown

	granule = 30 * time.Minute // estimates are rounded to this
)

// span returns the catalog's estimate for taking a skill from one level to
// another, before any credit.
func span(skill catalog.Skill, from, to catalog.Level) time.Duration {
	return skill.Effort * time.Duration(reach[to]-reach[from]) / time.Duration(reach[catalog.Intermediate])
}

// seasoned scales a transfer by how long the person has used the skill it
// comes from: full weight from three years on, less for fresh knowledge.
func seasoned(years float64) float64 {
	return min(1, 0.7+0.1*max(years, 0))
}

// estimate returns the base effort of a step, the effort left after credit
// for related skills, and those credits.
//
// Credit only shortens the way up to intermediate. Knowing TypeScript gets
// someone into Go faster; it does not make them an advanced Go developer
// any sooner once they are in.
func estimate(
	c *catalog.Catalog, skill catalog.Skill, from, to catalog.Level,
	levels map[catalog.SkillID]catalog.Level, have map[catalog.SkillID]Holding,
) (base, effort time.Duration, credits []Credit) {
	base = span(skill, from, to)
	entry := span(skill, min(from, catalog.Intermediate), min(to, catalog.Intermediate))

	var discount float64
	if entry > 0 {
		credits, discount = creditFor(c, skill, levels, have)
	}
	effort = base - time.Duration(float64(entry)*discount)
	return round(base), round(effort), credits
}

// creditFor finds the skills that shorten the way into skill, given the
// levels the person will have when the step starts, and returns them with
// the total share they cover.
//
// The strongest source counts in full, the second for half and the third
// for a quarter: what several related skills teach overlaps.
func creditFor(
	c *catalog.Catalog, skill catalog.Skill,
	levels map[catalog.SkillID]catalog.Level, have map[catalog.SkillID]Holding,
) ([]Credit, float64) {
	var found []Credit
	for _, t := range c.Transfers(skill.ID) {
		level := levels[t.From]
		if level == catalog.None {
			continue
		}
		known := have[t.From]
		found = append(found, Credit{
			From:    t.From,
			Level:   level,
			Planned: level > known.Level,
			Share:   t.Share * counts[level] * seasoned(known.Years),
			Note:    t.Note,
		})
	}
	slices.SortFunc(found, func(x, y Credit) int {
		return cmp.Or(cmp.Compare(y.Share, x.Share), cmp.Compare(c.Name(x.From), c.Name(y.From)))
	})
	found = found[:min(len(found), maxSources)]

	var total float64
	weight := 1.0
	for i := range found {
		found[i].Share *= weight
		total += found[i].Share
		weight /= 2
	}
	if total > MaxCredit {
		for i := range found {
			found[i].Share *= MaxCredit / total
		}
	}

	found = slices.DeleteFunc(found, func(cr Credit) bool { return cr.Share < minShare })
	total = 0
	for _, cr := range found {
		total += cr.Share
	}
	return found, total
}

// round brings an estimate to the nearest half hour, and never to zero: a
// step that is on the path takes some time.
func round(d time.Duration) time.Duration {
	return max(d.Round(granule), granule)
}
