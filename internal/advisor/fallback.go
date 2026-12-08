package advisor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/williangf/skillpath/internal/learning"
)

// Fallback asks a model and, when the model cannot answer, lets the rules
// answer in its place.
//
// An answer with nothing in it counts as no answer. Whether the skills a
// model names are skills of the catalog is not looked at here: the model's
// adapter turns the model's words into skills, and reports an answer it
// can turn into none as [Unusable].
type Fallback struct {
	model   learning.Advisor
	rules   learning.Advisor
	timeout time.Duration
	log     *slog.Logger
}

var _ learning.Advisor = (*Fallback)(nil)

// errEmpty is the cause given for an answer with nothing in it.
var errEmpty = errors.New("the answer was empty")

// NewFallback returns an advisor that gives model up to timeout for each
// answer and turns to rules when it fails. Failures are written to log; a
// nil log keeps them to itself. It panics without a model, without rules or
// with a timeout that is not positive: a service put together like that
// could not answer its first question, and is better stopped before it is
// asked one.
func NewFallback(model, rules learning.Advisor, timeout time.Duration, log *slog.Logger) *Fallback {
	switch {
	case model == nil, rules == nil:
		panic("advisor: NewFallback needs a model and rules")
	case timeout <= 0:
		panic("advisor: NewFallback needs a positive timeout")
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Fallback{model: model, rules: rules, timeout: timeout, log: log}
}

// Interpret reads a project description with the model, or with the rules
// when the model fails.
func (f *Fallback) Interpret(ctx context.Context, project learning.Project) (learning.Interpretation, error) {
	answer, err := ask(ctx, f.timeout, func(ctx context.Context) (learning.Interpretation, error) {
		return f.model.Interpret(ctx, project)
	})
	if err == nil && len(answer.Targets) == 0 {
		// A model that names no skill has not read the description in a
		// way the service can use. The rules get to look as well.
		err = &Failure{Reason: Unusable, Err: errEmpty}
	}
	if err == nil {
		return answer, nil
	}

	by, err := f.giveUp(ctx, "interpret", err)
	if err != nil {
		return learning.Interpretation{}, err
	}
	answer, err = f.rules.Interpret(ctx, project)
	if err != nil {
		return learning.Interpretation{}, err
	}
	answer.By = alongside(by, answer.By)
	return answer, nil
}

// Brief asks the model for advice on a step, or the rules when the model
// fails.
func (f *Fallback) Brief(ctx context.Context, req learning.BriefRequest) (learning.Briefing, error) {
	answer, err := ask(ctx, f.timeout, func(ctx context.Context) (learning.Briefing, error) {
		return f.model.Brief(ctx, req)
	})
	if err == nil && answer.Empty() {
		// Nothing but white space is nothing: the service would turn it
		// down, and the rules have something to say.
		err = &Failure{Reason: Unusable, Err: errEmpty}
	}
	if err == nil {
		return answer, nil
	}

	by, err := f.giveUp(ctx, "brief", err)
	if err != nil {
		return learning.Briefing{}, err
	}
	answer, err = f.rules.Brief(ctx, req)
	if err != nil {
		return learning.Briefing{}, err
	}
	answer.By = alongside(by, answer.By)
	return answer, nil
}

// ask makes one call to the model and gives it limit to answer.
//
// When that time is up, the call timed out: that is the reason for the
// failure whatever the model's adapter makes of the error it got back when
// the call was cut off.
//
// A model that panics has failed like one that returned an error, and the
// rules answer in its place. A panic is a mistake in the program and not a
// bad minute of a provider, so it is kept with its stack for the log.
func ask[T any](ctx context.Context, limit time.Duration, call func(context.Context) (T, error)) (answer T, err error) {
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			var none T
			answer, err = none, &crash{value: p, stack: debug.Stack()}
		}
	}()

	answer, err = call(limited)
	if err != nil && errors.Is(limited.Err(), context.DeadlineExceeded) {
		err = &Failure{Reason: TimedOut, Err: err}
	}
	return answer, err
}

// crash is the error of a call to the model that panicked.
type crash struct {
	value any
	stack []byte
}

func (c *crash) Error() string {
	return fmt.Sprintf("advisor: the call to the model panicked: %v", c.value)
}

// alongside returns the note that goes out with an answer of the rules
// given in a model's place: why the model did not answer, and what the
// rules have to say about their own answer.
func alongside(by, rules learning.Provenance) learning.Provenance {
	by.Notice = strings.TrimSpace(by.Notice + " " + rules.Notice)
	return by
}

// giveUp decides what follows a failed model call. When the request itself
// is over, because the person left or the server is stopping, there is
// nobody to answer and it returns that error. Otherwise it logs the failure
// and returns the note that goes out with the rules' answer. A panic is
// logged in both cases: the mistake is there whether or not somebody still
// waits for the answer.
func (f *Fallback) giveUp(ctx context.Context, call string, failure error) (learning.Provenance, error) {
	c, crashed := errors.AsType[*crash](failure)
	if err := ctx.Err(); err != nil {
		if crashed {
			f.log.LogAttrs(ctx, slog.LevelError, "the model panicked as the request ended",
				slog.String("call", call), slog.Any("error", failure), slog.String("stack", string(c.stack)))
		}
		return learning.Provenance{}, err
	}
	reason := reasonOf(failure)
	level := slog.LevelWarn
	attrs := []slog.Attr{slog.String("call", call), slog.String("reason", string(reason)), slog.Any("error", failure)}
	if crashed {
		level = slog.LevelError // somebody has to look at this one
		attrs = append(attrs, slog.String("stack", string(c.stack)))
	} else if reason == NotConfigured {
		level = slog.LevelDebug // not news: it was said once at start-up
	}
	f.log.LogAttrs(ctx, level, "the model gave no answer, the rules take over", attrs...)
	return learning.Provenance{Source: learning.FromRules, Notice: notice(reason, f.timeout)}, nil
}
