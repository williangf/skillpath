package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
)

// A command exports nothing, so its tests are inside the package. They run
// the program the way main does, with a temporary folder for its data.

// noEnv is the environment of a machine where nothing is set.
func noEnv(string) string { return "" }

// env is an environment in which the given names are set.
func env(set map[string]string) func(string) string {
	return func(name string) string { return set[name] }
}

// testKey stands for the key of the model's API. Nothing the program writes
// may repeat it.
const testKey = "key-for-tests"

// fresh is a client that opens a connection for each request and closes it
// when the answer has come. A connection that is left open and unused makes
// the server under test wait for it when it stops.
var fresh = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

// modelAPI stands in for the API of the language model. It reads every
// project the same way, unless it is told to turn requests down, and keeps
// what it was sent.
type modelAPI struct {
	url string

	mu     sync.Mutex
	sent   []modelRequest
	refuse int // when not zero, the status every request is answered with
}

type modelRequest struct {
	credentials string // what the headers that carry a key hold
	model       string
}

// theReading is what the stand-in model says about any project.
const (
	theReading   = `{"title": "Van positions", "skills": [{"skill": "Golang", "level": "advanced", "reason": "` + modelsReason + `"}]}`
	modelsReason = "The service is written in Go."
)

func serveModel(t *testing.T) *modelAPI {
	t.Helper()
	m := &modelAPI{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The body is read to its end before anything else: only then
		// does a server notice that its client has gone.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the request: %v", err)
		}
		var asked struct {
			Model string `json:"model"`
		}
		if err := json.Unmarshal(body, &asked); err != nil {
			t.Errorf("the request to the model is not JSON: %v", err)
		}
		m.mu.Lock()
		m.sent = append(m.sent, modelRequest{
			credentials: r.Header.Get("X-Api-Key") + r.Header.Get("Authorization"),
			model:       asked.Model,
		})
		refuse := m.refuse
		m.mu.Unlock()

		status, answer := http.StatusOK, map[string]any{
			"id": "msg_test", "type": "message", "role": "assistant", "model": asked.Model,
			"content":     []any{map[string]any{"type": "text", "text": theReading}},
			"stop_reason": "end_turn", "stop_sequence": nil,
			"usage": map[string]any{"input_tokens": 120, "output_tokens": 45},
		}
		if refuse != 0 {
			status, answer = refuse, map[string]any{
				"type":  "error",
				"error": map[string]any{"type": "authentication_error", "message": "That key is not one of ours."},
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Request-Id", "req_test_1")
		w.WriteHeader(status)
		if err := json.MarshalWrite(w, answer); err != nil {
			t.Errorf("answering for the model: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	m.url = srv.URL
	return m
}

// requests returns what the model was sent so far.
func (m *modelAPI) requests() []modelRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.sent)
}

// turnDown makes the model's API answer every request with status from now
// on; zero lets it answer as a model again.
func (m *modelAPI) turnDown(status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refuse = status
}

// describe starts a profile, describes a project in it and returns the page
// that shows what was made of the description.
func describe(t *testing.T, h http.Handler) string {
	t.Helper()
	created := ask(t, h, http.MethodPost, "/profiles/example", "")
	if created.Code != http.StatusSeeOther {
		t.Fatalf("POST /profiles/example: status %d, want %d", created.Code, http.StatusSeeOther)
	}
	profile := created.Header().Get("Location")
	if res := ask(t, h, http.MethodPost, profile+"/goal/project", "description=A+REST+API+in+Go+with+PostgreSQL."); res.Code != http.StatusSeeOther {
		t.Fatalf("describing a project: status %d, want %d", res.Code, http.StatusSeeOther)
	}
	page := ask(t, h, http.MethodGet, profile+"/goal", "")
	if page.Code != http.StatusOK {
		t.Fatalf("the goal page: status %d, want %d", page.Code, http.StatusOK)
	}
	return page.Body.String()
}

func TestParseFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want config
	}{
		{"nothing said", nil, config{addr: "127.0.0.1:4700", db: "data/skillpath.db"}},
		{"a demonstration gets a file of its own", []string{"-demo"}, config{addr: "127.0.0.1:4700", db: "data/demo.db", demo: true}},
		{"unless it is told which", []string{"-demo", "-db", "elsewhere.db"}, config{addr: "127.0.0.1:4700", db: "elsewhere.db", demo: true}},
		{"everything said", []string{"-addr", ":9000", "-db", "/var/lib/paths/profiles.db"}, config{addr: ":9000", db: "/var/lib/paths/profiles.db"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			got, err := parseFlags(tt.args, &stderr)
			if err != nil {
				t.Fatalf("parseFlags(%q): %v", tt.args, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseFlags(%q)\n got: %+v\nwant: %+v", tt.args, got, tt.want)
			}
			if stderr.Len() > 0 {
				t.Errorf("parseFlags(%q) wrote %q, want nothing", tt.args, stderr.String())
			}
		})
	}

	refused := []struct {
		name  string
		args  []string
		want  string // in the error
		usage bool   // the flags are listed for the person who got them wrong
	}{
		{"something that is not a flag", []string{"serve"}, `unexpected argument "serve"`, true},
		{"something after the flags", []string{"-demo", "now"}, `unexpected argument "now"`, true},
		{"a flag the program does not have", []string{"-port", "9000"}, "flag provided but not defined: -port", true},
		{"a flag without its value", []string{"-addr"}, "flag needs an argument: -addr", true},
		{"a switch given something that is not yes or no", []string{"-demo=perhaps"}, `invalid boolean value "perhaps"`, true},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			got, err := parseFlags(tt.args, &stderr)
			if !errors.Is(err, errUsage) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parseFlags(%q): %v, want a command line that cannot be read, because %q", tt.args, err, tt.want)
			}
			if !reflect.DeepEqual(got, config{}) {
				t.Errorf("parseFlags(%q) = %+v with an error, want nothing", tt.args, got)
			}
			// The person is told once what was wrong, and which flags
			// there are.
			if told := strings.Count(stderr.String(), tt.want); told != 1 {
				t.Errorf("parseFlags(%q) says what is wrong %d times, want once:\n%s", tt.args, told, stderr.String())
			}
			if listed := strings.Contains(stderr.String(), "-addr string"); listed != tt.usage {
				t.Errorf("parseFlags(%q) lists the flags: %t, want %t\n%s", tt.args, listed, tt.usage, stderr.String())
			}
		})
	}

	t.Run("asked what it takes, it lists its flags", func(t *testing.T) {
		t.Parallel()
		var stderr bytes.Buffer
		if _, err := parseFlags([]string{"-h"}, &stderr); !errors.Is(err, flag.ErrHelp) {
			t.Fatalf("parseFlags(-h): %v, want %v", err, flag.ErrHelp)
		}
		for _, name := range []string{"-addr string", "-db string", "-demo"} {
			if !strings.Contains(stderr.String(), name) {
				t.Errorf("the help does not list %s:\n%s", name, stderr.String())
			}
		}
	})
}

