// Command skillpath serves the learning-path service: pages for people and
// a small JSON API for programs, from one binary and one file of data.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
	"github.com/williangf/skillpath/internal/store"
	"github.com/williangf/skillpath/internal/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// The first signal asks the service to stop, which can take a moment.
	// From then on a signal means what it means to any program, so that a
	// second Ctrl-C ends a stop that takes too long.
	context.AfterFunc(ctx, stop)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stderr)
	stop()
	os.Exit(report(err, os.Stderr))
}

// errUsage marks a command line the program could not read. Whoever typed
// it was told what was wrong, and which flags there are, when it was read.
var errUsage = errors.New("the command line cannot be read")

// report tells the person how the program ended, when they have not been
// told yet, and returns the status that tells the shell.
func report(err error, stderr io.Writer) int {
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errUsage):
		return 2
	}
	fmt.Fprintln(stderr, "skillpath:", err)
	return 1
}

// How long the server waits, at most, for each part of a request. A page
// that asks the model something takes as long as the model does, so the
// time to answer is longer than the time the model gets.
const (
	modelTimeout  = 25 * time.Second
	headerTimeout = 5 * time.Second
	readTimeout   = 15 * time.Second
	writeTimeout  = modelTimeout + 20*time.Second
	idleTimeout   = 2 * time.Minute
)

// How long a service that was told to stop waits. The requests under way
// get a moment to finish. The model is given longer than that, so a request
// may still be waiting for it when the moment is over: it is told to stop
// waiting, and gets a second, short moment to return.
const (
	stopTimeout   = 10 * time.Second
	unwindTimeout = 2 * time.Second
)

// What the program reads from its environment. All of it is about the
// language model, and none of it is needed: without a key the catalog's
// rules answer in the model's place.
const (
	envKey     = "ANTHROPIC_API_KEY"      // the key of the model's API
	envKeyFile = "ANTHROPIC_API_KEY_FILE" // or the file that holds it
	envModel   = "SKILLPATH_MODEL"        // the model to ask, when not the default
	envBaseURL = "ANTHROPIC_BASE_URL"     // the API's address, when not Anthropic's own
)

// config is what the command line says, and what follows from it.
type config struct {
	addr string
	db   string
	demo bool

	// hosts are the names the service answers to; nil for any name. They
	// follow from where the service listens, see names.
	hosts []string
}

func parseFlags(args []string, stderr io.Writer) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("skillpath", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.addr, "addr", "127.0.0.1:4700", "the address to listen on")
	fs.StringVar(&cfg.db, "db", "", "the SQLite file that keeps the profiles (default data/skillpath.db, or data/demo.db with -demo)")
	fs.BoolVar(&cfg.demo, "demo", false, "add the controls for a demonstration: model calls that fail on request, and a clock that can be put forward")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return config{}, err
		}
		// The flag set has written the error and the flags it knows.
		return config{}, fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() > 0 {
		// It stops at the first word that is no flag and says nothing
		// about it, so that is said here, in the same way.
		err := fmt.Errorf("unexpected argument %q", fs.Arg(0))
		fmt.Fprintln(stderr, err)
		fs.Usage()
		return config{}, fmt.Errorf("%w: %w", errUsage, err)
	}
	if cfg.db == "" {
		// A demonstration moves the clock, and the plans it leaves behind
		// are dated in the future: they get a file of their own.
		cfg.db = "data/skillpath.db"
		if cfg.demo {
			cfg.db = "data/demo.db"
		}
	}
	return cfg, nil
}

// run is the program: it serves until ctx is done, then lets the requests
// that are under way finish.
func run(ctx context.Context, args []string, getenv func(string) string, stderr io.Writer) error {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(stderr, nil))

	// The address is taken first: which names the service answers to
	// depends on where it listens, and only the listener says that for
	// certain.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", cfg.addr, err)
	}
	cfg.hosts = names(cfg.addr, ln.Addr())

	app, err := build(ctx, cfg, getenv, log)
	if err != nil {
		_ = ln.Close() // nothing was served from it
		return err
	}
	defer app.close()

	log.Info("serving", "url", "http://"+ln.Addr().String(), "db", cfg.db, "demo", cfg.demo, "model", app.model)
	return serve(ctx, ln, app.handler, log, stopTimeout, unwindTimeout)
}

