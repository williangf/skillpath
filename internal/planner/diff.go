package planner

import (
	"slices"
	"time"
)

// Snapshot is what a plan looked like at one moment, kept so that the next
// plan can be compared with it.
type Snapshot struct {
	Steps  []StepKey
	Left   time.Duration
	Finish Day
}

// Snap records a path and its timeline.
func Snap(p Path, t Timeline) Snapshot {
	s := Snapshot{Steps: make([]StepKey, len(p.Steps)), Left: t.Left, Finish: t.Finish}
	for i, step := range p.Steps {
		s.Steps[i] = step.Key()
	}
	return s
}

// Change is the difference between two snapshots of a plan.
type Change struct {
	Added     []StepKey // steps on the new plan only, in its order
	Removed   []StepKey // steps on the old plan only, in its order
	Reordered bool      // the steps on both plans come in a different order

	LeftBefore, LeftAfter     time.Duration
	FinishBefore, FinishAfter Day
}

// Compare reports what is different in after.
func Compare(before, after Snapshot) Change {
	c := Change{
		LeftBefore: before.Left, LeftAfter: after.Left,
		FinishBefore: before.Finish, FinishAfter: after.Finish,
	}

	var keptBefore, keptAfter []StepKey
	for _, k := range before.Steps {
		if slices.Contains(after.Steps, k) {
			keptBefore = append(keptBefore, k)
		} else {
			c.Removed = append(c.Removed, k)
		}
	}
	for _, k := range after.Steps {
		if slices.Contains(before.Steps, k) {
			keptAfter = append(keptAfter, k)
		} else {
			c.Added = append(c.Added, k)
		}
	}
	c.Reordered = !slices.Equal(keptBefore, keptAfter)
	return c
}

// Same reports whether nothing changed between the two snapshots.
func (c Change) Same() bool {
	return len(c.Added) == 0 && len(c.Removed) == 0 && !c.Reordered &&
		c.LeftBefore == c.LeftAfter && c.FinishBefore == c.FinishAfter
}

// Delay returns how many days later the plan now finishes; negative when
// it finishes sooner, zero when either plan has no finish date.
func (c Change) Delay() int {
	if c.FinishBefore.IsZero() || c.FinishAfter.IsZero() {
		return 0
	}
	return c.FinishAfter.Sub(c.FinishBefore)
}
