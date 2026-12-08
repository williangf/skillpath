package web_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
	"github.com/williangf/skillpath/internal/web"
)

func TestDemoControlsAreOnlyThereInADemo(t *testing.T) {
	t.Parallel()

	t.Run("a service that is not a demo has none", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Model: &model{}})
		page := s.browser().get("/")
		if strings.Contains(page.Body, "Demo controls") || strings.Contains(page.Body, `action="/demo/`) {
			t.Error("the page holds the demo controls, and the service is not a demo")
		}
	})

	t.Run("a demo without a model has a clock and no model to fail", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Demo: true})
		b := s.browser()
		page := b.get("/")
		if !strings.Contains(page.Body, `action="/demo/clock"`) || !strings.Contains(page.Body, "Today is <strong>8 Dec 2026</strong>") {
			t.Error("the page does not hold the clock and the day it shows")
		}
		for _, button := range []string{`name="days" value="1">A day</button>`, `name="days" value="7">A week</button>`} {
			if !strings.Contains(page.Body, button) {
				t.Errorf("the clock has no button %s", button)
			}
		}
		if strings.Contains(page.Body, `action="/demo/model"`) {
			t.Error("the page offers to make model calls fail, and there is no model")
		}
		if res := b.post("/demo/model", url.Values{"reason": {string(advisor.TimedOut)}}); res.Status != http.StatusNotFound {
			t.Errorf("POST /demo/model: status %d, want %d", res.Status, http.StatusNotFound)
		}
	})

	t.Run("a demo with a model has both", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Model: &model{}, Demo: true})
		page := s.browser().get("/")
		for _, action := range []string{`action="/demo/clock"`, `action="/demo/model"`} {
			if !strings.Contains(page.Body, action) {
				t.Errorf("the page holds no form with %s", action)
			}
		}
		// The control offers every way a call can fail, and none is chosen.
		want := []choice{
			{Value: "", Label: "Answer as usual", Chosen: true},
			{Value: "timeout", Label: "Time out"},
			{Value: "rate_limited", Label: "Be rate limited"},
			{Value: "overloaded", Label: "Be overloaded"},
			{Value: "rejected", Label: "Reject the request"},
			{Value: "refused", Label: "Decline to answer"},
			{Value: "unusable", Label: "Send an answer that cannot be used"},
			{Value: "unreachable", Label: "Be unreachable"},
		}
		if got := choices(page.Body); !slices.Equal(got, want) {
			t.Errorf("the control offers:\n got: %+v\nwant: %+v", got, want)
		}
	})
}

