package web_test

import (
	"fmt"
	"html"
	"maps"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

func TestHome(t *testing.T) {
	t.Parallel()

	t.Run("a service nobody has used yet", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		page := s.browser().get("/")
		if page.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
		}
		for _, words := range []string{
			"A learning path that starts from what you already know.",
			"Try it with an example profile",
			"Start a profile",
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q", words)
			}
		}
		if page.has("kept by this service") {
			t.Error("the page lists profiles, and there are none")
		}
		if got, want := page.header(), "Skillpath No model: the catalog's rules answer No model"; got != want {
			t.Errorf("the top of the page:\n got: %q\nwant: %q", got, want)
		}
		if !strings.Contains(page.Body, "<title>Learning paths · Skillpath</title>") {
			t.Error("the page has another title than Learning paths · Skillpath")
		}
	})

	t.Run("a profile with a goal is listed by its path", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		plain, err := s.svc.CreateProfile(t.Context(), "Sam Field", "Back-end developer")
		if err != nil {
			t.Fatalf("CreateProfile: %v", err)
		}
		busy := s.withGoal()

		page := s.browser().get("/")
		for _, words := range []string{
			"2 profiles kept by this service",
			"Sam Field", "Back-end developer", "0 skills", "No goal yet",
			"Alex Rivers", "15 skills", goBackendTitle,
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q", words)
			}
		}
		for _, link := range []string{
			`href="/p/` + plain.ID.String() + `"`,
			`href="/p/` + busy.String() + `/path"`,
		} {
			if !strings.Contains(page.Body, link) {
				t.Errorf("the page has no link %s", link)
			}
		}
	})
}

// skillRow returns the markup of one skill of a profile page, by its name.
func skillRow(t *testing.T, page answer, name string) string {
	t.Helper()
	row, ok := named(page.Body, "skill", name)
	if !ok {
		t.Fatalf("the profile page has no row for %s", name)
	}
	return row.Rest
}

// current returns the tabs a page marks as the one being shown.
func current(page answer) []string {
	var tabs []string
	for _, e := range elements(page.Body, "aria-current") {
		if e.is("aria-current", "page") {
			tabs = append(tabs, e.says())
		}
	}
	return tabs
}

// newSkillLevel returns the level at which the form that adds a skill
// starts: the choice made in the one list of levels that names no skill.
func newSkillLevel(t *testing.T, page answer) string {
	t.Helper()
	var lists []element
	for _, e := range elements(page.Body, "name") {
		if _, labelled := e.attr("aria-label"); e.is("name", "level") && !labelled {
			lists = append(lists, e)
		}
	}
	if len(lists) != 1 {
		t.Fatalf("the page has %d lists of levels for a new skill, want 1", len(lists))
	}
	list, _, _ := strings.Cut(lists[0].Rest, "</select>")
	made := chosen(list)
	if len(made) != 1 {
		t.Fatalf("the list of levels for a new skill has %d choices made, want 1", len(made))
	}
	return made[0]
}

func TestProfilePage(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	base := "/p/" + id.String()
	// Half a year of one skill and no years given for another, so that the
	// years are not all whole numbers.
	for _, k := range []learning.Known{
		{Skill: s.skill("Docker"), Level: catalog.Beginner, Years: 0.5},
		{Skill: s.skill("Kubernetes"), Level: catalog.Beginner},
	} {
		if _, err := s.svc.SetSkill(t.Context(), id, k); err != nil {
			t.Fatalf("SetSkill: %v", err)
		}
	}

	page := s.browser().get(base)
	if page.Status != http.StatusOK {
		t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
	}
	if !strings.Contains(page.Body, "<title>Alex Rivers · Skillpath</title>") {
		t.Error("the page is not titled with the name of the profile")
	}
	for _, words := range []string{
		"Alex Rivers", "Front-end developer, eight years of JavaScript",
		"16 skills.", "Next: a goal",
	} {
		if !page.has(words) {
			t.Errorf("the page does not say %q", words)
		}
	}

	for _, k := range s.profile(id).Skills {
		name := s.skills.Name(k.Skill)
		if remove := fmt.Sprintf(`action="%s/skills/%d/remove"`, base, k.Skill); !strings.Contains(page.Body, remove) {
			t.Errorf("there is no form to take %s off the profile", name)
		}
		var levels []string
		for _, e := range elements(page.Body, "aria-label") {
			if e.is("aria-label", "Level in "+name) {
				list, _, _ := strings.Cut(e.Rest, "</select>")
				levels = append(levels, chosen(list)...)
			}
		}
		if !slices.Equal(levels, []string{k.Level.String()}) {
			t.Errorf("the list of levels for %s shows %v as chosen, want %s", name, levels, k.Level)
		}
	}
	// Each row is a form of its own: it names its skill by ID and shows the
	// years that were given, and none where none were.
	var fractions, without int
	for _, k := range s.profile(id).Skills {
		name := s.skills.Name(k.Skill)
		row := skillRow(t, page, name)
		if !hidden(row, "skill", strconv.Itoa(int(k.Skill))) {
			t.Errorf("the row of %s does not name the skill by its ID", name)
		}
		years := ""
		switch {
		case k.Years == 0:
			without++
		case k.Years != math.Trunc(k.Years):
			fractions++
			fallthrough
		default:
			years = strconv.FormatFloat(k.Years, 'f', -1, 64)
		}
		if got, ok := starts(row, "years"); !ok || got != years {
			t.Errorf("the row of %s shows %q years (a field for them: %t), want %q", name, got, ok, years)
		}
	}
	if fractions == 0 || without == 0 {
		t.Errorf("%d skills have part of a year and %d have no years: the test needs one of each", fractions, without)
	}
	js, _ := starts(skillRow(t, page, "JavaScript"), "years")
	docker, _ := starts(skillRow(t, page, "Docker"), "years")
	if js != "8" || docker != "0.5" {
		t.Errorf("the page shows %q years of JavaScript and %q of Docker, want 8 and 0.5", js, docker)
	}

	if got := current(page); !slices.Equal(got, []string{"Profile"}) {
		t.Errorf("the page marks %v as the tab being shown, want Profile", got)
	}
	if newSkillLevel(t, page) != catalog.Intermediate.String() {
		t.Error("the form that adds a skill does not start at intermediate")
	}
	// What each level means is there for a person to place themselves.
	for _, l := range catalog.Levels() {
		if want := levelWord(l) + " " + l.Milestone(); !page.has(want) {
			t.Errorf("the page does not say %q", want)
		}
	}

	// A skill can be added once: the names to pick from leave out the ones
	// the profile already has.
	names, ok := byID(page.Body, "skill-names", "</datalist>")
	if !ok {
		t.Fatal("the page has no list of names to pick a skill from")
	}
	if !offers(choices(names), "Golang") {
		t.Error("Golang cannot be picked, and the profile does not have it")
	}
	if offers(choices(names), "JavaScript") {
		t.Error("JavaScript can be picked, and the profile already has it")
	}

	if _, err := s.svc.SetPresetGoal(t.Context(), id, goBackend); err != nil {
		t.Fatalf("SetPresetGoal: %v", err)
	}
	page = s.browser().get(base)
	if !page.has("Working towards "+goBackendTitle) || page.has("Next: a goal") {
		t.Errorf("with a goal, the page does not say what the profile is working towards:\n%s", page.text())
	}
}

