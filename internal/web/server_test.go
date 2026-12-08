package web_test

import (
	"context"
	"errors"
	"html"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
	"github.com/williangf/skillpath/internal/web"
)

func TestNewNeedsAService(t *testing.T) {
	t.Parallel()
	if srv, err := web.New(web.Config{}); err == nil || srv != nil {
		t.Errorf("web.New without a service = %v, %v; want an error", srv, err)
	}
}

// A server needs nothing but a service. Left to itself it writes no log,
// names no model and shows instants in the zone of the machine.
func TestNewWithAServiceAndNothingElse(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	srv, err := web.New(web.Config{Service: s.svc})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	b := &browser{t: t, handler: srv, cookies: make(map[string]*http.Cookie)}

	page := b.get("/p/" + id.String() + "/goal")
	if page.Status != http.StatusOK {
		t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
	}
	here := opening.In(time.Local)
	if want := "Role goal, set on " + phrase.Date(planner.DayOf(here)) + ", " + here.Format("15:04") + "."; !page.has(want) {
		t.Errorf("the page does not say %q\n%s", want, page.text())
	}
	if got, want := page.header(), "Skillpath Alex Rivers Profile Goal Path No model: the catalog's rules answer No model"; got != want {
		t.Errorf("the top of the page says:\n got: %s\nwant: %s", got, want)
	}
	if strings.Contains(page.Body, "Demo controls") {
		t.Error("the page holds the controls of a demonstration")
	}
	// A failure it has nowhere to log is still answered.
	if res := b.get("/p/" + id.String() + "/nothing"); res.Status != http.StatusNotFound {
		t.Errorf("a page that is not there: status %d, want %d", res.Status, http.StatusNotFound)
	}

	// Told a zone, it shows the same instant as people there read it: the
	// day before, in the afternoon.
	west, err := web.New(web.Config{Service: s.svc, Zone: time.FixedZone("UTC-9", -9*60*60)})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	b = &browser{t: t, handler: west, cookies: make(map[string]*http.Cookie)}
	if page := b.get("/p/" + id.String() + "/goal"); !page.has("Role goal, set on 7 Dec 2026, 14:30.") {
		t.Errorf("nine hours west of UTC the page does not say the goal was set on 7 Dec 2026, 14:30:\n%s", page.text())
	}
}

// What a browser is told to hold a page to goes out with every answer,
// whatever the answer is.
func TestEveryAnswerCarriesThePolicy(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Demo: true})
	id := s.withGoal()

	const policy = "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; " +
		"form-action 'self'; frame-ancestors 'none'; base-uri 'none'"
	tests := []struct {
		name    string
		request func(*testing.T) *http.Request
		status  int
		cache   string
	}{
		{"a page", get("/p/" + id.String() + "/path"), http.StatusOK, "no-store"},
		{"a page that does not exist", get("/nowhere"), http.StatusNotFound, "no-store"},
		{"a form that is answered with an address", func(t *testing.T) *http.Request {
			return formRequest(t.Context(), "/demo/clock", "days=1")
		}, http.StatusSeeOther, ""},
		{"a form that is shown again", func(t *testing.T) *http.Request {
			return formRequest(t.Context(), "/p/"+id.String()+"/goal/project", "description=")
		}, http.StatusUnprocessableEntity, "no-store"},
		{"a form another site made a browser send", func(t *testing.T) *http.Request {
			req := formRequest(t.Context(), "/profiles", "name=Mallory")
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			return req
		}, http.StatusForbidden, "no-store"},
		{"an answer of the API", get("/api/v1/goals"), http.StatusOK, "no-store"},
		{"an error of the API", get("/api/v1/nothing"), http.StatusNotFound, "no-store"},
		{"a static file", get("/static/app.css"), http.StatusOK, "no-cache"},
		{"the health check", get("/healthz"), http.StatusOK, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := s.browser().send(tt.request(t))
			if res.Status != tt.status {
				t.Fatalf("status %d, want %d", res.Status, tt.status)
			}
			for name, want := range map[string]string{
				"Content-Security-Policy": policy,
				"X-Content-Type-Options":  "nosniff",
				"Referrer-Policy":         "same-origin",
				"Cache-Control":           tt.cache,
			} {
				if got := res.Header.Get(name); got != want {
					t.Errorf("%s: %q, want %q", name, got, want)
				}
			}
		})
	}
}