func TestNames(t *testing.T) {
	t.Parallel()
	here := func(ip net.IP) net.Addr { return &net.TCPAddr{IP: ip, Port: 4700} }
	local := func(asked string) []string { return []string{"localhost", "127.0.0.1", "::1", asked} }

	tests := []struct {
		name      string
		asked     string
		listening net.Addr
		want      []string // nil: the service answers to every name
	}{
		{"the address it listens on when nothing is said", "127.0.0.1:4700", here(net.IPv4(127, 0, 0, 1)), local("127.0.0.1")},
		{"this machine by name", "localhost:8080", here(net.IPv4(127, 0, 0, 1)), local("localhost")},
		{"this machine by name, in capitals", "LOCALHOST:8080", here(net.IPv4(127, 0, 0, 1)), local("LOCALHOST")},
		{"this machine by its full name", "localhost.:8080", here(net.IPv4(127, 0, 0, 1)), local("localhost.")},
		{"this machine by a name of its own", "paths.internal:8080", here(net.IPv4(127, 0, 0, 1)), local("paths.internal")},
		{"this machine over IPv6", "[::1]:4700", here(net.IPv6loopback), local("::1")},
		{"another address of this machine alone", "127.0.0.2:4700", here(net.IPv4(127, 0, 0, 2)), local("127.0.0.2")},
		{"every interface", ":9000", here(net.IPv6unspecified), nil},
		{"every interface, written out", "0.0.0.0:9000", here(net.IPv4zero), nil},
		{"an address other machines reach", "192.168.1.20:4700", here(net.IPv4(192, 168, 1, 20)), nil},
		{"a name other machines reach", "paths.example:80", here(net.IPv4(203, 0, 113, 7)), nil},
		{"a name that only looks like this machine", "localhost:80", here(net.IPv4(203, 0, 113, 7)), nil},
		{"a listener that is no TCP listener", "127.0.0.1:4700", &net.UnixAddr{Name: "socket", Net: "unix"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := names(tt.asked, tt.listening); !slices.Equal(got, tt.want) {
				t.Errorf("names(%q, %v) = %q, want %q", tt.asked, tt.listening, got, tt.want)
			}
		})
	}
}

// How the program ends is said once: by the flag set for a command line it
// could not read, and by main for everything else.
func TestReport(t *testing.T) {
	t.Parallel()
	_, unread := parseFlags([]string{"-port", "9000"}, io.Discard)

	tests := []struct {
		name   string
		err    error
		status int
		says   string
	}{
		{"it was told to stop", nil, 0, ""},
		{"it was asked for help", flag.ErrHelp, 0, ""},
		{"a command line it could not read", unread, 2, ""},
		{"anything else", errors.New("listening on 127.0.0.1:4700: address already in use"), 1,
			"skillpath: listening on 127.0.0.1:4700: address already in use\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			if got := report(tt.err, &stderr); got != tt.status || stderr.String() != tt.says {
				t.Errorf("report(%v) = %d and wrote %q, want %d and %q", tt.err, got, stderr.String(), tt.status, tt.says)
			}
		})
	}
}