func TestGoalPage(t *testing.T) {
	t.Parallel()

	t.Run("without a goal it offers the ways to set one", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		base := "/p/" + id.String()

		page := s.browser().get(base + "/goal")
		if page.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
		}
		presets := 0
		for preset := range s.skills.Presets() {
			presets++
			if !hidden(page.Body, "preset", preset.ID) {
				t.Errorf("%s cannot be chosen", preset.Title)
			}
		}
		if got := len(items(page.Body, "preset")); got != presets {
			t.Errorf("the page shows %d ready-made goals, want %d", got, presets)
		}
		for _, words := range []string{
			"Where do you want to get to?",
			"A project of your own",
			"No language model is configured, so your words are matched against the catalog's keywords",
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q", words)
			}
		}
		for _, action := range []string{base + "/goal/preset", base + "/goal/project"} {
			if !strings.Contains(page.Body, `action="`+action+`"`) {
				t.Errorf("no form on the page is sent to %s", action)
			}
		}
	})

	t.Run("with a model it names who reads a project", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Model: &model{}})
		page := s.browser().get("/p/" + s.example().String() + "/goal")
		if want := modelName + " reads it and picks the skills it takes from the catalog"; !page.has(want) {
			t.Errorf("the page does not say %q", want)
		}
		if got, want := page.header(), "Skillpath Alex Rivers Profile Goal Path "+modelName+" Model on"; got != want {
			t.Errorf("the top of the page:\n got: %q\nwant: %q", got, want)
		}
	})

	t.Run("with a goal it shows the gap", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		plan := s.view(id).Plan

		page := s.browser().get("/p/" + id.String() + "/goal")
		if page.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
		}
		for _, words := range []string{
			goBackendTitle,
			// Half past one in the morning in the service's zone: in UTC it
			// would read 7 Dec 2026, 23:30.
			"Role goal, set on 8 Dec 2026, 01:30.",
			fmt.Sprintf("%d missing %d partly there %d already yours", plan.Count(planner.Missing), plan.Count(planner.Partial), plan.Count(planner.Met)),
			phrase.Hours(plan.Left) + " " + phrase.Count(len(plan.Steps), "step") + ", done by " + phrase.Date(plan.Finish),
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q\n%s", words, page.text())
			}
		}
		if got := len(items(page.Body, "need")); got != len(plan.Needs) {
			t.Errorf("the gap has %d rows, want %d", got, len(plan.Needs))
		}
		for _, n := range plan.Needs {
			if name := s.skills.Name(n.Skill); !page.has(name) {
				t.Errorf("the gap does not name %s", name)
			}
		}
		if page.has("A project of your own") {
			t.Error("the page offers to set a goal, and nobody asked to change it")
		}
		if got := current(page); !slices.Equal(got, []string{"Goal"}) {
			t.Errorf("the page marks %v as the tab being shown, want Goal", got)
		}
		// Anything in the catalog can be added to a goal, at a level that
		// starts in the middle.
		names, _ := byID(page.Body, "skill-names", "</datalist>")
		if got := len(choices(names)); got != s.skills.Len() {
			t.Errorf("%d skills can be picked for the goal, want the %d of the catalog", got, s.skills.Len())
		}
		if newSkillLevel(t, page) != catalog.Intermediate.String() {
			t.Error("the form that adds a skill to the goal does not start at intermediate")
		}
		if !strings.Contains(page.Body, "<title>"+goBackendTitle+" · Skillpath</title>") {
			t.Error("the page is not titled with the goal")
		}
	})

	t.Run("asked to change it offers the others", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()

		page := s.browser().get("/p/" + id.String() + "/goal?change")
		for _, words := range []string{"Choose another goal", "It takes the place of " + goBackendTitle} {
			if !page.has(words) {
				t.Errorf("the page does not say %q", words)
			}
		}
		if got := strings.Count(page.text(), "Your goal now"); got != 1 {
			t.Errorf("%d ready-made goals are marked as the goal the profile has, want 1", got)
		}
		if strings.Contains(page.Body, `aria-label="Choose `+goBackendTitle+`"`) {
			t.Error("the goal the profile has can be chosen again")
		}
		if !strings.Contains(page.Body, `aria-label="Choose Kotlin backend developer"`) {
			t.Error("another goal cannot be chosen")
		}
	})
}