// The policy allows no inline script and no inline style. A page that held
// one would lose it in a browser, without a word, so no page may.
func TestPagesHoldNothingThePolicyForbids(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{Model: &model{}, Demo: true})
	id := s.withGoal()
	if _, err := s.svc.Brief(t.Context(), id, s.firstStep(id).Key(), false); err != nil {
		t.Fatalf("Brief: %v", err)
	}
	base := "/p/" + id.String()

	for _, target := range []string{"/", base, base + "/goal", base + "/goal?change", base + "/path", "/nowhere"} {
		page := s.browser().get(target)
		body := strings.ToLower(page.Body)
		for _, forbidden := range []string{"<style", " style=", "<script>", " onclick=", " onsubmit=", " onchange=", " onload=", "javascript:"} {
			if at := strings.Index(body, forbidden); at >= 0 {
				t.Errorf("%s holds %q: …%s…", target, forbidden, page.Body[max(0, at-60):min(len(page.Body), at+80)])
			}
		}
		// Whatever a page loads, links to or sends a form to is part of
		// this service: an address on it, or a place on the page itself.
		for _, m := range addressRE.FindAllStringSubmatch(page.Body, -1) {
			to := html.UnescapeString(m[2])
			if !strings.HasPrefix(to, "#") && (!strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//")) {
				t.Errorf("%s holds %s=%q, which leads away from the service", target, m[1], to)
			}
		}
		if n := strings.Count(body, "<script"); n != 1 || !strings.Contains(body, `<script src="/static/app.js?v=`) {
			t.Errorf("%s holds %d scripts, want the one of the service, by its address", target, n)
		}
	}
}

var addressRE = regexp.MustCompile(`\s(src|href|action|formaction|poster|data)="([^"]*)"`)

func TestStaticFiles(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	b := s.browser()

	// The files a page asks for, at the addresses it asks for them.
	home := b.get("/")
	var assets []string
	for _, m := range linkRE.FindAllStringSubmatch(home.Body, -1) {
		if strings.HasPrefix(m[1], "/static/") {
			assets = append(assets, m[1])
		}
	}
	slices.Sort(assets)
	types := map[string]string{".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".svg": "image/svg+xml"}
	if len(assets) != len(types) {
		t.Fatalf("the home page asks for %v, want a style sheet, a script and an icon", assets)
	}
	for _, asset := range assets {
		file, version, _ := strings.Cut(asset, "?v=")
		if len(version) != 12 {
			t.Errorf("%s does not name a version of the files", asset)
		}
		res := b.get(asset)
		if res.Status != http.StatusOK || res.Body == "" {
			t.Errorf("GET %s: status %d and %d bytes, want the file", asset, res.Status, len(res.Body))
		}
		if got, want := res.Header.Get("Content-Type"), types[file[strings.LastIndex(file, "."):]]; got != want {
			t.Errorf("GET %s: Content-Type %q, want %q", asset, got, want)
		}
		// An address with a version never changes what it holds, so a
		// browser may keep it for good. Without one it has to ask.
		if got, want := res.Header.Get("Cache-Control"), "public, max-age=31536000, immutable"; got != want {
			t.Errorf("GET %s: Cache-Control %q, want %q", asset, got, want)
		}
		if got := b.get(file).Header.Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s: Cache-Control %q, want no-cache", file, got)
		}
	}

	for _, target := range []string{"/static/missing.css", "/static/templates/layout.html", "/static/server.go"} {
		if res := b.get(target); res.Status != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want %d", target, res.Status, http.StatusNotFound)
		}
	}
	if res := b.post("/static/app.css", nil); res.Status != http.StatusNotFound {
		t.Errorf("POST /static/app.css: status %d, want %d", res.Status, http.StatusNotFound)
	}
}

