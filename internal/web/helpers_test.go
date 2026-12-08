package web_test

import (
	"bytes"
	"context"
	"errors"
	"html"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
	"github.com/williangf/skillpath/internal/store"
	"github.com/williangf/skillpath/internal/web"
)

// zone is the time zone the service under test runs in: two hours ahead of
// UTC, so that a page which showed an instant in UTC would be caught.
var zone = time.FixedZone("UTC+2", 2*60*60)

// opening is the instant every test starts at: half past one in the morning
// of Tuesday 8 December 2026 in the service's zone. In UTC it is still
// Monday.
var opening = time.Date(2026, time.December, 8, 1, 30, 0, 0, zone)

// today is the day the service counts as today at the opening instant.
const today = "2026-12-08"

// modelName is what the language model of a test calls itself.
const modelName = "test-model"

// The address of the ready-made goal most tests set, and its title.
const (
	goBackend      = "go-backend-developer"
	goBackendTitle = "Go backend developer"
)

// setup says what a test's service is made of. The zero value is the
// service as it runs without a key: a SQLite file, and the catalog's rules
// answering in place of a model.
type setup struct {
	Model   learning.Advisor // a language model, put in front of the rules
	Advisor learning.Advisor // takes the place of the whole advisor, rules included
	Store   learning.Store   // takes the place of the SQLite file
	Deaf    bool             // the SQLite file does its work whatever the context says
	Demo    bool             // add the controls for a demonstration
}

// site is a service under test: the server, and the parts a test looks at
// behind its back.
type site struct {
	t       *testing.T
	handler http.Handler
	svc     *learning.Service
	skills  *catalog.Catalog
	clock   *web.Clock
	faults  *advisor.Faults // nil without a model
	log     *logBook
}

func newSite(t *testing.T, cfg setup) *site {
	t.Helper()
	skills, err := catalog.Load()
	if err != nil {
		t.Fatalf("loading the catalog: %v", err)
	}

	profiles := cfg.Store
	if profiles == nil {
		db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "profiles.db"))
		if err != nil {
			t.Fatalf("opening the store: %v", err)
		}
		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("closing the store: %v", err)
			}
		})
		profiles = db
		if cfg.Deaf {
			profiles = deaf{db}
		}
	}

	s := &site{t: t, skills: skills, log: &logBook{}}
	s.clock = web.NewClock(func() time.Time { return opening })
	log := slog.New(slog.NewTextHandler(s.log, &slog.HandlerOptions{Level: slog.LevelDebug}))

	name := ""
	answers := cfg.Advisor
	switch {
	case answers != nil:
	case cfg.Model != nil:
		name = modelName
		s.faults = advisor.NewFaults(cfg.Model)
		answers = advisor.NewFallback(s.faults, advisor.NewRules(skills), time.Minute, log)
	default:
		answers = advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(skills), time.Minute, log)
	}
	s.svc = learning.NewService(skills, profiles, answers, s.clock.Now)

	var demo *web.Demo
	if cfg.Demo {
		demo = &web.Demo{Clock: s.clock, Faults: s.faults}
	}
	srv, err := web.New(web.Config{Service: s.svc, Log: log, Model: name, Zone: zone, Demo: demo})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	s.handler = srv
	return s
}

// skill returns the ID of a skill of the catalog.
func (s *site) skill(name string) catalog.SkillID {
	s.t.Helper()
	skill, ok := s.skills.Lookup(name)
	if !ok {
		s.t.Fatalf("the catalog has no skill called %q", name)
	}
	return skill.ID
}

// profile reads a profile straight from the service.
func (s *site) profile(id uuid.UUID) learning.Profile {
	s.t.Helper()
	p, err := s.svc.Profile(s.t.Context(), id)
	if err != nil {
		s.t.Fatalf("reading profile %s: %v", id, err)
	}
	return p
}

// view reads a profile and its plan straight from the service.
func (s *site) view(id uuid.UUID) learning.View {
	s.t.Helper()
	v, err := s.svc.View(s.t.Context(), id)
	if err != nil {
		s.t.Fatalf("reading the plan of profile %s: %v", id, err)
	}
	return v
}

// lastEvent returns the newest entry of a goal's history.
func (s *site) lastEvent(id uuid.UUID) learning.Event {
	s.t.Helper()
	p := s.profile(id)
	if p.Goal == nil || len(p.Goal.Events) == 0 {
		s.t.Fatalf("profile %s has no history yet", id)
	}
	return p.Goal.Events[len(p.Goal.Events)-1]
}