func TestPathPage(t *testing.T) {
	t.Parallel()

	t.Run("without a goal it leads to one", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.example()
		page := s.browser().get("/p/" + id.String() + "/path")
		if page.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
		}
		if !page.has("No path yet") || !strings.Contains(page.Body, `href="/p/`+id.String()+`/goal"`) {
			t.Errorf("the page does not lead to where a goal is picked:\n%s", page.text())
		}
	})

	t.Run("with a goal it shows the steps in order", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		id := s.withGoal()
		base := "/p/" + id.String()
		v := s.view(id)
		plan := v.Plan

		page := s.browser().get(base + "/path")
		if page.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
		}

		var got, next []string
		for _, row := range stepRows(page) {
			got = append(got, row.anchor)
			if row.next {
				next = append(next, row.anchor)
			}
		}
		var want []string
		for _, st := range plan.Steps {
			want = append(want, fmt.Sprintf("step-%d-%s", st.Skill, st.To))
		}
		if !slices.Equal(got, want) {
			t.Errorf("the steps on the page:\n got: %v\nwant: %v", got, want)
		}
		if !slices.Equal(next, want[:1]) {
			t.Errorf("the steps marked as the next one: %v, want the first, %s", next, want[0])
		}
		if n := strings.Count(page.text(), "Next up"); n != 1 {
			t.Errorf("%d steps are marked as next, want 1", n)
		}

		first := plan.Steps[0]
		for _, action := range []string{
			base + "/sessions",
			stepAddress(id, first.Key()) + "/done",
			stepAddress(id, first.Key()) + "/brief",
			base + "/pace",
		} {
			if !strings.Contains(page.Body, `action="`+action+`"`) {
				t.Errorf("no form on the page is sent to %s", action)
			}
		}

		pace := plan.Calendar.Pace
		for _, words := range []string{
			goBackendTitle,
			"0% of the way",
			phrase.Hours(plan.Left) + " left to study",
			phrase.Date(plan.Finish) + " finish, at " + phrase.Hours(pace.PerDay) + " on " + phrase.Days(pace.Days),
			phrase.Hours(plan.Saved) + " shorter for what you already know",
			fmt.Sprintf("%d steps to go", len(plan.Steps)),
			phrase.Hours(pace.PerDay) + " on " + phrase.Days(pace.Days) + ": " + phrase.Hours(pace.PerWeek()) + " a week.",
			s.lastEvent(id).Summary,
			"8 Dec 2026, 01:30",
		} {
			if !page.has(words) {
				t.Errorf("the page does not say %q\n%s", words, page.text())
			}
		}
		// The history says what each change did to the plan.
		did := s.lastEvent(id).Details
		if len(did) == 0 {
			t.Fatal("setting the goal left no details in the history")
		}
		if want := s.lastEvent(id).Summary + " " + strings.Join(did, " "); !page.has(want) {
			t.Errorf("the history does not say %q\n%s", want, page.text())
		}
		if got := current(page); !slices.Equal(got, []string{"Path"}) {
			t.Errorf("the page marks %v as the tab being shown, want Path", got)
		}
		// A deadline is a day from today on.
		if field := `name="deadline" value="" min="` + today + `"`; !strings.Contains(page.Body, field) {
			t.Errorf("the deadline is not offered as %s", field)
		}

		// Study time is logged for a day from the one the goal was set to
		// today, both counted where the service runs.
		day := `name="day" value="` + today + `" min="` + today + `" max="` + today + `"`
		if !strings.Contains(page.Body, day) {
			t.Errorf("the day a session is logged for is not offered as %s", day)
		}
	})
}

func TestWhatIsNotThere(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	base := "/p/" + id.String()
	nobody := "/p/" + uuid.NewV7().String()
	golang := fmt.Sprint(s.skill("Golang"))

	tests := []struct {
		name   string
		method string
		target string
		form   url.Values
	}{
		{name: "an address nothing answers", method: http.MethodGet, target: "/nowhere"},
		{name: "a profile whose address is not an ID", method: http.MethodGet, target: "/p/alex"},
		{name: "a profile nobody created", method: http.MethodGet, target: nobody},
		{name: "the goal of a profile nobody created", method: http.MethodGet, target: nobody + "/goal"},
		{name: "the path of a profile nobody created", method: http.MethodGet, target: nobody + "/path"},
		{name: "a page under a profile that has no such page", method: http.MethodGet, target: base + "/settings"},
		{name: "a form address asked for as a page", method: http.MethodGet, target: "/profiles"},
		{name: "a page address sent a form", method: http.MethodPost, target: base},
		{name: "the goal of a profile whose address is not an ID", method: http.MethodGet, target: "/p/alex/goal"},
		{name: "the path of a profile whose address is not an ID", method: http.MethodGet, target: "/p/alex/path"},
		{name: "a change to a profile nobody created", method: http.MethodPost, target: nobody + "/skills/" + golang + "/remove"},
		{name: "deleting a profile nobody created", method: http.MethodPost, target: nobody + "/delete"},
		{name: "a goal for a profile nobody created", method: http.MethodPost, target: nobody + "/goal/preset", form: url.Values{"preset": {goBackend}}},
		{name: "a skill the catalog does not have", method: http.MethodPost, target: base + "/skills/999999/remove"},
		{name: "a skill that is not a number", method: http.MethodPost, target: base + "/skills/golang/remove"},
		{name: "something a goal's skill cannot be told to do", method: http.MethodPost, target: base + "/goal/skills/" + golang + "/explode"},
		{name: "a step to a level that does not exist", method: http.MethodPost, target: base + "/steps/" + golang + "/wizard/done"},
		{name: "a step to no level at all", method: http.MethodPost, target: base + "/steps/" + golang + "/none/done"},
		{name: "advice on a step to a level that does not exist", method: http.MethodPost, target: base + "/steps/" + golang + "/wizard/brief"},
		{name: "a step of a skill the catalog does not have", method: http.MethodPost, target: base + "/steps/999999/intermediate/done"},
		{name: "advice on a step of a skill the catalog does not have", method: http.MethodPost, target: base + "/steps/999999/intermediate/brief"},
		{name: "the folder of the static files", method: http.MethodGet, target: "/static/"},
		{name: "the demo's clock, on a service that is not a demo", method: http.MethodPost, target: "/demo/clock"},
		{name: "the demo's model control, on a service that is not a demo", method: http.MethodPost, target: "/demo/model"},
	}
	// The cases run side by side, inside a test of their own: it is over
	// when they all are, and only then is what they left behind looked at.
	t.Run("asked for", func(t *testing.T) {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				b := s.browser()
				var page answer
				if tt.method == http.MethodPost {
					page = b.post(tt.target, tt.form)
				} else {
					page = b.get(tt.target)
				}
				if page.Status != http.StatusNotFound {
					t.Fatalf("%s %s: status %d, want %d", tt.method, tt.target, page.Status, http.StatusNotFound)
				}
				if want := "404 Nothing here This page does not exist, or the profile it belonged to was deleted. Back to the start"; page.text() != want {
					t.Errorf("the page says:\n got: %q\nwant: %q", page.text(), want)
				}
				if got := page.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
					t.Errorf("Content-Type %q, want a page", got)
				}
			})
		}
	})

	// None of the above touched the profile.
	if got := len(s.profile(id).Skills); got != 15 {
		t.Errorf("the profile has %d skills, want the 15 it started with", got)
	}
}