// A form of this site is the only thing that may change something here.
func TestAFormFromAnotherSiteIsRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers map[string]string
		allowed bool
	}{
		{"a form of this site", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://example.com"}, true},
		{"an address typed by hand", map[string]string{"Sec-Fetch-Site": "none"}, true},
		{"a program that is not a browser", nil, true},
		{"an older browser, from this site", map[string]string{"Origin": "http://example.com"}, true},
		{"a page of another site", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, false},
		{"a page of a sibling site", map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "http://other.example.com"}, false},
		{"an older browser, from another site", map[string]string{"Origin": "https://evil.example"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{})
			req := formRequest(t.Context(), "/profiles", url.Values{"name": {"Mallory"}}.Encode())
			for name, value := range tt.headers {
				req.Header.Set(name, value)
			}
			res := s.browser().send(req)

			list, err := s.svc.Profiles(t.Context())
			if err != nil {
				t.Fatalf("Profiles: %v", err)
			}
			if tt.allowed {
				if res.Status != http.StatusSeeOther || len(list) != 1 {
					t.Errorf("status %d and %d profiles, want the form carried out", res.Status, len(list))
				}
				return
			}
			if res.Status != http.StatusForbidden || len(list) != 0 {
				t.Errorf("status %d and %d profiles, want the form refused and nothing created", res.Status, len(list))
			}
			if want := "403 Not from here This request came from another site, so it was not carried out. Back to the start"; res.text() != want {
				t.Errorf("the page says:\n got: %q\nwant: %q", res.text(), want)
			}
			if logged := s.log.lines(`route="POST (no route)"`, "status=403"); len(logged) != 1 {
				t.Errorf("the log holds %d lines about the refusal, want 1:\n%s", len(logged), s.log)
			}
		})
	}

	t.Run("reading is not changing", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		if res := s.browser().send(req); res.Status != http.StatusOK {
			t.Errorf("a page opened from another site answers %d, want %d", res.Status, http.StatusOK)
		}
	})
}

// The log names the route of a request and never its address or its form:
// what people type, and which profile is theirs, stay out of it.
func TestTheLogNamesRoutesAndNothingTyped(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	b := s.browser()

	_, landed := b.submit("/profiles", url.Values{"name": {"Zebra Quartz"}, "headline": {"Keeper of xylophones"}})
	id := strings.TrimPrefix(landed, "/p/")
	b.submit(landed+"/goal/project", url.Values{"title": {"Marmalade"}, "description": {"A kumquat tracker in Go, with PostgreSQL."}})
	b.submit(landed+"/skills", url.Values{"skill": {"Wombat herding"}, "level": {"expert"}})
	b.get(landed + "/path")
	b.get("/static/app.css")
	b.get("/healthz")
	b.get("/nowhere/" + id)

	log := s.log.String()
	for _, typed := range []string{"Zebra", "xylophones", "Marmalade", "kumquat", "Wombat", id} {
		if strings.Contains(log, typed) {
			t.Errorf("the log holds %q, which somebody typed or which names their profile:\n%s", typed, log)
		}
	}
	for _, want := range [][]string{
		{"level=INFO", "msg=request", `route="POST /profiles"`, "status=303", "bytes=0", "took="},
		{"level=INFO", `route="POST /p/{id}/goal/project"`, "status=303"},
		{"level=INFO", `route="POST /p/{id}/skills"`, "status=303"},
		{"level=INFO", `route="GET /p/{id}/path"`, "status=200"},
		{"level=INFO", "route=/", "status=404"},
		{"level=DEBUG", `route="GET /static/{file}"`, "status=200"},
		{"level=DEBUG", `route="GET /healthz"`, "status=200"},
	} {
		if len(s.log.lines(want...)) == 0 {
			t.Errorf("the log has no line with %v:\n%s", want, log)
		}
	}
	if got := len(s.log.lines("msg=request")); got != 10 {
		t.Errorf("the log has %d lines for 10 requests:\n%s", got, log)
	}
}

