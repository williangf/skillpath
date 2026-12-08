package web

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// Where the pages of a profile live.
func profileURL(id uuid.UUID) string { return "/p/" + id.String() }
func goalURL(id uuid.UUID) string    { return profileURL(id) + "/goal" }
func pathURL(id uuid.UUID) string    { return profileURL(id) + "/path" }

// stepAnchor names the place of a step on the path page.
func stepAnchor(k planner.StepKey) string {
	return "step-" + strconv.Itoa(int(k.Skill)) + "-" + k.To.String()
}

func navOf(p learning.Profile, active tab) *nav {
	return &nav{Base: profileURL(p.ID), Name: p.Name, Active: active}
}

// The home page: what the service is, and the profiles it keeps.

type homePage struct {
	page
	Profiles []profileCard
}

type profileCard struct {
	learning.Summary
	URL string
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) error {
	list, err := s.svc.Profiles(r.Context())
	if err != nil {
		return err
	}
	data := &homePage{Title: "Learning paths", Profiles: make([]profileCard, len(list))}
	for i, p := range list {
		card := profileCard{Summary: p, URL: profileURL(p.ID)}
		if p.Goal != "" {
			card.URL = pathURL(p.ID) // someone with a goal comes back for the path
		}
		data.Profiles[i] = card
	}
	return s.render(w, r, http.StatusOK, "home", data)
}

// The profile page: what a person knows.

type profilePage struct {
	page
	Base     string
	Name     string
	Headline string
	Skills   []skillRow
	Levels   []levelOption // for a skill that is being added
	Guide    []levelGuide  // what each level means
	Catalog  []string      // the names a skill can be picked from
	Goal     string        // what the person is working towards; empty without a goal
}

// levelGuide says what someone at a level can do, so that a person can
// place themselves.
type levelGuide struct {
	Label     string
	Milestone string
}

type skillRow struct {
	ID     catalog.SkillID
	Name   string
	Levels []levelOption
	Years  string
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	p, err := s.svc.Profile(r.Context(), id)
	if err != nil {
		return err
	}

	data := &profilePage{
		Title:    p.Name,
		Nav:      navOf(p, tabProfile),
		Base:     profileURL(id),
		Name:     p.Name,
		Headline: p.Headline,
		Skills:   make([]skillRow, len(p.Skills)),
		Levels:   levelOptions(catalog.Intermediate),
		Catalog:  s.skillNames(func(id catalog.SkillID) bool { return p.Level(id) != catalog.None }),
	}
	if p.Goal != nil {
		data.Goal = p.Goal.Title
	}
	for _, l := range catalog.Levels() {
		data.Guide = append(data.Guide, levelGuide{Label: title(l.String()), Milestone: l.Milestone()})
	}
	for i, k := range p.Skills {
		row := skillRow{ID: k.Skill, Name: s.catalog.Name(k.Skill), Levels: levelOptions(k.Level)}
		if k.Years > 0 {
			row.Years = strconv.FormatFloat(k.Years, 'f', -1, 64)
		}
		data.Skills[i] = row
	}
	return s.render(w, r, http.StatusOK, "profile", data)
}

// skillNames lists the skills of the catalog by name, without those skip
// picks out. A nil skip keeps them all.
func (s *Server) skillNames(skip func(catalog.SkillID) bool) []string {
	names := make([]string, 0, s.catalog.Len())
	for skill := range s.catalog.Skills() {
		if skip == nil || !skip(skill.ID) {
			names = append(names, skill.Name)
		}
	}
	return names
}

// The goal page: what a person wants to reach, set against what they know.

type goalPage struct {
	page
	Base    string
	Goal    *goalView    // nil until a goal is set
	Chooser *chooserView // set while a goal is being picked
}

// chooserView is the three ways to set a goal: a role, a stack, or a
// project in the person's own words.
type chooserView struct {
	Roles, Stacks []presetCard
	Reader        string        // the model that reads a project description; empty when rules do
	Draft         *projectDraft // a project that was refused, to be corrected
}