// Every form of a profile is at an address that names the profile. One
// that names none is not there, whatever the form says.
func TestFormsAtAnAddressThatIsNoProfile(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	golang := fmt.Sprint(s.skill("Golang"))
	form := url.Values{
		"skill": {"Golang"}, "level": {"beginner"}, "preset": {goBackend},
		"description": {"A REST API in Go."}, "hours": {"1"}, "days": {"mon"}, "day": {today},
	}
	for _, target := range []string{
		"/p/alex/delete",
		"/p/alex/skills",
		"/p/alex/skills/" + golang + "/remove",
		"/p/alex/goal/preset",
		"/p/alex/goal/project",
		"/p/alex/goal/skills",
		"/p/alex/goal/skills/" + golang + "/pin",
		"/p/alex/pace",
		"/p/alex/sessions",
		"/p/alex/steps/" + golang + "/intermediate/done",
		"/p/alex/steps/" + golang + "/intermediate/brief",
	} {
		if res := s.browser().post(target, form); res.Status != http.StatusNotFound || !res.has("Nothing here") {
			t.Errorf("POST %s: status %d, want %d and the page that says nothing is there", target, res.Status, http.StatusNotFound)
		}
	}
	if list, err := s.svc.Profiles(t.Context()); err != nil || len(list) != 0 {
		t.Errorf("the service keeps %d profiles (%v), want none", len(list), err)
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	res := s.browser().get("/healthz")
	if res.Status != http.StatusOK || res.Body != "ok\n" {
		t.Errorf("GET /healthz: %d %q, want 200 and ok", res.Status, res.Body)
	}
	if got := res.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type %q, want plain text", got)
	}
	// It is asked for all day, so its line in the log is one for debugging.
	if logged := s.log.lines("level=DEBUG", `route="GET /healthz"`, "status=200", "bytes=3"); len(logged) != 1 {
		t.Errorf("the log does not hold one line for the check with its status and size:\n%s", s.log)
	}
}

var (
	formRE = regexp.MustCompile(`<form[^>]*\saction="([^"]+)"`)
	linkRE = regexp.MustCompile(`\s(?:href|src)="(/[^"]*)"`)
)

// TestEveryAddressOnAPageLeadsSomewhere opens every page of a profile that
// has used all there is to use, and follows what the pages point at: a link
// has to open, and a form has to be sent somewhere that takes forms. It is
// what notices a template and a route that have drifted apart.
func TestEveryAddressOnAPageLeadsSomewhere(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Model: &model{}, Demo: true})
	id := s.withGoal()
	base := "/p/" + id.String()
	ctx := t.Context()

	// Use what leaves something on a page: a skill moved to the front, one
	// left out, study time, advice, a finished step.
	first := s.firstStep(id)
	if _, err := s.svc.Pin(ctx, id, s.skill("Docker")); err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if _, err := s.svc.DropFromGoal(ctx, id, s.skill("Microservices")); err != nil {
		t.Fatalf("DropFromGoal: %v", err)
	}
	if _, err := s.svc.Brief(ctx, id, s.firstStep(id).Key(), false); err != nil {
		t.Fatalf("Brief: %v", err)
	}
	if _, err := s.svc.Complete(ctx, id, first.Key()); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	b := s.browser()
	forms := make(map[string]bool)
	links := make(map[string]bool)
	for _, target := range []string{"/", base, base + "/goal", base + "/goal?change", base + "/path", "/nowhere"} {
		page := b.get(target)
		for _, m := range formRE.FindAllStringSubmatch(page.Body, -1) {
			forms[html.UnescapeString(m[1])] = true
		}
		for _, m := range linkRE.FindAllStringSubmatch(page.Body, -1) {
			links[html.UnescapeString(m[1])] = true
		}
	}
	if len(forms) < 20 || len(links) < 8 {
		t.Fatalf("the pages hold %d forms and %d links: fewer than there are, so they were not read right", len(forms), len(links))
	}

	for _, link := range slices.Sorted(maps.Keys(links)) {
		if res := b.get(link); res.Status != http.StatusOK {
			t.Errorf("the link %s answers %d, want %d", link, res.Status, http.StatusOK)
		}
	}

	// Deleting the profile goes last: after it, nothing of the profile is
	// left to send a form to.
	order := slices.Sorted(maps.Keys(forms))
	last := slices.IndexFunc(order, func(action string) bool { return strings.HasSuffix(action, "/delete") })
	if last < 0 {
		t.Fatal("no page has a form that deletes the profile")
	}
	order = append(slices.Delete(order, last, last+1), base+"/delete")
	for _, action := range order {
		res := b.post(action, url.Values{})
		switch res.Status {
		case http.StatusSeeOther, http.StatusUnprocessableEntity:
			// A change that was made, or an empty form that was refused.
		default:
			t.Errorf("a form sent to %s is answered with %d, want a redirect or a refusal", action, res.Status)
		}
	}
}

// gapRow returns the markup of one row of the gap, by the name of its skill.
func gapRow(t *testing.T, page answer, name string) string {
	t.Helper()
	return gapItem(t, page, name).Rest
}

// gapItem returns one row of the gap as an element, by the name of its
// skill.
func gapItem(t *testing.T, page answer, name string) element {
	t.Helper()
	row, ok := named(page.Body, "need", name)
	if !ok {
		t.Fatalf("the gap has no row for %s", name)
	}
	return row
}