// A service that only the person at the machine can reach has no accounts.
// A page of another site can still make their browser ask, under a name of
// that site's own that points at this machine. The service answers to the
// names it was given and to no other.
func TestAServiceAnswersToItsOwnNames(t *testing.T) {
	t.Parallel()
	s := newSite(t, setup{})
	id := s.withGoal()
	book := &logBook{}
	local, err := web.New(web.Config{
		Service: s.svc,
		Log:     slog.New(slog.NewTextHandler(book, nil)),
		Hosts:   []string{"localhost", "127.0.0.1", "::1"},
	})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	b := &browser{t: t, handler: local, cookies: make(map[string]*http.Cookie)}
	page := "/p/" + id.String()

	for _, host := range []string{"localhost:4700", "127.0.0.1:4700", "[::1]:4700", "localhost", "LocalHost:80", "localhost.:4700", "[::1]"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, page, nil)
		req.Host = host
		if res := b.send(req); res.Status != http.StatusOK {
			t.Errorf("asked as %s: status %d, want %d", host, res.Status, http.StatusOK)
		}
	}

	const sorry = "This service does not answer under that name. Open it at the address it says it serves on."
	for _, host := range []string{"attacker.example:4700", "localhost.attacker.example", "127.0.0.1.attacker.example:4700", "127.0.0.2:4700", "[::2]:4700", ""} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, page, nil)
		req.Host = host
		res := b.send(req)
		if res.Status != http.StatusMisdirectedRequest || !res.has("Not at this address "+sorry) || res.has("Alex Rivers") {
			t.Errorf("asked as %q: status %d, want %d and a page that shows nothing of the profile\n%s",
				host, res.Status, http.StatusMisdirectedRequest, res.text())
		}
	}

	// The cases run side by side, inside a test of their own: it is over
	// when they all are, and only then is the log looked at.
	t.Run("under another name", func(t *testing.T) {
		t.Run("the API says so in JSON", func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/profiles/"+id.String()+"/plan", nil)
			req.Host = "attacker.example"
			res := b.send(req)
			if res.Status != http.StatusMisdirectedRequest {
				t.Fatalf("status %d, want %d", res.Status, http.StatusMisdirectedRequest)
			}
			if got := decode[errorBody](t, res).Error; got.Code != "wrong_host" || got.Message != sorry {
				t.Errorf("the error is %s: %s", got.Code, got.Message)
			}
		})

		t.Run("a form changes nothing", func(t *testing.T) {
			t.Parallel()
			before := len(s.profile(id).Skills)
			req := formRequest(t.Context(), page+"/skills", "skill=Rust&level=expert")
			req.Host = "attacker.example:4700"
			if res := b.send(req); res.Status != http.StatusMisdirectedRequest || len(res.Set) != 0 {
				t.Errorf("status %d with %d cookies, want %d and none", res.Status, len(res.Set), http.StatusMisdirectedRequest)
			}
			if after := len(s.profile(id).Skills); after != before {
				t.Errorf("the profile has %d skills, want the %d it had", after, before)
			}
		})
	})

	// A name nobody typed is the browser's doing or an attacker's, not a
	// failure of the service: the request is in the log, and no error.
	if failures := book.lines("level=ERROR"); len(failures) != 0 {
		t.Errorf("the log reports failures: %q", failures)
	}
}

// broken is a store that fails at everything, or panics.
type broken struct {
	err   error
	panic any
}

func (b broken) fail() error {
	if b.panic != nil {
		panic(b.panic)
	}
	return b.err
}

func (b broken) Create(context.Context, learning.Profile) error { return b.fail() }
func (b broken) Profile(context.Context, uuid.UUID) (learning.Profile, error) {
	return learning.Profile{}, b.fail()
}
func (b broken) Profiles(context.Context) ([]learning.Summary, error) { return nil, b.fail() }
func (b broken) Update(context.Context, uuid.UUID, func(*learning.Profile) error) error {
	return b.fail()
}
func (b broken) Delete(context.Context, uuid.UUID) error { return b.fail() }

// shelf is a store that holds one profile as it is, whatever the catalog
// makes of it, and takes no change.
type shelf struct{ kept learning.Profile }

func (s shelf) Create(context.Context, learning.Profile) error { return errors.ErrUnsupported }
func (s shelf) Profile(_ context.Context, id uuid.UUID) (learning.Profile, error) {
	if id != s.kept.ID {
		return learning.Profile{}, learning.ErrNotFound
	}
	return s.kept, nil
}
func (s shelf) Profiles(context.Context) ([]learning.Summary, error) { return nil, nil }
func (s shelf) Update(context.Context, uuid.UUID, func(*learning.Profile) error) error {
	return errors.ErrUnsupported
}
func (s shelf) Delete(context.Context, uuid.UUID) error { return errors.ErrUnsupported }