// presetCard is a ready-made goal, measured against the profile.
type presetCard struct {
	ID      string
	Action  string // where choosing it is sent
	Title   string
	Summary string
	Skills  []statusChip // what it asks for, and where the person stands on each
	Steps   int
	Left    time.Duration
	Current bool // it is the goal the profile has now
}

type statusChip struct {
	Name   string
	Status planner.Status
	Label  string // the status in words
}

// projectDraft is a project as it was typed, and why it was not accepted.
type projectDraft struct {
	Title       string
	Description string
	Problem     note
}

type goalView struct {
	Title       string
	Kind        string
	Description string  // of a project, in the person's words
	By          *byline // who read the description
	Set         time.Time

	Missing, Partial, Met, Dropped int
	Needs                          []needRow
	Levels                         []levelOption // for a skill that is being added
	Catalog                        []string

	Steps  int
	Left   time.Duration
	Finish planner.Day
}

// needRow is one skill of the gap.
type needRow struct {
	ID     catalog.SkillID
	Name   string
	Status planner.Status
	Label  string // the status in words
	Bar    levelBar
	Have   string
	Want   string
	Why    string        // what brought the skill onto the plan
	Levels []levelOption // to change the level the goal asks for; nil for a prerequisite

	Pinned                                bool
	CanPin, CanUnpin, CanDrop, CanRestore bool
}

// byline says where a piece of text came from.
type byline struct {
	Model  string // the model that wrote it; empty when the rules did
	Notice string // why no model did
	At     time.Time
}

func bylineOf(by learning.Provenance, at time.Time) *byline {
	if by.Source == "" {
		return nil
	}
	b := &byline{Notice: by.Notice, At: at}
	if by.Source == learning.FromModel {
		b.Model = cmp.Or(by.Model, "a language model")
	}
	return b
}

func (s *Server) goal(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	return s.showGoal(w, r, id, http.StatusOK, nil)
}

// showGoal writes the goal page. draft is a project that was just refused:
// the page then shows it again, with the reason, for the person to correct.
func (s *Server) showGoal(w http.ResponseWriter, r *http.Request, id uuid.UUID, status int, draft *projectDraft) error {
	view, err := s.svc.View(r.Context(), id)
	if err != nil {
		return err
	}
	p := view.Profile

	data := &goalPage{Title: "Goal", Nav: navOf(p, tabGoal), Base: profileURL(id)}
	if view.Plan != nil {
		data.Goal = s.goalView(view)
		data.Title = p.Goal.Title
	}
	if view.Plan == nil || draft != nil || r.URL.Query().Has("change") {
		data.Chooser, err = s.chooserView(p, draft)
		if err != nil {
			return err
		}
	}
	if draft != nil {
		// This page answers the form, at the form's address. Where the
		// form itself lives is the place to come back to.
		data.Here = goalURL(id) + "?change"
	}
	return s.render(w, r, status, "goal", data)
}

