package web_test

import (
	"encoding/json/v2"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// The types below are the API as a program that calls it would write it
// down. They name every member, and decoding refuses one they do not name,
// so a member that is renamed or added breaks a test here.

type requirementBody struct {
	Skill string `json:"skill"`
	Level string `json:"level"`
}

type skillBody struct {
	ID            int               `json:"id"`
	Name          string            `json:"name"`
	Aliases       []string          `json:"aliases"`
	EffortMinutes int               `json:"effort_minutes"`
	Requires      []requirementBody `json:"requires"`
}

type goalBody struct {
	ID       string            `json:"id"`
	Kind     string            `json:"kind"`
	Title    string            `json:"title"`
	Summary  string            `json:"summary"`
	Requires []requirementBody `json:"requires"`
}

type needBody struct {
	Skill    string   `json:"skill"`
	SkillID  int      `json:"skill_id"`
	Have     string   `json:"have"`
	Want     string   `json:"want"`
	Status   string   `json:"status"`
	Origin   string   `json:"origin"`
	NeededBy []string `json:"needed_by"`
}

type creditBody struct {
	From    string  `json:"from"`
	Level   string  `json:"level"`
	Share   float64 `json:"share"`
	Planned bool    `json:"planned"`
	Note    string  `json:"note"`
}

type stepBody struct {
	Skill         string       `json:"skill"`
	SkillID       int          `json:"skill_id"`
	From          string       `json:"from"`
	To            string       `json:"to"`
	Origin        string       `json:"origin"`
	BaseMinutes   int          `json:"base_minutes"`
	EffortMinutes int          `json:"effort_minutes"`
	SpentMinutes  int          `json:"spent_minutes"`
	LeftMinutes   int          `json:"left_minutes"`
	Start         string       `json:"start"`
	End           string       `json:"end"`
	Late          bool         `json:"late"`
	After         []string     `json:"after"`
	Credits       []creditBody `json:"credits"`
}

type paceBody struct {
	MinutesPerDay int      `json:"minutes_per_day"`
	Days          []string `json:"days"`
}

type deadlineBody struct {
	Day                   string `json:"day"`
	OnTrack               bool   `json:"on_track"`
	SpareDays             int    `json:"spare_days"`
	ShortMinutes          int    `json:"short_minutes"`
	RequiredMinutesPerDay int    `json:"required_minutes_per_day"`
}

type planBody struct {
	Today         string        `json:"today"`
	Goal          string        `json:"goal"`
	Gap           []needBody    `json:"gap"`
	Path          []stepBody    `json:"path"`
	Pace          paceBody      `json:"pace"`
	EffortMinutes int           `json:"effort_minutes"`
	SpentMinutes  int           `json:"spent_minutes"`
	LeftMinutes   int           `json:"left_minutes"`
	SavedMinutes  int           `json:"saved_minutes"`
	Finish        string        `json:"finish"`
	Deadline      *deadlineBody `json:"deadline"`
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// decode reads the body of an answer from the API. It fails the test when
// the answer is not JSON, or holds a member the type does not name.
func decode[T any](t *testing.T, res answer) T {
	t.Helper()
	if got := res.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type %q, want JSON", got)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", got)
	}
	var v T
	if err := json.Unmarshal([]byte(res.Body), &v, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("the body does not read as %T: %v\n%s", v, err, excerpt(res.Body))
	}
	return v
}

func whole(d time.Duration) int { return int(d.Round(time.Minute) / time.Minute) }