// example stores the example profile, the way the button on the home page
// does, and returns its ID.
func (s *site) example() uuid.UUID {
	s.t.Helper()
	p, err := s.svc.CreateExample(s.t.Context())
	if err != nil {
		s.t.Fatalf("creating the example profile: %v", err)
	}
	return p.ID
}

// withGoal stores the example profile and gives it a ready-made goal.
func (s *site) withGoal() uuid.UUID {
	s.t.Helper()
	id := s.example()
	if _, err := s.svc.SetPresetGoal(s.t.Context(), id, goBackend); err != nil {
		s.t.Fatalf("setting a goal: %v", err)
	}
	return id
}

// everyKind stores the example profile with a plan that has every kind of
// step in it: one moved to the front, one the person added, one another
// skill needs, one that builds on a skill left out, steps made shorter by
// what is known today and by what comes earlier on the path, one that is
// started, one whose planned time is in, later stretches of a skill, and
// steps that end after the deadline.
func (s *site) everyKind() uuid.UUID {
	s.t.Helper()
	id := s.withGoal()
	ctx := s.t.Context()
	do := func(_ learning.Outcome, err error) {
		s.t.Helper()
		if err != nil {
			s.t.Fatalf("setting the plan up: %v", err)
		}
	}
	day := planner.DayOf(opening)

	do(s.svc.AddToGoal(ctx, id, planner.Target{Skill: s.skill("Kubernetes"), Level: catalog.Beginner}))
	do(s.svc.AddToGoal(ctx, id, planner.Target{Skill: s.skill("Spring Boot"), Level: catalog.Beginner})) // brings Java along
	do(s.svc.AddToGoal(ctx, id, planner.Target{Skill: s.skill("Kotlin"), Level: catalog.Beginner}))      // shorter after Java
	do(s.svc.DropFromGoal(ctx, id, s.skill("SQL")))                                                      // PostgreSQL builds on it
	do(s.svc.Pin(ctx, id, s.skill("Docker")))
	do(s.svc.LogSession(ctx, id, learning.Session{Day: day, Skill: s.skill("Golang"), Spent: 150 * time.Minute}))
	do(s.svc.LogSession(ctx, id, learning.Session{Day: day, Skill: s.skill("Docker"), Spent: 15 * time.Hour}))
	do(s.svc.SetPace(ctx, id, planner.DefaultPace, planner.Date(2027, time.March, 31)))
	return id
}

// firstStep returns the step a profile's path starts with.
func (s *site) firstStep(id uuid.UUID) learning.StepView {
	s.t.Helper()
	v := s.view(id)
	if v.Plan == nil || len(v.Plan.Steps) == 0 {
		s.t.Fatalf("profile %s has no step to take", id)
	}
	return v.Plan.Steps[0]
}

// stepAddress is where the forms of a step are sent.
func stepAddress(id uuid.UUID, key planner.StepKey) string {
	return "/p/" + id.String() + "/steps/" + strconv.Itoa(int(key.Skill)) + "/" + key.To.String()
}

// browser is a person at the site. It keeps cookies between requests the way
// a browser does, and nothing else.
type browser struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
}

func (s *site) browser() *browser {
	return &browser{t: s.t, handler: s.handler, cookies: make(map[string]*http.Cookie)}
}

// answer is what came back for one request.
type answer struct {
	t      *testing.T
	Status int
	Header http.Header
	Body   string
	Set    []*http.Cookie // the cookies this answer set or removed
}

// send makes one request, with the cookies the browser holds, and keeps the
// cookies of the answer.
func (b *browser) send(req *http.Request) answer {
	b.t.Helper()
	for _, c := range b.cookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	rec := httptest.NewRecorder()
	b.handler.ServeHTTP(rec, req)
	res := rec.Result()

	set := res.Cookies()
	for _, c := range set {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
			continue
		}
		b.cookies[c.Name] = c
	}
	return answer{t: b.t, Status: res.StatusCode, Header: res.Header, Body: rec.Body.String(), Set: set}
}

// get asks for a page. A browser keeps the part of an address after # to
// itself, and so does this one.
func (b *browser) get(target string) answer {
	b.t.Helper()
	target, _, _ = strings.Cut(target, "#")
	return b.send(httptest.NewRequestWithContext(b.t.Context(), http.MethodGet, target, nil))
}