// A row of the gap offers what can be done to its skill, and nothing else.
func TestGapRowsOfferWhatCanBeDone(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	ctx := t.Context()
	// A project goal: PostgreSQL brings SQL along, which the goal itself
	// does not ask for.
	if _, err := s.svc.SetProjectGoal(ctx, id, "Bookings", "A REST API in Go with PostgreSQL, shipped in Docker, kept in Git."); err != nil {
		t.Fatalf("SetProjectGoal: %v", err)
	}
	if _, err := s.svc.Pin(ctx, id, s.skill("Docker")); err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if _, err := s.svc.DropFromGoal(ctx, id, s.skill("PostgreSQL")); err != nil {
		t.Fatalf("DropFromGoal: %v", err)
	}
	// Something the person knows better than the goal needs it.
	if _, err := s.svc.AddToGoal(ctx, id, planner.Target{Skill: s.skill("JavaScript"), Level: catalog.Beginner}); err != nil {
		t.Fatalf("AddToGoal: %v", err)
	}
	plan := s.view(id).Plan
	page := s.browser().get("/p/" + id.String() + "/goal")

	if want := fmt.Sprintf("%d missing %d partly there %d already yours %d left out",
		plan.Count(planner.Missing), plan.Count(planner.Partial), plan.Count(planner.Met), plan.Count(planner.Dropped)); !page.has(want) || plan.Count(planner.Dropped) != 1 {
		t.Errorf("the page does not count the gap as %q\n%s", want, page.text())
	}

	const (
		level   = `aria-label="Level the goal asks for in %s"`
		pin     = `aria-label="Start with %s"`
		unpin   = `aria-label="Let the plan place %s"`
		drop    = `aria-label="Leave %s out"`
		restore = `aria-label="Bring %s back"`
	)
	tests := []struct {
		skill  string
		says   string   // what the row says about where the person stands
		offers []string // the controls it holds, and no other
	}{
		{"Golang", "Golang Missing", []string{level, pin, drop}},
		{"Docker", "Docker Partly there First", []string{level, unpin, drop}},
		{"Git", "Git You have it", []string{level}},
		{"JavaScript", "JavaScript You have it Added by you Advanced asks for Beginner", []string{level}},
		{"PostgreSQL", "PostgreSQL Left out", []string{restore}},
	}
	for _, tt := range tests {
		row := gapRow(t, page, tt.skill)
		words := plain(row[strings.Index(row, ">")+1:])
		if !strings.HasPrefix(words, tt.says) {
			t.Errorf("the row for %s says %q, want it to start with %q", tt.skill, words, tt.says)
		}
		for _, control := range []string{level, pin, unpin, drop, restore} {
			has := strings.Contains(row, fmt.Sprintf(control, tt.skill))
			if want := slices.Contains(tt.offers, control); has != want {
				t.Errorf("the row for %s holds %s: %t, want %t", tt.skill, fmt.Sprintf(control, tt.skill), has, want)
			}
		}
	}
	for _, n := range plan.Needs {
		name := s.skills.Name(n.Skill)
		if _, marked := gapItem(t, page, name).attr("data-left-out"); marked != (name == "PostgreSQL") {
			t.Errorf("the row of %s is marked as left out: %t", name, marked)
		}
	}

	// Each row draws the level that is there and the level that is wanted,
	// and says the same in words for whoever cannot see the drawing.
	for name, label := range map[string]string{
		"Golang": "Not known yet, intermediate wanted",
		"Docker": "Beginner now, intermediate wanted",
		"Git":    "Intermediate",
	} {
		if levels := drawn(gapRow(t, page, name)); len(levels) != 1 || levels[0].Label != label {
			t.Errorf("the levels of %s are described as %+v, want %q", name, levels, label)
		}
	}
	for _, n := range plan.Needs {
		name := s.skills.Name(n.Skill)
		row := gapRow(t, page, name)
		var marks []string
		for _, l := range catalog.Levels() {
			switch {
			case l <= n.Have:
				marks = append(marks, "have")
			case l <= n.Want:
				marks = append(marks, "want")
			default:
				marks = append(marks, "")
			}
		}
		if levels := drawn(row); len(levels) != 1 || !slices.Equal(levels[0].Marks, marks) {
			t.Errorf("the levels of %s, %s of %s, are drawn as %+v, want %q", name, n.Have, n.Want, levels, marks)
		}
		// The form that changes the level names the skill by its ID.
		has := hidden(row, "skill", strconv.Itoa(int(n.Skill)))
		if offered := strings.Contains(row, `aria-label="Level the goal asks for in `); has != offered {
			t.Errorf("the row of %s offers a level: %t, and names the skill by its ID: %t", name, offered, has)
		}
	}
}

// cards returns what each ready-made goal in a part of a page says.
func cards(markup string) []string {
	var out []string
	for _, e := range items(markup, "preset") {
		card, _, _ := strings.Cut(e.Rest, "</article>")
		out = append(out, plain(card))
	}
	return out
}

// Every ready-made goal is shown with what it would take this person: the
// skills it asks for and where they stand on each, the hours and the steps.
// Roles and stacks are kept apart.
func TestReadyMadeGoalsAreMeasuredAgainstTheProfile(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	profile := s.profile(id)
	page := s.browser().get("/p/" + id.String() + "/goal?change")

	_, rest, _ := strings.Cut(page.Body, "<h2>A role</h2>")
	roles, rest, _ := strings.Cut(rest, "<h2>A stack</h2>")
	stacks, _, _ := strings.Cut(rest, `id="project"`)
	got := map[catalog.PresetKind][]string{catalog.Role: cards(roles), catalog.Stack: cards(stacks)}

	standing := map[planner.Status]string{planner.Missing: "Missing", planner.Partial: "Partly there", planner.Met: "You have it"}
	want := make(map[catalog.PresetKind][]string)
	var met, open int
	for preset := range s.skills.Presets() {
		v, err := s.svc.Preview(learning.Draft{Skills: profile.Skills, Preset: preset.ID})
		if err != nil {
			t.Fatalf("Preview(%s): %v", preset.ID, err)
		}
		words := []string{preset.Title, preset.Summary}
		for _, n := range v.Plan.Needs {
			if n.Origin == planner.FromGoal {
				words = append(words, s.skills.Name(n.Skill)+" : "+standing[n.Status])
			}
		}
		if steps := len(v.Plan.Steps); steps > 0 {
			open++
			words = append(words, phrase.Hours(v.Plan.Left)+" of study in "+phrase.Count(steps, "step"))
		} else {
			met++
			words = append(words, "Your profile already meets this.")
		}
		if preset.ID == goBackend {
			words = append(words, "Your goal now")
		} else {
			words = append(words, "Choose")
		}
		want[preset.Kind] = append(want[preset.Kind], strings.Join(words, " "))
	}
	for _, kind := range []catalog.PresetKind{catalog.Role, catalog.Stack} {
		if len(got[kind]) != len(want[kind]) {
			t.Fatalf("the page shows %d goals of the kind %s, want %d", len(got[kind]), kind, len(want[kind]))
		}
		for i := range want[kind] {
			if got[kind][i] != want[kind][i] {
				t.Errorf("%s %d:\n got: %s\nwant: %s", kind, i+1, got[kind][i], want[kind][i])
			}
		}
	}
	if open == 0 {
		t.Error("no ready-made goal leaves this profile anything to study, so the hours were not looked at")
	}
	t.Logf("%d ready-made goals leave something to study, %d are met already", open, met)
}