func TestAPICatalog(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	b := s.browser()

	t.Run("the skills", func(t *testing.T) {
		t.Parallel()
		res := b.get("/api/v1/skills")
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", res.Status, http.StatusOK)
		}
		got := decode[struct {
			Skills []skillBody `json:"skills"`
		}](t, res).Skills

		var want []skillBody
		for skill := range s.skills.Skills() {
			w := skillBody{ID: int(skill.ID), Name: skill.Name, Aliases: skill.Aliases, EffortMinutes: whole(skill.Effort)}
			for _, q := range skill.Requires {
				w.Requires = append(w.Requires, requirementBody{Skill: s.skills.Name(q.Skill), Level: q.Level.String()})
			}
			want = append(want, w)
		}
		if len(got) != len(want) || len(got) == 0 {
			t.Fatalf("the API lists %d skills, want the %d of the catalog", len(got), len(want))
		}
		for i := range want {
			if got[i].ID != want[i].ID || got[i].Name != want[i].Name || got[i].EffortMinutes != want[i].EffortMinutes ||
				!slices.Equal(got[i].Aliases, want[i].Aliases) || !slices.Equal(got[i].Requires, want[i].Requires) {
				t.Errorf("skill %d:\n got: %+v\nwant: %+v", i, got[i], want[i])
			}
		}

		// One of them written out, so that the shape is on the page here.
		at := slices.IndexFunc(got, func(sk skillBody) bool { return sk.Name == "Go HTTP Services" })
		if at < 0 {
			t.Fatal("the API does not list Go HTTP Services")
		}
		if sk := got[at]; sk.EffortMinutes <= 0 || !slices.Contains(sk.Requires, requirementBody{Skill: "Golang", Level: "intermediate"}) {
			t.Errorf("Go HTTP Services is %+v, want an effort and Golang before it", sk)
		}
	})

	t.Run("the ready-made goals", func(t *testing.T) {
		t.Parallel()
		res := b.get("/api/v1/goals")
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", res.Status, http.StatusOK)
		}
		got := decode[struct {
			Goals []goalBody `json:"goals"`
		}](t, res).Goals

		var want []goalBody
		for preset := range s.skills.Presets() {
			w := goalBody{ID: preset.ID, Kind: string(preset.Kind), Title: preset.Title, Summary: preset.Summary}
			for _, q := range preset.Requires {
				w.Requires = append(w.Requires, requirementBody{Skill: s.skills.Name(q.Skill), Level: q.Level.String()})
			}
			want = append(want, w)
		}
		if len(got) != len(want) || len(got) == 0 {
			t.Fatalf("the API lists %d goals, want the %d of the catalog", len(got), len(want))
		}
		for i := range want {
			if got[i].ID != want[i].ID || got[i].Kind != want[i].Kind || got[i].Title != want[i].Title ||
				got[i].Summary != want[i].Summary || !slices.Equal(got[i].Requires, want[i].Requires) {
				t.Errorf("goal %d:\n got: %+v\nwant: %+v", i, got[i], want[i])
			}
		}
		if first := got[0]; first.ID != goBackend || first.Kind != "role" || first.Requires[0] != (requirementBody{Skill: "Golang", Level: "advanced"}) {
			t.Errorf("the first goal is %+v, want the Go backend developer", first)
		}
	})
}

