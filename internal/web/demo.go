package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

// Demo holds the controls for showing the service off. Two things about a
// learning path are hard to show in a few minutes: what happens when a call
// to the model fails, and what happens when study days go by unused. With
// these controls a person can make either happen from the page.
type Demo struct {
	// Faults makes calls to the model fail on request. Nil leaves the
	// control out: a service without a model has no calls to fail.
	Faults *advisor.Faults

	// Clock is the clock the service counts its days by.
	Clock *Clock
}

// Clock is a clock that can be put forward, a day at a time. It never goes
// back: a plan that has seen a day pass cannot be shown that day again.
type Clock struct {
	now func() time.Time

	mu    sync.Mutex
	ahead int // days
}

// maxAhead is how far a clock can be put forward in all.
const maxAhead = 2 * 365

// NewClock returns a clock that follows now until it is put forward. A nil
// now means the system's clock.
func NewClock(now func() time.Time) *Clock {
	if now == nil {
		now = time.Now
	}
	return &Clock{now: now}
}

// Now returns the time on the clock: the real time of day, on a date that
// is as many days ahead as the clock was put forward.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now().AddDate(0, 0, c.ahead)
}

// Advance puts the clock forward by a number of days and reports whether it
// did. It does nothing for a number that is not positive, or once the clock
// is two years ahead.
func (c *Clock) Advance(days int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if days <= 0 || days > maxAhead-c.ahead {
		return false
	}
	c.ahead += days
	return true
}

// faultChoices are the failures the page offers, in the words it uses for
// them. The first is no failure at all.
var faultChoices = []struct {
	reason advisor.Reason
	label  string
}{
	{"", "Answer as usual"},
	{advisor.TimedOut, "Time out"},
	{advisor.RateLimited, "Be rate limited"},
	{advisor.Overloaded, "Be overloaded"},
	{advisor.Rejected, "Reject the request"},
	{advisor.Refused, "Decline to answer"},
	{advisor.Unusable, "Send an answer that cannot be used"},
	{advisor.Unreachable, "Be unreachable"},
}

// demoView is the box of controls at the foot of a page.
type demoView struct {
	Faults []faultOption // empty when there is no model whose calls could fail
	Today  string
}

type faultOption struct {
	Value    string
	Label    string
	Selected bool
}

func (s *Server) demoView() *demoView {
	if s.demo == nil {
		return nil
	}
	v := &demoView{}
	if c := s.demo.Clock; c != nil {
		v.Today = phrase.Date(planner.DayOf(c.Now()))
	}
	if f := s.demo.Faults; f != nil {
		now := f.Simulating()
		for _, choice := range faultChoices {
			v.Faults = append(v.Faults, faultOption{
				Value: string(choice.reason), Label: choice.label, Selected: choice.reason == now,
			})
		}
	}
	return v
}

// modelView says who answers when the advisor is asked something.
func (s *Server) modelView() modelView {
	switch {
	case s.model == "":
		return modelView{State: lightNone, Text: "No model: the catalog's rules answer", Short: "No model"}
	case s.demo != nil && s.demo.Faults != nil && s.demo.Faults.Simulating() != "":
		return modelView{State: lightOff, Text: s.model + ": calls are made to fail", Short: "Model failing"}
	}
	return modelView{State: lightLive, Text: s.model, Short: "Model on"}
}

// demoModel makes the calls to the model fail, or work again.
func (s *Server) demoModel(w http.ResponseWriter, r *http.Request) error {
	if s.demo.Faults == nil {
		return learning.ErrNotFound
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := localPath(f.Get("back"))

	reason := advisor.Reason(f.Get("reason"))
	for _, choice := range faultChoices {
		if choice.reason != reason {
			continue
		}
		s.demo.Faults.Simulate(reason)
		s.log.InfoContext(r.Context(), "demo: model calls", "simulating", string(reason))
		n := note{Title: "Calls to the model go through again"}
		if reason != "" {
			n = note{Title: "From now on, calls to the model fail", Details: []string{
				"Simulated failure: " + strings.ToLower(choice.label) + ".",
				"Describe a project or ask for a step to be explained to see what the service does about it.",
			}}
		}
		leave(w, r, n)
		redirect(w, r, back)
		return nil
	}
	return s.refuse(w, r, back, invalid("That is not a failure this service can simulate."))
}

// demoClock puts the clock forward.
func (s *Server) demoClock(w http.ResponseWriter, r *http.Request) error {
	if s.demo.Clock == nil {
		return learning.ErrNotFound
	}
	f, err := fields(r)
	if err != nil {
		return err
	}
	back := localPath(f.Get("back"))

	days, err := strconv.Atoi(f.Get("days"))
	if err != nil || !s.demo.Clock.Advance(days) {
		return s.refuse(w, r, back, invalid("The clock moves forward by a number of days, up to two years in all."))
	}
	today := planner.DayOf(s.demo.Clock.Now())
	s.log.InfoContext(r.Context(), "demo: clock put forward", "days", days, "today", today.String())
	leave(w, r, note{Title: "The clock moved " + phrase.Count(days, "day") + " ahead", Details: []string{
		"Today is now " + phrase.Date(today) + ".",
		"Study days that went by unused push a plan out: open a path to see by how much.",
	}})
	redirect(w, r, back)
	return nil
}

// localPath returns an address when it names a page of this service, and
// the home page otherwise. It keeps a form field from sending a browser to
// another site.
func localPath(to string) string {
	// The address is judged as it was written. What a browser makes of
	// one is settled before anything in it is decoded: it has to start
	// with one slash, and hold nothing a browser would drop or turn into
	// a slash on the way.
	if !strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//") || strings.ContainsAny(to, "\\\r\n\t") {
		return "/"
	}
	u, err := url.Parse(to)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return "/"
	}
	return u.RequestURI()
}
