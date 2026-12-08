package web

import (
	"encoding/json/v2"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// The JSON API is the same service for a program: the catalog, the
// ready-made goals, and a plan for a profile and a goal sent in one
// request. Its types are written for the wire: names where the service
// keeps numbers, and whole minutes where it keeps durations.
//
// A list is always in an answer, with or without anything in it, so a
// caller never has to ask whether the member is there. What is left out is
// a flag that is false and a part that does not apply, such as the deadline
// of a plan that has none.

type skillWire struct {
	ID            catalog.SkillID   `json:"id"`
	Name          string            `json:"name"`
	Aliases       []string          `json:"aliases"`
	EffortMinutes int               `json:"effort_minutes"` // from nothing to intermediate
	Requires      []requirementWire `json:"requires"`
}

type requirementWire struct {
	Skill string        `json:"skill"`
	Level catalog.Level `json:"level"`
}

type goalWire struct {
	ID       string             `json:"id"`
	Kind     catalog.PresetKind `json:"kind"`
	Title    string             `json:"title"`
	Summary  string             `json:"summary"`
	Requires []requirementWire  `json:"requires"`
}

// planRequest is a profile and a goal to plan for. Nothing in it is stored.
type planRequest struct {
	Skills   []knownWire  `json:"skills"`
	Goal     string       `json:"goal"`    // the id of a ready-made goal, or
	Targets  []targetWire `json:"targets"` // the skills to reach
	Pace     *paceWire    `json:"pace"`
	Start    planner.Day  `json:"start"`
	Deadline planner.Day  `json:"deadline"`
}

// knownWire and targetWire name a skill the way a person would: by its
// name, by another name it goes by, or by its ID written as text.
type knownWire struct {
	Skill string        `json:"skill"`
	Level catalog.Level `json:"level"`
	Years float64       `json:"years"`
}

type targetWire struct {
	Skill string        `json:"skill"`
	Level catalog.Level `json:"level"`
}

type paceWire struct {
	MinutesPerDay int      `json:"minutes_per_day"`
	Days          []string `json:"days"` // mon, tue, wed, thu, fri, sat, sun
}

type planWire struct {
	Today planner.Day `json:"today"`
	Goal  string      `json:"goal"`
	Gap   []needWire  `json:"gap"`
	Path  []stepWire  `json:"path"`
	Pace  paceWire    `json:"pace"`

	EffortMinutes int           `json:"effort_minutes"`
	SpentMinutes  int           `json:"spent_minutes"`
	LeftMinutes   int           `json:"left_minutes"`
	SavedMinutes  int           `json:"saved_minutes"`
	Finish        planner.Day   `json:"finish"` // empty when nothing is left to study
	Deadline      *deadlineWire `json:"deadline,omitzero"`
}

type needWire struct {
	Skill    string          `json:"skill"`
	SkillID  catalog.SkillID `json:"skill_id"`
	Have     catalog.Level   `json:"have"`
	Want     catalog.Level   `json:"want"`
	Status   planner.Status  `json:"status"`
	Origin   planner.Origin  `json:"origin"`
	NeededBy []string        `json:"needed_by"`
}

type stepWire struct {
	Skill   string          `json:"skill"`
	SkillID catalog.SkillID `json:"skill_id"`
	From    catalog.Level   `json:"from"`
	To      catalog.Level   `json:"to"`
	Origin  planner.Origin  `json:"origin"`

	BaseMinutes   int `json:"base_minutes"`   // the catalog's estimate
	EffortMinutes int `json:"effort_minutes"` // what prior knowledge leaves of it
	SpentMinutes  int `json:"spent_minutes"`
	LeftMinutes   int `json:"left_minutes"`

	Start   planner.Day  `json:"start"`
	End     planner.Day  `json:"end"`
	Late    bool         `json:"late,omitzero"` // it ends after the deadline
	After   []string     `json:"after"`
	Credits []creditWire `json:"credits"`
}

type creditWire struct {
	From    string        `json:"from"`
	Level   catalog.Level `json:"level"`
	Share   float64       `json:"share"`
	Planned bool          `json:"planned,omitzero"` // learned earlier on this path
	Note    string        `json:"note"`
}

type deadlineWire struct {
	Day                   planner.Day `json:"day"`
	OnTrack               bool        `json:"on_track"`
	SpareDays             int         `json:"spare_days"`
	ShortMinutes          int         `json:"short_minutes"`
	RequiredMinutesPerDay int         `json:"required_minutes_per_day,omitzero"` // left out when on track, and when no pace would do
}

type errorWire struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *Server) apiSkills(w http.ResponseWriter, _ *http.Request) error {
	skills := make([]skillWire, 0, s.catalog.Len())
	for skill := range s.catalog.Skills() {
		skills = append(skills, skillWire{
			ID:            skill.ID,
			Name:          skill.Name,
			Aliases:       skill.Aliases,
			EffortMinutes: minutes(skill.Effort),
			Requires:      s.requirements(skill.Requires),
		})
	}
	return writeJSON(w, http.StatusOK, struct {
		Skills []skillWire `json:"skills"`
	}{skills})
}