// samePlan fails the test unless a plan from the API says what the service
// says about the same profile and goal.
func samePlan(t *testing.T, s *site, got planBody, v learning.View) {
	t.Helper()
	plan := v.Plan
	if got.Today != v.Today.String() || got.Goal != v.Profile.Goal.Title {
		t.Errorf("the plan is for %q on %s, want %q on %s", got.Goal, got.Today, v.Profile.Goal.Title, v.Today)
	}
	totals := [4]int{got.EffortMinutes, got.SpentMinutes, got.LeftMinutes, got.SavedMinutes}
	if want := [4]int{whole(plan.Effort), whole(plan.Spent), whole(plan.Left), whole(plan.Saved)}; totals != want {
		t.Errorf("effort, spent, left and saved minutes: %v, want %v", totals, want)
	}
	if got.Finish != plan.Finish.String() {
		t.Errorf("finish %q, want %q", got.Finish, plan.Finish)
	}

	var days []string
	for _, d := range plan.Calendar.Pace.Days.List() {
		days = append(days, strings.ToLower(d.String()[:3]))
	}
	if got.Pace.MinutesPerDay != whole(plan.Calendar.Pace.PerDay) || !slices.Equal(got.Pace.Days, days) {
		t.Errorf("pace %+v, want %d minutes on %v", got.Pace, whole(plan.Calendar.Pace.PerDay), days)
	}

	if len(got.Gap) != len(plan.Needs) {
		t.Fatalf("the gap has %d skills, want %d", len(got.Gap), len(plan.Needs))
	}
	for i, n := range plan.Needs {
		want := needBody{
			Skill: s.skills.Name(n.Skill), SkillID: int(n.Skill), Have: n.Have.String(), Want: n.Want.String(),
			Status: string(n.Status), Origin: string(n.Origin),
		}
		for _, by := range n.NeededBy {
			want.NeededBy = append(want.NeededBy, s.skills.Name(by))
		}
		g := got.Gap[i]
		if !slices.Equal(g.NeededBy, want.NeededBy) {
			t.Errorf("gap %d is needed by %v, want %v", i, g.NeededBy, want.NeededBy)
		}
		g.NeededBy, want.NeededBy = nil, nil
		if !equalNeed(g, want) {
			t.Errorf("gap %d:\n got: %+v\nwant: %+v", i, g, want)
		}
	}

	if len(got.Path) != len(plan.Steps) {
		t.Fatalf("the path has %d steps, want %d", len(got.Path), len(plan.Steps))
	}
	for i, st := range plan.Steps {
		g := got.Path[i]
		var after []string
		for _, k := range st.After {
			after = append(after, s.skills.Name(k.Skill)+" to "+k.To.String())
		}
		var credits []creditBody
		for _, c := range st.Credits {
			share := math.Round(c.Share*100) / 100
			credits = append(credits, creditBody{From: s.skills.Name(c.From), Level: c.Level.String(), Share: share, Planned: c.Planned, Note: c.Note})
		}
		if !slices.Equal(g.After, after) || !slices.Equal(g.Credits, credits) {
			t.Errorf("step %d comes after %v with credits %+v, want %v and %+v", i, g.After, g.Credits, after, credits)
		}
		g.After, g.Credits = nil, nil
		want := stepBody{
			Skill: s.skills.Name(st.Skill), SkillID: int(st.Skill), From: st.From.String(), To: st.To.String(), Origin: string(st.Origin),
			BaseMinutes: whole(st.Base), EffortMinutes: whole(st.Effort), SpentMinutes: whole(st.Spent), LeftMinutes: whole(st.Left),
			Start: st.Slot.Start.String(), End: st.Slot.End.String(), Late: st.Late,
		}
		if !equalStep(g, want) {
			t.Errorf("step %d:\n got: %+v\nwant: %+v", i, g, want)
		}
	}

	switch b := plan.Budget; {
	case b == nil && got.Deadline != nil:
		t.Errorf("the plan has a deadline, %+v, and nobody set one", got.Deadline)
	case b != nil && got.Deadline == nil:
		t.Errorf("the plan has no deadline, want %s", b.Deadline)
	case b != nil:
		want := deadlineBody{Day: b.Deadline.String(), OnTrack: b.OnTrack(), SpareDays: b.SpareDays, ShortMinutes: whole(b.Short)}
		if b.Required <= planner.MaxPerDay {
			want.RequiredMinutesPerDay = whole(b.Required)
		}
		if *got.Deadline != want {
			t.Errorf("deadline:\n got: %+v\nwant: %+v", *got.Deadline, want)
		}
	}
}

func equalNeed(a, b needBody) bool {
	return a.Skill == b.Skill && a.SkillID == b.SkillID && a.Have == b.Have && a.Want == b.Want && a.Status == b.Status && a.Origin == b.Origin
}

func equalStep(a, b stepBody) bool {
	return a.Skill == b.Skill && a.SkillID == b.SkillID && a.From == b.From && a.To == b.To && a.Origin == b.Origin &&
		a.BaseMinutes == b.BaseMinutes && a.EffortMinutes == b.EffortMinutes && a.SpentMinutes == b.SpentMinutes &&
		a.LeftMinutes == b.LeftMinutes && a.Start == b.Start && a.End == b.End && a.Late == b.Late
}