// A profile can hold a skill the catalog no longer has: the file outlives
// the version of the service that wrote it. No ready-made goal can be
// measured against such a profile, and the page says that the service has
// a problem. It does not show every goal as one the person has met.
func TestAProfileNoGoalCanBeMeasuredAgainst(t *testing.T) {
	t.Parallel()
	id := uuid.NewV7()
	s := newSite(t, setup{Store: shelf{kept: learning.Profile{
		ID:      id,
		Name:    "Sam Okafor",
		Skills:  []learning.Known{{Skill: 999_999, Level: catalog.Advanced}},
		Created: opening,
		Updated: opening,
	}}})

	page := s.browser().get("/p/" + id.String() + "/goal")
	if page.Status != http.StatusInternalServerError {
		t.Fatalf("status %d, want %d\n%s", page.Status, http.StatusInternalServerError, excerpt(page.Body))
	}
	if page.has("already meets") || page.has("999999") || page.has("catalog") {
		t.Errorf("the page shows goals, or says what went wrong inside the service:\n%s", page.text())
	}
	logged := s.log.lines("level=ERROR", `msg="request failed"`, "status=500", `route="GET /p/{id}/goal"`)
	if len(logged) != 1 {
		t.Fatalf("the log holds %d lines about the failure, want 1:\n%s", len(logged), s.log)
	}
	for _, want := range []string{"measuring the goal", id.String(), "Skill 999999 is not in the catalog."} {
		if !strings.Contains(logged[0], want) {
			t.Errorf("the line of the log does not say %q:\n%s", want, logged[0])
		}
	}
}

// A goal is reached when its last step is done. The page says so, keeps
// what was finished, newest first, and leads on to the next goal.
func TestAGoalThatIsReached(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	ctx := t.Context()
	if _, err := s.svc.SetProjectGoal(ctx, id, "Containers and queries", "Docker and SQL."); err != nil {
		t.Fatalf("SetProjectGoal: %v", err)
	}
	steps := s.view(id).Plan.Steps
	if len(steps) != 2 {
		t.Fatalf("the goal takes %d steps, and this test needs one that takes two", len(steps))
	}
	path := "/p/" + id.String() + "/path"

	// The first step: an hour of study, then done.
	if _, err := s.svc.LogSession(ctx, id, learning.Session{Day: planner.DayOf(opening), Skill: steps[0].Skill, Spent: time.Hour}); err != nil {
		t.Fatalf("LogSession: %v", err)
	}
	if _, err := s.svc.Complete(ctx, id, steps[0].Key()); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	page := s.browser().get(path)
	if !page.has("1 step to go") || page.has("You have reached this goal") || len(stepRows(page)) != 1 {
		t.Errorf("with one step left the page shows %d steps and says:\n%s", len(stepRows(page)), page.text())
	}

	// The goal has a deadline, and the page says how the rest fits...
	deadline := planner.DayOf(opening).AddDays(365)
	if _, err := s.svc.SetPace(ctx, id, planner.DefaultPace, deadline); err != nil {
		t.Fatalf("SetPace: %v", err)
	}
	if page := s.browser().get(path); !page.has("On track for " + phrase.Date(deadline)) {
		t.Errorf("with a step left and a deadline the page does not say how they fit:\n%s", page.text())
	}

	if _, err := s.svc.Complete(ctx, id, steps[1].Key()); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	page = s.browser().get(path)
	// ...until there is no rest: a goal that is reached is not on track
	// for anything.
	if page.has("On track") || page.has("does not fit") {
		t.Errorf("the page measures a goal that is reached against its deadline:\n%s", page.text())
	}
	for _, words := range []string{
		"100% of the way",
		"0m left to study",
		"Done nothing left to study",
		"0 steps to go",
		"You have reached this goal Every skill it asks for is at the level it asks for. Choose the next goal",
	} {
		if !page.has(words) {
			t.Errorf("the page does not say %q\n%s", words, page.text())
		}
	}
	if len(stepRows(page)) != 0 {
		t.Errorf("the page shows %d steps of a goal that is reached", len(stepRows(page)))
	}
	var leads []string
	for _, e := range elements(page.Body, "href") {
		if e.is("href", "/p/"+id.String()+"/goal?change") {
			leads = append(leads, e.says())
		}
	}
	if !slices.Contains(leads, "Choose the next goal") {
		t.Errorf("the links to where a goal is chosen say %q, want one that says to choose the next goal", leads)
	}

	done := s.profile(id).Goal.Done
	if len(done) != 2 || done[0].Spent != time.Hour || done[0].Spent == done[0].Planned {
		t.Fatalf("the goal records %+v, want two finished steps and an hour on the first", done)
	}
	finished := []string{"Finished"}
	for _, d := range slices.Backward(done) {
		finished = append(finished,
			s.skills.Name(d.Skill)+" to "+d.To.String(), phrase.Date(d.Day),
			phrase.Hours(d.Spent)+" logged, "+phrase.Hours(d.Planned)+" planned")
	}
	if want := strings.Join(finished, " ") + " What changed"; !page.has(want) {
		t.Errorf("the page does not say %q\n%s", want, page.text())
	}
}

// What a skill builds on comes onto the gap by itself, and says so. The
// level it is needed at is not the person's to pick.
func TestGapShowsWhatASkillBuildsOn(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.example()
	if _, err := s.svc.SetProjectGoal(t.Context(), id, "Bookings", "A REST API in Go with PostgreSQL."); err != nil {
		t.Fatalf("SetProjectGoal: %v", err)
	}
	var found bool
	for _, n := range s.view(id).Plan.Needs {
		if n.Origin != planner.Prerequisite {
			continue
		}
		found = true
		name := s.skills.Name(n.Skill)
		row := gapRow(t, s.browser().get("/p/"+id.String()+"/goal"), name)
		var by []string
		for _, skill := range n.NeededBy {
			by = append(by, s.skills.Name(skill))
		}
		if want := "Needed for " + phrase.List(by); !strings.Contains(row, want) {
			t.Errorf("the row for %s does not say %q", name, want)
		}
		if strings.Contains(row, `aria-label="Level the goal asks for in `) {
			t.Errorf("the row for %s lets the person pick the level another skill needs it at", name)
		}
	}
	if !found {
		t.Fatal("the goal brings no skill along, so there was nothing to look at: pick another goal for this test")
	}
}