// ask sends one request to the service that was put together, without a
// socket in between.
func ask(t *testing.T, h http.Handler, method, target, form string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(form))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBuild(t *testing.T) {
	t.Parallel()
	quiet := slog.New(slog.DiscardHandler)

	t.Run("it makes the folder of the database and serves from it", func(t *testing.T) {
		t.Parallel()
		db := filepath.Join(t.TempDir(), "kept", "here", "profiles.db")
		app, err := build(t.Context(), config{db: db}, noEnv, quiet)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		t.Cleanup(app.close)

		if _, err := os.Stat(db); err != nil {
			t.Errorf("the database is not where it was asked for: %v", err)
		}
		if app.model != "none" {
			t.Errorf("the model in use is %q, want none: no key was given", app.model)
		}
		if res := ask(t, app.handler, http.MethodGet, "/healthz", ""); res.Code != http.StatusOK || res.Body.String() != "ok\n" {
			t.Errorf("GET /healthz: %d %q, want 200 and ok", res.Code, res.Body.String())
		}

		// What is stored through the pages is there for the API to read.
		created := ask(t, app.handler, http.MethodPost, "/profiles/example", "")
		if created.Code != http.StatusSeeOther {
			t.Fatalf("POST /profiles/example: status %d, want %d", created.Code, http.StatusSeeOther)
		}
		profile := created.Header().Get("Location")
		if res := ask(t, app.handler, http.MethodPost, profile+"/goal/preset", "preset=go-backend-developer"); res.Code != http.StatusSeeOther {
			t.Fatalf("setting a goal: status %d, want %d", res.Code, http.StatusSeeOther)
		}
		plan := ask(t, app.handler, http.MethodGet, "/api/v1/profiles/"+strings.TrimPrefix(profile, "/p/")+"/plan", "")
		if plan.Code != http.StatusOK || !strings.Contains(plan.Body.String(), `"goal":"Go backend developer"`) {
			t.Errorf("the plan of the profile: status %d\n%s", plan.Code, plan.Body.String())
		}

		// Without a model the rules read a project, and the page says so.
		project := ask(t, app.handler, http.MethodPost, profile+"/goal/project", "description=A+REST+API+in+Go+with+PostgreSQL.")
		if project.Code != http.StatusSeeOther {
			t.Fatalf("describing a project: status %d, want %d", project.Code, http.StatusSeeOther)
		}
		if page := ask(t, app.handler, http.MethodGet, profile+"/goal", "").Body.String(); !strings.Contains(page, "Catalog rules") {
			t.Error("the goal page does not say that the catalog's rules read the project")
		}

		// The controls of a demonstration are not part of the service.
		if res := ask(t, app.handler, http.MethodPost, "/demo/clock", "days=1"); res.Code != http.StatusNotFound {
			t.Errorf("POST /demo/clock: status %d, want %d", res.Code, http.StatusNotFound)
		}
		if page := ask(t, app.handler, http.MethodGet, "/", "").Body.String(); strings.Contains(page, "Demo controls") {
			t.Error("the home page shows the controls of a demonstration")
		}
	})

	t.Run("a demonstration has a clock to move, and no model to fail without a model", func(t *testing.T) {
		t.Parallel()
		app, err := build(t.Context(), config{db: filepath.Join(t.TempDir(), "demo.db"), demo: true}, noEnv, quiet)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		t.Cleanup(app.close)

		page := ask(t, app.handler, http.MethodGet, "/", "").Body.String()
		if !strings.Contains(page, "Demo controls") || !strings.Contains(page, `action="/demo/clock"`) {
			t.Error("the home page does not show the clock of a demonstration")
		}
		if strings.Contains(page, `action="/demo/model"`) {
			t.Error("the home page offers to fail the calls of a model that is not there")
		}
		if res := ask(t, app.handler, http.MethodPost, "/demo/clock", "days=1&back=/"); res.Code != http.StatusSeeOther {
			t.Errorf("POST /demo/clock: status %d, want %d", res.Code, http.StatusSeeOther)
		}
		if res := ask(t, app.handler, http.MethodPost, "/demo/model", "reason=timeout"); res.Code != http.StatusNotFound {
			t.Errorf("POST /demo/model: status %d, want %d", res.Code, http.StatusNotFound)
		}
	})

	t.Run("what was stored is there the next time", func(t *testing.T) {
		t.Parallel()
		cfg := config{db: filepath.Join(t.TempDir(), "profiles.db")}
		first, err := build(t.Context(), cfg, noEnv, quiet)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		created := ask(t, first.handler, http.MethodPost, "/profiles/example", "")
		first.close()

		second, err := build(t.Context(), cfg, noEnv, quiet)
		if err != nil {
			t.Fatalf("build, the second time: %v", err)
		}
		t.Cleanup(second.close)
		if res := ask(t, second.handler, http.MethodGet, created.Header().Get("Location"), ""); res.Code != http.StatusOK {
			t.Errorf("the profile stored before the service stopped: status %d, want %d", res.Code, http.StatusOK)
		}
	})

	// A demonstration moves its clock, and what it stores is dated by that
	// clock. Started again, it goes on from the day it had reached: a
	// clock back on the real day would find the goal dated a month from
	// now, and take no study time for it.
	t.Run("a demonstration goes on from the day it had reached", func(t *testing.T) {
		t.Parallel()
		cfg := config{db: filepath.Join(t.TempDir(), "demo.db"), demo: true}
		first, err := build(t.Context(), cfg, noEnv, quiet)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		profile := ask(t, first.handler, http.MethodPost, "/profiles/example", "").Header().Get("Location")
		for _, form := range [][2]string{
			{"/demo/clock", "days=30&back=/"},
			{profile + "/goal/preset", "preset=go-backend-developer"},
		} {
			if res := ask(t, first.handler, http.MethodPost, form[0], form[1]); res.Code != http.StatusSeeOther {
				t.Fatalf("POST %s: status %d, want %d", form[0], res.Code, http.StatusSeeOther)
			}
		}
		first.close()

		var log bytes.Buffer
		second, err := build(t.Context(), cfg, noEnv, slog.New(slog.NewTextHandler(&log, nil)))
		if err != nil {
			t.Fatalf("build, the second time: %v", err)
		}
		t.Cleanup(second.close)
		if !strings.Contains(log.String(), `msg="the demonstration goes on from the day it had reached"`) {
			t.Errorf("the program does not say that the clock was put forward:\n%s", log.String())
		}

		type plan struct {
			Path []struct {
				SkillID      int `json:"skill_id"`
				SpentMinutes int `json:"spent_minutes"`
			} `json:"path"`
		}
		read := func() plan {
			t.Helper()
			res := ask(t, second.handler, http.MethodGet, "/api/v1/profiles/"+strings.TrimPrefix(profile, "/p/")+"/plan", "")
			var p plan
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || len(p.Path) == 0 {
				t.Fatalf("the plan of the profile: status %d, %v\n%s", res.Code, err, res.Body.String())
			}
			return p
		}
		step := read().Path[0]
		session := "skill=" + strconv.Itoa(step.SkillID) + "&hours=1"
		if res := ask(t, second.handler, http.MethodPost, profile+"/sessions", session); res.Code != http.StatusSeeOther {
			t.Fatalf("logging a session: status %d, want %d", res.Code, http.StatusSeeOther)
		}
		if got := read().Path[0].SpentMinutes; got != 60 {
			t.Errorf("an hour of study was logged and the step shows %d minutes: the goal was dated after the clock", got)
		}
	})

	t.Run("a place that cannot hold a database is an error", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		file := filepath.Join(dir, "a-file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		for name, db := range map[string]string{
			"a folder that would have to be inside a file": filepath.Join(file, "profiles.db"),
			"a folder in place of the file":                dir,
		} {
			app, err := build(t.Context(), config{db: db}, noEnv, quiet)
			if err == nil {
				app.close()
				t.Errorf("%s: build made a service", name)
			}
		}
	})
}