func TestAPIPlan(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	golang, docker, git := s.skill("Golang"), s.skill("Docker"), s.skill("Git")

	t.Run("a ready-made goal for the skills that came with the request", func(t *testing.T) {
		t.Parallel()
		// A skill by its name, by another name it goes by, and by its ID.
		res := s.browser().send(jsonRequest(t.Context(), "/api/v1/plan", `{
			"skills": [
				{"skill": "JavaScript", "level": "advanced", "years": 8},
				{"skill": "node", "level": "intermediate"},
				{"skill": "`+strconv.Itoa(int(git))+`", "level": "intermediate", "years": 6}
			],
			"goal": "stack-go"
		}`))
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)

		want, err := s.svc.Preview(learning.Draft{
			Skills: []learning.Known{
				{Skill: s.skill("JavaScript"), Level: catalog.Advanced, Years: 8},
				{Skill: s.skill("Node.js"), Level: catalog.Intermediate},
				{Skill: git, Level: catalog.Intermediate, Years: 6},
			},
			Preset: "stack-go",
		})
		if err != nil {
			t.Fatalf("Preview: %v", err)
		}
		samePlan(t, s, got, want)

		// Written out, so that the shape is on the page here.
		if got.Today != today || got.Goal != "Go" || got.Deadline != nil {
			t.Errorf("the plan is for %q on %s with deadline %+v", got.Goal, got.Today, got.Deadline)
		}
		if want := (paceBody{MinutesPerDay: 90, Days: []string{"mon", "tue", "wed", "thu", "fri"}}); got.Pace.MinutesPerDay != want.MinutesPerDay || !slices.Equal(got.Pace.Days, want.Days) {
			t.Errorf("pace %+v, want the default %+v", got.Pace, want)
		}
		first := got.Path[0]
		if first.Skill != "Golang" || first.SkillID != int(golang) || first.From != "none" || first.To != "intermediate" || first.Origin != "goal" ||
			first.Start != today || first.EffortMinutes >= first.BaseMinutes {
			t.Errorf("the first step is %+v, want Golang from nothing, starting today and shorter for what is known", first)
		}
		// A share is a part of the whole, to two decimals: the product it
		// comes from is not sent with every digit a float holds.
		if len(first.Credits) != 1 || first.Credits[0].From != "JavaScript" || first.Credits[0].Level != "advanced" || first.Credits[0].Share != 0.18 {
			t.Errorf("the first step is shorter for %+v, want 0.18 of it for JavaScript at advanced", first.Credits)
		}
		if !strings.Contains(res.Body, `"share":0.18,`) {
			t.Error(`the body does not hold "share":0.18 as a caller would read it`)
		}
		if got.SavedMinutes <= 0 || got.LeftMinutes != got.EffortMinutes || got.SpentMinutes != 0 {
			t.Errorf("minutes: %d of effort, %d left, %d spent, %d saved", got.EffortMinutes, got.LeftMinutes, got.SpentMinutes, got.SavedMinutes)
		}
	})

	t.Run("a list of skills to reach, a pace, a start and a deadline", func(t *testing.T) {
		t.Parallel()
		res := s.browser().send(jsonRequest(t.Context(), "/api/v1/plan", `{
			"targets": [{"skill": "Docker", "level": "intermediate"}, {"skill": "golang", "level": "beginner"}],
			"pace": {"minutes_per_day": 120, "days": ["sat", "Sunday"]},
			"start": "2027-01-04",
			"deadline": "2027-01-31"
		}`))
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)

		want, err := s.svc.Preview(learning.Draft{
			Targets:  []planner.Target{{Skill: docker, Level: catalog.Intermediate}, {Skill: golang, Level: catalog.Beginner}},
			Pace:     planner.Pace{PerDay: 2 * time.Hour, Days: planner.WeekdaysOf(time.Saturday, time.Sunday)},
			Start:    planner.Date(2027, time.January, 4),
			Deadline: planner.Date(2027, time.January, 31),
		})
		if err != nil {
			t.Fatalf("Preview: %v", err)
		}
		samePlan(t, s, got, want)

		if got.Today != "2027-01-04" || got.Goal != "Custom goal" {
			t.Errorf("the plan is for %q on %s", got.Goal, got.Today)
		}
		if !slices.Equal(got.Pace.Days, []string{"sat", "sun"}) || got.Pace.MinutesPerDay != 120 {
			t.Errorf("pace %+v, want two hours on Saturdays and Sundays", got.Pace)
		}
		// The first study day after a Monday start is the Saturday.
		if got.Path[0].Start != "2027-01-09" {
			t.Errorf("the first step starts on %s, want Saturday 2027-01-09", got.Path[0].Start)
		}
		if d := got.Deadline; d == nil || d.Day != "2027-01-31" || d.OnTrack || d.ShortMinutes <= 0 ||
			d.RequiredMinutesPerDay <= 120 || d.RequiredMinutesPerDay > 12*60 {
			t.Errorf("deadline %+v, want one the plan misses at two hours a day and would make with more", d)
		}
	})

	t.Run("a deadline no pace can make names no pace", func(t *testing.T) {
		t.Parallel()
		res := s.browser().send(jsonRequest(t.Context(), "/api/v1/plan", `{"goal": "`+goBackend+`", "deadline": "2026-12-11"}`))
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)
		if d := got.Deadline; d == nil || d.OnTrack || d.ShortMinutes <= 0 || d.RequiredMinutesPerDay != 0 {
			t.Errorf("deadline %+v, want one that is missed and no pace that would make it", d)
		}
		if strings.Contains(res.Body, "required_minutes_per_day") {
			t.Error("the body names a pace for a deadline no pace can make")
		}
		if late := got.Path[len(got.Path)-1]; !late.Late {
			t.Errorf("the last step, %+v, is not marked as ending after the deadline", late)
		}
	})

	t.Run("a deadline that is made names no pace either", func(t *testing.T) {
		t.Parallel()
		res := s.browser().send(jsonRequest(t.Context(), "/api/v1/plan", `{"targets": [{"skill": "Git", "level": "beginner"}], "deadline": "2027-12-31"}`))
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)
		if d := got.Deadline; d == nil || !d.OnTrack || d.SpareDays <= 0 || d.ShortMinutes != 0 || d.RequiredMinutesPerDay != 0 {
			t.Errorf("deadline %+v, want one that is made with days to spare", d)
		}
		if strings.Contains(res.Body, "required_minutes_per_day") || strings.Contains(res.Body, `"late"`) {
			t.Errorf("the body says more than there is to say about a plan on track:\n%s", res.Body)
		}
	})

	t.Run("nothing is stored", func(t *testing.T) {
		t.Parallel()
		fresh := newSite(t, setup{})
		res := fresh.browser().send(jsonRequest(t.Context(), "/api/v1/plan", `{"goal": "stack-go"}`))
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d", res.Status, http.StatusOK)
		}
		if list, err := fresh.svc.Profiles(t.Context()); err != nil || len(list) != 0 {
			t.Errorf("the service keeps %d profiles (%v), want none", len(list), err)
		}
	})

	refusals := []struct {
		name    string
		body    string
		status  int
		code    string
		message string
	}{
		{"no body", ``, http.StatusBadRequest, "unreadable", "The body has to be one JSON object."},
		{"a body that is not JSON", `goal=stack-go`, http.StatusBadRequest, "unreadable", "The body has to be one JSON object."},
		{"a list where an object belongs", `[]`, http.StatusBadRequest, "unreadable", "The body has to be one JSON object."},
		{"two objects", `{"goal": "stack-go"} {"goal": "stack-go"}`, http.StatusBadRequest, "unreadable", "The body has to be one JSON object."},
		{"an object that is cut short", `{"goal": "stack-go"`, http.StatusBadRequest, "unreadable", "The body has to be one JSON object."},
		{"a member the API does not have", `{"goal": "stack-go", "skils": []}`, http.StatusBadRequest, "unreadable",
			"There is no field /skils in a request for a plan."},
		{"a member of a skill the API does not have", `{"goal": "stack-go", "skills": [{"skill": "Git", "level": "expert", "since": 2019}]}`,
			http.StatusBadRequest, "unreadable", "There is no field /skills/0/since in a request for a plan."},
		{"a member whose name goes on and on", `{"goal": "stack-go", "` + strings.Repeat("x", 300) + `": 1}`, http.StatusBadRequest, "unreadable",
			"There is no field /" + strings.Repeat("x", 76) + "… in a request for a plan."},
		{"a level that does not exist", `{"goal": "stack-go", "skills": [{"skill": "Git", "level": "expert"}, {"skill": "SQL", "level": "wizard"}]}`,
			http.StatusBadRequest, "unreadable", "The value at /skills/1/level is not one this field takes."},
		{"text where a list belongs", `{"goal": "stack-go", "skills": "Git"}`, http.StatusBadRequest, "unreadable",
			"The value at /skills is not one this field takes."},
		{"a date that is not one", `{"goal": "stack-go", "start": "next Monday"}`, http.StatusBadRequest, "unreadable",
			"The value at /start is not one this field takes."},
		{"the day dates are counted from", `{"goal": "stack-go", "deadline": "1970-01-01"}`, http.StatusBadRequest, "unreadable",
			"The value at /deadline is not one this field takes."},
		{"minutes that are text", `{"goal": "stack-go", "pace": {"minutes_per_day": "90", "days": ["mon"]}}`, http.StatusBadRequest, "unreadable",
			"The value at /pace/minutes_per_day is not one this field takes."},

		{"no goal", `{}`, http.StatusUnprocessableEntity, "invalid", "A plan needs a goal: a ready-made one, or a list of skills to reach."},
		{"a goal that does not exist", `{"goal": "stack-cobol"}`, http.StatusUnprocessableEntity, "invalid",
			`There is no ready-made goal called "stack-cobol".`},
		{"both kinds of goal", `{"goal": "stack-go", "targets": [{"skill": "Git", "level": "expert"}]}`, http.StatusUnprocessableEntity, "invalid",
			"Give a ready-made goal or a list of skills to reach, not both."},
		{"a skill the catalog does not have", `{"goal": "stack-go", "skills": [{"skill": "Cobol 2000", "level": "expert"}]}`,
			http.StatusUnprocessableEntity, "invalid", `"Cobol 2000" is not a skill in the catalog.`},
		{"a target the catalog does not have", `{"targets": [{"skill": "Cobol 2000", "level": "expert"}]}`,
			http.StatusUnprocessableEntity, "invalid", `"Cobol 2000" is not a skill in the catalog.`},
		{"a skill known at no level", `{"goal": "stack-go", "skills": [{"skill": "Git"}]}`, http.StatusUnprocessableEntity, "invalid",
			"Pick a level from beginner to expert for Git."},
		{"a skill listed twice to reach", `{"targets": [{"skill": "Git", "level": "expert"}, {"skill": "git", "level": "beginner"}]}`,
			http.StatusUnprocessableEntity, "invalid", "Git is listed twice."},
		{"a skill known twice", `{"goal": "stack-go", "skills": [{"skill": "Git", "level": "expert"}, {"skill": "git", "level": "beginner"}]}`,
			http.StatusUnprocessableEntity, "invalid", "Git is listed twice."},
		{"a pace of nothing", `{"goal": "stack-go", "pace": {}}`, http.StatusUnprocessableEntity, "invalid",
			"A pace names at least one study day and the minutes for each."},
		{"a pace below zero", `{"goal": "stack-go", "pace": {"minutes_per_day": -30, "days": ["mon"]}}`, http.StatusUnprocessableEntity, "invalid",
			"minutes_per_day is a number of minutes in a day."},
		{"a pace no duration can count", `{"goal": "stack-go", "pace": {"minutes_per_day": 9000000000000000, "days": ["mon"]}}`,
			http.StatusUnprocessableEntity, "invalid", "minutes_per_day is a number of minutes in a day."},
		{"a pace longer than a day of study", `{"goal": "stack-go", "pace": {"minutes_per_day": 1000, "days": ["mon"]}}`,
			http.StatusUnprocessableEntity, "invalid", "Pick at least one study day, and between 15m and 12h a day."},
		{"a pace on a day no week has", `{"goal": "stack-go", "pace": {"minutes_per_day": 60, "days": ["mon", "someday"]}}`,
			http.StatusUnprocessableEntity, "invalid", `"someday" is not a day of the week. Write mon, tue, wed, thu, fri, sat or sun.`},
		{"a deadline before the start", `{"goal": "stack-go", "start": "2027-01-04", "deadline": "2027-01-01"}`, http.StatusUnprocessableEntity, "invalid",
			"A deadline of 1 Jan 2027 comes before the plan starts, on 4 Jan 2027. Pick a later day, or none."},
		{"a start in another decade", `{"goal": "stack-go", "start": "2040-01-01"}`, http.StatusUnprocessableEntity, "invalid",
			"A plan that starts on 1 Jan 2040 is more than ten years away from today."},

		{"more than the service reads", `{"goal": "stack-go", "skills": [` + strings.Repeat(`{"skill":"Git","level":"expert"},`, 2000) + `{}]}`,
			http.StatusRequestEntityTooLarge, "too_large", "That is more than this service reads in one request."},
	}
	for _, tt := range refusals {
		t.Run("refused: "+tt.name, func(t *testing.T) {
			t.Parallel()
			res := s.browser().send(jsonRequest(t.Context(), "/api/v1/plan", tt.body))
			if res.Status != tt.status {
				t.Fatalf("status %d, want %d\n%s", res.Status, tt.status, excerpt(res.Body))
			}
			got := decode[errorBody](t, res).Error
			if got.Code != tt.code || got.Message != tt.message {
				t.Errorf("the error:\n got: %s: %s\nwant: %s: %s", got.Code, got.Message, tt.code, tt.message)
			}
		})
	}
}