func TestAFailureNobodyExpected(t *testing.T) {
	t.Parallel()
	const (
		sorry   = "The service ran into a problem it did not expect. Try again; if it keeps happening, its log says why."
		private = "disk on fire at /var/lib/secret"
	)
	profile := "/p/" + uuid.NewV7().String()

	tests := []struct {
		name    string
		store   broken
		request func(*testing.T) *http.Request
		api     bool
		route   string
		logged  []string
	}{
		{
			name:    "a page",
			store:   broken{err: errors.New(private)},
			request: get("/"),
			route:   `route="GET /{$}"`,
			logged:  []string{"level=ERROR", `msg="request failed"`, "status=500", private},
		},
		{
			name:  "a form",
			store: broken{err: errors.New(private)},
			request: func(t *testing.T) *http.Request {
				return formRequest(t.Context(), profile+"/skills", "skill=Golang&level=beginner")
			},
			route:  `route="POST /p/{id}/skills"`,
			logged: []string{"level=ERROR", `msg="request failed"`, "status=500", private},
		},
		{
			name:    "the API",
			store:   broken{err: errors.New(private)},
			request: get("/api/v1/profiles/" + uuid.NewV7().String() + "/plan"),
			api:     true,
			route:   `route="GET /api/v1/profiles/{id}/plan"`,
			logged:  []string{"level=ERROR", `msg="request failed"`, "status=500", private},
		},
		{
			name:    "a page whose handler panics",
			store:   broken{panic: private},
			request: get(profile + "/path"),
			route:   `route="GET /p/{id}/path"`,
			logged:  []string{"level=ERROR", `msg="a handler panicked"`, "panic=", private, "stack=", "goroutine"},
		},
		{
			name:    "an API call whose handler panics",
			store:   broken{panic: errors.New(private)},
			request: get("/api/v1/profiles/" + uuid.NewV7().String() + "/plan"),
			api:     true,
			route:   `route="GET /api/v1/profiles/{id}/plan"`,
			logged:  []string{"level=ERROR", `msg="a handler panicked"`, "panic=", private, "stack="},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{Store: tt.store})
			res := s.browser().send(tt.request(t))
			if res.Status != http.StatusInternalServerError {
				t.Fatalf("status %d, want %d\n%s", res.Status, http.StatusInternalServerError, excerpt(res.Body))
			}
			if strings.Contains(res.Body, "disk on fire") || strings.Contains(res.Body, "secret") || strings.Contains(res.Body, "goroutine") {
				t.Errorf("the answer says what went wrong inside the service:\n%s", excerpt(res.Body))
			}
			if tt.api {
				got := decode[errorBody](t, res).Error
				if got.Code != "internal" || got.Message != sorry {
					t.Errorf("the error is %s: %s", got.Code, got.Message)
				}
			} else if want := "500 Something went wrong " + sorry + " Back to the start"; res.text() != want {
				t.Errorf("the page says:\n got: %q\nwant: %q", res.text(), want)
			}

			if logged := s.log.lines(append(tt.logged, tt.route)...); len(logged) != 1 {
				t.Errorf("the log holds %d lines with %v and %s, want 1:\n%s", len(logged), tt.logged, tt.route, s.log)
			}
			// One failure is one error in the log, however it came about.
			if failures := s.log.lines("level=ERROR"); len(failures) != 1 {
				t.Errorf("the log reports %d failures, want 1:\n%s", len(failures), s.log)
			}
			if logged := s.log.lines("msg=request", "status=500", tt.route); len(logged) != 1 {
				t.Errorf("the log holds %d lines for the request, want 1:\n%s", len(logged), s.log)
			}
		})
	}

	// A handler that panics with this value asks for the connection to be
	// dropped. That is for the server above to do, not for a page to
	// explain.
	t.Run("a handler that asks for the connection to be dropped", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Store: broken{panic: http.ErrAbortHandler}})
		var got any
		func() {
			defer func() { got = recover() }()
			s.browser().get("/")
		}()
		if got != http.ErrAbortHandler {
			t.Errorf("the panic that came out is %v, want http.ErrAbortHandler passed on", got)
		}
		if logged := s.log.lines("a handler panicked"); len(logged) != 0 {
			t.Errorf("the log reports it as a failure: %q", logged)
		}
	})
}

