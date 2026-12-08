package web_test

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

func TestCreatingAndDeletingAProfile(t *testing.T) {
	t.Parallel()

	t.Run("a profile is created and opened", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		page, landed := s.browser().submit("/profiles", url.Values{
			"name": {"  Sam Field "}, "headline": {"Back-end developer"},
		})

		list, err := s.svc.Profiles(t.Context())
		if err != nil || len(list) != 1 {
			t.Fatalf("the service keeps %d profiles (%v), want 1", len(list), err)
		}
		if want := "/p/" + list[0].ID.String(); landed != want {
			t.Errorf("the browser was sent to %s, want %s", landed, want)
		}
		if list[0].Name != "Sam Field" || list[0].Headline != "Back-end developer" {
			t.Errorf("the profile is %q, %q", list[0].Name, list[0].Headline)
		}
		wantNotes(t, page, shown{Title: "Profile created", Details: []string{"Add what you know, then pick a goal."}})
		if !page.has("Nothing yet. Add the languages and tools you work with.") {
			t.Errorf("the new profile is not shown as empty:\n%s", page.text())
		}
	})

	t.Run("a profile without a name is not", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		page, landed := s.browser().submit("/profiles", url.Values{"name": {"   "}, "headline": {"Back-end developer"}})
		if landed != "/" {
			t.Errorf("the browser was sent to %s, want the home page", landed)
		}
		wantNotes(t, page, refused("The name is required."))
		if list, err := s.svc.Profiles(t.Context()); err != nil || len(list) != 0 {
			t.Errorf("the service keeps %d profiles (%v), want none", len(list), err)
		}
	})

	t.Run("the example profile is created and opened", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		page, landed := s.browser().submit("/profiles/example", nil)

		list, err := s.svc.Profiles(t.Context())
		if err != nil || len(list) != 1 {
			t.Fatalf("the service keeps %d profiles (%v), want 1", len(list), err)
		}
		if want := "/p/" + list[0].ID.String(); landed != want {
			t.Errorf("the browser was sent to %s, want %s", landed, want)
		}
		wantNotes(t, page, shown{Title: "Example profile created", Details: []string{
			"Alex Rivers is an invented developer. Change anything, then pick a goal.",
		}})
		if !page.has("15 skills.") {
			t.Errorf("the example profile is not shown with its skills:\n%s", page.text())
		}
	})

	t.Run("a profile is deleted with all it holds", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		b := s.browser()

		page, landed := b.submit("/p/"+id.String()+"/delete", nil)
		if landed != "/" {
			t.Errorf("the browser was sent to %s, want the home page", landed)
		}
		wantNotes(t, page, shown{Title: "Profile deleted", Details: []string{"Its goal, its progress and its history went with it."}})
		if page.has("Alex Rivers") {
			t.Error("the home page still lists the profile")
		}
		if res := b.get("/p/" + id.String()); res.Status != http.StatusNotFound {
			t.Errorf("the page of the deleted profile answers %d, want %d", res.Status, http.StatusNotFound)
		}
	})
}

