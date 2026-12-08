package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// Every handler in this file answers a form. It reads the form into the
// types the service works with, runs one use case, and sends the browser
// back to a page with a note on what the change did. Whether the change is
// allowed is for the service to say: nothing is decided here.

// finish ends the handling of a form: it leaves a note on what the change
// did, or on why it was refused, and sends the browser to a page.
func (s *Server) finish(w http.ResponseWriter, r *http.Request, to string, out learning.Outcome, err error) error {
	if err != nil {
		return s.refuse(w, r, to, err)
	}
	leave(w, r, notesOf(out)...)
	redirect(w, r, to)
	return nil
}

// refuse sends the browser to a page with the reason a change was not
// made, when the reason is one the person can do something about. Any other
// error is returned as it is, and so is every error of a request that was
// told to stop: the page the browser would be sent to is not coming.
func (s *Server) refuse(w http.ResponseWriter, r *http.Request, to string, err error) error {
	n, ok := refusal(err)
	if !ok || ended(r) {
		return err
	}
	s.logAdvisor(r, err)
	leave(w, r, n)
	redirect(w, r, to)
	return nil
}

// logAdvisor writes down why the advisor gave no answer, when that is what
// err says. The person is told only that it could not answer, so the log
// is the one place the reason is kept.
func (s *Server) logAdvisor(r *http.Request, err error) {
	if errors.Is(err, learning.ErrAdvisor) {
		s.log.WarnContext(r.Context(), "the advisor gave no answer", "route", route(r), "err", err)
	}
}

func (s *Server) createProfile(w http.ResponseWriter, r *http.Request) error {
	f, err := fields(r)
	if err != nil {
		return err
	}
	p, err := s.svc.CreateProfile(r.Context(), f.Get("name"), f.Get("headline"))
	if err != nil {
		return s.refuse(w, r, "/", err)
	}
	leave(w, r, note{Title: "Profile created", Details: []string{"Add what you know, then pick a goal."}})
	redirect(w, r, profileURL(p.ID))
	return nil
}

func (s *Server) createExample(w http.ResponseWriter, r *http.Request) error {
	p, err := s.svc.CreateExample(r.Context())
	if err != nil {
		return err
	}
	leave(w, r, note{Title: "Example profile created", Details: []string{
		p.Name + " is an invented developer. Change anything, then pick a goal.",
	}})
	redirect(w, r, profileURL(p.ID))
	return nil
}

func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	if err := s.svc.DeleteProfile(r.Context(), id); err != nil {
		return err
	}
	leave(w, r, note{Title: "Profile deleted", Details: []string{"Its goal, its progress and its history went with it."}})
	redirect(w, r, "/")
	return nil
}

func (s *Server) setSkill(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := profileURL(id)

	skill, err := s.svc.Skill(f.Get("skill"))
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	level, err := levelField(f, "level")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	years, err := yearsField(f, "years")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	out, err := s.svc.SetSkill(r.Context(), id, learning.Known{Skill: skill.ID, Level: level, Years: years})
	return s.finish(w, r, back, out, err)
}

func (s *Server) removeSkill(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	skill, err := s.pathSkill(r)
	if err != nil {
		return err
	}
	out, err := s.svc.RemoveSkill(r.Context(), id, skill)
	return s.finish(w, r, profileURL(id), out, err)
}

func (s *Server) setPresetGoal(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	out, err := s.svc.SetPresetGoal(r.Context(), id, f.Get("preset"))
	return s.finish(w, r, goalURL(id), out, err)
}

func (s *Server) setProjectGoal(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	name, description := f.Get("title"), f.Get("description")

	out, err := s.svc.SetProjectGoal(r.Context(), id, name, description)
	if err != nil {
		n, ok := refusal(err)
		if !ok || ended(r) {
			return err
		}
		// A description takes a while to write. Where another form would
		// send the browser away with a note, this one is shown again as it
		// was typed, with the reason next to it.
		s.logAdvisor(r, err)
		draft := &projectDraft{Title: name, Description: description, Problem: n}
		return s.showGoal(w, r, id, explain(err).Status, draft)
	}
	leave(w, r, notesOf(out)...)
	redirect(w, r, goalURL(id))
	return nil
}

func (s *Server) addToGoal(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := goalURL(id)

	skill, err := s.svc.Skill(f.Get("skill"))
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	level, err := levelField(f, "level")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	out, err := s.svc.AddToGoal(r.Context(), id, planner.Target{Skill: skill.ID, Level: level})
	return s.finish(w, r, back, out, err)
}

// adjustGoal handles the four things that can be done to one skill of a
// goal: leave it out, bring it back, move it to the front, let it go where
// the plan puts it.
func (s *Server) adjustGoal(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	skill, err := s.pathSkill(r)
	if err != nil {
		return err
	}

	var change func(context.Context, uuid.UUID, catalog.SkillID) (learning.Outcome, error)
	switch r.PathValue("action") {
	case "drop":
		change = s.svc.DropFromGoal
	case "restore":
		change = s.svc.RestoreToGoal
	case "pin":
		change = s.svc.Pin
	case "unpin":
		change = s.svc.Unpin
	default:
		return learning.ErrNotFound
	}
	out, err := change(r.Context(), id, skill)
	return s.finish(w, r, goalURL(id), out, err)
}

func (s *Server) setPace(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := pathURL(id)

	perDay, err := timeField(f, "hours", "minutes")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	days, err := weekdaysField(f, "days")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	deadline, err := dayField(f, "deadline")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	out, err := s.svc.SetPace(r.Context(), id, planner.Pace{PerDay: perDay, Days: days}, deadline)
	return s.finish(w, r, back, out, err)
}