func TestBuildWithAModel(t *testing.T) {
	t.Parallel()
	quiet := slog.New(slog.DiscardHandler)

	// started puts the service together in an environment and fails the
	// test when that does not work.
	started := func(t *testing.T, cfg config, set map[string]string, log *slog.Logger) *app {
		t.Helper()
		if cfg.db == "" {
			cfg.db = filepath.Join(t.TempDir(), "profiles.db")
		}
		app, err := build(t.Context(), cfg, env(set), log)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		t.Cleanup(app.close)
		return app
	}
	// byTheModel checks that a goal page shows the model's reading of a
	// project, and that one request with the key and the model went out.
	byTheModel := func(t *testing.T, page string, api *modelAPI, model string) {
		t.Helper()
		if !strings.Contains(page, modelsReason) || strings.Contains(page, "Catalog rules") {
			t.Error("the goal page does not show what the model made of the project")
		}
		sent := api.requests()
		if len(sent) != 1 {
			t.Fatalf("the model was asked %d times, want once", len(sent))
		}
		if sent[0].model != model {
			t.Errorf("the model asked is %q, want %q", sent[0].model, model)
		}
		if !strings.HasSuffix(sent[0].credentials, testKey) {
			t.Error("the request to the model does not carry the key, whole and with nothing after it")
		}
	}

	t.Run("with a key, the model that was named reads a project", func(t *testing.T) {
		t.Parallel()
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: testKey, envModel: "claude-test-1", envBaseURL: api.url}, quiet)

		if app.model != "claude-test-1" {
			t.Errorf("the model in use is %q, want claude-test-1", app.model)
		}
		byTheModel(t, describe(t, app.handler), api, "claude-test-1")

		// It is a model to ask, not a demonstration: nothing offers to
		// make its calls fail.
		if res := ask(t, app.handler, http.MethodPost, "/demo/model", "reason=timeout"); res.Code != http.StatusNotFound {
			t.Errorf("POST /demo/model: status %d, want %d", res.Code, http.StatusNotFound)
		}
	})

	t.Run("with no model named, the default one is asked", func(t *testing.T) {
		t.Parallel()
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: testKey, envBaseURL: api.url}, quiet)

		if app.model != advisor.DefaultModel {
			t.Errorf("the model in use is %q, want the default, %q", app.model, advisor.DefaultModel)
		}
		byTheModel(t, describe(t, app.handler), api, advisor.DefaultModel)
	})

	t.Run("the key can be in a file, the way it is usually saved", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "key")
		if err := os.WriteFile(file, []byte(testKey+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKeyFile: file, envModel: "claude-test-1", envBaseURL: api.url}, quiet)

		byTheModel(t, describe(t, app.handler), api, "claude-test-1")
	})

	t.Run("a key in the environment comes before the one in a file", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "key")
		if err := os.WriteFile(file, []byte("another-key\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: "  " + testKey + "\n", envKeyFile: file, envModel: "claude-test-1", envBaseURL: api.url}, quiet)

		byTheModel(t, describe(t, app.handler), api, "claude-test-1")
	})

	t.Run("white space around a setting is not part of it", func(t *testing.T) {
		t.Parallel()
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: testKey, envModel: " claude-test-1\n", envBaseURL: " " + api.url + "\n"}, quiet)

		if app.model != "claude-test-1" {
			t.Errorf("the model in use is %q, want claude-test-1", app.model)
		}
		byTheModel(t, describe(t, app.handler), api, "claude-test-1")
	})

	t.Run("white space is no key", func(t *testing.T) {
		t.Parallel()
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: " \n", envBaseURL: api.url}, quiet)

		if app.model != "none" {
			t.Errorf("the model in use is %q, want none", app.model)
		}
		if page := describe(t, app.handler); !strings.Contains(page, "Catalog rules") {
			t.Error("the goal page does not say that the catalog's rules read the project")
		}
		if sent := api.requests(); len(sent) != 0 {
			t.Errorf("the model was asked %d times without a key, want never", len(sent))
		}
	})

	t.Run("a key file that cannot be used is an error, and nothing is started", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		blank := filepath.Join(dir, "blank")
		if err := os.WriteFile(blank, []byte(" \n"), 0o600); err != nil {
			t.Fatal(err)
		}
		missing := filepath.Join(dir, "missing")

		// The third is a key put where a path belongs: the error names the
		// variable, and never what the variable holds.
		for name, file := range map[string]string{"a file that is not there": missing, "a file with nothing in it": blank, "a key in place of a path": testKey} {
			db := filepath.Join(t.TempDir(), "profiles.db")
			app, err := build(t.Context(), config{db: db}, env(map[string]string{envKeyFile: file}), quiet)
			if err == nil {
				app.close()
				t.Errorf("%s: build made a service", name)
				continue
			}
			if !strings.Contains(err.Error(), "reading the key of the model") || !strings.Contains(err.Error(), envKeyFile) {
				t.Errorf("%s: the error does not say which setting names a file without a key: %v", name, err)
			}
			if strings.Contains(err.Error(), file) {
				t.Errorf("%s: the error repeats what %s holds: %v", name, envKeyFile, err)
			}
			if _, err := os.Stat(db); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s: a database was made before the key was found missing (%v)", name, err)
			}
		}
		if _, err := build(t.Context(), config{db: filepath.Join(t.TempDir(), "profiles.db")}, env(map[string]string{envKeyFile: missing}), quiet); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a file that is not there: %v, want an error that says so", err)
		}
	})

	t.Run("a key or an address that cannot be one is an error, and nothing is started", func(t *testing.T) {
		t.Parallel()
		twoLines := filepath.Join(t.TempDir(), "key")
		if err := os.WriteFile(twoLines, []byte(testKey+"\n"+testKey+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		tests := map[string]struct {
			set  map[string]string
			says string
		}{
			"a key file with two lines":   {map[string]string{envKeyFile: twoLines}, "the API key"},
			"a key with words around it":  {map[string]string{envKey: "the key is " + testKey}, "the API key"},
			"an address with no scheme":   {map[string]string{envKey: testKey, envBaseURL: "localhost:4700"}, "the address of the API"},
			"an address that is not http": {map[string]string{envKey: testKey, envBaseURL: "ftp://models.example.com"}, "the address of the API"},
		}
		for name, tt := range tests {
			db := filepath.Join(t.TempDir(), "profiles.db")
			app, err := build(t.Context(), config{db: db}, env(tt.set), quiet)
			if err == nil {
				app.close()
				t.Errorf("%s: build made a service", name)
				continue
			}
			if !strings.Contains(err.Error(), tt.says) {
				t.Errorf("%s: the error does not say that %s is wrong: %v", name, tt.says, err)
			}
			if strings.Contains(err.Error(), testKey) {
				t.Errorf("%s: the error repeats the key: %v", name, err)
			}
			if _, err := os.Stat(db); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s: a database was made before the setting was found wrong (%v)", name, err)
			}
		}
	})

	t.Run("a demonstration can make the model's calls fail, and then none goes out", func(t *testing.T) {
		t.Parallel()
		api := serveModel(t)
		app := started(t, config{demo: true}, map[string]string{envKey: testKey, envModel: "claude-test-1", envBaseURL: api.url}, quiet)

		if page := ask(t, app.handler, http.MethodGet, "/", "").Body.String(); !strings.Contains(page, `action="/demo/model"`) {
			t.Error("the home page does not offer to make the model's calls fail")
		}
		if res := ask(t, app.handler, http.MethodPost, "/demo/model", "reason=timeout&back=/"); res.Code != http.StatusSeeOther {
			t.Fatalf("POST /demo/model: status %d, want %d", res.Code, http.StatusSeeOther)
		}
		page := describe(t, app.handler)
		if !strings.Contains(page, "Catalog rules") || !strings.Contains(page, "did not answer within") {
			t.Error("the goal page does not say that the model timed out and the catalog's rules read the project")
		}
		if sent := api.requests(); len(sent) != 0 {
			t.Errorf("a failure that is only shown sent %d requests to the model, want none", len(sent))
		}

		if res := ask(t, app.handler, http.MethodPost, "/demo/model", "reason=&back=/"); res.Code != http.StatusSeeOther {
			t.Fatalf("POST /demo/model, to answer as usual: status %d, want %d", res.Code, http.StatusSeeOther)
		}
		byTheModel(t, describe(t, app.handler), api, "claude-test-1")
	})

	t.Run("what it writes says what an answer cost and why one failed, and never the key", func(t *testing.T) {
		t.Parallel()
		written := newJournal()
		api := serveModel(t)
		app := started(t, config{}, map[string]string{envKey: testKey, envModel: "claude-test-1", envBaseURL: api.url},
			slog.New(slog.NewTextHandler(written, &slog.HandlerOptions{Level: slog.LevelDebug})))

		describe(t, app.handler)
		api.turnDown(http.StatusUnauthorized)
		if page := describe(t, app.handler); !strings.Contains(page, "turned the request down") {
			t.Error("the goal page does not say that the model's service turned the request down")
		}

		log := written.String()
		for _, words := range []string{
			`msg="the model answered" call=interpret model=claude-test-1 input_tokens=120 output_tokens=45`,
			`call=interpret reason=rejected`,
			`401 authentication_error (request req_test_1)`,
		} {
			if !strings.Contains(log, words) {
				t.Errorf("the log lacks %q:\n%s", words, log)
			}
		}
		for _, private := range []string{testKey, "A REST API in Go", modelsReason, "That key is not one of ours"} {
			if strings.Contains(log, private) {
				t.Errorf("the log repeats %q:\n%s", private, log)
			}
		}
	})
}