func TestSkillForms(t *testing.T) {
	t.Parallel()

	t.Run("a skill is added by name", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()

		page, landed := s.browser().submit(base+"/skills", url.Values{"skill": {" golang "}, "level": {"Beginner"}, "years": {"0.5"}})
		if landed != base {
			t.Errorf("the browser was sent to %s, want %s", landed, base)
		}
		wantNotes(t, page, shown{Title: "Golang set to beginner on the profile"})

		p := s.profile(id)
		want := learning.Known{Skill: s.skill("Golang"), Level: catalog.Beginner, Years: 0.5}
		if got := p.Skills[len(p.Skills)-1]; got != want || len(p.Skills) != 16 {
			t.Errorf("the profile ends with %+v among %d skills, want %+v among 16", got, len(p.Skills), want)
		}
	})

	t.Run("a skill is changed by the number its row sends", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()
		sql := s.skill("SQL")

		page, _ := s.browser().submit(base+"/skills", url.Values{"skill": {fmt.Sprint(sql)}, "level": {"advanced"}, "years": {""}})
		wantNotes(t, page, shown{Title: "SQL set to advanced on the profile"})
		p := s.profile(id)
		if got := p.Level(sql); got != catalog.Advanced || len(p.Skills) != 15 {
			t.Errorf("SQL is at %s among %d skills, want advanced among 15", got, len(p.Skills))
		}
	})

	t.Run("raising a level finishes the steps that led to it", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()
		first := s.firstStep(id)

		page, _ := s.browser().submit(base+"/skills", url.Values{
			"skill": {s.skills.Name(first.Skill)}, "level": {first.To.String()},
		})
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := "That finishes 1 step: "; len(event.Details) == 0 || !strings.HasPrefix(event.Details[0], want) {
			t.Errorf("the history does not say which step the change finished: %q", event.Details)
		}
		if done := s.profile(id).Goal.Done; len(done) != 1 || done[0].Skill != first.Skill || done[0].To != first.To {
			t.Errorf("finished steps: %+v, want the first step of the path", done)
		}
	})

	t.Run("a skill is taken off", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()
		jest := s.skill("Jest")

		page, landed := s.browser().submit(fmt.Sprintf("%s/skills/%d/remove", base, jest), nil)
		if landed != base {
			t.Errorf("the browser was sent to %s, want %s", landed, base)
		}
		wantNotes(t, page, shown{Title: "Jest taken off the profile"})
		if p := s.profile(id); p.Level(jest) != catalog.None || len(p.Skills) != 14 {
			t.Errorf("Jest is at %s among %d skills, want it gone from 14", p.Level(jest), len(p.Skills))
		}
	})

	refusals := []struct {
		name   string
		target string // under the profile
		form   url.Values
		want   string
	}{
		{"no skill", "/skills", url.Values{"level": {"beginner"}}, "Name a skill."},
		{"a skill the catalog does not have", "/skills", url.Values{"skill": {"Cobol 2000"}, "level": {"beginner"}},
			`"Cobol 2000" is not a skill in the catalog.`},
		{"no level", "/skills", url.Values{"skill": {"Golang"}}, "Pick a level from beginner to expert."},
		{"a level that does not exist", "/skills", url.Values{"skill": {"Golang"}, "level": {"wizard"}},
			"Pick a level from beginner to expert."},
		{"the level that means not knowing it", "/skills", url.Values{"skill": {"Golang"}, "level": {"none"}},
			"Pick a level from beginner to expert for Golang."},
		{"years that are not a number", "/skills", url.Values{"skill": {"Golang"}, "level": {"beginner"}, "years": {"a few"}},
			"Years of experience is a number, such as 2 or 0.5."},
		{"more years than a career has", "/skills", url.Values{"skill": {"Golang"}, "level": {"beginner"}, "years": {"99"}},
			"Years of experience with Golang must be between 0 and 60."},
		{"years that are not a count of anything", "/skills", url.Values{"skill": {"Golang"}, "level": {"beginner"}, "years": {"NaN"}},
			"Years of experience with Golang must be between 0 and 60."},
		{"taking off a skill the profile does not have", "/skills/%d/remove", nil, "Golang is not on the profile."},
	}
	for _, tt := range refusals {
		t.Run("refused: "+tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{})
			id := s.example()
			base := "/p/" + id.String()
			before := s.profile(id)

			target := base + tt.target
			if strings.Contains(target, "%d") {
				target = fmt.Sprintf(target, s.skill("Golang"))
			}
			page, landed := s.browser().submit(target, tt.form)
			if landed != base {
				t.Errorf("the browser was sent to %s, want %s", landed, base)
			}
			wantNotes(t, page, refused(tt.want))
			if after := s.profile(id); !reflect.DeepEqual(after, before) {
				t.Errorf("the profile changed:\n got: %+v\nwant: %+v", after, before)
			}
		})
	}
}