// Study time and "done" belong to the stretch of a skill that is open: the
// first step of that skill. A later step of the same skill waits its turn.
func TestOnlyTheOpenStretchOfASkillCanBeWorkedOn(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	page := s.browser().get("/p/" + id.String() + "/path")

	seen := make(map[int]bool)
	var later int
	for _, st := range s.view(id).Plan.Steps {
		address := stepAddress(id, st.Key())
		open := !seen[int(st.Skill)]
		seen[int(st.Skill)] = true
		if !open {
			later++
		}
		if has := strings.Contains(page.Body, `action="`+address+`/done"`); has != open {
			t.Errorf("%s to %s can be marked as done: %t, want %t", s.skills.Name(st.Skill), st.To, has, open)
		}
		if !strings.Contains(page.Body, `action="`+address+`/brief"`) {
			t.Errorf("%s to %s cannot be explained", s.skills.Name(st.Skill), st.To)
		}
	}
	if later == 0 {
		t.Fatal("no skill of this goal takes two steps, so there was nothing to look at: pick another goal for this test")
	}
	if got := len(elements(page.Body, "data-panel")); got != 2*len(seen) {
		t.Errorf("the page holds %d panels for logging time and finishing, want two for each of %d skills", got, len(seen))
	}
}

func TestPathAgainstADeadline(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	probe := s.withGoal()
	finish := s.view(probe).Plan.Finish

	tests := []struct {
		name     string
		deadline planner.Day
		want     func(b planner.Budget) string
		late     bool
	}{
		{"far away", planner.Date(2027, 12, 31), func(b planner.Budget) string {
			return fmt.Sprintf("On track for 31 Dec 2027. The plan ends %s before it.", phrase.Count(b.SpareDays, "day"))
		}, false},
		{"on the day the plan ends", finish, func(planner.Budget) string {
			return "On track for " + phrase.Date(finish) + ". The plan ends on the day itself."
		}, false},
		{"closer than the pace allows", planner.Date(2027, 3, 31), func(b planner.Budget) string {
			return fmt.Sprintf("%s of study does not fit before 31 Mar 2027. %s on each study day would make it fit.",
				phrase.Hours(b.Short), phrase.Hours(b.Required))
		}, true},
		{"closer than any pace allows", planner.Date(2026, 12, 11), func(b planner.Budget) string {
			return phrase.Hours(b.Short) + " of study does not fit before 11 Dec 2026. No pace gets there: move the deadline, or leave something out of the goal."
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id := s.withGoal()
			if _, err := s.svc.SetPace(t.Context(), id, planner.DefaultPace, tt.deadline); err != nil {
				t.Fatalf("SetPace: %v", err)
			}
			budget := s.view(id).Plan.Budget
			if budget == nil {
				t.Fatal("the plan has no budget, and it has a deadline")
			}
			page := s.browser().get("/p/" + id.String() + "/path")
			if want := tt.want(*budget); !page.has(want) {
				t.Errorf("the page does not say %q\n%s", want, page.text())
			}
			if got := page.has("Ends after the deadline"); got != tt.late {
				t.Errorf("steps are marked as ending after the deadline: %t, want %t", got, tt.late)
			}
		})
	}
}

// The path page shows the newest part of a long history and says how much
// it leaves out.
func TestPathShowsTheNewestPartOfALongHistory(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	docker := s.skill("Docker")
	for range 14 {
		if _, err := s.svc.Pin(t.Context(), id, docker); err != nil {
			t.Fatalf("Pin: %v", err)
		}
		if _, err := s.svc.Unpin(t.Context(), id, docker); err != nil {
			t.Fatalf("Unpin: %v", err)
		}
	}
	events := s.profile(id).Goal.Events
	if len(events) != 29 {
		t.Fatalf("the history has %d entries, want the goal and 28 changes", len(events))
	}

	page := s.browser().get("/p/" + id.String() + "/path")
	if got := strings.Count(page.Body, `<time datetime="`); got != 25 {
		t.Errorf("the page shows %d entries of the history, want 25", got)
	}
	if !page.has("4 earlier changes not shown.") {
		t.Errorf("the page does not say how much of the history it leaves out:\n%s", page.text())
	}
	history := page.text()[strings.Index(page.text(), "What changed"):]
	if !strings.Contains(history, "Docker back where the plan puts it") || strings.Contains(history, "Goal set:") {
		t.Errorf("the history does not start from the newest entry and leave out the oldest:\n%s", history)
	}
	if !strings.Contains(page.Body, `<time datetime="2026-12-07T23:30:00Z">8 Dec 2026, 01:30</time>`) {
		t.Error("an entry is not dated as an instant for programs and in the service's zone for people")
	}
}

// shownStep is a step as the path page shows it.
type shownStep struct {
	anchor string
	next   bool   // marked as the one to do next
	words  string // what it says
	markup string
}

// stepRows returns the steps of a path page in the order they are shown.
func stepRows(page answer) []shownStep {
	var rows []shownStep
	for _, e := range items(page.Body, "step") {
		row, _, _ := strings.Cut(e.Rest, "</ol>") // the last step ends where the list does
		anchor, _ := e.attr("id")
		_, next := e.attr("data-next")
		rows = append(rows, shownStep{anchor: anchor, next: next, words: plain(row), markup: row})
	}
	return rows
}

// levelWord is a level as a label names it.
func levelWord(l catalog.Level) string {
	if l == catalog.None {
		return "New"
	}
	word := l.String()
	return strings.ToUpper(word[:1]) + word[1:]
}