// journal is what the program writes while a test runs it. A test can wait
// for a line of it instead of for time to pass.
type journal struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	wrote chan struct{}
}

func newJournal() *journal { return &journal{wrote: make(chan struct{}, 1)} }

func (j *journal) Write(p []byte) (int, error) {
	j.mu.Lock()
	n, err := j.buf.Write(p)
	j.mu.Unlock()
	select {
	case j.wrote <- struct{}{}:
	default: // somebody was already told to look
	}
	return n, err
}

func (j *journal) String() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.buf.String()
}

// line returns the first line that holds words, as soon as it is written.
// It gives up when the program ends first: stopped carries how it ended.
func (j *journal) line(t *testing.T, words string, stopped <-chan error) string {
	t.Helper()
	for {
		for line := range strings.Lines(j.String()) {
			if strings.Contains(line, words) {
				return line
			}
		}
		select {
		case <-j.wrote:
		case err := <-stopped:
			t.Fatalf("the program ended (%v) before it wrote %q:\n%s", err, words, j)
		case <-t.Context().Done():
			t.Fatalf("the test ended before the program wrote %q:\n%s", words, j)
		}
	}
}

// answer is what a request sent to a server under test came back with.
type answer struct {
	status int
	body   string
	err    error
}

// serving runs serve with a handler and sends it one request. It returns
// how to tell the server to stop, what the server writes, how it ended and
// what the request came back with.
func serving(t *testing.T, handler http.HandlerFunc, grace, unwind time.Duration) (context.CancelFunc, *journal, <-chan error, <-chan answer) {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	log := newJournal()
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, ln, handler, slog.New(slog.NewTextHandler(log, nil)), grace, unwind) }()

	answered := make(chan answer, 1)
	go func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String()+"/", nil)
		if err != nil {
			answered <- answer{err: err}
			return
		}
		res, err := fresh.Do(req)
		if err != nil {
			answered <- answer{err: err}
			return
		}
		body, err := io.ReadAll(res.Body)
		if cerr := res.Body.Close(); err == nil {
			err = cerr
		}
		answered <- answer{status: res.StatusCode, body: string(body), err: err}
	}()
	return stop, log, stopped, answered
}