// post sends a form and returns the answer as it is, without following it.
func (b *browser) post(target string, form url.Values) answer {
	b.t.Helper()
	return b.send(formRequest(b.t.Context(), target, form.Encode()))
}

// submit sends a form and opens the page the site sends the browser to. It
// returns that page and its address, and fails the test when the form was
// not answered with a redirect.
func (b *browser) submit(target string, form url.Values) (page answer, landed string) {
	b.t.Helper()
	res := b.post(target, form)
	if res.Status != http.StatusSeeOther {
		b.t.Fatalf("POST %s: status %d, want %d and an address to go to\n%s",
			target, res.Status, http.StatusSeeOther, excerpt(res.Body))
	}
	landed = res.Header.Get("Location")
	page = b.get(landed)
	if page.Status != http.StatusOK {
		b.t.Fatalf("POST %s led to %s, which answered %d\n%s", target, landed, page.Status, excerpt(page.Body))
	}
	return page, landed
}

func formRequest(ctx context.Context, target, body string) *http.Request {
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// jsonRequest is a request to the API with a body.
func jsonRequest(ctx context.Context, target, body string) *http.Request {
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// shown is a note as a page shows it.
type shown struct {
	Title   string
	Details []string
	Error   bool
}

// The pages mark what a test has to find with attributes that say what a
// thing is: data-note on a note, data-item on a row or a card of a list,
// data-name on the name it goes by, data-panel on a form that opens and
// data-light on the light beside the model's name. How a thing looks is
// left out of the tests: its classes, and the order its attributes are
// written in, can change without one of them noticing.

var (
	openRE   = regexp.MustCompile(`<[a-zA-Z][^>]*>`)
	attrRE   = regexp.MustCompile(`\s([a-zA-Z][-a-zA-Z0-9]*)(?:="([^"]*)")?`)
	itemRE   = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	headerRE = regexp.MustCompile(`(?s)<header\b[^>]*>(.*?)</header>`)
	tagRE    = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRE  = regexp.MustCompile(`\s+`)
)

// element is one element of a page as a search found it: its opening tag,
// and the markup that follows the tag up to the next element the same
// search found, or to the end.
type element struct {
	Tag  string
	Rest string
}

// attr returns the value of an attribute of the element, and whether the
// element has it. An attribute written without a value has an empty one.
func (e element) attr(name string) (string, bool) {
	for _, m := range attrRE.FindAllStringSubmatch(e.Tag, -1) {
		if m[1] == name {
			return html.UnescapeString(m[2]), true
		}
	}
	return "", false
}

// is reports whether the element has an attribute with a value.
func (e element) is(name, value string) bool {
	got, ok := e.attr(name)
	return ok && got == value
}

// says returns the words that follow the opening tag, up to the next tag.
func (e element) says() string {
	words, _, _ := strings.Cut(e.Rest, "<")
	return strings.TrimSpace(html.UnescapeString(words))
}

// elements returns the elements of a piece of markup that have an
// attribute, in the order they are written.
func elements(markup, attr string) []element {
	var (
		out  []element
		from int
	)
	for _, at := range openRE.FindAllStringIndex(markup, -1) {
		e := element{Tag: markup[at[0]:at[1]]}
		if _, ok := e.attr(attr); !ok {
			continue
		}
		if n := len(out); n > 0 {
			out[n-1].Rest = markup[from:at[0]]
		}
		out, from = append(out, e), at[1]
	}
	if n := len(out); n > 0 {
		out[n-1].Rest = markup[from:]
	}
	return out
}

// items returns the rows or the cards of one kind in a piece of markup.
func items(markup, kind string) []element {
	var out []element
	for _, e := range elements(markup, "data-item") {
		if e.is("data-item", kind) {
			out = append(out, e)
		}
	}
	return out
}

// named returns the row of one kind that goes by a name, with what the row
// holds as what follows its tag, and whether the page has such a row.
func named(markup, kind, name string) (element, bool) {
	for _, e := range items(markup, kind) {
		e.Rest, _, _ = strings.Cut(e.Rest, "</li>")
		for _, n := range elements(e.Rest, "data-name") {
			if n.says() == name {
				return e, true
			}
		}
	}
	return element{}, false
}

// drawing is a row of marks that draws where somebody stands on a skill,
// and the words that say the same.
type drawing struct {
	Label string
	Marks []string // "have", "want", or nothing for a level beyond both
}

// drawn returns the drawings in a piece of markup, in order.
func drawn(markup string) []drawing {
	var out []drawing
	for _, e := range elements(markup, "role") {
		if !e.is("role", "img") {
			continue
		}
		d := drawing{}
		d.Label, _ = e.attr("aria-label")
		inside, _, _ := strings.Cut(e.Rest, "</span>")
		for _, tag := range openRE.FindAllString(inside, -1) {
			mark, _ := element{Tag: tag}.attr("class")
			d.Marks = append(d.Marks, mark)
		}
		out = append(out, d)
	}
	return out
}

// hidden reports whether a piece of markup holds a hidden form field with a
// name and a value.
func hidden(markup, name, value string) bool {
	for _, e := range elements(markup, "name") {
		if e.is("type", "hidden") && e.is("name", name) && e.is("value", value) {
			return true
		}
	}
	return false
}

// starts returns the value a form field of a piece of markup starts with,
// and whether the markup holds a field of that name.
func starts(markup, name string) (string, bool) {
	for _, e := range elements(markup, "name") {
		if e.is("name", name) {
			value, _ := e.attr("value")
			return value, true
		}
	}
	return "", false
}

// byID returns the markup inside the element of a page that has an ID, up
// to the closing tag given, and whether the page has such an element.
func byID(markup, id, end string) (string, bool) {
	for _, e := range elements(markup, "id") {
		if e.is("id", id) {
			inside, _, _ := strings.Cut(e.Rest, end)
			return inside, true
		}
	}
	return "", false
}

// offers reports whether a list of choices holds one with a value.
func offers(list []choice, value string) bool {
	return slices.ContainsFunc(list, func(c choice) bool { return c.Value == value })
}

// choice is one of the choices a form offers in a list.
type choice struct {
	Value, Label string
	Chosen       bool
}

// choices returns the choices in a piece of markup, in order.
func choices(markup string) []choice {
	var out []choice
	for _, e := range elements(markup, "value") {
		if !strings.HasPrefix(e.Tag, "<option") {
			continue
		}
		value, _ := e.attr("value")
		_, picked := e.attr("selected")
		out = append(out, choice{Value: value, Label: e.says(), Chosen: picked})
	}
	return out
}

// chosen returns the values of the choices that are marked as made.
func chosen(markup string) []string {
	var out []string
	for _, c := range choices(markup) {
		if c.Chosen {
			out = append(out, c.Value)
		}
	}
	return out
}

// notes returns the notes at the top of a page, in order. It fails the
// test when the page holds a note it cannot read: a page whose notes went
// unread would look like a page without any.
func (a answer) notes() []shown {
	a.t.Helper()
	var out []shown
	for _, e := range elements(a.Body, "data-note") {
		kind, _ := e.attr("data-note")
		body, _, whole := strings.Cut(e.Rest, "data-dismiss")
		titles := elements(body, "data-note-title")
		if !whole || len(titles) != 1 || (kind != "done" && kind != "refused") {
			a.t.Fatalf("the page holds a note that cannot be read: %s", excerpt(e.Tag+e.Rest))
		}
		n := shown{Title: titles[0].says(), Error: kind == "refused"}
		for _, item := range itemRE.FindAllStringSubmatch(body, -1) {
			n.Details = append(n.Details, html.UnescapeString(item[1]))
		}
		out = append(out, n)
	}
	// Every note has a button that puts it away, and nothing else has one.
	if buttons := len(elements(a.Body, "data-dismiss")); buttons != len(out) {
		a.t.Fatalf("the page holds %d notes that can be put away, and %d could be read", buttons, len(out))
	}
	return out
}

// light returns the state of the light beside the model's name.
func (a answer) light() string {
	a.t.Helper()
	lights := elements(a.Body, "data-light")
	if len(lights) != 1 {
		a.t.Fatalf("the page has %d lights for the model, want 1", len(lights))
	}
	state, _ := lights[0].attr("data-light")
	return state
}

// text returns what a page says, without its markup: the words a person
// reads, with single spaces between them.
func (a answer) text() string {
	body := a.Body
	if _, main, ok := strings.Cut(body, `<main id="main">`); ok {
		body, _, _ = strings.Cut(main, "</main>")
	}
	return plain(body)
}

// plain returns the words of a piece of markup, with single spaces between
// them.
func plain(markup string) string {
	return strings.TrimSpace(spaceRE.ReplaceAllString(html.UnescapeString(tagRE.ReplaceAllString(markup, " ")), " "))
}

// header returns what the top of a page says, without its markup.
func (a answer) header() string {
	m := headerRE.FindStringSubmatch(a.Body)
	if m == nil {
		return ""
	}
	return plain(m[1])
}

// has reports whether a page says something, in the words a person reads.
func (a answer) has(words string) bool {
	return strings.Contains(a.text(), words)
}

// excerpt cuts a body down to what is worth printing when a test fails.
func excerpt(body string) string {
	const most = 600
	if len(body) <= most {
		return body
	}
	return body[:most] + "…"
}

// wantNotes fails the test unless a page shows exactly these notes.
func wantNotes(t *testing.T, page answer, want ...shown) {
	t.Helper()
	got := page.notes()
	if len(got) != len(want) {
		t.Fatalf("the page shows %d notes, want %d\n got: %+v\nwant: %+v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i].Title != want[i].Title || got[i].Error != want[i].Error || !slices.Equal(got[i].Details, want[i].Details) {
			t.Errorf("note %d:\n got: %+v\nwant: %+v", i, got[i], want[i])
		}
	}
}

// refused is the note a page shows for a change that was not made.
func refused(reason string) shown { return shown{Title: reason, Error: true} }

// said is the note a page shows for an entry of the history. A note holds
// up to six lines of detail.
func said(e learning.Event) shown {
	details := e.Details
	if len(details) > 6 {
		details = details[:6]
	}
	return shown{Title: e.Summary, Details: details}
}

// logBook collects what the server writes to its log.
type logBook struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logBook) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *logBook) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// lines returns the lines of the log that hold every one of the words.
func (l *logBook) lines(words ...string) []string {
	var out []string
	for line := range strings.Lines(l.String()) {
		all := true
		for _, w := range words {
			all = all && strings.Contains(line, w)
		}
		if all {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// model is a language model for a test: it answers with what the test put
// into it, signed as a model's answer, or fails.
type model struct {
	reading  learning.Interpretation
	briefing learning.Briefing
	err      error
}

var byModel = learning.Provenance{Source: learning.FromModel, Model: modelName}

func (m *model) Interpret(context.Context, learning.Project) (learning.Interpretation, error) {
	if m.err != nil {
		return learning.Interpretation{}, m.err
	}
	reading := m.reading
	reading.By = byModel
	return reading, nil
}

func (m *model) Brief(context.Context, learning.BriefRequest) (learning.Briefing, error) {
	if m.err != nil {
		return learning.Briefing{}, m.err
	}
	briefing := m.briefing
	briefing.By = byModel
	return briefing, nil
}

// deaf is a store that does its work whatever the context says. It stands
// for the moment in which a call had already passed the store when its
// request was told to stop.
type deaf struct{ inner learning.Store }

func (d deaf) Create(ctx context.Context, p learning.Profile) error {
	return d.inner.Create(context.WithoutCancel(ctx), p)
}

func (d deaf) Profile(ctx context.Context, id uuid.UUID) (learning.Profile, error) {
	return d.inner.Profile(context.WithoutCancel(ctx), id)
}

func (d deaf) Profiles(ctx context.Context) ([]learning.Summary, error) {
	return d.inner.Profiles(context.WithoutCancel(ctx))
}

func (d deaf) Update(ctx context.Context, id uuid.UUID, change func(*learning.Profile) error) error {
	return d.inner.Update(context.WithoutCancel(ctx), id, change)
}

func (d deaf) Delete(ctx context.Context, id uuid.UUID) error {
	return d.inner.Delete(context.WithoutCancel(ctx), id)
}

// interrupted is an advisor whose question is cut short. Asked anything, it
// has the request told to stop, by the function it is, and then gives up the
// way an advisor does that was waiting for a model: with what its context
// says.
type interrupted func()

func (stop interrupted) Interpret(ctx context.Context, _ learning.Project) (learning.Interpretation, error) {
	stop()
	return learning.Interpretation{}, ctx.Err()
}

func (stop interrupted) Brief(ctx context.Context, _ learning.BriefRequest) (learning.Briefing, error) {
	stop()
	return learning.Briefing{}, ctx.Err()
}

// errDown is what a model that cannot be reached fails with.
var errDown = errors.New("the model is down")
