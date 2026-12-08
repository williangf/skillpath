package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// maxBody is the most a request may send. The longest thing a person types
// here is a project description of a few thousand characters.
const maxBody = 64 << 10

// policy tells a browser what a page of this service may do: load styles,
// scripts and images from the service itself and nowhere else, send its
// forms here, and never show up inside a frame. There is no inline script
// or style on any page, so none is allowed.
const policy = "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; " +
	"form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// secured sets the headers that hold a browser to the policy.
func secured(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// named turns away a request sent to a name the service does not go by.
//
// The service has no accounts: on the loopback interface, the person at the
// machine is the only one who can reach it. A page of another site can
// still make their browser try, under a name of that site's own which it
// points at this machine, and the browser then takes the answer for that
// site's. Such a request says which name it was sent to.
func (s *Server) named(next http.Handler) http.Handler {
	if s.hosts == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hosts[hostOf(r.Host)] {
			s.fail(w, r, errWrongHost)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// hostOf returns the name in a Host header as names are compared: without
// the port, the brackets around an IPv6 address and the dot that may end a
// full name, and in small letters.
func hostOf(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.TrimSuffix(strings.Trim(host, "[]"), ".")
	return strings.ToLower(host)
}

// limited stops a request body from being read past maxBody.
func limited(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// cached lets a browser keep a static file for good when the address names
// the version of the files, as every address a page writes does: a new
// build has new addresses. Asked for without a version, a file is fetched
// again each time.
func cached(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("v") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

// logged writes one line for each request: the route, what came back and
// how long it took. It names the route and not the address, and never a
// form: what people type stays out of the log.
func (s *Server) logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)

		level := slog.LevelInfo
		if quiet(r) {
			level = slog.LevelDebug
		}
		s.log.Log(r.Context(), level, "request",
			"route", route(r),
			"status", rec.status,
			"bytes", rec.size,
			"took", time.Since(start).Round(time.Microsecond),
		)
	})
}

// quiet reports whether a request is one of the many nobody wants to read
// about: a static file, or a health check.
func quiet(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/static/") || r.URL.Path == "/healthz"
}

// route names what a request asked for by the pattern that matched it, such
// as "GET /p/{id}/path". A request that was turned away before it reached a
// pattern has only its method.
func route(r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}
	return r.Method + " (no route)"
}

// recovered turns a panic in a handler into an answer that says something
// went wrong, and a line in the log that says what.
func (s *Server) recovered(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(v) // how a handler asks the server to drop the connection
			}
			s.log.ErrorContext(r.Context(), "a handler panicked",
				"route", route(r), "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
			s.fail(w, r, errPanic)
		}()
		next.ServeHTTP(w, r)
	})
}

// recorder notes the status and the size of an answer on its way out.
type recorder struct {
	http.ResponseWriter
	status int
	size   int64
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.size += int64(n)
	return n, err
}

// Unwrap lets [http.ResponseController] reach the writer underneath.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