// reached waits until the request sent to a server is in its handler.
func reached(t *testing.T, begun <-chan struct{}, answered <-chan answer) {
	t.Helper()
	select {
	case <-begun:
	case got := <-answered:
		t.Fatalf("the request came back before it reached the handler: %+v", got)
	}
}

// TestServe tells a server to stop while a request is under way. Each
// handler stands for a page that asks the model something: it waits, for
// the test or for its own context.
func TestServe(t *testing.T) {
	t.Parallel()

	t.Run("a request under way is answered before the server stops", func(t *testing.T) {
		t.Parallel()
		begun, finish := make(chan struct{}), make(chan struct{})
		stop, log, stopped, answered := serving(t, func(w http.ResponseWriter, r *http.Request) {
			close(begun)
			<-finish
			if err := r.Context().Err(); err != nil {
				t.Errorf("the request was told to stop waiting (%v) while it had time left", err)
			}
			_, _ = io.WriteString(w, "done")
		}, time.Minute, time.Minute)

		reached(t, begun, answered)
		stop()
		log.line(t, `msg="stopping: requests under way`, stopped)
		close(finish)

		if got := <-answered; got.err != nil || got.status != http.StatusOK || got.body != "done" {
			t.Errorf("the request came back with %+v, want 200 and done", got)
		}
		if err := <-stopped; err != nil {
			t.Errorf("serve, told to stop: %v, want no error", err)
		}
		if strings.Contains(log.String(), "told to stop waiting") {
			t.Errorf("the server says it cut a request short that finished in time:\n%s", log)
		}
	})

	// The time requests get to finish is shorter than the time a model
	// gets to answer. A request that is still waiting when it is over has
	// its context ended, and the server stops once the request has returned:
	// nothing is closed under it.
	t.Run("a request that is still waiting is told to stop, and then the server stops", func(t *testing.T) {
		t.Parallel()
		begun, ended := make(chan struct{}), make(chan error, 1)
		stop, log, stopped, answered := serving(t, func(_ http.ResponseWriter, r *http.Request) {
			close(begun)
			<-r.Context().Done() // the way a call to the model waits
			ended <- r.Context().Err()
		}, 10*time.Millisecond, time.Minute)

		reached(t, begun, answered)
		stop()
		if err := <-ended; !errors.Is(err, context.Canceled) {
			t.Errorf("the request stopped waiting with %v, want context.Canceled", err)
		}
		if err := <-stopped; err != nil {
			t.Errorf("serve, with a request that stopped waiting when told: %v, want no error", err)
		}
		if !strings.Contains(log.String(), "level=WARN") || !strings.Contains(log.String(), "told to stop waiting") {
			t.Errorf("the server does not say that it cut a request short:\n%s", log)
		}
		<-answered
	})

	t.Run("a request that does not return is cut off, and that is an error", func(t *testing.T) {
		t.Parallel()
		begun, release := make(chan struct{}), make(chan struct{})
		t.Cleanup(func() { close(release) })
		stop, _, stopped, answered := serving(t, func(http.ResponseWriter, *http.Request) {
			close(begun)
			<-release // whatever its context says
		}, 10*time.Millisecond, 10*time.Millisecond)

		reached(t, begun, answered)
		stop()
		if err := <-stopped; !errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "stopping: ") {
			t.Errorf("serve, with a request that never returns: %v, want an error that says stopping took too long", err)
		}
		if got := <-answered; got.err == nil {
			t.Errorf("the request came back with status %d, want a connection that was cut", got.status)
		}
	})

	// The server looks for what is left only now and then, so the time
	// running out does not by itself mean that a request is open. Here it
	// waits for a connection that has asked for nothing yet, after a request
	// that was answered: neither of them is open.
	t.Run("a connection that asked for nothing is not reported as a request cut short", func(t *testing.T) {
		t.Parallel()
		var lc net.ListenConfig
		inner, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ln := &noted{Listener: inner, accepted: make(chan struct{}, 1)}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		log := newJournal()
		stopped := make(chan error, 1)
		go func() {
			stopped <- serve(ctx, ln, http.NotFoundHandler(), slog.New(slog.NewTextHandler(log, nil)), 10*time.Millisecond, 10*time.Millisecond)
		}()

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+inner.Addr().String()+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := fresh.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := res.Body.Close(); err != nil {
			t.Fatal(err)
		}
		<-ln.accepted

		var d net.Dialer
		silent, err := d.DialContext(t.Context(), "tcp", inner.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = silent.Close() }() // the server may have closed it first
		<-ln.accepted
		stop()
		<-stopped // with or without an error: the connection may outlast the wait
		if !strings.Contains(log.String(), `msg="stopping: requests under way`) || strings.Contains(log.String(), "told to stop waiting") {
			t.Errorf("the server says it cut a request short, and none was open:\n%s", log)
		}
	})

	t.Run("what the server itself has to say goes to the log", func(t *testing.T) {
		t.Parallel()
		stop, log, stopped, answered := serving(t, func(http.ResponseWriter, *http.Request) {
			panic("a handler that fails")
		}, time.Minute, time.Minute)

		if got := <-answered; got.err == nil {
			t.Errorf("the request came back with status %d, want a connection that was cut", got.status)
		}
		// The server speaks before it cuts the connection, so there is
		// nothing to wait for.
		said := log.String()
		for _, part := range []string{"level=WARN", "http: panic serving", "a handler that fails"} {
			if !strings.Contains(said, part) {
				t.Errorf("the log does not hold %q, which the server said:\n%s", part, said)
			}
		}
		stop()
		if err := <-stopped; err != nil {
			t.Errorf("serve, told to stop: %v, want no error", err)
		}
	})

	t.Run("a listener that cannot be used is an error", func(t *testing.T) {
		t.Parallel()
		var lc net.ListenConfig
		ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		if err := ln.Close(); err != nil {
			t.Fatal(err)
		}
		err = serve(t.Context(), ln, http.NotFoundHandler(), slog.New(slog.DiscardHandler), time.Minute, time.Minute)
		if err == nil || !strings.HasPrefix(err.Error(), "serving: ") {
			t.Errorf("serve on a closed listener: %v, want an error that says serving failed", err)
		}
	})
}