func TestGoalForms(t *testing.T) {
	t.Parallel()

	t.Run("a ready-made goal is set", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()

		page, landed := s.browser().submit(base+"/goal/preset", url.Values{"preset": {goBackend}})
		if landed != base+"/goal" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/goal")
		}
		event := s.lastEvent(id)
		if event.Summary != "Goal set: "+goBackendTitle || len(event.Details) == 0 {
			t.Errorf("the history starts with %+v", event)
		}
		wantNotes(t, page, said(event))
		if g := s.profile(id).Goal; g == nil || g.Preset != goBackend || g.Kind != learning.RoleGoal {
			t.Errorf("the goal of the profile is %+v", g)
		}
	})

	t.Run("a project is read by the rules when there is no model", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()
		const description = "A booking service for a small clinic: a REST API in Go with PostgreSQL behind it, shipped in Docker."

		page, landed := s.browser().submit(base+"/goal/project", url.Values{
			"title": {"Clinic bookings"}, "description": {description},
		})
		if landed != base+"/goal" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/goal")
		}
		const notice = "No language model is configured, so this comes from the catalog's rules."
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := "The description was matched against the catalog by rules. " + notice; event.Summary != "Goal set: Clinic bookings" || event.Details[0] != want {
			t.Errorf("the history starts with %+v", event)
		}

		g := s.profile(id).Goal
		var targets []string
		for _, target := range g.Targets {
			targets = append(targets, s.skills.Name(target.Skill))
		}
		if want := []string{"REST API", "Golang", "PostgreSQL", "Docker"}; !slices.Equal(targets, want) {
			t.Errorf("the project takes %v, want %v", targets, want)
		}
		for _, words := range []string{
			"Clinic bookings", "Project goal, set on 8 Dec 2026, 01:30.",
			"The project, in your words " + description,
			"Catalog rules " + notice + " 8 Dec 2026, 01:30",
			`The description mentions "REST API".`, `The description mentions "Go".`,
			`The description mentions "PostgreSQL".`, `The description mentions "Docker".`,
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q\n%s", words, page.text())
			}
		}
	})

	t.Run("a project is read by the model when there is one", func(t *testing.T) {
		t.Parallel()
		m := &model{}
		s := newSite(t, setup{Model: m})
		m.reading = learning.Interpretation{
			Title: "Sensor dashboard",
			Targets: []learning.Target{
				{Skill: s.skill("Rust"), Level: catalog.Intermediate, Reason: "The firmware side is written in it."},
				{Skill: s.skill("PostgreSQL"), Level: catalog.Beginner, Reason: "Readings are kept in it."},
			},
		}
		id := s.example()
		base := "/p/" + id.String()

		page, _ := s.browser().submit(base+"/goal/project", url.Values{"description": {"Something with sensors."}})
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := "The description was read by " + modelName + "."; event.Summary != "Goal set: Sensor dashboard" || event.Details[0] != want {
			t.Errorf("the history starts with %+v", event)
		}
		for _, words := range []string{
			"Sensor dashboard",
			"The project, in your words Something with sensors. " + modelName + " 8 Dec 2026, 01:30",
			"The firmware side is written in it.", "Readings are kept in it.",
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q\n%s", words, page.text())
			}
		}
		if page.has("Catalog rules") {
			t.Error("the page says the rules read the project, and the model did")
		}
	})

	t.Run("a skill is added to the goal", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()

		page, landed := s.browser().submit(base+"/goal/skills", url.Values{"skill": {"k8s"}, "level": {"advanced"}})
		if landed != base+"/goal" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/goal")
		}
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if event.Summary != "Kubernetes added to the goal at advanced" {
			t.Errorf("the history ends with %q", event.Summary)
		}
		targets := s.profile(id).Goal.Targets
		want := learning.Target{Skill: s.skill("Kubernetes"), Level: catalog.Advanced, Added: true}
		if got := targets[len(targets)-1]; got != want {
			t.Errorf("the goal ends with %+v, want %+v", got, want)
		}
		if !page.has("Kubernetes Missing Added by you") {
			t.Errorf("the gap does not show the skill as added by the person:\n%s", page.text())
		}

		// The same form with another level changes what the goal asks
		// for, and the note says so.
		page, _ = s.browser().submit(base+"/goal/skills", url.Values{"skill": {"Kubernetes"}, "level": {"beginner"}})
		event = s.lastEvent(id)
		wantNotes(t, page, said(event))
		if event.Summary != "The goal now asks for Kubernetes at beginner, not advanced" {
			t.Errorf("the history ends with %q", event.Summary)
		}
		page, _ = s.browser().submit(base+"/goal/skills", url.Values{"skill": {"Kubernetes"}, "level": {"beginner"}})
		wantNotes(t, page, refused("The goal already asks for Kubernetes at beginner."))
	})

	t.Run("a skill is left out, brought back, moved to the front and let go", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()
		b := s.browser()
		docker := s.skill("Docker")
		action := func(what string) string { return fmt.Sprintf("%s/goal/skills/%d/%s", base, docker, what) }

		steps := []struct {
			action  string
			summary string
			dropped []catalog.SkillID
			first   []catalog.SkillID
		}{
			{"pin", "Docker moved to the front", nil, []catalog.SkillID{docker}},
			{"unpin", "Docker back where the plan puts it", nil, nil},
			{"drop", "Docker left out of the plan", []catalog.SkillID{docker}, nil},
			{"restore", "Docker back on the plan", nil, nil},
		}
		for _, step := range steps {
			page, landed := b.submit(action(step.action), nil)
			if landed != base+"/goal" {
				t.Errorf("%s: the browser was sent to %s, want %s", step.action, landed, base+"/goal")
			}
			event := s.lastEvent(id)
			wantNotes(t, page, said(event))
			if event.Summary != step.summary {
				t.Errorf("%s: the history ends with %q, want %q", step.action, event.Summary, step.summary)
			}
			g := s.profile(id).Goal
			if !slices.Equal(g.Dropped, step.dropped) || !slices.Equal(g.First, step.first) {
				t.Errorf("%s: left out %v and in front %v, want %v and %v", step.action, g.Dropped, g.First, step.dropped, step.first)
			}
		}
	})

	refusals := []struct {
		name   string
		target string // under the profile; %d is Docker
		form   url.Values
		want   string
	}{
		{"a ready-made goal that does not exist", "/goal/preset", url.Values{"preset": {"stack-cobol"}},
			`There is no ready-made goal called "stack-cobol".`},
		{"no ready-made goal at all", "/goal/preset", nil, `There is no ready-made goal called "".`},
		{"adding a skill the catalog does not have", "/goal/skills", url.Values{"skill": {"Cobol 2000"}, "level": {"beginner"}},
			`"Cobol 2000" is not a skill in the catalog.`},
		{"adding a skill at no level", "/goal/skills", url.Values{"skill": {"Kubernetes"}, "level": {"wizard"}},
			"Pick a level from beginner to expert."},
		{"bringing back what was not left out", "/goal/skills/%d/restore", nil, "Docker was not left out."},
		{"letting go what was not moved", "/goal/skills/%d/unpin", nil, "Docker was not moved to the front."},
	}
	for _, tt := range refusals {
		t.Run("refused: "+tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{})
			id := s.withGoal()
			base := "/p/" + id.String()
			before := s.profile(id)

			target := base + tt.target
			if strings.Contains(target, "%d") {
				target = fmt.Sprintf(target, s.skill("Docker"))
			}
			page, landed := s.browser().submit(target, tt.form)
			if landed != base+"/goal" {
				t.Errorf("the browser was sent to %s, want %s", landed, base+"/goal")
			}
			wantNotes(t, page, refused(tt.want))
			if after := s.profile(id); !reflect.DeepEqual(after, before) {
				t.Errorf("the profile changed:\n got: %+v\nwant: %+v", after, before)
			}
		})
	}
}