func (s *Server) goalView(v learning.View) *goalView {
	g, plan := v.Profile.Goal, v.Plan
	gv := &goalView{
		Title:       g.Title,
		Kind:        title(string(g.Kind)),
		Description: g.Description,
		By:          bylineOf(g.By, g.Set),
		Set:         g.Set,
		Missing:     plan.Count(planner.Missing),
		Partial:     plan.Count(planner.Partial),
		Met:         plan.Count(planner.Met),
		Dropped:     plan.Count(planner.Dropped),
		Needs:       make([]needRow, len(plan.Needs)),
		Levels:      levelOptions(catalog.Intermediate),
		Catalog:     s.skillNames(nil),
		Steps:       len(plan.Steps),
		Left:        plan.Left,
		Finish:      plan.Finish,
	}

	reasons := make(map[catalog.SkillID]string, len(g.Targets))
	for _, t := range g.Targets {
		reasons[t.Skill] = t.Reason
	}
	onPath := make(map[catalog.SkillID]bool, len(plan.Steps))
	for _, st := range plan.Steps {
		onPath[st.Skill] = true
	}

	for i, n := range plan.Needs {
		pinned := slices.Contains(g.First, n.Skill)
		row := needRow{
			ID:         n.Skill,
			Name:       s.catalog.Name(n.Skill),
			Status:     n.Status,
			Label:      statusLabel(n.Status),
			Bar:        barOf(n.Have, n.Want),
			Have:       levelLabel(n.Have),
			Want:       levelLabel(n.Want),
			Pinned:     pinned,
			CanPin:     onPath[n.Skill] && !pinned,
			CanUnpin:   pinned,
			CanDrop:    n.Open(),
			CanRestore: n.Status == planner.Dropped,
		}
		switch n.Origin {
		case planner.Prerequisite:
			row.Why = "Needed for " + s.names(n.NeededBy)
		case planner.FromPerson:
			row.Why = "Added by you"
		default:
			row.Why = reasons[n.Skill]
		}
		if n.Origin != planner.Prerequisite && n.Status != planner.Dropped {
			row.Levels = levelOptions(n.Want)
		}
		gv.Needs[i] = row
	}
	return gv
}

// chooserView measures every ready-made goal against a profile. A goal that
// cannot be measured is a fault of the service: the skills come from its
// own store and the goal from its own catalog, so nothing the person typed
// is to blame, and the page is not shown with a card that says nothing is
// left to learn.
func (s *Server) chooserView(p learning.Profile, draft *projectDraft) (*chooserView, error) {
	c := &chooserView{Reader: s.model, Draft: draft}
	for preset := range s.catalog.Presets() {
		card := presetCard{
			ID:      preset.ID,
			Action:  goalURL(p.ID) + "/preset",
			Title:   preset.Title,
			Summary: preset.Summary,
			Current: p.Goal != nil && p.Goal.Preset == preset.ID,
		}
		// Planning is quick and stores nothing, so every ready-made goal
		// can be shown with the gap it would leave this person.
		v, err := s.svc.Preview(learning.Draft{Skills: p.Skills, Preset: preset.ID})
		if err != nil {
			// The text of the error and not the error itself: one that
			// was written for a person who sent a form would be shown as
			// their mistake.
			return nil, fmt.Errorf("web: measuring the goal %q against profile %s: %v", preset.ID, p.ID, err)
		}
		card.Steps, card.Left = len(v.Plan.Steps), v.Plan.Left
		for _, n := range v.Plan.Needs {
			if n.Origin == planner.FromGoal {
				card.Skills = append(card.Skills, statusChip{Name: s.catalog.Name(n.Skill), Status: n.Status, Label: statusLabel(n.Status)})
			}
		}
		if preset.Kind == catalog.Role {
			c.Roles = append(c.Roles, card)
		} else {
			c.Stacks = append(c.Stacks, card)
		}
	}
	return c, nil
}

// statusLabel says where a person stands on a skill.
func statusLabel(st planner.Status) string {
	switch st {
	case planner.Missing:
		return "Missing"
	case planner.Partial:
		return "Partly there"
	case planner.Met:
		return "You have it"
	case planner.Dropped:
		return "Left out"
	}
	return string(st)
}

// levelLabel names a level on a page. Knowing nothing of a skill is not a
// level, and reads better as a word of its own.
func levelLabel(l catalog.Level) string {
	if l == catalog.None {
		return "New"
	}
	return title(l.String())
}

// names writes a list of skills as a sentence does.
func (s *Server) names(ids []catalog.SkillID) string {
	words := make([]string, len(ids))
	for i, id := range ids {
		words[i] = s.catalog.Name(id)
	}
	return phrase.List(words)
}

// The path page: the steps in order, the progress on each, and the dates.

type pathPage struct {
	page
	Base string
	Plan *pathView // nil until the profile has a goal
}

