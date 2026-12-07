package planner_test

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

const hour = time.Hour

// checkPath verifies what must hold for any path, whatever the request:
// nothing starts before its prerequisites, every skill climbs without gaps
// from what the person has to what is wanted, and the numbers add up.
func (w world) checkPath(req planner.Request, p planner.Path) {
	w.t.Helper()

	levels := make(map[catalog.SkillID]catalog.Level)
	for id, h := range req.Have {
		levels[id] = h.Level
	}
	done := make(map[planner.StepKey]bool)

	for _, s := range p.Steps {
		name := w.c.Name(s.Skill) + "→" + s.To.String()
		skill, _ := w.c.Skill(s.Skill)

		if s.From != levels[s.Skill] || s.To <= s.From {
			w.t.Errorf("%s: goes from %v to %v, but the person is at %v by then", name, s.From, s.To, levels[s.Skill])
		}
		for _, r := range skill.Requires {
			unmet := slices.Contains(s.Unmet, r)
			if levels[r.Skill] < r.Level && !unmet {
				w.t.Errorf("%s: starts before %s reaches %v", name, w.c.Name(r.Skill), r.Level)
			}
			if unmet && !slices.Contains(req.Dropped, r.Skill) {
				w.t.Errorf("%s: reports %s as unmet, but it was not dropped", name, w.c.Name(r.Skill))
			}
		}
		for _, k := range s.After {
			if !done[k] {
				w.t.Errorf("%s: comes before %s→%v, which it lists in After", name, w.c.Name(k.Skill), k.To)
			}
		}
		if s.Effort <= 0 || s.Effort > s.Base {
			w.t.Errorf("%s: effort %v with base %v", name, s.Effort, s.Base)
		}
		if s.Effort%(30*time.Minute) != 0 {
			w.t.Errorf("%s: effort %v is not a whole number of half hours", name, s.Effort)
		}
		var credit float64
		for _, c := range s.Credits {
			credit += c.Share
			if levels[c.From] == catalog.None || c.Share <= 0 || c.Note == "" {
				w.t.Errorf("%s: credit from %s is empty or unearned: %+v", name, w.c.Name(c.From), c)
			}
		}
		if credit > planner.MaxCredit+1e-9 {
			w.t.Errorf("%s: credits add up to %v, above the cap", name, credit)
		}

		levels[s.Skill] = s.To
		done[s.Key()] = true
	}

	for _, n := range p.Gap.Needs {
		if n.Open() && levels[n.Skill] != n.Want {
			w.t.Errorf("%s ends at %v, want %v", w.c.Name(n.Skill), levels[n.Skill], n.Want)
		}
		if !n.Open() && levels[n.Skill] != n.Have {
			w.t.Errorf("%s is %s and still has a step", w.c.Name(n.Skill), n.Status)
		}
	}
}

