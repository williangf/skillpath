// Package web is the HTTP face of the service: pages rendered on the server
// for people, and a small JSON API for programs.
//
// A page is read with GET and changed with a form that POSTs. Every POST
// answers with a redirect to the page it came from, and a note about what
// the change did travels there in a cookie: reloading a page never repeats
// an action.
package web

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
)

//go:embed static
var staticFiles embed.FS

// Config is what a [Server] is built from.
type Config struct {
	Service *learning.Service
	Log     *slog.Logger

	// Model names the language model behind the service's advisor. It is
	// empty when the service runs without one.
	Model string

	// Zone is the time zone instants are shown in. It should be the zone of
	// the clock the service counts its days by. Nil means the system's.
	Zone *time.Location

	// Demo holds the controls for showing the service off: failing model
	// calls and a clock that can be moved. Nil leaves them out.
	Demo *Demo

	// Hosts are the names the service goes by, as a browser writes them in
	// an address: "localhost", "127.0.0.1". A request sent to any other
	// name is turned away. Empty means every name: the service is then
	// meant to be reached from other machines, and whoever put it there
	// decides what it is called.
	Hosts []string
}

// Server answers the HTTP requests of the service. Build one with [New].
type Server struct {
	svc     *learning.Service
	catalog *catalog.Catalog
	log     *slog.Logger
	model   string
	zone    *time.Location
	demo    *Demo
	hosts   map[string]bool // nil when the service answers to every name
	pages   map[string]*template.Template
	version string // of the static files, as part of their addresses
	handler http.Handler
}

// New returns a server for cfg. The page templates are parsed here, so a
// mistake in one of them stops the service when it starts and not when
// somebody opens the page.
func New(cfg Config) (*Server, error) {
	if cfg.Service == nil {
		return nil, errors.New("web: a server needs a service")
	}
	s := &Server{
		svc:     cfg.Service,
		catalog: cfg.Service.Catalog(),
		log:     cfg.Log,
		model:   cfg.Model,
		zone:    cfg.Zone,
		demo:    cfg.Demo,
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	if s.zone == nil {
		s.zone = time.Local
	}
	for _, name := range cfg.Hosts {
		if s.hosts == nil {
			s.hosts = make(map[string]bool, len(cfg.Hosts))
		}
		s.hosts[hostOf(name)] = true
	}

	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, fmt.Errorf("web: opening the static files: %w", err)
	}
	if s.version, err = versionOf(static); err != nil {
		return nil, fmt.Errorf("web: reading the static files: %w", err)
	}
	if s.pages, err = s.parsePages(); err != nil {
		return nil, err
	}
	s.handler = s.routes(static)
	return s, nil
}

// ServeHTTP implements [http.Handler].
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) routes(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	page := func(pattern string, h handler) { mux.Handle(pattern, s.page(h)) }
	api := func(pattern string, h handler) { mux.Handle(pattern, s.api(h)) }

	page("GET /{$}", s.home)
	page("POST /profiles", s.createProfile)
	page("POST /profiles/example", s.createExample)

	page("GET /p/{id}", s.profile)
	page("POST /p/{id}/delete", s.deleteProfile)
	page("POST /p/{id}/skills", s.setSkill)
	page("POST /p/{id}/skills/{skill}/remove", s.removeSkill)

	page("GET /p/{id}/goal", s.goal)
	page("POST /p/{id}/goal/preset", s.setPresetGoal)
	page("POST /p/{id}/goal/project", s.setProjectGoal)
	page("POST /p/{id}/goal/skills", s.addToGoal)
	page("POST /p/{id}/goal/skills/{skill}/{action}", s.adjustGoal)

	page("GET /p/{id}/path", s.path)
	page("POST /p/{id}/pace", s.setPace)
	page("POST /p/{id}/sessions", s.logSession)
	page("POST /p/{id}/steps/{skill}/{level}/done", s.completeStep)
	page("POST /p/{id}/steps/{skill}/{level}/brief", s.briefStep)

	if s.demo != nil {
		page("POST /demo/model", s.demoModel)
		page("POST /demo/clock", s.demoClock)
	}

	api("GET /api/v1/skills", s.apiSkills)
	api("GET /api/v1/goals", s.apiGoals)
	api("POST /api/v1/plan", s.apiPlan)
	api("GET /api/v1/profiles/{id}/plan", s.apiProfilePlan)
	api("/api/", func(http.ResponseWriter, *http.Request) error { return learning.ErrNotFound })

	// One file at a time: the folder itself is not a page, and lists nothing.
	mux.Handle("GET /static/{file}", http.StripPrefix("/static/", cached(http.FileServerFS(static))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})
	// Whatever no pattern above matches is a page that does not exist. That
	// goes for an address that is known, asked with a method it does not
	// take: here a page or a form is an address and a method together. The
	// answer is the one any address that leads nowhere gets, in the shape
	// its sender reads, where a bare "method not allowed" from the router
	// would be neither a page nor JSON.
	page("/", func(http.ResponseWriter, *http.Request) error { return learning.ErrNotFound })

	// A form of this site is the only thing that may change something here:
	// a POST that a page of another site makes a browser send is refused.
	guard := http.NewCrossOriginProtection()
	guard.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, errCrossOrigin)
	}))

	return secured(s.logged(s.recovered(s.named(guard.Handler(limited(mux))))))
}

// handler answers a request, or says why it cannot.
type handler func(w http.ResponseWriter, r *http.Request) error

// page turns a handler into an [http.Handler] whose failures are shown as a
// page.
func (s *Server) page(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			s.pageError(w, r, err)
		}
	})
}

// api turns a handler into an [http.Handler] whose failures are reported as
// JSON.
func (s *Server) api(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			s.apiError(w, r, err)
		}
	})
}