func (s *Server) apiGoals(w http.ResponseWriter, _ *http.Request) error {
	var goals []goalWire
	for preset := range s.catalog.Presets() {
		goals = append(goals, goalWire{
			ID: preset.ID, Kind: preset.Kind, Title: preset.Title, Summary: preset.Summary,
			Requires: s.requirements(preset.Requires),
		})
	}
	return writeJSON(w, http.StatusOK, struct {
		Goals []goalWire `json:"goals"`
	}{goals})
}

// apiPlan plans for a profile and a goal that come with the request.
func (s *Server) apiPlan(w http.ResponseWriter, r *http.Request) error {
	var in planRequest
	if err := json.UnmarshalRead(r.Body, &in, json.RejectUnknownMembers(true)); err != nil {
		return malformedBody(err)
	}

	draft := learning.Draft{Preset: in.Goal, Start: in.Start, Deadline: in.Deadline}
	for _, k := range in.Skills {
		skill, err := s.svc.Skill(k.Skill)
		if err != nil {
			return err
		}
		draft.Skills = append(draft.Skills, learning.Known{Skill: skill.ID, Level: k.Level, Years: k.Years})
	}
	for _, t := range in.Targets {
		skill, err := s.svc.Skill(t.Skill)
		if err != nil {
			return err
		}
		draft.Targets = append(draft.Targets, planner.Target{Skill: skill.ID, Level: t.Level})
	}
	if p := in.Pace; p != nil {
		days, err := parseWeekdays(p.Days)
		if err != nil {
			return err
		}
		if p.MinutesPerDay < 0 || p.MinutesPerDay > maxMinutes {
			return invalid("minutes_per_day is a number of minutes in a day.")
		}
		draft.Pace = planner.Pace{PerDay: time.Duration(p.MinutesPerDay) * time.Minute, Days: days}
		if draft.Pace == (planner.Pace{}) {
			return invalid("A pace names at least one study day and the minutes for each.")
		}
	}

	view, err := s.svc.Preview(draft)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, s.planWire(view))
}

// apiProfilePlan returns the plan of a stored profile as it stands today.
func (s *Server) apiProfilePlan(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	view, err := s.svc.View(r.Context(), id)
	if err != nil {
		return err
	}
	if view.Plan == nil {
		return learning.ErrNoGoal
	}
	return writeJSON(w, http.StatusOK, s.planWire(view))
}