func TestDemoClock(t *testing.T) {
	t.Parallel()

	t.Run("days that go by push a plan out, and the page says by how much", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Demo: true})
		id := s.withGoal()
		path := "/p/" + id.String() + "/path"
		b := s.browser()
		before := s.view(id).Plan.Finish

		// The form comes back to the page it is on.
		if !hidden(b.get(path).Body, "back", path) {
			t.Fatalf("the clock's form does not come back to %s", path)
		}
		page, landed := b.submit("/demo/clock", url.Values{"days": {"7"}, "back": {path}})
		if landed != path {
			t.Errorf("the browser was sent to %s, want %s", landed, path)
		}
		wantNotes(t, page, shown{Title: "The clock moved 7 days ahead", Details: []string{
			"Today is now 15 Dec 2026.",
			"Study days that went by unused push a plan out: open a path to see by how much.",
		}})

		v := s.view(id)
		if v.Today != planner.Date(2026, 12, 15) || v.Plan.Drift == nil || v.Plan.Finish <= before {
			t.Fatalf("a week on, today is %s, the finish %s (it was %s) and the drift %+v", v.Today, v.Plan.Finish, before, v.Plan.Drift)
		}
		for _, words := range append([]string{v.Plan.Drift.Summary + "."}, v.Plan.Drift.Details...) {
			if !page.has(words) {
				t.Errorf("the page does not say %q\n%s", words, page.text())
			}
		}
		if want := "7 days went by since the plan was last touched"; v.Plan.Drift.Summary != want {
			t.Errorf("the drift is summed up as %q, want %q", v.Plan.Drift.Summary, want)
		}
		if !strings.Contains(page.Body, "Today is <strong>15 Dec 2026</strong>") {
			t.Error("the clock on the page does not show the new day")
		}
		// Study time can now be logged for any day of the week that passed.
		if day := `name="day" value="2026-12-15" min="` + today + `" max="2026-12-15"`; !strings.Contains(page.Body, day) {
			t.Errorf("the day a session is logged for is not offered as %s", day)
		}
		if logged := s.log.lines("demo: clock put forward", "days=7", "today=2026-12-15"); len(logged) != 1 {
			t.Errorf("the log holds %d lines about the clock, want 1:\n%s", len(logged), s.log)
		}
	})

	t.Run("the next change after the days went by keeps the two apart", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Demo: true})
		id := s.withGoal()
		b := s.browser()
		first := s.firstStep(id)

		b.post("/demo/clock", url.Values{"days": {"7"}})
		page, _ := b.submit(stepAddress(id, first.Key())+"/done", nil)

		events := s.profile(id).Goal.Events
		drift, done := events[len(events)-2], events[len(events)-1]
		want := said(drift)
		want.Title = "Before that: " + want.Title
		wantNotes(t, page, said(done), want)
		if drift.Kind != learning.CalendarMoved || done.Kind != learning.StepFinished {
			t.Errorf("the history ends with a %s and a %s, want the days that passed and then the finished step", drift.Kind, done.Kind)
		}
	})

	t.Run("it only goes forward, and no further than two years", func(t *testing.T) {
		t.Parallel()
		const reason = "The clock moves forward by a number of days, up to two years in all."
		s := newSite(t, setup{Demo: true})
		b := s.browser()

		for _, days := range []string{"", "0", "-3", "a week", "1.5", "731", "99999999999999999999"} {
			page, landed := b.submit("/demo/clock", url.Values{"days": {days}})
			if landed != "/" {
				t.Errorf("days=%q: the browser was sent to %s, want the home page", days, landed)
			}
			wantNotes(t, page, refused(reason))
		}
		if got := planner.DayOf(s.clock.Now()); got != planner.Date(2026, 12, 8) {
			t.Fatalf("after the refusals the clock shows %s, want the day it started on", got)
		}

		if page, _ := b.submit("/demo/clock", url.Values{"days": {"730"}}); len(page.notes()) != 1 || page.notes()[0].Error {
			t.Errorf("730 days: %+v, want the clock moved", page.notes())
		}
		page, _ := b.submit("/demo/clock", url.Values{"days": {"1"}})
		wantNotes(t, page, refused(reason))
		if got := planner.DayOf(s.clock.Now()); got != planner.Date(2028, 12, 7) {
			t.Errorf("the clock shows %s, want 730 days after it started", got)
		}
	})

	// The form says where to go back to. That is a field anybody can
	// write, so it only ever leads to a page of this service.
	t.Run("it comes back to a page of this service and to no other", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Demo: true})
		tests := []struct {
			back string
			want string
		}{
			{"", "/"},
			{"/", "/"},
			{"/p/0195b2c6-7d7a-7000-8000-000000000000/goal?change", "/p/0195b2c6-7d7a-7000-8000-000000000000/goal?change"},
			{"/p/x/path#step-52-beginner", "/p/x/path"},
			{"/a b", "/a%20b"},
			{"path", "/"},
			{"https://evil.example/", "/"},
			{"http://evil.example/p/x", "/"},
			{"//evil.example", "/"},
			{"//evil.example/p/x", "/"},
			{"///evil.example", "/"},
			{`/\evil.example`, "/"},
			{`\\evil.example`, "/"},
			{"/\t/evil.example", "/"},
			{"/ok\r\nSet-Cookie: x=1", "/"},
			{"javascript:alert(1)", "/"},
			{"mailto:someone@example.com", "/"},
			{"?next=//evil.example", "/"},
			{"%2F%2Fevil.example", "/"},
			{"%2Fp%2Fx", "/"},
			{"/%zz", "/"}, // not an address at all
			{"/p/x?a=1&b=2", "/p/x?a=1&b=2"},
			{"/%2F%2Fevil.example", "/%2F%2Fevil.example"}, // a path of this service, whatever it spells
		}
		for _, tt := range tests {
			res := s.browser().post("/demo/clock", url.Values{"days": {"1"}, "back": {tt.back}})
			if got := res.Header.Get("Location"); res.Status != http.StatusSeeOther || got != tt.want {
				t.Errorf("back=%q: status %d to %q, want %d to %q", tt.back, res.Status, got, http.StatusSeeOther, tt.want)
			}
			if len(res.Header.Values("Set-Cookie")) != 1 {
				t.Errorf("back=%q: the answer sets %q, want the note and nothing else", tt.back, res.Header.Values("Set-Cookie"))
			}
		}
	})
}