// A description takes a while to write. When it is refused the page comes
// back with what was typed, and nothing is lost.
func TestAProjectThatIsRefusedIsShownAgain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		advisor     learning.Advisor // nil for the rules
		description string
		status      int
		title       string
		reason      string
	}{
		{
			name:        "nothing in it names a skill",
			description: "Something nice for my grandmother <3",
			status:      http.StatusUnprocessableEntity,
			// Who looked is part of the answer: a model may read what the
			// rules can place nothing in.
			title: "Nothing in that description matches a skill in the catalog. Name the languages and tools the project uses, or pick a ready-made goal. " +
				"No language model is configured, so this comes from the catalog's rules.",
		},
		{
			name:        "it is empty",
			description: "   ",
			status:      http.StatusUnprocessableEntity,
			title:       "The description is required.",
		},
		{
			name:        "the advisor has no answer at all",
			advisor:     &model{err: errDown},
			description: "A REST API in Go.",
			status:      http.StatusBadGateway,
			title:       "The advisor could not answer",
			reason:      "Nothing was changed. Try again in a moment.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{Advisor: tt.advisor})
			id := s.withGoal()
			base := "/p/" + id.String()
			before := s.profile(id)

			b := s.browser()
			page := b.post(base+"/goal/project", url.Values{"title": {`Gran's "thing"`}, "description": {tt.description}})
			if page.Status != tt.status {
				t.Fatalf("status %d, want %d\n%s", page.Status, tt.status, excerpt(page.Body))
			}
			if got := page.Header.Get("Location"); got != "" {
				t.Errorf("the browser is sent to %s, and should stay on the form", got)
			}
			if want := strings.TrimSpace(tt.title + " " + tt.reason); !page.has(want) {
				t.Errorf("the form does not say why it was refused: %q\n%s", want, page.text())
			}
			if !strings.Contains(page.Body, `name="title" maxlength="120" autocomplete="off" value="Gran&#39;s &#34;thing&#34;"`) {
				t.Error("the title that was typed is not in its field")
			}
			if tt.description != "" && !strings.Contains(page.Body, ">"+strings.ReplaceAll(tt.description, "<", "&lt;")+"</textarea>") {
				t.Error("the description that was typed is not in its field")
			}
			// The form is shown where goals are chosen, with the goal the
			// profile already has left alone.
			if !page.has("Choose another goal") {
				t.Errorf("the form is not shown among the ways to set a goal:\n%s", page.text())
			}
			if len(page.notes()) != 0 || len(page.Set) != 0 {
				t.Errorf("the page leaves notes %+v and cookies %v, and the reason is on the form", page.notes(), page.Set)
			}
			if after := s.profile(id); !reflect.DeepEqual(after, before) {
				t.Errorf("the profile changed:\n got: %+v\nwant: %+v", after, before)
			}
			// What the person is not told is in the log, once: why the
			// advisor had no answer. A form the person can correct is no
			// failure of the service, and nothing is logged about it.
			logged := s.log.lines("level=WARN", "the advisor gave no answer")
			if tt.status == http.StatusBadGateway {
				if len(logged) != 1 || !strings.Contains(logged[0], `route="POST /p/{id}/goal/project"`) || !strings.Contains(logged[0], errDown.Error()) {
					t.Errorf("the log says %q, want one warning with the route and the cause", logged)
				}
			} else if len(logged) != 0 {
				t.Errorf("the log reports a form that was refused: %q", logged)
			}
			if failed := s.log.lines("level=ERROR"); len(failed) != 0 {
				t.Errorf("the log reports a failure of the service: %q", failed)
			}
		})
	}
}