type pathView struct {
	Goal    string
	Reached bool
	Ring    ringView

	Left, Spent, Saved time.Duration
	Finish             planner.Day
	Budget             *budgetView
	Drift              *note // what the days that went by did to the plan

	Steps   []stepRow
	Pace    paceView
	Done    []doneRow
	History []historyRow
	Older   int // events of the history that are not shown

	Today planner.Day
	Since planner.Day // the day the goal was set: the first a session can be logged for
}

// budgetView measures the path against the deadline.
type budgetView struct {
	Deadline  planner.Day
	OnTrack   bool
	SpareDays int
	Short     time.Duration
	Required  time.Duration // a day, to make it fit; zero when no pace would
}

type stepRow struct {
	Anchor   string
	Skill    catalog.SkillID
	Name     string
	From, To string
	Level    string // the level the step leads to, as part of an address
	Bar      levelBar

	Next    bool   // the step to take up now
	Open    bool   // the stretch of its skill that can be worked on
	Origin  string // what brought the step onto the path, when it was not the goal itself
	Pinned  bool
	Late    bool // it ends after the deadline
	Covered bool // the planned time has been put in

	Base, Effort, Spent, Left time.Duration
	Days                      string

	Credits   []creditRow
	Unmet     string // what it builds on and the person left out
	After     string // the steps to finish first
	Milestone string // what someone at the level it leads to can do
	Brief     *briefView
}

// creditRow is what makes a step shorter: a skill, or several that carry the
// same things over, and the note on what those are.
type creditRow struct {
	From []creditFrom
	Note string
}

// creditFrom is one of the skills of a creditRow.
type creditFrom struct {
	Lead    string // what stands between it and the skill before it in a list
	Name    string
	Level   string
	Planned bool // learned earlier on this path, not known today
}

// creditRows says what shortens a step, a note at a time. Skills that carry
// the same things over share a row, so that a note is read once; the rows
// keep the order the plan gives its credits, the strongest first.
func creditRows(c *catalog.Catalog, credits []planner.Credit) []creditRow {
	var rows []creditRow
	rowOf := make(map[string]int)
	for _, credit := range credits {
		i, ok := rowOf[credit.Note]
		if !ok {
			i = len(rows)
			rowOf[credit.Note] = i
			rows = append(rows, creditRow{Note: credit.Note})
		}
		rows[i].From = append(rows[i].From, creditFrom{
			Name: c.Name(credit.From), Level: credit.Level.String(), Planned: credit.Planned,
		})
	}
	for _, row := range rows {
		for i := range row.From {
			switch i {
			case 0:
			case len(row.From) - 1:
				row.From[i].Lead = " and "
			default:
				row.From[i].Lead = ", "
			}
		}
	}
	return rows
}

type briefView struct {
	Focus    string
	Practice []string
	DoneWhen []string
	By       *byline
}

type paceView struct {
	Hours, Minutes int
	Days           []dayOption
	Deadline       string // as a date field holds it
	Summary        string
	PerWeek        time.Duration
}

type dayOption struct {
	Value   string
	Label   string
	Checked bool
}

type doneRow struct {
	Name           string
	To             string
	Day            planner.Day
	Spent, Planned time.Duration
}

type historyRow struct {
	At      time.Time
	Summary string
	Details []string
}

// maxHistory is how much of a goal's history the path page shows.
const maxHistory = 25

func (s *Server) path(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	view, err := s.svc.View(r.Context(), id)
	if err != nil {
		return err
	}
	data := &pathPage{Title: "Path", Nav: navOf(view.Profile, tabPath), Base: profileURL(id)}
	if view.Plan != nil {
		data.Plan = s.pathView(view)
	}
	return s.render(w, r, http.StatusOK, "path", data)
}