// A demonstration is made of the controls it was given. The model's can be
// there without the clock.
func TestDemoWithoutAClock(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Model: &model{}})
	srv, err := web.New(web.Config{Service: s.svc, Model: modelName, Zone: zone, Demo: &web.Demo{Faults: s.faults}})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	b := &browser{t: t, handler: srv, cookies: make(map[string]*http.Cookie)}

	page := b.get("/")
	if !strings.Contains(page.Body, `action="/demo/model"`) {
		t.Error("the page does not offer to make model calls fail")
	}
	if strings.Contains(page.Body, `action="/demo/clock"`) || strings.Contains(page.Body, "Today is") {
		t.Error("the page shows a clock, and the demonstration has none")
	}
	if res := b.post("/demo/clock", url.Values{"days": {"1"}}); res.Status != http.StatusNotFound {
		t.Errorf("POST /demo/clock: status %d, want %d", res.Status, http.StatusNotFound)
	}
	if _, landed := b.submit("/demo/model", url.Values{"reason": {string(advisor.Overloaded)}, "back": {"/"}}); landed != "/" || s.faults.Simulating() != advisor.Overloaded {
		t.Errorf("the control led to %s and the model is made to fail with %q, want / and %q", landed, s.faults.Simulating(), advisor.Overloaded)
	}
}

// A demo control comes back to the page it was used on, the part after the
// question mark included: the list of goals stays the list of goals.
func TestDemoControlsComeBackToThePageTheyAreOn(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Demo: true})
	id := s.withGoal()
	base := "/p/" + id.String()
	b := s.browser()

	for _, target := range []string{"/", base, base + "/goal", base + "/goal?change", base + "/path"} {
		if !hidden(b.get(target).Body, "back", target) {
			t.Errorf("the clock on %s does not come back to it", target)
		}
	}
	// A form that is shown again stands at the address it was sent to. Its
	// controls come back to where the form lives.
	again := b.post(base+"/goal/project", url.Values{"description": {""}})
	if !hidden(again.Body, "back", base+"/goal?change") {
		t.Errorf("the clock on a form that is shown again does not come back to the form")
	}
	// A page that says something went wrong is nowhere to come back to.
	if !hidden(b.post(base+"/nothing", nil).Body, "back", "/") {
		t.Errorf("the clock on a page that failed does not lead home")
	}
}

func TestClock(t *testing.T) {
	t.Parallel()

	t.Run("it follows the clock it was given, days ahead", func(t *testing.T) {
		t.Parallel()
		c := web.NewClock(func() time.Time { return opening })
		if got := c.Now(); !got.Equal(opening) {
			t.Errorf("Now() = %s, want %s", got, opening)
		}
		for _, days := range []int{0, -1, 731} {
			if c.Advance(days) {
				t.Errorf("Advance(%d) moved the clock", days)
			}
		}
		if !c.Advance(3) || !c.Advance(4) {
			t.Fatal("Advance(3) and Advance(4) did not move the clock")
		}
		// The same time of day, a week on.
		if got, want := c.Now(), opening.AddDate(0, 0, 7); !got.Equal(want) || got.Location() != opening.Location() {
			t.Errorf("Now() = %s, want %s", got, want)
		}
		if c.Advance(724) || !c.Advance(723) || c.Advance(1) {
			t.Error("the clock does not stop at two years ahead")
		}
	})

	t.Run("without one it follows the system's", func(t *testing.T) {
		t.Parallel()
		c := web.NewClock(nil)
		before := time.Now()
		got := c.Now()
		if after := time.Now(); got.Before(before) || got.After(after) {
			t.Errorf("Now() = %s, want a time between %s and %s", got, before, after)
		}
	})
}