// noted is a listener that says when it has handed a connection to its
// server.
type noted struct {
	net.Listener
	accepted chan struct{}
}

func (n *noted) Accept() (net.Conn, error) {
	conn, err := n.Listener.Accept()
	if err == nil {
		select {
		case n.accepted <- struct{}{}:
		default: // somebody was already told
		}
	}
	return conn, err
}

// Every part of a request has a limit, and a page gets longer to answer
// than the model gets to answer the page: otherwise a page that waits for
// the model would be cut off before it could say that the model was late.
func TestServerLimits(t *testing.T) {
	t.Parallel()
	srv := server(http.NotFoundHandler(), t.Context(), slog.New(slog.DiscardHandler))

	for what, limit := range map[string]time.Duration{
		"reading a header":   srv.ReadHeaderTimeout,
		"reading a request":  srv.ReadTimeout,
		"writing an answer":  srv.WriteTimeout,
		"an idle connection": srv.IdleTimeout,
	} {
		if limit <= 0 {
			t.Errorf("%s has no limit", what)
		}
	}
	if srv.WriteTimeout <= modelTimeout {
		t.Errorf("an answer may take %s and the model %s: the page would be cut off before the model is", srv.WriteTimeout, modelTimeout)
	}
	if srv.ReadHeaderTimeout > srv.ReadTimeout {
		t.Errorf("a header may take %s and the whole request %s", srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
	if srv.BaseContext == nil || srv.BaseContext(nil) != t.Context() {
		t.Error("the requests do not get the context they are to share")
	}
}

// A page that asks the model something can still be waiting when the time
// requests get to finish is over. It is told to stop waiting, and tells its
// sender that the service is stopping: the sender has not gone anywhere.
func TestStopWhileAPageWaitsForTheModel(t *testing.T) {
	t.Parallel()
	asked := make(chan struct{})
	var once sync.Once
	model := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		once.Do(func() { close(asked) })
		<-r.Context().Done() // it never answers
	}))
	t.Cleanup(model.Close)

	app, err := build(t.Context(), config{db: filepath.Join(t.TempDir(), "profiles.db")},
		env(map[string]string{envKey: testKey, envModel: "claude-test-1", envBaseURL: model.URL}), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	t.Cleanup(app.close)
	created := ask(t, app.handler, http.MethodPost, "/profiles/example", "")
	if created.Code != http.StatusSeeOther {
		t.Fatalf("POST /profiles/example: status %d, want %d", created.Code, http.StatusSeeOther)
	}
	profile := created.Header().Get("Location")

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	log := newJournal()
	stopped := make(chan error, 1)
	go func() {
		stopped <- serve(ctx, ln, app.handler, slog.New(slog.NewTextHandler(log, nil)), 20*time.Millisecond, time.Minute)
	}()

	answered := make(chan answer, 1)
	go func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+ln.Addr().String()+profile+"/goal/project",
			strings.NewReader("description=A+REST+API+in+Go+with+PostgreSQL."))
		if err != nil {
			answered <- answer{err: err}
			return
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := fresh.Do(req)
		if err != nil {
			answered <- answer{err: err}
			return
		}
		body, err := io.ReadAll(res.Body)
		if cerr := res.Body.Close(); err == nil {
			err = cerr
		}
		answered <- answer{status: res.StatusCode, body: string(body), err: err}
	}()

	select {
	case <-asked:
	case got := <-answered:
		t.Fatalf("the page came back before the model was asked: %+v", got)
	}
	stop()
	got := <-answered
	if got.err != nil || got.status != http.StatusServiceUnavailable || !strings.Contains(got.body, "The service is stopping") {
		t.Errorf("the page came back with status %d (%v), want %d and a page that says the service is stopping:\n%s",
			got.status, got.err, http.StatusServiceUnavailable, got.body)
	}
	if err := <-stopped; err != nil {
		t.Errorf("serve, with a page that stopped waiting when told: %v, want no error", err)
	}
	if !strings.Contains(log.String(), "told to stop waiting") || !strings.Contains(log.String(), "requests=1") {
		t.Errorf("the server does not say that one request was told to stop waiting:\n%s", log)
	}
}

var servingRE = regexp.MustCompile(`url=(http://127\.0\.0\.1:\d+)`)