// serve answers the requests that reach ln until ctx is done, and then
// stops in two steps. The requests under way get grace to finish. One that
// is still open after that is most likely waiting for the model, which is
// given longer: the context all requests share ends, so that it stops
// waiting, and it gets unwind to tell its sender that the service is
// stopping. Only a request that outlasts that as well is cut off, which is
// an error: whoever closes the database next may close it under that
// request.
func serve(ctx context.Context, ln net.Listener, handler http.Handler, log *slog.Logger, grace, unwind time.Duration) error {
	// The requests outlive ctx, which ends when the service is told to
	// stop. Their own context ends when they have had their time, and
	// says why, so that a page can tell its reader.
	requests, end := context.WithCancelCause(context.WithoutCancel(ctx))
	defer end(nil)
	var open atomic.Int64
	srv := server(counted(handler, &open), requests, log)

	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return fmt.Errorf("serving: %w", err)
	case <-ctx.Done():
	}

	log.Info("stopping: requests under way get a moment to finish")
	late := time.AfterFunc(grace, func() {
		// The time alone does not say that a request is still open: the
		// server looks for what is left only twice a second.
		if n := open.Load(); n > 0 {
			log.Warn("stopping: what is still open is told to stop waiting", "requests", n)
		}
		end(web.ErrStopping)
	})
	defer late.Stop()
	limit, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace+unwind)
	defer cancel()
	if err := srv.Shutdown(limit); err != nil {
		_ = srv.Close()
		return fmt.Errorf("stopping: %w", err)
	}
	return nil
}

// server returns the HTTP server of the service. Every request gets the
// context all of them share, and none may take longer than the limits at
// the top of this file.
func server(handler http.Handler, requests context.Context, log *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           handler,
		BaseContext:       func(net.Listener) context.Context { return requests },
		ReadHeaderTimeout: headerTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		// What the server itself has to say, such as a handler that
		// panicked, goes where everything else is written.
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}

// counted keeps count, in open, of the requests next is working on.
func counted(next http.Handler, open *atomic.Int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		open.Add(1)
		defer open.Add(-1)
		next.ServeHTTP(w, r)
	})
}

// app is the service put together: what answers requests, and what has to
// be closed when it stops.
type app struct {
	handler http.Handler
	model   string // the language model in use; "none" without one
	close   func()
}

// build puts the service together from its parts: the catalog, the store,
// the advisor in front of them and the pages on top.
func build(ctx context.Context, cfg config, getenv func(string) string, log *slog.Logger) (*app, error) {
	skills, err := catalog.Load()
	if err != nil {
		return nil, fmt.Errorf("loading the catalog: %w", err)
	}
	// What the environment says is read before anything is made: a key or
	// an address that cannot be used stops the program with nothing behind
	// it. Without a model the rules answer every question, through the path
	// a failed call takes.
	key, err := modelKey(getenv)
	if err != nil {
		return nil, err
	}
	var model learning.Advisor = advisor.Unconfigured{}
	modelName := ""
	if key == "" {
		log.Info("no key for a language model: the catalog's rules answer in its place", "set", envKey)
	} else {
		claude, err := advisor.NewClaude(skills, advisor.ClaudeConfig{
			Key: key, Model: strings.TrimSpace(getenv(envModel)), BaseURL: strings.TrimSpace(getenv(envBaseURL)), Log: log,
		})
		if err != nil {
			return nil, err
		}
		model, modelName = claude, claude.Model()
	}

	if dir := filepath.Dir(cfg.db); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("making a place for the database: %w", err)
		}
	}
	profiles, err := store.Open(ctx, cfg.db)
	if err != nil {
		return nil, err
	}
	closeStore := func() {
		if err := profiles.Close(); err != nil {
			log.Error("closing the database", "err", err)
		}
	}

	now := time.Now
	var demo *web.Demo
	if cfg.demo {
		clock := web.NewClock(nil)
		now = clock.Now
		demo = &web.Demo{Clock: clock}
		if modelName != "" {
			faults := advisor.NewFaults(model)
			model, demo.Faults = faults, faults
		}
	}

	answers := advisor.NewFallback(model, advisor.NewRules(skills), modelTimeout, log)
	service := learning.NewService(skills, profiles, answers, now)
	if demo != nil {
		if err := resume(ctx, demo.Clock, service, log); err != nil {
			closeStore()
			return nil, err
		}
	}
	pages, err := web.New(web.Config{Service: service, Log: log, Model: modelName, Demo: demo, Hosts: cfg.hosts})
	if err != nil {
		closeStore()
		return nil, err
	}
	return &app{handler: pages, model: cmp.Or(modelName, "none"), close: closeStore}, nil
}