// A list is in an answer whether or not it holds anything, so a program
// that reads one never has to ask if the member is there.
func TestAPIListsAreAlwaysThere(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.everyKind()

	tests := []struct {
		name    string
		address string
		list    string
		members []string
	}{
		{"the skills", "/api/v1/skills", "skills", []string{"aliases", "requires"}},
		{"the ready-made goals", "/api/v1/goals", "goals", []string{"requires"}},
		{"the gap of a plan", "/api/v1/profiles/" + id.String() + "/plan", "gap", []string{"needed_by"}},
		{"the path of a plan", "/api/v1/profiles/" + id.String() + "/plan", "path", []string{"after", "credits"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := s.browser().get(tt.address)
			if res.Status != http.StatusOK {
				t.Fatalf("status %d, want %d", res.Status, http.StatusOK)
			}
			var doc map[string]any
			if err := json.Unmarshal([]byte(res.Body), &doc); err != nil {
				t.Fatalf("the body is not a JSON object: %v", err)
			}
			items, _ := doc[tt.list].([]any)
			if len(items) == 0 {
				t.Fatalf("the answer has nothing under %q", tt.list)
			}
			empty := make(map[string]int)
			for i, item := range items {
				object, _ := item.(map[string]any)
				for _, member := range tt.members {
					values, ok := object[member].([]any)
					if !ok {
						t.Errorf("%s %d: %q is %v, want a list", tt.list, i, member, object[member])
					}
					if ok && len(values) == 0 {
						empty[member]++
					}
				}
			}
			// Every goal asks for something. Of the other lists at least
			// one is empty here, or none of this was looked at.
			for _, member := range tt.members {
				if tt.list != "goals" && empty[member] == 0 {
					t.Errorf("no %q is empty under %q: change what the test looks at", member, tt.list)
				}
			}
		})
	}
}