// TestRun starts the program the way main does, on the loopback interface
// and at a port the system picks.
func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("it serves until it is told to stop", func(t *testing.T) {
		t.Parallel()
		db := filepath.Join(t.TempDir(), "profiles.db")
		log := newJournal()
		ctx, stop := context.WithCancel(t.Context())
		defer stop()

		stopped := make(chan error, 1)
		go func() { stopped <- run(ctx, []string{"-addr", "127.0.0.1:0", "-db", db}, noEnv, log) }()

		serving := log.line(t, "msg=serving", stopped)
		// The database is open while the program serves: its write-ahead
		// log sits next to it until it is closed.
		if _, err := os.Stat(db + "-wal"); err != nil {
			t.Errorf("no write-ahead log next to the database while the program serves: %v", err)
		}
		m := servingRE.FindStringSubmatch(serving)
		if m == nil {
			t.Fatalf("the program does not say where it serves: %s", serving)
		}
		for _, words := range []string{"db=" + db, "demo=false", "model=none"} {
			if !strings.Contains(serving, words) {
				t.Errorf("the line that says the program serves lacks %q: %s", words, serving)
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, m[1]+"/healthz", nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := fresh.Do(req)
		if err != nil {
			t.Fatalf("GET /healthz: %v", err)
		}
		body, err := io.ReadAll(res.Body)
		if cerr := res.Body.Close(); err != nil || cerr != nil {
			t.Fatalf("reading the answer: %v, %v", err, cerr)
		}
		if res.StatusCode != http.StatusOK || string(body) != "ok\n" {
			t.Errorf("GET /healthz: %d %q, want 200 and ok", res.StatusCode, body)
		}

		// It listens on this machine alone, and answers to this machine's
		// names alone: not to a name another site pointed at it.
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, m[1]+"/healthz", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "attacker.example"
		res, err = fresh.Do(req)
		if err != nil {
			t.Fatalf("GET /healthz under another name: %v", err)
		}
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
		if res.StatusCode != http.StatusMisdirectedRequest {
			t.Errorf("GET /healthz under another name: %d, want %d", res.StatusCode, http.StatusMisdirectedRequest)
		}

		stop()
		if err := <-stopped; err != nil {
			t.Errorf("run, told to stop: %v, want no error", err)
		}
		if !strings.Contains(log.String(), `msg="stopping: `) {
			t.Errorf("the program does not say that it stops:\n%s", log)
		}
		if _, err := os.Stat(db + "-wal"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the database was not closed when the program ended: its write-ahead log is still there (%v)", err)
		}
	})

	// The names it answers to follow from where it listens, however the
	// address was spelled.
	t.Run("this machine spelled another way is still this machine alone", func(t *testing.T) {
		t.Parallel()
		if _, err := net.DefaultResolver.LookupHost(t.Context(), "LOCALHOST"); err != nil {
			t.Skipf("this machine does not know itself as LOCALHOST: %v", err)
		}
		log := newJournal()
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		stopped := make(chan error, 1)
		go func() {
			stopped <- run(ctx, []string{"-addr", "LOCALHOST:0", "-db", filepath.Join(t.TempDir(), "profiles.db")}, noEnv, log)
		}()
		port := regexp.MustCompile(`url=http://\S+:(\d+) `).FindStringSubmatch(log.line(t, "msg=serving", stopped))
		if port == nil {
			t.Fatalf("the program does not say where it serves:\n%s", log)
		}

		for host, want := range map[string]int{
			"LOCALHOST:" + port[1]:        http.StatusOK,
			"localhost:" + port[1]:        http.StatusOK,
			"attacker.example:" + port[1]: http.StatusMisdirectedRequest,
		} {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://LOCALHOST:"+port[1]+"/healthz", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Host = host
			res, err := fresh.Do(req)
			if err != nil {
				t.Fatalf("GET /healthz as %s: %v", host, err)
			}
			if err := res.Body.Close(); err != nil {
				t.Error(err)
			}
			if res.StatusCode != want {
				t.Errorf("GET /healthz as %s: %d, want %d", host, res.StatusCode, want)
			}
		}
		stop()
		if err := <-stopped; err != nil {
			t.Errorf("run, told to stop: %v, want no error", err)
		}
	})

	t.Run("with a key, it says which model it asks and keeps the key to itself", func(t *testing.T) {
		t.Parallel()
		log := newJournal()
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		set := env(map[string]string{envKey: testKey, envModel: "claude-test-1"})

		stopped := make(chan error, 1)
		go func() {
			stopped <- run(ctx, []string{"-addr", "127.0.0.1:0", "-db", filepath.Join(t.TempDir(), "profiles.db")}, set, log)
		}()
		if serving := log.line(t, "msg=serving", stopped); !strings.Contains(serving, "model=claude-test-1") {
			t.Errorf("the line that says the program serves does not name the model: %s", serving)
		}
		stop()
		if err := <-stopped; err != nil {
			t.Errorf("run, told to stop: %v, want no error", err)
		}
		if strings.Contains(log.String(), testKey) {
			t.Errorf("the program wrote the key:\n%s", log)
		}
	})

	t.Run("an address that is taken is an error", func(t *testing.T) {
		t.Parallel()
		var lc net.ListenConfig
		taken, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := taken.Close(); err != nil {
				t.Error(err)
			}
		}()
		addr := taken.Addr().String()

		log := newJournal()
		err = run(t.Context(), []string{"-addr", addr, "-db", filepath.Join(t.TempDir(), "profiles.db")}, noEnv, log)
		if err == nil || !strings.Contains(err.Error(), "listening on "+addr) || !errors.Is(err, syscall.EADDRINUSE) {
			t.Errorf("run: %v, want an error that says %s is in use", err, addr)
		}
		if strings.Contains(log.String(), "msg=serving") {
			t.Errorf("the program says it serves:\n%s", log)
		}
	})

	t.Run("a command line it cannot read is an error, and nothing starts", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		log := newJournal()
		err := run(t.Context(), []string{"-db", filepath.Join(dir, "profiles.db"), "serve"}, noEnv, log)
		if !errors.Is(err, errUsage) || !strings.Contains(err.Error(), `unexpected argument "serve"`) {
			t.Errorf("run: %v, want an error about the argument", err)
		}
		if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
			t.Errorf("the program left %d files behind (%v), want none", len(left), err)
		}
	})

	t.Run("asked for help, it lists its flags and starts nothing", func(t *testing.T) {
		t.Parallel()
		log := newJournal()
		if err := run(t.Context(), []string{"-h"}, noEnv, log); !errors.Is(err, flag.ErrHelp) {
			t.Errorf("run(-h): %v, want %v", err, flag.ErrHelp)
		}
		if !strings.Contains(log.String(), "-addr string") || strings.Contains(log.String(), "msg=serving") {
			t.Errorf("the program wrote:\n%s", log)
		}
	})

	t.Run("a database it cannot open is an error", func(t *testing.T) {
		t.Parallel()
		log := newJournal()
		err := run(t.Context(), []string{"-addr", "127.0.0.1:0", "-db", t.TempDir()}, noEnv, log)
		if err == nil {
			t.Fatal("run served from a folder in place of a database")
		}
		if strings.Contains(log.String(), "msg=serving") {
			t.Errorf("the program says it serves:\n%s", log)
		}
	})
}