// modelKey returns the key of the model's API: the one in the environment,
// or the content of the file the environment names. Having neither is not
// an error. The key is handed to the model's client and to nothing else.
//
// A file that cannot be used is reported by the name of the variable and
// not by what the variable holds: a key put there by mistake, where a path
// belongs, would be printed with it.
func modelKey(getenv func(string) string) (string, error) {
	if key := strings.TrimSpace(getenv(envKey)); key != "" {
		return key, nil
	}
	path := getenv(envKeyFile)
	if path == "" {
		return "", nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if at, ok := errors.AsType[*fs.PathError](err); ok {
			err = at.Err // what went wrong, without the path it went wrong at
		}
		return "", fmt.Errorf("reading the key of the model from the file %s names: %w", envKeyFile, err)
	}
	key := strings.TrimSpace(string(content))
	if key == "" {
		return "", fmt.Errorf("reading the key of the model: the file %s names is empty", envKeyFile)
	}
	return key, nil
}

// names returns the names a browser may reach the service under, given
// the address it was asked to listen on and the one it listens on. On an
// address of this machine alone they are the ways to write "this machine",
// with the one that was asked for: a request sent to any other name did not
// come from an address the person typed. On any other address the service
// is there to be reached from outside, under names only its operator knows,
// and none is returned: it answers to all of them.
//
// The address it listens on decides, because the one that was asked for
// can be spelled in more ways than can be told apart here: LOCALHOST, a
// name with a dot at its end, or a name of this machine's own choosing.
func names(asked string, listening net.Addr) []string {
	tcp, ok := listening.(*net.TCPAddr)
	if !ok || !tcp.IP.IsLoopback() {
		return nil
	}
	local := []string{"localhost", "127.0.0.1", "::1"}
	if host, _, err := net.SplitHostPort(asked); err == nil && host != "" {
		local = append(local, host)
	}
	return local
}

// resume puts the clock of a demonstration on the day its file had reached.
// A demonstration moves its clock and leaves plans behind that are dated
// ahead of the real day. A clock that started over on the real day would
// find their goals set in the future, and take no study time for them.
func resume(ctx context.Context, clock *web.Clock, service *learning.Service, log *slog.Logger) error {
	list, err := service.Profiles(ctx)
	if err != nil {
		return fmt.Errorf("reading what the last demonstration left: %w", err)
	}
	var newest time.Time
	for _, p := range list {
		if p.Updated.After(newest) {
			newest = p.Updated
		}
	}
	if newest.IsZero() {
		return nil
	}
	today := clock.Now()
	reached := planner.DayOf(newest.In(today.Location()))
	days := reached.Sub(planner.DayOf(today))
	switch {
	case days <= 0:
	case clock.Advance(days):
		log.Info("the demonstration goes on from the day it had reached", "today", reached.String(), "days_ahead", days)
	default:
		log.Warn("the file of the demonstration is dated further ahead than its clock goes", "newest", reached.String())
	}
	return nil
}