func TestPlanForAFrontendDeveloperMovingToGo(t *testing.T) {
	t.Parallel()
	w := realWorld(t)
	req := planner.Request{Have: w.frontendDeveloper(), Targets: w.goBackendRole()}

	path := w.plan(req)
	w.checkPath(req, path)

	// Go is wanted at advanced and its sub-skills need it at intermediate,
	// so it is visited twice with everything else in between. REST API and
	// Git are already at the level of the role and get no step.
	want := []string{
		"Golang→intermediate",
		"Go HTTP Services→intermediate",
		"Go Testing→intermediate",
		"Go Concurrency→intermediate",
		"SQL→intermediate",
		"PostgreSQL→intermediate",
		"Docker→intermediate",
		"Microservices→beginner",
		"Golang→advanced",
	}
	if got := w.steps(path); !slices.Equal(got, want) {
		t.Fatalf("steps = %v\nwant    %v", got, want)
	}

	// The way into Go is shorter for someone with five years of TypeScript:
	// 0.30 × 0.9 from TypeScript, plus half of 0.20 × 0.9 from JavaScript.
	intro := w.step(path, "Golang→intermediate")
	if intro.Base != 80*hour || intro.Effort != 51*hour {
		t.Errorf("Go to intermediate: base %v, effort %v; want 80h and 51h", intro.Base, intro.Effort)
	}
	if got := w.creditSources(intro); !slices.Equal(got, []string{"TypeScript", "JavaScript"}) {
		t.Errorf("Go to intermediate is shortened by %v, want TypeScript then JavaScript", got)
	}
	if got := intro.Credits[0].Share; math.Abs(got-0.27) > 1e-9 {
		t.Errorf("TypeScript covers %v of the way into Go, want 0.27", got)
	}

	// Past intermediate nothing carries over any more.
	deep := w.step(path, "Golang→advanced")
	if deep.Base != 80*hour || deep.Effort != 80*hour || len(deep.Credits) != 0 {
		t.Errorf("Go to advanced: base %v, effort %v, credits %v; want 80h, 80h and none", deep.Base, deep.Effort, deep.Credits)
	}
	if want := []planner.StepKey{intro.Key()}; !slices.Equal(deep.After, want) {
		t.Errorf("Go to advanced comes after %v, want %v", deep.After, want)
	}

	// A partial skill only costs the part that is missing: SQL from
	// beginner to intermediate is 6 tenths of its 40 hours.
	if sql := w.step(path, "SQL→intermediate"); sql.From != catalog.Beginner || sql.Base != 24*hour {
		t.Errorf("SQL: from %v, base %v; want beginner and 24h", sql.From, sql.Base)
	}

	// 80 + 25 + 15 + 25 + 24 + 30 + 15 + 16 + 80 hours before any credit.
	if path.Effort() != 266*hour || path.Saved() != 44*hour {
		t.Errorf("effort %v, saved %v; want 266h and 44h, 310h in all", path.Effort(), path.Saved())
	}
}

func (w world) creditSources(s planner.Step) []string {
	var out []string
	for _, c := range s.Credits {
		out = append(out, w.c.Name(c.From))
	}
	return out
}