func TestDemoModelControl(t *testing.T) {
	t.Parallel()
	const description = "A REST API in Go with PostgreSQL."

	m := &model{briefing: learning.Briefing{
		Focus: "Spend the time on interfaces.", Practice: []string{"Write a small tool."}, DoneWhen: []string{"You can explain a nil interface."},
	}}
	s := newSite(t, setup{Model: m, Demo: true})
	m.reading = learning.Interpretation{Title: "Sensor dashboard", Targets: []learning.Target{
		{Skill: s.skill("Rust"), Level: catalog.Intermediate, Reason: "The firmware side is written in it."},
	}}
	id := s.example()
	goal := "/p/" + id.String() + "/goal"
	b := s.browser()

	// While the model answers, the page says so.
	if got, want := b.get(goal).header(), "Skillpath Alex Rivers Profile Goal Path "+modelName+" Model on"; got != want {
		t.Fatalf("the top of the page:\n got: %q\nwant: %q", got, want)
	}

	// Calls are made to fail, and every page says so.
	page, landed := b.submit("/demo/model", url.Values{"reason": {string(advisor.RateLimited)}, "back": {goal}})
	if landed != goal {
		t.Errorf("the browser was sent to %s, want %s", landed, goal)
	}
	wantNotes(t, page, shown{Title: "From now on, calls to the model fail", Details: []string{
		"Simulated failure: be rate limited.",
		"Describe a project or ask for a step to be explained to see what the service does about it.",
	}})
	if got, want := page.header(), "Skillpath Alex Rivers Profile Goal Path "+modelName+": calls are made to fail Model failing"; got != want {
		t.Errorf("the top of the page:\n got: %q\nwant: %q", got, want)
	}
	if light, made := page.light(), chosen(page.Body); light != "off" || !slices.Equal(made, []string{"rate_limited"}) {
		t.Errorf("the light is %q and the control shows %q as chosen, want it off and the failure that was asked for", light, made)
	}
	if s.faults.Simulating() != advisor.RateLimited {
		t.Fatalf("the model is made to fail with %q, want %q", s.faults.Simulating(), advisor.RateLimited)
	}

	// A project is described: the rules read it, and the page says why.
	const notice = "The model is rate limited right now. This comes from the catalog's rules instead."
	page, _ = b.submit(goal+"/project", url.Values{"description": {description}})
	event := s.lastEvent(id)
	wantNotes(t, page, said(event))
	if want := "The description was matched against the catalog by rules. " + notice; event.Details[0] != want {
		t.Errorf("the history says %q, want %q", event.Details[0], want)
	}
	if want := "Catalog rules " + notice; !page.has(want) {
		t.Errorf("the page does not say %q\n%s", want, page.text())
	}
	if g := s.profile(id).Goal; g.By.Source != learning.FromRules || len(g.Targets) != 3 {
		t.Errorf("the goal was read by %+v into %d skills, want the rules and 3", g.By, len(g.Targets))
	}
	if logged := s.log.lines("level=WARN", "reason=rate_limited"); len(logged) != 1 || strings.Contains(logged[0], "PostgreSQL") {
		t.Errorf("the log holds %q, want one warning that names the reason and nothing the person wrote", logged)
	}

	// Calls go through again, and the model reads the same description.
	page, _ = b.submit("/demo/model", url.Values{"reason": {""}, "back": {goal + "?change"}})
	wantNotes(t, page, shown{Title: "Calls to the model go through again"})
	if light := page.light(); light != "live" {
		t.Errorf("the light is %q, want it back on", light)
	}
	page, _ = b.submit(goal+"/project", url.Values{"description": {description}})
	if g := s.profile(id).Goal; g.By != byModel || g.Title != "Sensor dashboard" {
		t.Errorf("the goal %q was read by %+v, want the model", g.Title, g.By)
	}
	if page.has("Catalog rules") || !page.has("The firmware side is written in it.") {
		t.Errorf("the page does not show the model's reading:\n%s", page.text())
	}

	// A failure the service cannot simulate is not one.
	page, _ = b.submit("/demo/model", url.Values{"reason": {"on_fire"}, "back": {goal}})
	wantNotes(t, page, refused("That is not a failure this service can simulate."))
	if s.faults.Simulating() != "" {
		t.Errorf("the model is made to fail with %q, and nothing was chosen", s.faults.Simulating())
	}
}