func TestProgressForms(t *testing.T) {
	t.Parallel()

	t.Run("the pace and the deadline are set", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()

		page, landed := s.browser().submit(base+"/pace", url.Values{
			"hours": {"2"}, "minutes": {"30"}, "days": {"mon", "wed", "sat"}, "deadline": {"2027-12-31"},
		})
		if landed != base+"/path" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/path")
		}
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := "Pace set to 2h 30m on Mon, Wed and Sat, to be done by 31 Dec 2027"; event.Summary != want {
			t.Errorf("the history ends with %q, want %q", event.Summary, want)
		}
		g := s.profile(id).Goal
		wantPace := planner.Pace{PerDay: 150 * time.Minute, Days: planner.WeekdaysOf(time.Monday, time.Wednesday, time.Saturday)}
		if g.Pace != wantPace || g.Deadline != planner.Date(2027, time.December, 31) {
			t.Errorf("the goal has pace %+v and deadline %s", g.Pace, g.Deadline)
		}
		// The form shows what was set, ready to be changed again.
		for _, field := range []string{
			`name="hours" value="2"`, `name="minutes" value="30"`,
			`name="days" value="mon" checked`, `name="days" value="wed" checked`, `name="days" value="sat" checked`,
			`name="deadline" value="2027-12-31"`,
		} {
			if !strings.Contains(page.Body, field) {
				t.Errorf("the pace form does not hold %s", field)
			}
		}
		if strings.Contains(page.Body, `name="days" value="tue" checked`) {
			t.Error("the pace form ticks Tuesday, which is not a study day")
		}
		if !page.has("On track for 31 Dec 2027.") {
			t.Errorf("the page does not measure the plan against the deadline:\n%s", page.text())
		}
	})

	t.Run("study time is logged for a step", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()
		first := s.firstStep(id)
		name := s.skills.Name(first.Skill)

		page, landed := s.browser().submit(base+"/sessions", url.Values{
			"skill": {fmt.Sprint(first.Skill)}, "hours": {"2"}, "minutes": {"30"}, "day": {today}, "note": {"The tour, twice"},
		})
		if landed != base+"/path" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/path")
		}
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := "2h 30m logged for " + name; event.Summary != want {
			t.Errorf("the history ends with %q, want %q", event.Summary, want)
		}
		want := learning.Session{Day: planner.Date(2026, time.December, 8), Skill: first.Skill, Spent: 150 * time.Minute, Note: "The tour, twice"}
		if got := s.profile(id).Goal.Sessions; len(got) != 1 || got[0] != want {
			t.Errorf("the sessions of the goal: %+v, want %+v", got, want)
		}
		if words := "2h 30m logged " + phrase.Hours(first.Effort) + " planned"; !page.has(words) {
			t.Errorf("the step does not show %q\n%s", words, page.text())
		}
		// What the person wrote about the session is in the history, and
		// stays there after the note of this one change is gone.
		if again := s.browser().get(landed); !again.has("Your note: The tour, twice") {
			t.Errorf("the history does not show what was written about the session:\n%s", again.text())
		}
	})

	t.Run("a step is marked as done and the next one comes up", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()
		first := s.firstStep(id)
		name := s.skills.Name(first.Skill)

		page, landed := s.browser().submit(stepAddress(id, first.Key())+"/done", nil)
		if landed != base+"/path" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/path")
		}
		event := s.lastEvent(id)
		wantNotes(t, page, said(event))
		if want := fmt.Sprintf("Finished %s to %s", name, first.To); event.Summary != want {
			t.Errorf("the history ends with %q, want %q", event.Summary, want)
		}

		p := s.profile(id)
		if got := p.Level(first.Skill); got != first.To {
			t.Errorf("the profile has %s at %s, want %s", name, got, first.To)
		}
		next := s.firstStep(id)
		if next.Key() == first.Key() {
			t.Fatalf("the path still starts with %s to %s", name, first.To)
		}
		var marked []string
		for _, row := range stepRows(page) {
			if row.next {
				marked = append(marked, row.anchor)
			}
		}
		if want := fmt.Sprintf("step-%d-%s", next.Skill, next.To); !slices.Equal(marked, []string{want}) {
			t.Errorf("the page marks %v as the next step, want %s", marked, s.skills.Name(next.Skill))
		}
		if words := fmt.Sprintf("Finished %s to %s 8 Dec 2026", name, first.To); !page.has(words) {
			t.Errorf("the page does not list the finished step: %q\n%s", words, page.text())
		}
	})

	t.Run("a step is explained on the step itself", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		first := s.firstStep(id)
		b := s.browser()

		res := b.post(stepAddress(id, first.Key())+"/brief", nil)
		anchor := fmt.Sprintf("/p/%s/path#step-%d-%s", id, first.Skill, first.To)
		if res.Status != http.StatusSeeOther || res.Header.Get("Location") != anchor {
			t.Fatalf("status %d to %q, want %d to %s", res.Status, res.Header.Get("Location"), http.StatusSeeOther, anchor)
		}
		if len(res.Set) != 0 {
			t.Errorf("the answer leaves a note, and the advice is the answer: %v", res.Set)
		}

		kept := s.firstStep(id).Brief
		if kept == nil || kept.By.Source != learning.FromRules {
			t.Fatalf("the advice kept for the step: %+v, want the rules' own", kept)
		}
		page := b.get(anchor)
		for _, words := range []string{
			"Where to put the effort " + kept.Focus,
			"Things to build or do " + strings.Join(kept.Practice, " "),
			"Ways to check yourself " + strings.Join(kept.DoneWhen, " "),
			"Catalog rules No language model is configured, so this comes from the catalog's rules. 8 Dec 2026, 01:30",
			"Ask again",
		} {
			if !page.has(words) {
				t.Errorf("the step does not say %q\n%s", words, page.text())
			}
		}
		if !hidden(page.Body, "fresh", "1") {
			t.Error("asking again does not ask for a new answer")
		}
	})

	t.Run("advice a model wrote is kept until a new answer is asked for", func(t *testing.T) {
		t.Parallel()
		m := &model{briefing: learning.Briefing{
			Focus:    "Spend the time on interfaces.",
			Practice: []string{"Write a small tool."},
			DoneWhen: []string{"You can explain a nil interface."},
		}}
		s := newSite(t, setup{Model: m, Demo: true})
		id := s.withGoal()
		first := s.firstStep(id)
		b := s.browser()
		brief := stepAddress(id, first.Key()) + "/brief"

		page, _ := b.submit(brief, nil)
		if !page.has("Spend the time on interfaces.") || !page.has(modelName+" 8 Dec 2026, 01:30") {
			t.Fatalf("the step does not show the model's advice:\n%s", page.text())
		}

		// The model stops answering. What it wrote is still there, and is
		// not asked for again...
		s.faults.Simulate(advisor.Overloaded)
		page, _ = b.submit(brief, nil)
		if !page.has("Spend the time on interfaces.") {
			t.Errorf("the model's advice is gone:\n%s", page.text())
		}
		// ...until the person asks for a new answer, which says where it
		// came from.
		page, _ = b.submit(brief, url.Values{"fresh": {"1"}})
		if page.has("Spend the time on interfaces.") {
			t.Error("a new answer was asked for, and the old one is still shown")
		}
		if want := "Catalog rules The model's service is having trouble right now. This comes from the catalog's rules instead."; !page.has(want) {
			t.Errorf("the step does not say %q\n%s", want, page.text())
		}
	})

	t.Run("an advisor with no answer leaves a note and a line in the log", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Advisor: &model{err: errDown}})
		id := s.withGoal()
		base := "/p/" + id.String()
		first := s.firstStep(id)

		page, landed := s.browser().submit(stepAddress(id, first.Key())+"/brief", nil)
		if landed != base+"/path" {
			t.Errorf("the browser was sent to %s, want %s", landed, base+"/path")
		}
		wantNotes(t, page, shown{Title: "The advisor could not answer", Details: []string{"Nothing was changed. Try again in a moment."}, Error: true})
		if s.firstStep(id).Brief != nil {
			t.Error("advice was kept, and there was none")
		}
		logged := s.log.lines("level=WARN", "the advisor gave no answer")
		if len(logged) != 1 || !strings.Contains(logged[0], `route="POST /p/{id}/steps/{skill}/{level}/brief"`) || !strings.Contains(logged[0], errDown.Error()) {
			t.Errorf("the log says %q, want one warning with the route and the cause", logged)
		}
	})

	refusals := []struct {
		name   string
		target string // under the profile; %d is the skill of the first step, %s the level it leads to
		form   url.Values
		want   string
	}{
		{"a pace of no time at all", "/pace", url.Values{"days": {"mon"}},
			"Pick at least one study day, and between 15m and 12h a day."},
		{"a pace on no day", "/pace", url.Values{"hours": {"1"}},
			"Pick at least one study day, and between 15m and 12h a day."},
		{"a day that no week has", "/pace", url.Values{"hours": {"1"}, "days": {"mon", "someday"}},
			`"someday" is not a day of the week. Write mon, tue, wed, thu, fri, sat or sun.`},
		{"hours that are not a whole number", "/pace", url.Values{"hours": {"1.5"}, "days": {"mon"}},
			"Give the time as hours and minutes, in whole numbers."},
		{"hours below zero", "/pace", url.Values{"hours": {"-1"}, "days": {"mon"}},
			"Give the time as hours and minutes, in whole numbers."},
		{"more hours than a duration can count", "/pace", url.Values{"hours": {"99999999999"}, "days": {"mon"}},
			"Give the time as hours and minutes, in whole numbers."},
		{"more minutes than a duration can count", "/pace", url.Values{"minutes": {"99999999999"}, "days": {"mon"}},
			"Give the time as hours and minutes, in whole numbers."},
		{"a deadline that is not a date", "/pace", url.Values{"hours": {"1"}, "days": {"mon"}, "deadline": {"next spring"}},
			"Give the day as a date, such as 2026-12-31."},
		// Read as no date, this one would have taken the deadline away
		// without a word.
		{"a deadline on the day dates are counted from", "/pace", url.Values{"hours": {"1"}, "days": {"mon"}, "deadline": {"1970-01-01"}},
			"Give the day as a date, such as 2026-12-31."},
		{"a deadline that has passed", "/pace", url.Values{"hours": {"1"}, "days": {"mon"}, "deadline": {"2026-12-01"}},
			"A deadline of 1 Dec 2026 comes before the plan starts, on 8 Dec 2026. Pick a later day, or none."},
		{"a session of no time", "/sessions", url.Values{"skill": {"%d"}, "day": {today}},
			"A session lasts between 1 minute and 16h."},
		{"a session whose minutes are not a number", "/sessions", url.Values{"skill": {"%d"}, "minutes": {"a few"}, "day": {today}},
			"Give the time as hours and minutes, in whole numbers."},
		{"a session for no skill", "/sessions", url.Values{"hours": {"1"}, "day": {today}}, "Name a skill."},
		{"a session for a skill that is not on the path", "/sessions", url.Values{"skill": {"JavaScript"}, "hours": {"1"}, "day": {today}},
			"JavaScript is not a step of the path."},
		{"a session on a day that has not come", "/sessions", url.Values{"skill": {"%d"}, "hours": {"1"}, "day": {"2026-12-09"}},
			"9 Dec 2026 has not come yet. Log a session on the day it happens, or afterwards."},
		{"a session from before the goal was set", "/sessions", url.Values{"skill": {"%d"}, "hours": {"1"}, "day": {"2026-12-07"}},
			"This goal was set on 8 Dec 2026. What you learned before that belongs on the profile: raise the level there."},
		{"a session on a day that is not a date", "/sessions", url.Values{"skill": {"%d"}, "hours": {"1"}, "day": {"yesterday"}},
			"Give the day as a date, such as 2026-12-31."},
		{"finishing a step that is not the next stretch of its skill", "/steps/%d/expert/done", nil,
			"The path has changed: %s to expert is not its next stretch any more. Load the page again."},
		{"advice on a step that is not on the path", "/steps/%d/expert/brief", nil,
			"%s to expert is not a step of the path."},
	}
	for _, tt := range refusals {
		t.Run("refused: "+tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{})
			id := s.withGoal()
			base := "/p/" + id.String()
			first := s.firstStep(id)
			before := s.profile(id)

			target := base + tt.target
			if strings.Contains(target, "%d") {
				target = fmt.Sprintf(target, first.Skill)
			}
			form := url.Values{}
			for name, values := range tt.form {
				for _, v := range values {
					form.Add(name, strings.ReplaceAll(v, "%d", fmt.Sprint(first.Skill)))
				}
			}
			want := tt.want
			if strings.Contains(want, "%s") {
				want = fmt.Sprintf(want, s.skills.Name(first.Skill))
			}

			page, landed := s.browser().submit(target, form)
			if landed != base+"/path" {
				t.Errorf("the browser was sent to %s, want %s", landed, base+"/path")
			}
			wantNotes(t, page, refused(want))
			if after := s.profile(id); !reflect.DeepEqual(after, before) {
				t.Errorf("the profile changed:\n got: %+v\nwant: %+v", after, before)
			}
		})
	}
}

