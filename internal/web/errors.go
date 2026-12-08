package web

import (
	"context"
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

// ErrStopping is the cause to end the context of the requests with when the
// service has to stop and can wait for them no longer. Whoever starts the
// server passes it to the function that cancels the context all requests
// share. A request that ends for this reason still has its sender, who is
// told that the service is stopping; one whose context ended for any other
// reason has lost its sender, and is not answered.
var ErrStopping = errors.New("web: the service is stopping")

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
	case errors.Is(err, ErrStopping):
		return problem{http.StatusServiceUnavailable, "stopping", "The service is stopping",
			"It was stopped while it worked on this, and nothing was changed. Try again in a moment."}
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

// ended reports whether the request has been told to stop, for either
// reason: its sender left, or the service is stopping. No page comes after
// the one being answered, so nothing can be left for a next page to show.
func ended(r *http.Request) bool {
	return r.Context().Err() != nil
}

// gone reports whether whoever sent the request has stopped waiting for it.
func gone(r *http.Request) bool {
	return ended(r) && !stopping(r)
}

// stopping reports whether the request was told to stop waiting because
// the service is stopping. Its sender is still there.
func stopping(r *http.Request) bool {
	return errors.Is(context.Cause(r.Context()), ErrStopping)
}

// explainTo puts into words, for its sender, why a request failed. Work
// that was cut short because the service is stopping fails in words of its
// own ("context canceled", or what a database makes of that), and the stop
// is what the sender has to hear about. A reason the person can act on,
// such as a value that is not allowed, stays what it is.
//
// The error that comes back is the one for the log. When the work failed of
// the stop itself that is [ErrStopping], which is no failure. Anything else
// that went wrong in those last moments is still told to the sender as the
// stop, and keeps its cause for whoever reads the log.
func explainTo(r *http.Request, err error) (problem, error) {
	p := explain(err)
	if !stopping(r) || p.Status < http.StatusInternalServerError {
		return p, err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, ErrStopping) {
		err = ErrStopping
	}
	return explain(ErrStopping), err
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
	// A change that needs a goal leads to where a goal is picked, unless
	// the request was told to stop: then no next page is coming.
	if r.Method == http.MethodPost && errors.Is(err, learning.ErrNoGoal) && !ended(r) {
		if id, err := profileID(r); err == nil {
			leave(w, r, note{Title: "Pick a goal first", Details: []string{"This profile has no goal yet."}, Error: true})
			redirect(w, r, goalURL(id))
			return
		}
	}

	p, err := explainTo(r, err)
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
// reported a second time. A stop is no failure, and whoever stops the
// service writes it down.
func (s *Server) logFailure(r *http.Request, p problem, err error) {
	if p.Status < http.StatusInternalServerError || errors.Is(err, errPanic) || errors.Is(err, ErrStopping) {
		return
	}
	s.log.ErrorContext(r.Context(), "request failed", "route", route(r), "status", p.Status, "err", err)
}

// errorPage is what the error template shows.
type errorPage struct {
	page
	Problem problem
}