func (s *Server) logSession(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := pathURL(id)

	skill, err := s.svc.Skill(f.Get("skill"))
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	spent, err := timeField(f, "hours", "minutes")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	day, err := dayField(f, "day")
	if err != nil {
		return s.refuse(w, r, back, err)
	}
	out, err := s.svc.LogSession(r.Context(), id, learning.Session{Day: day, Skill: skill.ID, Spent: spent, Note: f.Get("note")})
	return s.finish(w, r, back, out, err)
}

func (s *Server) completeStep(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	key, err := s.pathStep(r)
	if err != nil {
		return err
	}
	out, err := s.svc.Complete(r.Context(), id, key)
	return s.finish(w, r, pathURL(id), out, err)
}

// briefStep asks for advice on a step and sends the browser to where the
// advice shows: on the step itself. The advice is the answer, so there is
// no note to go with it.
func (s *Server) briefStep(w http.ResponseWriter, r *http.Request) error {
	id, err := profileID(r)
	if err != nil {
		return err
	}
	key, err := s.pathStep(r)
	if err != nil {
		return err
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	if _, err := s.svc.Brief(r.Context(), id, key, f.Get("fresh") != ""); err != nil {
		return s.refuse(w, r, pathURL(id), err)
	}
	redirect(w, r, pathURL(id)+"#"+stepAnchor(key))
	return nil
}

// What follows reads a request into the types the service works with.

// profileID reads the profile a request is about from its address.
func profileID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.UUID{}, learning.ErrNotFound // an address nobody was given
	}
	return id, nil
}

// pathSkill reads the skill a request is about from its address.
func (s *Server) pathSkill(r *http.Request) (catalog.SkillID, error) {
	n, err := strconv.Atoi(r.PathValue("skill"))
	if err != nil {
		return 0, learning.ErrNotFound
	}
	if _, ok := s.catalog.Skill(catalog.SkillID(n)); !ok {
		return 0, learning.ErrNotFound
	}
	return catalog.SkillID(n), nil
}

// pathStep reads the step a request is about from its address.
func (s *Server) pathStep(r *http.Request) (planner.StepKey, error) {
	skill, err := s.pathSkill(r)
	if err != nil {
		return planner.StepKey{}, err
	}
	level, err := catalog.ParseLevel(r.PathValue("level"))
	if err != nil || level == catalog.None {
		return planner.StepKey{}, learning.ErrNotFound
	}
	return planner.StepKey{Skill: skill, To: level}, nil
}

// fields reads the form a request carries.
func fields(r *http.Request) (url.Values, error) {
	if err := r.ParseForm(); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, errTooLarge
		}
		return nil, errUnreadable
	}
	return r.PostForm, nil
}

// invalid reports a field that cannot be read, in words for the person who
// filled it in.
func invalid(format string, args ...any) error {
	return &learning.InvalidError{Reason: fmt.Sprintf(format, args...)}
}

func levelField(f url.Values, name string) (catalog.Level, error) {
	level, err := catalog.ParseLevel(f.Get(name))
	if err != nil {
		return catalog.None, invalid("Pick a level from beginner to expert.")
	}
	return level, nil
}

// yearsField reads years of experience. An empty field means not given.
func yearsField(f url.Values, name string) (float64, error) {
	text := strings.TrimSpace(f.Get(name))
	if text == "" {
		return 0, nil
	}
	years, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, invalid("Years of experience is a number, such as 2 or 0.5.")
	}
	return years, nil
}

// The most a time field holds. The service has tighter limits of its own;
// these only keep the sum inside what a duration can count.
const (
	maxHours   = 1000
	maxMinutes = 60 * maxHours
)

// timeField reads a length of time typed as hours and minutes. Either may
// be left empty.
func timeField(f url.Values, hours, minutes string) (time.Duration, error) {
	h, okH := wholeField(f, hours, maxHours)
	m, okM := wholeField(f, minutes, maxMinutes)
	if !okH || !okM {
		return 0, invalid("Give the time as hours and minutes, in whole numbers.")
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute, nil
}

// wholeField reads a whole number from zero to limit. An empty field is
// zero.
func wholeField(f url.Values, name string, limit int) (int, bool) {
	text := strings.TrimSpace(f.Get(name))
	if text == "" {
		return 0, true
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 || n > limit {
		return 0, false
	}
	return n, true
}

// dayField reads a date. An empty field means no date.
func dayField(f url.Values, name string) (planner.Day, error) {
	text := strings.TrimSpace(f.Get(name))
	if text == "" {
		return planner.Day(0), nil
	}
	day, err := planner.ParseDay(text)
	if err != nil {
		return planner.Day(0), invalid("Give the day as a date, such as 2026-12-31.")
	}
	return day, nil
}

// weekdaysField reads the days of the week that were ticked.
func weekdaysField(f url.Values, name string) (planner.Weekdays, error) {
	return parseWeekdays(f[name])
}

// parseWeekdays reads days of the week written as mon, tue and so on.
func parseWeekdays(values []string) (planner.Weekdays, error) {
	days := make([]time.Weekday, 0, len(values))
	for _, v := range values {
		day, ok := parseWeekday(v)
		if !ok {
			return 0, invalid("%q is not a day of the week. Write mon, tue, wed, thu, fri, sat or sun.", clip(v, 20))
		}
		days = append(days, day)
	}
	return planner.WeekdaysOf(days...), nil
}

func parseWeekday(text string) (time.Weekday, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	for _, d := range planner.EveryDay.List() {
		if text == dayValue(d) || text == strings.ToLower(d.String()) {
			return d, true
		}
	}
	return 0, false
}