// A change that needs a goal, made on a profile that has none, leads to
// where a goal is picked.
func TestAChangeThatNeedsAGoal(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	base := "/p/" + id.String()
	golang := s.skill("Golang")

	tests := []struct {
		name   string
		target string
		form   url.Values
	}{
		{"adding a skill to the goal", "/goal/skills", url.Values{"skill": {"Golang"}, "level": {"beginner"}}},
		{"leaving a skill out", fmt.Sprintf("/goal/skills/%d/drop", golang), nil},
		{"bringing a skill back", fmt.Sprintf("/goal/skills/%d/restore", golang), nil},
		{"moving a skill to the front", fmt.Sprintf("/goal/skills/%d/pin", golang), nil},
		{"letting a skill go where the plan puts it", fmt.Sprintf("/goal/skills/%d/unpin", golang), nil},
		{"setting the pace", "/pace", url.Values{"hours": {"1"}, "days": {"mon"}}},
		{"logging study time", "/sessions", url.Values{"skill": {"Golang"}, "hours": {"1"}, "day": {today}}},
		{"finishing a step", fmt.Sprintf("/steps/%d/beginner/done", golang), nil},
		{"asking for advice on a step", fmt.Sprintf("/steps/%d/beginner/brief", golang), nil},
	}
	// The cases run side by side, inside a test of their own: it is over
	// when they all are, and only then is what they left behind looked at.
	t.Run("tried", func(t *testing.T) {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				page, landed := s.browser().submit(base+tt.target, tt.form)
				if landed != base+"/goal" {
					t.Errorf("the browser was sent to %s, want %s", landed, base+"/goal")
				}
				wantNotes(t, page, shown{Title: "Pick a goal first", Details: []string{"This profile has no goal yet."}, Error: true})
				if !page.has("Where do you want to get to?") {
					t.Errorf("the page does not offer the ways to set a goal:\n%s", page.text())
				}
			})
		}
	})

	if s.profile(id).Goal != nil {
		t.Error("the profile has a goal now, and nobody set one")
	}
}