// Every step of the path says what the plan says about it, and nothing
// else: the levels, the hours and why they are fewer, the days, what brought
// it there, what it waits for and what it lacks.
func TestEveryStepSaysWhatThePlanSays(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.everyKind()

	plan := s.view(id).Plan
	page := s.browser().get("/p/" + id.String() + "/path")
	rows := stepRows(page)
	if len(rows) != len(plan.Steps) {
		t.Fatalf("the page shows %d steps, want the %d of the plan", len(rows), len(plan.Steps))
	}

	// The ring at the top draws how much of the way is behind.
	progress := plan.Progress()
	if progress <= 0 || progress >= 1 {
		t.Fatalf("the plan is %.2f of the way, so there is no ring worth looking at: change what the test sets up", progress)
	}
	percent := plan.Percent()
	const around = 2 * math.Pi * 56 // the circle in the template has a radius of 56
	for _, markup := range []string{
		fmt.Sprintf(`aria-label="%d percent of the way"`, percent),
		fmt.Sprintf(`stroke-dasharray="%.1f %.1f"`, around*progress, around),
		fmt.Sprintf(`<b>%d%%</b><span>of the way</span>`, percent),
	} {
		if !strings.Contains(page.Body, markup) {
			t.Errorf("the page does not hold %s", markup)
		}
	}

	kinds := make(map[string]int)
	seen := make(map[catalog.SkillID]bool)
	for i, st := range plan.Steps {
		name := s.skills.Name(st.Skill)
		open := !seen[st.Skill]
		seen[st.Skill] = true
		said := []string{name, levelWord(st.From), levelWord(st.To)}
		say := func(kind, words string) {
			said = append(said, words)
			kinds[kind]++
		}

		if i == 0 {
			say("next", "Next up")
		}
		if st.Pinned {
			say("moved to the front", "Moved to the front")
		}
		if st.Covered() {
			say("covered by the time logged", "Planned time is in")
		}
		if st.Late {
			say("late for the deadline", "Ends after the deadline")
		}

		hours := phrase.Hours(st.Effort)
		if st.Spent > 0 {
			hours = phrase.Hours(st.Left) + " left of " + hours
		}
		said = append(said, hours)
		if st.Effort < st.Base {
			say("shorter for what is known", "instead of "+phrase.Hours(st.Base))
		}
		said = append(said, phrase.Span(st.Slot.Start, st.Slot.End))
		switch st.Origin {
		case planner.Prerequisite:
			var by []string
			for _, skill := range st.NeededBy {
				by = append(by, s.skills.Name(skill))
			}
			say("needed by another skill", "Needed for "+phrase.List(by))
		case planner.FromPerson:
			say("added by the person", "Added by you")
		}
		if st.Spent > 0 {
			say("started", fmt.Sprintf("%s of %s %s logged %s planned",
				phrase.Hours(st.Spent), phrase.Hours(st.Effort), phrase.Hours(st.Spent), phrase.Hours(st.Effort)))
		}
		// Skills that carry the same things over are named together, and
		// what they carry over is said once.
		var notes []string
		from := make(map[string][]string)
		for _, c := range st.Credits {
			words := s.skills.Name(c.From) + " at " + c.Level.String()
			if c.Planned {
				words += " (from earlier on this path)"
				kinds["shorter for what comes earlier"]++
			}
			if _, ok := from[c.Note]; !ok {
				notes = append(notes, c.Note)
			}
			from[c.Note] = append(from[c.Note], words)
		}
		for _, note := range notes {
			verb := " makes"
			if len(from[note]) > 1 {
				verb = " make"
				kinds["shorter for several skills at once"]++
			}
			said = append(said, phrase.List(from[note])+verb+" this shorter. "+note)
		}
		if len(st.Unmet) > 0 {
			var lacks []string
			for _, r := range st.Unmet {
				lacks = append(lacks, s.skills.Name(r.Skill)+" at "+r.Level.String())
			}
			say("built on something left out", "This builds on "+phrase.List(lacks)+", which you left out of the goal.")
		}
		if len(st.After) > 0 {
			var first []string
			for _, k := range st.After {
				first = append(first, s.skills.Name(k.Skill)+" to "+k.To.String())
			}
			say("after another step", "Comes after "+phrase.List(first)+".")
		}
		said = append(said, "You are there when this is true of you: "+st.To.Milestone())
		if open {
			said = append(said,
				"Log study time Hours Minutes Day Note (optional) Log it",
				"Mark as done A step is done when you say so. Say so when this is true of you: "+st.To.Milestone(),
				"Your profile moves up to "+st.To.String()+" in "+name+", and the rest of the plan is worked out again from there.",
				"Yes, I am there")
		} else {
			kinds["a later stretch of its skill"]++
		}
		said = append(said, "Explain this step")

		row := rows[i]
		if want := fmt.Sprintf("step-%d-%s", st.Skill, st.To); row.anchor != want {
			t.Errorf("step %d is anchored at %q, want %q", i+1, row.anchor, want)
		}
		if want := strings.Join(said, " "); row.words != want {
			t.Errorf("step %d, %s to %s:\n got: %s\nwant: %s", i+1, name, st.To, row.words, want)
		}

		// What the words do not show: the bar of a step that is started,
		// and the skill its study time is logged for.
		if st.Spent > 0 {
			var bars []string
			for _, e := range elements(row.markup, "max") {
				if !strings.HasPrefix(e.Tag, "<progress") {
					continue
				}
				of, _ := e.attr("max")
				at, _ := e.attr("value")
				_, full := e.attr("data-full")
				bars = append(bars, fmt.Sprintf("%s of %s, full: %t", at, of, full))
			}
			want := fmt.Sprintf("%d of %d, full: %t", whole(st.Spent), whole(st.Effort), st.Covered())
			if !slices.Equal(bars, []string{want}) {
				t.Errorf("step %d, %s to %s, shows the bars %q, want %q", i+1, name, st.To, bars, want)
			}
		}
		if has := hidden(row.markup, "skill", strconv.Itoa(int(st.Skill))); has != open {
			t.Errorf("step %d, %s to %s, holds the field that logs time for its skill: %t, want %t", i+1, name, st.To, has, open)
		}
	}

	// The comparison above is only as good as the plan it ran on.
	for _, kind := range []string{
		"next", "moved to the front", "covered by the time logged", "late for the deadline",
		"shorter for what is known", "shorter for what comes earlier", "shorter for several skills at once",
		"needed by another skill",
		"added by the person", "started", "built on something left out", "after another step",
		"a later stretch of its skill",
	} {
		if kinds[kind] == 0 {
			t.Errorf("no step of this plan is %s, so the page was not looked at for one: change what the test sets up", kind)
		}
	}
}