func TestAPIProfilePlan(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	b := s.browser()

	t.Run("the plan of a profile, with the progress on it", func(t *testing.T) {
		t.Parallel()
		id := s.withGoal()
		first := s.firstStep(id)
		_, err := s.svc.LogSession(t.Context(), id, learning.Session{
			Day: planner.Date(2026, time.December, 8), Skill: first.Skill, Spent: 45 * time.Minute,
		})
		if err != nil {
			t.Fatalf("LogSession: %v", err)
		}
		_, err = s.svc.SetPace(t.Context(), id, planner.Pace{PerDay: time.Hour, Days: planner.Workdays}, planner.Date(2027, time.March, 31))
		if err != nil {
			t.Fatalf("SetPace: %v", err)
		}

		res := b.get("/api/v1/profiles/" + id.String() + "/plan")
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)
		samePlan(t, s, got, s.view(id))

		if got.Goal != goBackendTitle || got.SpentMinutes != 45 || got.Path[0].SpentMinutes != 45 {
			t.Errorf("the plan is for %q with %d minutes spent, %d of them on the first step; want 45 and 45",
				got.Goal, got.SpentMinutes, got.Path[0].SpentMinutes)
		}
		if d := got.Deadline; d == nil || d.Day != "2027-03-31" {
			t.Errorf("deadline %+v, want 2027-03-31", d)
		}
	})

	t.Run("a plan with every kind of step in it", func(t *testing.T) {
		t.Parallel()
		id := s.everyKind()
		res := b.get("/api/v1/profiles/" + id.String() + "/plan")
		if res.Status != http.StatusOK {
			t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusOK, res.Body)
		}
		got := decode[planBody](t, res)
		samePlan(t, s, got, s.view(id))

		var planned, late, needed int
		for _, st := range got.Path {
			if st.Late {
				late++
			}
			for _, c := range st.Credits {
				if c.Planned {
					planned++
				}
			}
		}
		for _, n := range got.Gap {
			needed += len(n.NeededBy)
		}
		if planned == 0 || late == 0 || needed == 0 {
			t.Errorf("the plan has %d credits from earlier on the path, %d late steps and %d skills needed by others: the test needs some of each",
				planned, late, needed)
		}
	})

	t.Run("a profile without a goal has no plan", func(t *testing.T) {
		t.Parallel()
		res := b.get("/api/v1/profiles/" + s.example().String() + "/plan")
		if res.Status != http.StatusNotFound {
			t.Fatalf("status %d, want %d", res.Status, http.StatusNotFound)
		}
		got := decode[errorBody](t, res).Error
		if got.Code != "no_goal" || got.Message != "This profile has no goal yet, so there is no plan to show." {
			t.Errorf("the error is %s: %s", got.Code, got.Message)
		}
	})
}