func TestPlanSplitsASkillOnlyWhenTheRestIsWorthComingBackFor(t *testing.T) {
	t.Parallel()
	// Tool needs Lang at beginner. With 100 hours to intermediate, the 60
	// that follow beginner are worth a second visit; with 30 they are not.
	tests := []struct {
		name string
		lang string
		want []string
	}{
		{"long skill", "Lang 100", []string{"Lang→beginner", "Tool→beginner", "Lang→intermediate"}},
		{"short skill", "Lang 30", []string{"Lang→intermediate", "Tool→beginner"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := smallWorld(t, tt.lang, "Tool 10 Lang:beginner")
			req := planner.Request{Targets: w.targets("Lang:intermediate", "Tool:beginner")}
			path := w.plan(req)
			w.checkPath(req, path)
			if got := w.steps(path); !slices.Equal(got, tt.want) {
				t.Errorf("steps = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanOrder(t *testing.T) {
	t.Parallel()
	w := smallWorld(t,
		"Alpha 10",
		"Beta 10",
		"Gamma 10 Beta:beginner",
		"Delta 10",
		"Zeta 10 Delta:beginner",
	)

	tests := []struct {
		name string
		req  planner.Request
		want []string
	}{
		{
			name: "the order of the goal decides between free steps",
			req:  planner.Request{Targets: w.targets("Delta:beginner", "Alpha:beginner", "Beta:beginner")},
			want: []string{"Delta→beginner", "Alpha→beginner", "Beta→beginner"},
		},
		{
			name: "a prerequisite goes right before the first skill that needs it",
			req:  planner.Request{Targets: w.targets("Alpha:beginner", "Gamma:beginner", "Delta:beginner")},
			want: []string{"Alpha→beginner", "Beta→beginner", "Gamma→beginner", "Delta→beginner"},
		},
		{
			name: "a prerequisite listed late in the goal still comes first",
			req:  planner.Request{Targets: w.targets("Gamma:beginner", "Alpha:beginner", "Beta:intermediate")},
			want: []string{"Beta→intermediate", "Gamma→beginner", "Alpha→beginner"},
		},
		{
			name: "added skills follow the goal",
			req: planner.Request{
				Targets: w.targets("Delta:beginner"),
				Added:   w.targets("Alpha:beginner"),
			},
			want: []string{"Delta→beginner", "Alpha→beginner"},
		},
		{
			name: "a pinned skill jumps the queue and takes its prerequisites along",
			req: planner.Request{
				Targets: w.targets("Alpha:beginner", "Gamma:beginner", "Zeta:beginner"),
				First:   w.ids("Zeta"),
			},
			want: []string{"Delta→beginner", "Zeta→beginner", "Alpha→beginner", "Beta→beginner", "Gamma→beginner"},
		},
		{
			name: "pins are honoured in the order they were made",
			req: planner.Request{
				Targets: w.targets("Alpha:beginner", "Beta:beginner", "Delta:beginner"),
				First:   w.ids("Delta", "Beta"),
			},
			want: []string{"Delta→beginner", "Beta→beginner", "Alpha→beginner"},
		},
		{
			name: "a dropped skill gets no step",
			req: planner.Request{
				Targets: w.targets("Alpha:beginner", "Delta:beginner"),
				Dropped: w.ids("Alpha"),
			},
			want: []string{"Delta→beginner"},
		},
		{
			name: "nothing to learn, nothing to plan",
			req: planner.Request{
				Have:    w.have("Alpha:expert"),
				Targets: w.targets("Alpha:beginner"),
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := w.in(t)
			path := w.plan(tt.req)
			w.checkPath(tt.req, path)
			if got := w.steps(path); !slices.Equal(got, tt.want) {
				t.Errorf("steps = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanStartsWithASkillEvenWhenWhatBuildsOnItIsKnown(t *testing.T) {
	t.Parallel()
	// Tool needs Lang at intermediate, so for a newcomer Lang stops there
	// and goes on to advanced at the end. Someone who has Tool already has
	// no reason to stop: Lang is one stretch from nothing to advanced. That
	// stretch is still the first of the goal's first skill, and must not be
	// ranked as if it were the deepening that comes last.
	w := smallWorld(t,
		"Lang 80",
		"Tool 20 Lang:intermediate",
		"Other 20",
	)
	targets := w.targets("Lang:advanced", "Tool:intermediate", "Other:intermediate")

	tests := []struct {
		name string
		have map[catalog.SkillID]planner.Holding
		want []string
	}{
		{
			name: "a newcomer comes back to the language at the end",
			want: []string{"Lang→intermediate", "Tool→intermediate", "Other→intermediate", "Lang→advanced"},
		},
		{
			name: "with the tool known, the language is one stretch and comes first",
			have: w.have("Tool:intermediate"),
			want: []string{"Lang→advanced", "Other→intermediate"},
		},
		{
			name: "from the level the plan stops at, going on is the deepening",
			have: w.have("Lang:intermediate"),
			want: []string{"Tool→intermediate", "Other→intermediate", "Lang→advanced"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := w.in(t)
			req := planner.Request{Have: tt.have, Targets: targets}
			path := w.plan(req)
			w.checkPath(req, path)
			if got := w.steps(path); !slices.Equal(got, tt.want) {
				t.Errorf("steps = %v, want %v", got, tt.want)
			}
			w.checkOrderHolds(req, path)
		})
	}
}

// Where a skill first stops is read off the goal as it stands: a skill the
// person left out makes no other skill stop, and one the person added does.
func TestPlanStopsASkillWhereTheGoalAsItStandsBuildsOnIt(t *testing.T) {
	t.Parallel()
	w := smallWorld(t,
		"Lang 80",
		"Tool 20 Lang:intermediate",
		"Other 20",
	)
	have := w.have("Lang:intermediate")

	tests := []struct {
		name string
		req  planner.Request
		want []string
	}{
		{
			name: "with the tool in the goal, going on with the language waits",
			req:  planner.Request{Have: have, Targets: w.targets("Lang:advanced", "Tool:beginner", "Other:beginner")},
			want: []string{"Tool→beginner", "Other→beginner", "Lang→advanced"},
		},
		{
			name: "with the tool left out, nothing builds on the language and it keeps its place",
			req: planner.Request{
				Have:    have,
				Targets: w.targets("Lang:advanced", "Tool:beginner", "Other:beginner"),
				Dropped: w.ids("Tool"),
			},
			want: []string{"Lang→advanced", "Other→beginner"},
		},
		{
			name: "a tool the person added makes the language wait as well",
			req: planner.Request{
				Have:    have,
				Targets: w.targets("Lang:advanced", "Other:beginner"),
				Added:   w.targets("Tool:beginner"),
			},
			want: []string{"Other→beginner", "Tool→beginner", "Lang→advanced"},
		},
		{
			name: "without the tool, the language keeps its place",
			req:  planner.Request{Have: have, Targets: w.targets("Lang:advanced", "Other:beginner")},
			want: []string{"Lang→advanced", "Other→beginner"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := w.in(t)
			path := w.plan(tt.req)
			w.checkPath(tt.req, path)
			if got := w.steps(path); !slices.Equal(got, tt.want) {
				t.Errorf("steps = %v, want %v", got, tt.want)
			}
			w.checkOrderHolds(tt.req, path)
		})
	}
}

func TestPlanMarksAStepWhosePrerequisiteWasDropped(t *testing.T) {
	t.Parallel()
	w := realWorld(t)
	req := planner.Request{
		Have:    w.have("JavaScript:advanced"),
		Targets: w.targets("React.js:beginner"),
		Dropped: w.ids("HTML"),
	}
	path := w.plan(req)
	w.checkPath(req, path)

	// CSS needs HTML as well, so both steps carry the warning.
	if got, want := w.steps(path), []string{"CSS→beginner", "React.js→beginner"}; !slices.Equal(got, want) {
		t.Fatalf("steps = %v, want %v", got, want)
	}
	html := catalog.Requirement{Skill: w.id("HTML"), Level: catalog.Beginner}
	for _, s := range path.Steps {
		if !slices.Contains(s.Unmet, html) {
			t.Errorf("%s: unmet = %v, want it to hold HTML at beginner", w.c.Name(s.Skill), s.Unmet)
		}
	}
	if css := path.Steps[0]; css.Pinned || css.Origin != planner.Prerequisite {
		t.Errorf("CSS should be a prerequisite that nobody pinned: %+v", css)
	}
}

func TestCredit(t *testing.T) {
	t.Parallel()
	w := realWorld(t)

	t.Run("a skill learned earlier on the path shortens a later one", func(t *testing.T) {
		t.Parallel()
		w := w.in(t)
		req := planner.Request{
			Have:    w.have("SQL:intermediate:4"),
			Targets: w.targets("PostgreSQL:intermediate", "MySQL:intermediate"),
		}
		path := w.plan(req)
		w.checkPath(req, path)

		if first := w.step(path, "PostgreSQL→intermediate"); len(first.Credits) != 0 || first.Effort != 30*hour {
			t.Errorf("PostgreSQL: effort %v with credits %v, want the full 30h", first.Effort, first.Credits)
		}
		second := w.step(path, "MySQL→intermediate")
		if len(second.Credits) != 1 {
			t.Fatalf("MySQL credits = %+v, want one, from PostgreSQL", second.Credits)
		}
		// 0.6 for the family × 0.6 at intermediate × 0.7 for knowledge that
		// is brand new: a quarter of MySQL's 25 hours.
		c := second.Credits[0]
		if c.From != w.id("PostgreSQL") || !c.Planned || c.Level != catalog.Intermediate || math.Abs(c.Share-0.252) > 1e-9 {
			t.Errorf("MySQL credit = %+v, want PostgreSQL, planned, at intermediate, share 0.252", c)
		}
		if second.Effort != 18*hour+30*time.Minute {
			t.Errorf("MySQL effort = %v, want 18h30m", second.Effort)
		}
	})

	t.Run("the same skills in the other order cost the same in all", func(t *testing.T) {
		t.Parallel()
		w := w.in(t)
		// Both databases are in one family with one share, so which of
		// the two is learned first must not change the total.
		forward := w.plan(planner.Request{
			Have:    w.have("SQL:intermediate"),
			Targets: w.targets("MySQL:beginner", "MSSQL:beginner"),
		})
		back := w.plan(planner.Request{
			Have:    w.have("SQL:intermediate"),
			Targets: w.targets("MSSQL:beginner", "MySQL:beginner"),
		})
		if forward.Steps[0].Skill == back.Steps[0].Skill {
			t.Fatalf("both plans start with %s", w.c.Name(forward.Steps[0].Skill))
		}
		if len(forward.Steps[1].Credits) != 1 || len(back.Steps[1].Credits) != 1 {
			t.Errorf("the second database should be shortened by the first in both orders")
		}
	})

	t.Run("credit is capped and stops at intermediate", func(t *testing.T) {
		t.Parallel()
		w := w.in(t)
		req := planner.Request{
			Have:    w.have("TypeScript:expert:10"),
			Targets: w.targets("JavaScript:advanced"),
		}
		path := w.plan(req)
		w.checkPath(req, path)

		// TypeScript covers 0.8 of JavaScript, capped at 0.7, and only of
		// the 80 hours up to intermediate: 160 − 56.
		js := w.step(path, "JavaScript→advanced")
		if js.Base != 160*hour || js.Effort != 104*hour {
			t.Errorf("JavaScript: base %v, effort %v; want 160h and 104h", js.Base, js.Effort)
		}
		if len(js.Credits) != 1 || math.Abs(js.Credits[0].Share-planner.MaxCredit) > 1e-9 {
			t.Errorf("JavaScript credits = %+v, want one at the cap", js.Credits)
		}
	})

	t.Run("years of use add weight, up to three", func(t *testing.T) {
		t.Parallel()
		w := w.in(t)
		effort := func(holding string) time.Duration {
			path := w.plan(planner.Request{Have: w.have(holding), Targets: w.targets("Kotlin:intermediate")})
			return path.Steps[0].Effort
		}
		fresh, seasoned, veteran := effort("Java:advanced"), effort("Java:advanced:3"), effort("Java:advanced:20")
		if fresh <= seasoned || seasoned != veteran {
			t.Errorf("Kotlin after Java: %v with no years, %v with three, %v with twenty; want less time with experience, level from three years on", fresh, seasoned, veteran)
		}
	})

	t.Run("at most three sources count", func(t *testing.T) {
		t.Parallel()
		w := w.in(t)
		path := w.plan(planner.Request{
			Have:    w.have("Java:expert:9", "Python:expert:9", "PHP:expert:9", "C#:expert:9", "Kotlin:expert:9"),
			Targets: w.targets("Golang:beginner"),
		})
		if got := len(path.Steps[0].Credits); got != 3 {
			t.Errorf("Go is shortened by %d skills, want 3: %v", got, w.creditSources(path.Steps[0]))
		}
	})
}

// Every ready-made goal has to produce a valid path for someone who starts
// from nothing and for someone who knows a good deal already.
func TestPlanEveryPreset(t *testing.T) {
	t.Parallel()
	w := realWorld(t)

	profiles := map[string]map[catalog.SkillID]planner.Holding{
		"newcomer":           nil,
		"frontend developer": w.frontendDeveloper(),
	}
	for preset := range w.c.Presets() {
		for who, have := range profiles {
			t.Run(preset.ID+"/"+who, func(t *testing.T) {
				t.Parallel()
				w := w.in(t)
				req := planner.Request{Have: have}
				for _, r := range preset.Requires {
					req.Targets = append(req.Targets, planner.Target(r))
				}
				path := w.plan(req)
				w.checkPath(req, path)

				if again := w.plan(req); !reflect.DeepEqual(path, again) {
					t.Error("planning the same request twice gave two different paths")
				}
				if have == nil && len(path.Steps) < len(preset.Requires) {
					t.Errorf("a newcomer gets %d steps for %d skills", len(path.Steps), len(preset.Requires))
				}
				w.checkOrderHolds(req, path)
			})
		}
	}
}

// checkOrderHolds works through a path one step at a time and makes sure
// that finishing a step never reshuffles what is left. "What comes next"
// is only worth something if it is still true after the next step.
//
// It takes the steps in the order of the path. Someone who finishes a later
// step first may see the rest move: a skill whose prerequisite is suddenly
// out of the way can go ahead of a step the goal ranks below it.
func (w world) checkOrderHolds(req planner.Request, path planner.Path) {
	w.t.Helper()

	have := maps.Clone(req.Have)
	if have == nil {
		have = make(map[catalog.SkillID]planner.Holding)
	}
	req.Have = have
	for len(path.Steps) > 0 {
		done, rest := path.Steps[0], w.steps(planner.Path{Steps: path.Steps[1:]})
		known := have[done.Skill]
		known.Level = done.To
		have[done.Skill] = known

		path = w.plan(req)
		if got := w.steps(path); !slices.Equal(got, rest) {
			w.t.Fatalf("after %s the path is\n%v\nwant what was left of it\n%v", w.steps(planner.Path{Steps: []planner.Step{done}})[0], got, rest)
		}
	}
}
