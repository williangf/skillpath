package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/williangf/skillpath/internal/learning"
)

// What can go wrong with a request before a use case is reached.
var (
	errCrossOrigin = errors.New("web: the request came from another site")
	errWrongHost   = errors.New("web: the request was sent to a name the service does not go by")
	errTooLarge    = errors.New("web: the request is larger than the service reads")
	errUnreadable  = errors.New("web: the request cannot be read")
	errPanic       = errors.New("web: a handler panicked")
)

// statusClientGone is the status the log shows for a request whose sender
// left before the answer was ready. Nobody receives it; the number is the
// one nginx made a convention for this.
const statusClientGone = 499

// problem is a failure in words for whoever sent the request.
type problem struct {
	Status  int
	Code    string // for a program to test
	Title   string
	Message string
}

// explain puts an error into words. An error the service did not expect
// keeps its text for the log: the person gets a general apology.
func explain(err error) problem {
	if invalid, ok := errors.AsType[*learning.InvalidError](err); ok {
		return problem{http.StatusUnprocessableEntity, "invalid", "That cannot be done", invalid.Reason}
	}
	if m, ok := errors.AsType[*malformed](err); ok {
		return problem{http.StatusBadRequest, "unreadable", "That could not be read", m.what}
	}
	switch {
	case errors.Is(err, learning.ErrNotFound):
		return problem{http.StatusNotFound, "not_found", "Nothing here",
			"This page does not exist, or the profile it belonged to was deleted."}
	case errors.Is(err, learning.ErrNoGoal):
		return problem{http.StatusNotFound, "no_goal", "No goal yet",
			"This profile has no goal yet, so there is no plan to show."}
	case errors.Is(err, learning.ErrAdvisor):
		return problem{http.StatusBadGateway, "advisor_failed", "The advisor could not answer",
			"Nothing was changed. Try again in a moment."}
	case errors.Is(err, errCrossOrigin):
		return problem{http.StatusForbidden, "cross_origin", "Not from here",
			"This request came from another site, so it was not carried out."}
	case errors.Is(err, errWrongHost):
		return problem{http.StatusMisdirectedRequest, "wrong_host", "Not at this address",
			"This service does not answer under that name. Open it at the address it says it serves on."}
	case errors.Is(err, errTooLarge):
		return problem{http.StatusRequestEntityTooLarge, "too_large", "Too much to read",
			"That is more than this service reads in one request."}
	case errors.Is(err, errUnreadable):
		return problem{http.StatusBadRequest, "unreadable", "That could not be read",
			"The request did not have the shape this service expects."}
	}
	return problem{http.StatusInternalServerError, "internal", "Something went wrong",
		"The service ran into a problem it did not expect. Try again; if it keeps happening, its log says why."}
}

// isAPI reports whether a request is for the JSON API, whose failures are
// JSON as well.
func isAPI(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/api/")
}

// gone reports whether whoever sent the request has stopped waiting for it.
func gone(r *http.Request) bool {
	return r.Context().Err() != nil
}

// fail answers a request that could not be handled, in the form its sender
// reads: JSON for the API, a page for everything else.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if isAPI(r) {
		s.apiError(w, r, err)
		return
	}
	s.pageError(w, r, err)
}

// pageError answers a request for a page that failed.
func (s *Server) pageError(w http.ResponseWriter, r *http.Request, err error) {
	if gone(r) {
		w.WriteHeader(statusClientGone)
		return
	}
	// A change that needs a goal leads to where a goal is picked.
	if r.Method == http.MethodPost && errors.Is(err, learning.ErrNoGoal) {
		if id, err := profileID(r); err == nil {
			leave(w, r, note{Title: "Pick a goal first", Details: []string{"This profile has no goal yet."}, Error: true})
			redirect(w, r, goalURL(id))
			return
		}
	}

	p := explain(err)
	s.logFailure(r, p, err)
	data := &errorPage{Title: p.Title, Problem: p}
	if err := s.render(w, r, p.Status, "error", data); err != nil {
		// The page that reports errors is broken: say it in plain text.
		s.log.ErrorContext(r.Context(), "the error page failed", "route", route(r), "err", err)
		http.Error(w, p.Title+". "+p.Message, p.Status)
	}
}

// logFailure writes down a failure of the service itself, with its cause.
// A panic was written down where it was caught, with its stack, and is not
// reported a second time.
func (s *Server) logFailure(r *http.Request, p problem, err error) {
	if p.Status < http.StatusInternalServerError || errors.Is(err, errPanic) {
		return
	}
	s.log.ErrorContext(r.Context(), "request failed", "route", route(r), "status", p.Status, "err", err)
}

// errorPage is what the error template shows.
type errorPage struct {
	page
	Problem problem
}
