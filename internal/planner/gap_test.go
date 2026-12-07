package planner_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// needs writes a gap as "Skill have→want status origin" lines.
func (w world) needs(g planner.Gap) []string {
	var out []string
	for _, n := range g.Needs {
		line := w.c.Name(n.Skill) + " " + n.Have.String() + "→" + n.Want.String() +
			" " + string(n.Status) + " " + string(n.Origin)
		if len(n.NeededBy) > 0 {
			line += " for " + strings.Join(w.names(n.NeededBy), ", ")
		}
		out = append(out, line)
	}
	return out
}

func TestAnalyze(t *testing.T) {
	t.Parallel()
	w := realWorld(t)

	tests := []struct {
		name string
		req  planner.Request
		want []string
	}{
		{
			name: "no goal, no gap",
			req:  planner.Request{Have: w.have("Golang:expert")},
			want: nil,
		},
		{
			name: "goal skills keep their order and show where the person stands",
			req: planner.Request{
				Have:    w.have("Git:advanced", "SQL:beginner"),
				Targets: w.targets("SQL:intermediate", "Git:intermediate", "Redis:beginner"),
			},
			want: []string{
				"SQL beginner→intermediate partial goal",
				"Git advanced→intermediate met goal",
				"Redis none→beginner missing goal",
			},
		},
		{
			name: "prerequisites are followed all the way down",
			req:  planner.Request{Targets: w.targets("Next.js:beginner")},
			want: []string{
				"Next.js none→beginner missing goal",
				"CSS none→beginner missing prerequisite for React.js",
				"HTML none→beginner missing prerequisite for CSS, React.js",
				"JavaScript none→intermediate missing prerequisite for Node.js, React.js",
				"Node.js none→beginner missing prerequisite for Next.js",
				"React.js none→intermediate missing prerequisite for Next.js",
			},
		},
		{
			name: "a prerequisite that is already met asks nothing",
			req: planner.Request{
				Have:    w.have("JavaScript:advanced", "HTML:intermediate", "CSS:beginner"),
				Targets: w.targets("React.js:intermediate"),
			},
			want: []string{"React.js none→intermediate missing goal"},
		},
		{
			name: "a prerequisite known below the level needed is partial",
			req: planner.Request{
				Have:    w.have("SQL:beginner"),
				Targets: w.targets("PostgreSQL:beginner"),
			},
			want: []string{
				"PostgreSQL none→beginner missing goal",
				"SQL beginner→intermediate partial prerequisite for PostgreSQL",
			},
		},
		{
			name: "added skills come after the goal and bring their own prerequisites",
			req: planner.Request{
				Have:    w.have("Linux:beginner"),
				Targets: w.targets("Git:beginner"),
				Added:   w.targets("Kubernetes:beginner"),
			},
			want: []string{
				"Git none→beginner missing goal",
				"Kubernetes none→beginner missing added",
				"Docker none→intermediate missing prerequisite for Kubernetes",
			},
		},
		{
			name: "a skill wanted twice takes the higher level and the stronger origin",
			req: planner.Request{
				Targets: w.targets("SQL:beginner", "PostgreSQL:beginner"),
				Added:   w.targets("SQL:advanced"),
			},
			want: []string{
				"SQL none→advanced missing goal for PostgreSQL",
				"PostgreSQL none→beginner missing goal",
			},
		},
		{
			name: "a dropped skill stays on the list and pulls nothing in",
			req: planner.Request{
				Targets: w.targets("Kubernetes:beginner", "Git:beginner"),
				Dropped: w.ids("Kubernetes"),
			},
			want: []string{
				"Kubernetes none→beginner dropped goal",
				"Git none→beginner missing goal",
			},
		},
		{
			name: "a dropped prerequisite stays on the list too",
			req: planner.Request{
				Have:    w.have("Linux:beginner"),
				Targets: w.targets("Kubernetes:beginner"),
				Dropped: w.ids("Docker"),
			},
			want: []string{
				"Kubernetes none→beginner missing goal",
				"Docker none→intermediate dropped prerequisite for Kubernetes",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := w.in(t)
			gap, err := planner.Analyze(w.c, tt.req)
			if err != nil {
				t.Fatalf("Analyze() error: %v", err)
			}
			if got := w.needs(gap); !slices.Equal(got, tt.want) {
				t.Errorf("Analyze() needs:\n  %s\nwant:\n  %s",
					strings.Join(got, "\n  "), strings.Join(tt.want, "\n  "))
			}
		})
	}
}

// A level that is met when a skill is first looked at can stop being met
// when something else asks for more. The skill's own prerequisites have to
// be followed then.
func TestAnalyzeLooksAgainWhenALevelRises(t *testing.T) {
	t.Parallel()
	w := smallWorld(t,
		"Base 10",
		"Core 10 Base:beginner",
		"App 10 Core:advanced",
	)

	gap, err := planner.Analyze(w.c, planner.Request{
		Have:    w.have("Core:beginner"),
		Targets: w.targets("Core:beginner", "App:beginner"),
	})
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	want := []string{
		"Core beginner→advanced partial goal for App",
		"App none→beginner missing goal",
		"Base none→beginner missing prerequisite for Core",
	}
	if got := w.needs(gap); !slices.Equal(got, want) {
		t.Errorf("Analyze() needs:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestAnalyzeRejectsWhatItCannotPlan(t *testing.T) {
	t.Parallel()
	w := realWorld(t)
	golang := w.id("Golang")

	tests := []struct {
		name string
		req  planner.Request
		want string
	}{
		{"unknown target", planner.Request{Targets: []planner.Target{{Skill: 999999, Level: catalog.Beginner}}}, "not in the catalog"},
		{"unknown added skill", planner.Request{Added: []planner.Target{{Skill: 999999, Level: catalog.Beginner}}}, "not in the catalog"},
		{"unknown dropped skill", planner.Request{Dropped: []catalog.SkillID{999999}}, "not in the catalog"},
		{"unknown pinned skill", planner.Request{First: []catalog.SkillID{999999}}, "not in the catalog"},
		{"target without a level", planner.Request{Targets: []planner.Target{{Skill: golang}}}, "not a level to reach"},
		{"target with an invalid level", planner.Request{Targets: []planner.Target{{Skill: golang, Level: 9}}}, "not a level to reach"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := planner.Analyze(w.c, tt.req)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Analyze() error = %v, want one containing %q", err, tt.want)
			}
			if _, err := planner.Plan(w.c, tt.req); err == nil {
				t.Error("Plan() accepted the same request")
			}
		})
	}
}

func TestGapOpen(t *testing.T) {
	t.Parallel()
	w := realWorld(t)

	gap, err := planner.Analyze(w.c, planner.Request{
		Have:    w.have("Git:advanced", "SQL:beginner"),
		Targets: w.targets("SQL:intermediate", "Git:intermediate", "Redis:beginner", "Jira:beginner"),
		Dropped: w.ids("Jira"),
	})
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}
	var open []string
	for _, n := range gap.Open() {
		open = append(open, w.c.Name(n.Skill))
	}
	if want := []string{"SQL", "Redis"}; !slices.Equal(open, want) {
		t.Errorf("Open() = %v, want %v", open, want)
	}
}
