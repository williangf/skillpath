package planner_test

import (
	"fmt"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// A TypeScript developer who needs enough Go and PostgreSQL for a first
// service, studying an hour and a half on working days.
func Example() {
	c, err := catalog.Load()
	if err != nil {
		fmt.Println(err)
		return
	}
	id := func(name string) catalog.SkillID {
		s, _ := c.Lookup(name)
		return s.ID
	}

	path, err := planner.Plan(c, planner.Request{
		Have: map[catalog.SkillID]planner.Holding{
			id("JavaScript"): {Level: catalog.Advanced, Years: 8},
			id("TypeScript"): {Level: catalog.Advanced, Years: 5},
			id("REST API"):   {Level: catalog.Intermediate, Years: 5},
			id("SQL"):        {Level: catalog.Beginner, Years: 2},
		},
		Targets: []planner.Target{
			{Skill: id("Go HTTP Services"), Level: catalog.Beginner},
			{Skill: id("PostgreSQL"), Level: catalog.Beginner},
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	left := make([]time.Duration, len(path.Steps))
	for i, s := range path.Steps {
		left[i] = s.Effort
	}
	start := planner.Date(2026, time.December, 7)
	timeline, err := planner.Schedule(left, planner.DefaultPace, start)
	if err != nil {
		fmt.Println(err)
		return
	}

	for i, s := range path.Steps {
		fmt.Printf("%s to %s: %gh of %gh, done by %v\n",
			c.Name(s.Skill), s.To, s.Effort.Hours(), s.Base.Hours(), timeline.Slots[i].End)
		for _, credit := range s.Credits {
			fmt.Printf("  %.0f%% is covered by %s\n", credit.Share*100, c.Name(credit.From))
		}
	}
	fmt.Printf("%gh in all, %gh saved by what is already known\n", path.Effort().Hours(), path.Saved().Hours())

	deadline := planner.Date(2027, time.February, 26)
	if budget := planner.Fit(timeline, planner.DefaultPace, start, deadline); !budget.OnTrack() {
		fmt.Printf("%gh do not fit by %v; %v a day would\n", budget.Short.Hours(), deadline, budget.Required)
	}

	// Output:
	// Golang to intermediate: 51h of 80h, done by 2027-01-21
	//   27% is covered by TypeScript
	//   9% is covered by JavaScript
	// Go HTTP Services to beginner: 10h of 10h, done by 2027-02-01
	// SQL to intermediate: 24h of 24h, done by 2027-02-23
	// PostgreSQL to beginner: 12h of 12h, done by 2027-03-05
	// 97h in all, 29h saved by what is already known
	// 7h do not fit by 2027-02-26; 1h45m0s a day would
}