func TestFormsThatCannotBeRead(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	target := "/p/" + id.String() + "/skills"
	before := s.profile(id)

	tests := []struct {
		name   string
		body   string
		status int
		want   string
	}{
		{
			name:   "more than the service reads",
			body:   "skill=Golang&level=beginner&years=" + strings.Repeat("1", 64<<10),
			status: http.StatusRequestEntityTooLarge,
			want:   "413 Too much to read That is more than this service reads in one request. Back to the start",
		},
		{
			name:   "a body that is not a form",
			body:   "skill=%zz&level=beginner",
			status: http.StatusBadRequest,
			want:   "400 That could not be read The request did not have the shape this service expects. Back to the start",
		},
	}
	// The cases run side by side, inside a test of their own: it is over
	// when they all are, and only then is what they left behind looked at.
	t.Run("refused", func(t *testing.T) {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				page := s.browser().send(formRequest(t.Context(), target, tt.body))
				if page.Status != tt.status {
					t.Fatalf("status %d, want %d", page.Status, tt.status)
				}
				if got := page.text(); got != tt.want {
					t.Errorf("the page says:\n got: %q\nwant: %q", got, tt.want)
				}
			})
		}
	})

	// A form of exactly the size the service reads goes through.
	fits := "skill=Golang&level=beginner&note=" + strings.Repeat("x", 64<<10-len("skill=Golang&level=beginner&note="))
	if res := s.browser().send(formRequest(t.Context(), target, fits)); res.Status != http.StatusSeeOther {
		t.Errorf("a form of %d bytes is answered with %d, want %d", len(fits), res.Status, http.StatusSeeOther)
	}
	after := s.profile(id)
	if got := after.Level(s.skill("Golang")); got != catalog.Beginner || len(after.Skills) != len(before.Skills)+1 {
		t.Errorf("after the forms the profile has Golang at %s among %d skills, want beginner among %d",
			got, len(after.Skills), len(before.Skills)+1)
	}
}