func (s *Server) pathView(v learning.View) *pathView {
	g, plan := v.Profile.Goal, v.Plan
	pv := &pathView{
		Goal:    g.Title,
		Reached: plan.Reached(),
		Ring:    ringOf(plan),
		Left:    plan.Left,
		Spent:   plan.Spent,
		Saved:   plan.Saved,
		Finish:  plan.Finish,
		Steps:   make([]stepRow, len(plan.Steps)),
		Pace:    paceViewOf(plan.Calendar.Pace, g.Deadline),
		Today:   v.Today,
		Since:   planner.DayOf(g.Set.In(s.zone)),
	}
	if b := plan.Budget; b != nil {
		pv.Budget = &budgetView{Deadline: b.Deadline, OnTrack: b.OnTrack(), SpareDays: b.SpareDays, Short: b.Short}
		if b.Required <= planner.MaxPerDay {
			pv.Budget.Required = b.Required
		}
	}
	if d := plan.Drift; d != nil {
		pv.Drift = &note{Title: d.Summary, Details: d.Details}
	}

	seen := make(map[catalog.SkillID]bool, len(plan.Steps))
	for i, st := range plan.Steps {
		row := stepRow{
			Anchor:    stepAnchor(st.Key()),
			Skill:     st.Skill,
			Name:      s.catalog.Name(st.Skill),
			From:      levelLabel(st.From),
			To:        levelLabel(st.To),
			Level:     st.To.String(),
			Bar:       barOf(st.From, st.To),
			Next:      i == 0,
			Open:      !seen[st.Skill],
			Pinned:    st.Pinned,
			Late:      st.Late,
			Covered:   st.Covered(),
			Base:      st.Base,
			Effort:    st.Effort,
			Spent:     st.Spent,
			Left:      st.Left,
			Days:      phrase.Span(st.Slot.Start, st.Slot.End),
			Milestone: st.To.Milestone(),
		}
		seen[st.Skill] = true

		switch st.Origin {
		case planner.Prerequisite:
			row.Origin = "Needed for " + s.names(st.NeededBy)
		case planner.FromPerson:
			row.Origin = "Added by you"
		}
		row.Credits = creditRows(s.catalog, st.Credits)
		unmet := make([]string, len(st.Unmet))
		for j, u := range st.Unmet {
			unmet[j] = s.catalog.Name(u.Skill) + " at " + u.Level.String()
		}
		row.Unmet = phrase.List(unmet)
		after := make([]string, len(st.After))
		for j, k := range st.After {
			after[j] = s.catalog.Name(k.Skill) + " to " + k.To.String()
		}
		row.After = phrase.List(after)
		if b := st.Brief; b != nil {
			row.Brief = &briefView{Focus: b.Focus, Practice: b.Practice, DoneWhen: b.DoneWhen, By: bylineOf(b.By, b.At)}
		}
		pv.Steps[i] = row
	}

	for _, d := range slices.Backward(g.Done) {
		pv.Done = append(pv.Done, doneRow{
			Name: s.catalog.Name(d.Skill), To: d.To.String(), Day: d.Day, Spent: d.Spent, Planned: d.Planned,
		})
	}
	for _, e := range slices.Backward(g.Events) {
		if len(pv.History) == maxHistory {
			break
		}
		pv.History = append(pv.History, historyRow{At: e.At, Summary: e.Summary, Details: e.Details})
	}
	pv.Older = len(g.Events) - len(pv.History)
	return pv
}

func paceViewOf(pace planner.Pace, deadline planner.Day) paceView {
	pv := paceView{
		Hours:    int(pace.PerDay / time.Hour),
		Minutes:  int(pace.PerDay % time.Hour / time.Minute),
		Deadline: deadline.String(),
		Summary:  phrase.Hours(pace.PerDay) + " on " + phrase.Days(pace.Days),
		PerWeek:  pace.PerWeek(),
	}
	for _, d := range planner.EveryDay.List() {
		pv.Days = append(pv.Days, dayOption{Value: dayValue(d), Label: d.String()[:3], Checked: pace.Days.Has(d)})
	}
	return pv
}

// dayValue is a day of the week as a form and the API name it: mon, tue.
func dayValue(d time.Weekday) string {
	return strings.ToLower(d.String()[:3])
}