func TestAPIAnswersInJSONWhateverHappens(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})

	const nothing = "This page does not exist, or the profile it belonged to was deleted."
	tests := []struct {
		name    string
		request func(t *testing.T) *http.Request
		status  int
		code    string
		message string
	}{
		{"a profile nobody created", get("/api/v1/profiles/" + uuid.NewV7().String() + "/plan"), http.StatusNotFound, "not_found", nothing},
		{"a profile whose address is not an ID", get("/api/v1/profiles/alex/plan"), http.StatusNotFound, "not_found", nothing},
		{"an address the API does not have", get("/api/v1/courses"), http.StatusNotFound, "not_found", nothing},
		{"a version the API does not have", get("/api/v2/skills"), http.StatusNotFound, "not_found", nothing},
		{"the API itself", get("/api/"), http.StatusNotFound, "not_found", nothing},
		{"a list that is sent something", func(t *testing.T) *http.Request {
			return jsonRequest(t.Context(), "/api/v1/skills", `{}`)
		}, http.StatusNotFound, "not_found", nothing},
		{"a request another site made a browser send", func(t *testing.T) *http.Request {
			req := jsonRequest(t.Context(), "/api/v1/plan", `{"goal": "stack-go"}`)
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			return req
		}, http.StatusForbidden, "cross_origin", "This request came from another site, so it was not carried out."},
		{"the same, to an address the API does not have", func(t *testing.T) *http.Request {
			req := jsonRequest(t.Context(), "/api/courses", `{}`)
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			return req
		}, http.StatusForbidden, "cross_origin", "This request came from another site, so it was not carried out."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := s.browser().send(tt.request(t))
			if res.Status != tt.status {
				t.Fatalf("status %d, want %d\n%s", res.Status, tt.status, excerpt(res.Body))
			}
			got := decode[errorBody](t, res).Error
			if got.Code != tt.code || got.Message != tt.message {
				t.Errorf("the error:\n got: %s: %s\nwant: %s: %s", got.Code, got.Message, tt.code, tt.message)
			}
		})
	}
}

// get builds a request for an address when the test that sends it runs.
func get(target string) func(*testing.T) *http.Request {
	return func(t *testing.T) *http.Request {
		return httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	}
}