// Every address that takes a form says so when the form cannot be read,
// and changes nothing.
func TestEveryFormRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Model: &model{}, Demo: true})
	id := s.withGoal()
	base := "/p/" + id.String()
	first := s.firstStep(id)
	before := s.profile(id)

	for _, target := range []string{
		"/profiles",
		base + "/skills",
		base + "/goal/preset",
		base + "/goal/project",
		base + "/goal/skills",
		base + "/pace",
		base + "/sessions",
		stepAddress(id, first.Key()) + "/brief",
		"/demo/model",
		"/demo/clock",
	} {
		res := s.browser().send(formRequest(t.Context(), target, "name=%zz&skill=%zz&description=%zz&days=%zz"))
		if res.Status != http.StatusBadRequest || !res.has("That could not be read") {
			t.Errorf("POST %s: status %d, want %d and a page that says the form could not be read", target, res.Status, http.StatusBadRequest)
		}
	}
	if after := s.profile(id); !reflect.DeepEqual(after, before) {
		t.Errorf("the profile changed:\n got: %+v\nwant: %+v", after, before)
	}
	if list, err := s.svc.Profiles(t.Context()); err != nil || len(list) != 1 {
		t.Errorf("the service keeps %d profiles (%v), want the one it had", len(list), err)
	}
	if planner.DayOf(s.clock.Now()) != planner.Date(2026, time.December, 8) || s.faults.Simulating() != "" {
		t.Error("the demo controls were moved by forms that could not be read")
	}
}

// TestAFormAnsweredTwice sends the same form again, as a person does who
// goes back and presses the button a second time.
func TestAFormAnsweredTwice(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	first := s.firstStep(id)
	b := s.browser()
	done := stepAddress(id, first.Key()) + "/done"

	if _, landed := b.submit(done, nil); landed != "/p/"+id.String()+"/path" {
		t.Fatalf("the browser was sent to %s", landed)
	}
	page, _ := b.submit(done, nil)
	want := fmt.Sprintf("The path has changed: %s to %s is not its next stretch any more. Load the page again.",
		s.skills.Name(first.Skill), first.To)
	wantNotes(t, page, refused(want))
	if got := s.profile(id).Goal.Done; len(got) != 1 {
		t.Errorf("the step is recorded as done %d times, want once", len(got))
	}

	// The form that set the goal, sent again, would begin the goal again
	// and take the finished step with it.
	page, _ = b.submit("/p/"+id.String()+"/goal/preset", url.Values{"preset": {goBackend}})
	wantNotes(t, page, refused(goBackendTitle+" is the goal of this profile already."))
	if got := s.profile(id).Goal.Done; len(got) != 1 {
		t.Errorf("after the goal was set again %d steps are recorded as done, want the one that was", len(got))
	}
}