// A request whose sender has gone is not answered: nobody is there to read
// a page, and nothing is wrong with the service.
func TestARequestWhoseSenderHasGone(t *testing.T) {
	t.Parallel()
	const statusClientGone = 499

	tests := []struct {
		name    string
		asked   bool // the sender leaves while the advisor is asked, not before
		step    bool // the request is about the first step of the path, not the profile
		request func(ctx context.Context, base string) *http.Request
		route   string
	}{
		{
			name: "a page",
			request: func(ctx context.Context, base string) *http.Request {
				return httptest.NewRequestWithContext(ctx, http.MethodGet, base, nil)
			},
			route: `route="GET /p/{id}"`,
		},
		{
			name: "a form",
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/skills", "skill=Golang&level=beginner")
			},
			route: `route="POST /p/{id}/skills"`,
		},
		{
			name: "a form that would have been refused",
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/skills", "skill=Telepathy&level=beginner")
			},
			route: `route="POST /p/{id}/skills"`,
		},
		{
			name: "a project that would have been shown again",
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/goal/project", "description=")
			},
			route: `route="POST /p/{id}/goal/project"`,
		},
		{
			name:  "a project the advisor was still reading",
			asked: true,
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/goal/project", "description=A+REST+API+in+Go.")
			},
			route: `route="POST /p/{id}/goal/project"`,
		},
		{
			name:  "a step the advisor was still explaining",
			asked: true,
			step:  true,
			request: func(ctx context.Context, step string) *http.Request {
				return formRequest(ctx, step+"/brief", "")
			},
			route: `route="POST /p/{id}/steps/{skill}/{level}/brief"`,
		},
		{
			name: "an API call",
			request: func(ctx context.Context, base string) *http.Request {
				return httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/profiles/"+strings.TrimPrefix(base, "/p/")+"/plan", nil)
			},
			route: `route="GET /api/v1/profiles/{id}/plan"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var advisor learning.Advisor
			if tt.asked {
				advisor = interrupted(cancel)
			} else {
				cancel()
			}
			s := newSite(t, setup{Advisor: advisor})
			id := s.withGoal()
			before := s.profile(id)
			base := "/p/" + id.String()
			if tt.step {
				base = stepAddress(id, s.firstStep(id).Key())
			}

			res := s.browser().send(tt.request(ctx, base))
			if res.Status != statusClientGone || res.Body != "" || len(res.Set) != 0 {
				t.Errorf("status %d, %d bytes and %d cookies; want %d and nothing else", res.Status, len(res.Body), len(res.Set), statusClientGone)
			}
			if logged := s.log.lines("msg=request", "status=499", tt.route); len(logged) != 1 {
				t.Errorf("the log holds %d lines for the request, want 1:\n%s", len(logged), s.log)
			}
			if logged := s.log.lines("level=ERROR"); len(logged) != 0 {
				t.Errorf("the log reports a failure, and nothing failed: %q", logged)
			}
			if logged := s.log.lines("the advisor gave no answer"); len(logged) != 0 {
				t.Errorf("the log blames the advisor for a sender who left: %q", logged)
			}
			if after := s.profile(id); len(after.Skills) != len(before.Skills) || after.Goal.Title != before.Goal.Title {
				t.Errorf("the profile changed: %d skills towards %q, want %d towards %q",
					len(after.Skills), after.Goal.Title, len(before.Skills), before.Goal.Title)
			}
		})
	}
}

// A request that is still open when the service has to stop is told to stop
// waiting, the way one whose sender left is. Its sender has not gone
// anywhere, though, and reads why nothing came of it. Nothing was changed,
// and nothing failed.
func TestARequestTheServiceCouldNotWaitFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		asked   bool // the service stops while the advisor is asked, not before
		step    bool // the request is about the first step of the path, not the profile
		request func(ctx context.Context, base string) *http.Request
		route   string
		says    string
	}{
		{
			name: "a page",
			request: func(ctx context.Context, base string) *http.Request {
				return httptest.NewRequestWithContext(ctx, http.MethodGet, base, nil)
			},
			route: `route="GET /p/{id}"`,
			says:  "<h1>The service is stopping</h1>",
		},
		{
			name: "a form",
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/skills", "skill=Golang&level=beginner")
			},
			route: `route="POST /p/{id}/skills"`,
			says:  "<h1>The service is stopping</h1>",
		},
		{
			name:  "a project the advisor was still reading",
			asked: true,
			request: func(ctx context.Context, base string) *http.Request {
				return formRequest(ctx, base+"/goal/project", "description=A+REST+API+in+Go.")
			},
			route: `route="POST /p/{id}/goal/project"`,
			says:  "It was stopped while it worked on this, and nothing was changed.",
		},
		{
			name:  "a step the advisor was still explaining",
			asked: true,
			step:  true,
			request: func(ctx context.Context, step string) *http.Request {
				return formRequest(ctx, step+"/brief", "")
			},
			route: `route="POST /p/{id}/steps/{skill}/{level}/brief"`,
			says:  "<h1>The service is stopping</h1>",
		},
		{
			name: "an API call",
			request: func(ctx context.Context, base string) *http.Request {
				return httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/profiles/"+strings.TrimPrefix(base, "/p/")+"/plan", nil)
			},
			route: `route="GET /api/v1/profiles/{id}/plan"`,
			says:  `{"error":{"code":"stopping","message":"It was stopped while it worked on this, and nothing was changed. Try again in a moment."}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, end := context.WithCancelCause(t.Context())
			defer end(nil)
			var advisor learning.Advisor
			if tt.asked {
				advisor = interrupted(func() { end(web.ErrStopping) })
			} else {
				end(web.ErrStopping)
			}
			s := newSite(t, setup{Advisor: advisor})
			id := s.withGoal()
			before := s.profile(id)
			base := "/p/" + id.String()
			if tt.step {
				base = stepAddress(id, s.firstStep(id).Key())
			}

			res := s.browser().send(tt.request(ctx, base))
			if res.Status != http.StatusServiceUnavailable || !strings.Contains(res.Body, tt.says) {
				t.Errorf("status %d, want %d and a body that says %q:\n%s", res.Status, http.StatusServiceUnavailable, tt.says, res.Body)
			}
			if len(res.Set) != 0 {
				t.Errorf("the answer leaves a note for a next page, and none is coming: %v", res.Set)
			}
			if logged := s.log.lines("the advisor gave no answer"); len(logged) != 0 {
				t.Errorf("the log blames the advisor for a stop: %q", logged)
			}
			if logged := s.log.lines("msg=request", "status=503", tt.route); len(logged) != 1 {
				t.Errorf("the log holds %d lines for the request, want 1:\n%s", len(logged), s.log)
			}
			if logged := s.log.lines("level=ERROR"); len(logged) != 0 {
				t.Errorf("the log reports a failure, and nothing failed: %q", logged)
			}
			if after := s.profile(id); len(after.Skills) != len(before.Skills) || after.Goal.Title != before.Goal.Title {
				t.Errorf("the profile changed: %d skills towards %q, want %d towards %q",
					len(after.Skills), after.Goal.Title, len(before.Skills), before.Goal.Title)
			}
		})
	}

	// A reason the sender can act on is still the reason they are given.
	t.Run("a request that could not be read anyway", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})

		ctx, end := context.WithCancelCause(t.Context())
		end(web.ErrStopping)
		res := s.browser().send(jsonRequest(ctx, "/api/v1/plan", "{"))
		if res.Status != http.StatusBadRequest || !strings.Contains(res.Body, `"code":"unreadable"`) {
			t.Errorf("status %d, want %d and the reason the body could not be read:\n%s", res.Status, http.StatusBadRequest, res.Body)
		}
	})

	// A change that needs a goal leads to the page where one is picked,
	// with a note. During a stop that page is not coming either.
	t.Run("a change that needs a goal first", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Deaf: true})
		id := s.example() // a profile without a goal

		ctx, end := context.WithCancelCause(t.Context())
		end(web.ErrStopping)
		res := s.browser().send(formRequest(ctx, "/p/"+id.String()+"/pace", "hours=1&days=mon"))
		if res.Status != http.StatusNotFound || !res.has("No goal yet") {
			t.Errorf("status %d, want %d and the word that there is no goal yet:\n%s", res.Status, http.StatusNotFound, res.Body)
		}
		if to := res.Header.Get("Location"); to != "" || len(res.Set) != 0 {
			t.Errorf("the answer sends its reader on to %q with %d notes, and no next page is coming", to, len(res.Set))
		}
	})

	// Something else can go wrong in those last moments. The sender is told
	// about the stop all the same, and the log keeps what it was.
	t.Run("a request that failed of something else", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{Store: broken{err: errors.New("the disk is full")}})

		ctx, end := context.WithCancelCause(t.Context())
		end(web.ErrStopping)
		res := s.browser().send(httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil))
		if res.Status != http.StatusServiceUnavailable || !res.has("The service is stopping") {
			t.Errorf("status %d, want %d and the word that the service is stopping:\n%s", res.Status, http.StatusServiceUnavailable, res.Body)
		}
		if logged := s.log.lines("level=ERROR", "the disk is full"); len(logged) != 1 {
			t.Errorf("the log holds %d lines that say what failed, want 1:\n%s", len(logged), s.log)
		}
	})
}