func (s *Server) planWire(v learning.View) planWire {
	plan := v.Plan
	out := planWire{
		Today:         v.Today,
		Goal:          v.Profile.Goal.Title,
		Gap:           make([]needWire, len(plan.Needs)),
		Path:          make([]stepWire, len(plan.Steps)),
		Pace:          paceWire{MinutesPerDay: minutes(plan.Calendar.Pace.PerDay)},
		EffortMinutes: minutes(plan.Effort),
		SpentMinutes:  minutes(plan.Spent),
		LeftMinutes:   minutes(plan.Left),
		SavedMinutes:  minutes(plan.Saved),
		Finish:        plan.Finish,
	}
	for _, d := range plan.Calendar.Pace.Days.List() {
		out.Pace.Days = append(out.Pace.Days, dayValue(d))
	}
	if b := plan.Budget; b != nil {
		out.Deadline = &deadlineWire{Day: b.Deadline, OnTrack: b.OnTrack(), SpareDays: b.SpareDays, ShortMinutes: minutes(b.Short)}
		// More in a day than anybody can keep up is no way to make the
		// deadline. It is left out here as it is on the page.
		if b.Required <= planner.MaxPerDay {
			out.Deadline.RequiredMinutesPerDay = minutes(b.Required)
		}
	}

	for i, n := range plan.Needs {
		need := needWire{
			Skill: s.catalog.Name(n.Skill), SkillID: n.Skill,
			Have: n.Have, Want: n.Want, Status: n.Status, Origin: n.Origin,
		}
		for _, id := range n.NeededBy {
			need.NeededBy = append(need.NeededBy, s.catalog.Name(id))
		}
		out.Gap[i] = need
	}
	for i, st := range plan.Steps {
		step := stepWire{
			Skill: s.catalog.Name(st.Skill), SkillID: st.Skill,
			From: st.From, To: st.To, Origin: st.Origin,
			BaseMinutes: minutes(st.Base), EffortMinutes: minutes(st.Effort),
			SpentMinutes: minutes(st.Spent), LeftMinutes: minutes(st.Left),
			Start: st.Slot.Start, End: st.Slot.End, Late: st.Late,
		}
		for _, k := range st.After {
			step.After = append(step.After, s.catalog.Name(k.Skill)+" to "+k.To.String())
		}
		for _, c := range st.Credits {
			step.Credits = append(step.Credits, creditWire{
				From: s.catalog.Name(c.From), Level: c.Level, Share: hundredths(c.Share), Planned: c.Planned, Note: c.Note,
			})
		}
		out.Path[i] = step
	}
	return out
}

func (s *Server) requirements(reqs []catalog.Requirement) []requirementWire {
	out := make([]requirementWire, len(reqs))
	for i, q := range reqs {
		out[i] = requirementWire{Skill: s.catalog.Name(q.Skill), Level: q.Level}
	}
	return out
}

// hundredths rounds a share to two decimals. A share is worked out by
// multiplying, and what multiplying leaves in the last digits (0.18 as
// 0.18000000000000002) says nothing to a caller.
func hundredths(share float64) float64 {
	return math.Round(share*100) / 100
}

// minutes writes a duration as the API does, in whole minutes.
func minutes(d time.Duration) int {
	return int(d.Round(time.Minute) / time.Minute)
}

// writeJSON sends a value as JSON. It is written out in full before any of
// it is sent, so a value that cannot be written never leaves half an answer.
func writeJSON(w http.ResponseWriter, status int, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n')) // a write that fails means the caller has gone
	return nil
}

// maxPointer is how much of a place in a caller's JSON an error repeats.
const maxPointer = 80

// malformed is a body the API could not read, with what was wrong with it.
type malformed struct{ what string }

func (m *malformed) Error() string { return "web: " + m.what }

// malformedBody says what was wrong with a body in words that name the
// place in the caller's JSON, and none of the types of this program.
func malformedBody(err error) error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return errTooLarge
	}
	if sem, ok := errors.AsType[*json.SemanticError](err); ok {
		// The place is named in the caller's own words, and a caller can
		// make a name as long as a body may be.
		where := clip(string(sem.JSONPointer), maxPointer)
		switch {
		case errors.Is(err, json.ErrUnknownName):
			return &malformed{"There is no field " + where + " in a request for a plan."}
		case where != "":
			return &malformed{"The value at " + where + " is not one this field takes."}
		}
	}
	return &malformed{"The body has to be one JSON object."}
}

// apiError answers a request to the API that failed.
func (s *Server) apiError(w http.ResponseWriter, r *http.Request, err error) {
	if gone(r) {
		w.WriteHeader(statusClientGone)
		return
	}
	p, err := explainTo(r, err)
	s.logFailure(r, p, err)
	if err := writeJSON(w, p.Status, errorWire{Error: errorBody{Code: p.Code, Message: p.Message}}); err != nil {
		s.log.ErrorContext(r.Context(), "the error could not be written", "route", route(r), "err", err)
		http.Error(w, p.Message, p.Status)
	}
}
