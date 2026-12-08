package advisor_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

const limit = 20 * time.Second

var quiet = slog.New(slog.DiscardHandler)

var project = learning.Project{Description: "A service in Golang with Redis."}

func TestFallbackKeepsAModelAnswer(t *testing.T) {
	t.Parallel()
	c := load(t)
	by := learning.Provenance{Source: learning.FromModel, Model: "a-model"}
	m := &model{
		reading:  learning.Interpretation{Title: "Rate limiter", Targets: []learning.Target{{Skill: id(t, c, "Redis"), Level: catalog.Advanced}}, By: by},
		briefing: learning.Briefing{Focus: "Interfaces.", By: by},
	}
	rules := &model{}
	f := advisor.NewFallback(m, rules, limit, quiet)

	reading, err := f.Interpret(t.Context(), project)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	if reading.Title != "Rate limiter" || reading.By != by {
		t.Errorf("Interpret() = %+v, want the model's answer as it was", reading)
	}
	briefing, err := f.Brief(t.Context(), learning.BriefRequest{})
	if err != nil {
		t.Fatalf("Brief() error: %v", err)
	}
	if briefing.Focus != "Interfaces." || briefing.By != by {
		t.Errorf("Brief() = %+v, want the model's answer as it was", briefing)
	}
	if rules.calls != 0 {
		t.Errorf("the rules were asked %d times while the model answered", rules.calls)
	}
}

func TestFallbackAnswersFromRulesWhenTheModelFails(t *testing.T) {
	t.Parallel()
	c := load(t)
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}

	tests := []struct {
		name   string
		err    error
		reason advisor.Reason // as the log names it
		want   string         // part of the notice
	}{
		{"no key", &advisor.Failure{Reason: advisor.NotConfigured}, advisor.NotConfigured, "No language model is configured"},
		{"rate limited", &advisor.Failure{Reason: advisor.RateLimited, Err: errors.New("429")}, advisor.RateLimited, "rate limited"},
		{"provider trouble", &advisor.Failure{Reason: advisor.Overloaded}, advisor.Overloaded, "having trouble"},
		{"request turned down", &advisor.Failure{Reason: advisor.Rejected}, advisor.Rejected, "turned the request down"},
		{"model declined", &advisor.Failure{Reason: advisor.Refused}, advisor.Refused, "declined to answer"},
		{"answer out of shape", &advisor.Failure{Reason: advisor.Unusable}, advisor.Unusable, "could not be used"},
		{"a timeout reported by the model's client", &advisor.Failure{Reason: advisor.TimedOut}, advisor.TimedOut, "did not answer within 20s"},
		{"a deadline nobody sorted", context.DeadlineExceeded, advisor.TimedOut, "did not answer within 20s"},
		{"an error nobody sorted", errors.New("connection reset"), advisor.Unreachable, "could not be reached"},
		{"a sorted error that was wrapped", errors.Join(errors.New("while asking"), &advisor.Failure{Reason: advisor.RateLimited}), advisor.RateLimited, "rate limited"},
		{"a failure that is a nil pointer", (*advisor.Failure)(nil), advisor.Unreachable, "could not be reached"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			m := &model{err: tt.err}
			f := advisor.NewFallback(m, advisor.NewRules(c), limit, slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})))

			reading, err := f.Interpret(t.Context(), project)
			if err != nil {
				t.Fatalf("Interpret() error: %v", err)
			}
			if len(reading.Targets) != 2 {
				t.Errorf("Interpret() found %d skills, want the two the rules find", len(reading.Targets))
			}
			if reading.By.Source != learning.FromRules || reading.By.Model != "" || !strings.Contains(reading.By.Notice, tt.want) {
				t.Errorf("Interpret() is signed %+v, want the rules and a notice with %q", reading.By, tt.want)
			}

			briefing, err := f.Brief(t.Context(), learning.BriefRequest{Step: step})
			if err != nil {
				t.Fatalf("Brief() error: %v", err)
			}
			if briefing.Focus == "" {
				t.Error("Brief() has no advice from the rules")
			}
			if briefing.By.Source != learning.FromRules || !strings.Contains(briefing.By.Notice, tt.want) {
				t.Errorf("Brief() is signed %+v, want the rules and a notice with %q", briefing.By, tt.want)
			}
			// A failure is written down once for each call, with its
			// reason, whatever shape the error has.
			if got := strings.Count(out.String(), "reason="+string(tt.reason)+" "); got != 2 || strings.Count(out.String(), "\n") != 2 {
				t.Errorf("the log names the reason %s %d times, want once on each of 2 lines:\n%s", tt.reason, got, out.String())
			}
			if m.calls != 2 {
				t.Errorf("the model was asked %d times, want once for each question", m.calls)
			}
		})
	}
}

func TestFallbackStopsWaitingForAModel(t *testing.T) {
	t.Parallel()
	c := load(t)
	// Inside the bubble the clock is a fake one: the twenty seconds pass
	// as soon as everything is waiting for them.
	synctest.Test(t, func(t *testing.T) {
		m := &model{hang: true}
		f := advisor.NewFallback(m, advisor.NewRules(c), limit, quiet)

		start := time.Now()
		reading, err := f.Interpret(t.Context(), project)
		if err != nil {
			t.Fatalf("Interpret() error: %v", err)
		}
		if waited := time.Since(start); waited != limit {
			t.Errorf("Interpret() waited %s for the model, want %s", waited, limit)
		}
		if reading.By.Source != learning.FromRules || !strings.Contains(reading.By.Notice, "did not answer within 20s") {
			t.Errorf("Interpret() is signed %+v, want the rules and a notice about the time limit", reading.By)
		}

		briefing, err := f.Brief(t.Context(), learning.BriefRequest{Step: planner.Step{Skill: id(t, c, "Golang"), To: catalog.Advanced}})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if briefing.By.Source != learning.FromRules || !strings.Contains(briefing.By.Notice, "did not answer within 20s") {
			t.Errorf("Brief() is signed %+v, want the rules and a notice about the time limit", briefing.By)
		}
	})
}

// When the time the model was given is up, the call timed out. A client
// that is cut off reports it in words of its own, and the adapter around it
// may sort those words under another reason: the clock decides, and both
// questions get the same limit.
func TestFallbackTimesOutByItsOwnClock(t *testing.T) {
	t.Parallel()
	c := load(t)
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}

	tests := []struct {
		name   string
		cutOff error // what the model returns once its time is up
	}{
		{"an error nobody sorted", errors.New("Post https://models.example/v1: context deadline exceeded")},
		{"sorted as a network error", &advisor.Failure{Reason: advisor.Unreachable, Err: errors.New("the connection was closed")}},
		{"sorted as a request turned down", &advisor.Failure{Reason: advisor.Rejected}},
		{"what the context says", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var out bytes.Buffer
				m := &model{hang: true, cutOff: tt.cutOff}
				f := advisor.NewFallback(m, advisor.NewRules(c), limit, slog.New(slog.NewTextHandler(&out, nil)))

				start := time.Now()
				reading, err := f.Interpret(t.Context(), project)
				if err != nil {
					t.Fatalf("Interpret() error: %v", err)
				}
				if waited := time.Since(start); waited != limit {
					t.Errorf("Interpret() waited %s for the model, want %s", waited, limit)
				}
				if !strings.Contains(reading.By.Notice, "did not answer within 20s") {
					t.Errorf("Interpret() says %q, want a notice about the time limit", reading.By.Notice)
				}

				start = time.Now()
				briefing, err := f.Brief(t.Context(), learning.BriefRequest{Step: step})
				if err != nil {
					t.Fatalf("Brief() error: %v", err)
				}
				if waited := time.Since(start); waited != limit {
					t.Errorf("Brief() waited %s for the model, want %s", waited, limit)
				}
				if !strings.Contains(briefing.By.Notice, "did not answer within 20s") {
					t.Errorf("Brief() says %q, want a notice about the time limit", briefing.By.Notice)
				}

				if got := strings.Count(out.String(), "reason=timeout"); got != 2 {
					t.Errorf("%d log lines give a timeout as the reason, want 2:\n%s", got, out.String())
				}
				// What the client said is kept for whoever reads the log.
				if tt.cutOff != nil && strings.Count(out.String(), tt.cutOff.Error()) != 2 {
					t.Errorf("the log does not keep the client's own words, %q:\n%s", tt.cutOff, out.String())
				}
			})
		})
	}
}

// A model that panics has failed. The person gets the answer of the rules,
// and the log gets the panic with the place it came from, as an error: it
// is a mistake in the program, and nobody would look for it under a warning.
func TestFallbackAnswersWhenTheModelPanics(t *testing.T) {
	t.Parallel()
	c := load(t)
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}

	for _, thrown := range []any{"index out of range", errors.New("a nil map was written to")} {
		t.Run(fmt.Sprint(thrown), func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			m := &model{panics: thrown}
			f := advisor.NewFallback(m, advisor.NewRules(c), limit, slog.New(slog.NewTextHandler(&out, nil)))

			reading, err := f.Interpret(t.Context(), project)
			if err != nil {
				t.Fatalf("Interpret() error: %v", err)
			}
			if len(reading.Targets) != 2 || reading.By.Source != learning.FromRules || !strings.Contains(reading.By.Notice, "could not be reached") {
				t.Errorf("Interpret() = %+v, want the two skills the rules find and a notice that the model was not reached", reading)
			}
			briefing, err := f.Brief(t.Context(), learning.BriefRequest{Step: step})
			if err != nil {
				t.Fatalf("Brief() error: %v", err)
			}
			if briefing.Focus == "" || briefing.By.Source != learning.FromRules || !strings.Contains(briefing.By.Notice, "could not be reached") {
				t.Errorf("Brief() = %+v, want the advice of the rules and a notice that the model was not reached", briefing)
			}

			lines := strings.Split(strings.TrimSpace(out.String()), "\n")
			if len(lines) != 2 {
				t.Fatalf("%d log lines for two calls that panicked, want 2:\n%s", len(lines), out.String())
			}
			for i, call := range []string{"call=interpret", "call=brief"} {
				for _, want := range []string{"level=ERROR", call, "panicked: " + fmt.Sprint(thrown), "stack=", "helpers_test.go"} {
					if !strings.Contains(lines[i], want) {
						t.Errorf("log line %d has no %q in it:\n%s", i+1, want, lines[i])
					}
				}
			}
		})
	}
}

// What the rules have to say about their own answer goes out with the
// reason the model did not give one.
func TestFallbackPassesOnWhatTheRulesSay(t *testing.T) {
	t.Parallel()
	c := load(t)
	f := advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(c), limit, quiet)

	long := learning.Project{Description: "python java kotlin golang php ruby rust elixir scala clojure docker kubernetes terraform redis"}
	reading, err := f.Interpret(t.Context(), long)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	want := learning.Provenance{
		Source: learning.FromRules,
		Notice: "No language model is configured, so this comes from the catalog's rules. The description mentions 14 skills, and the first 8 were taken.",
	}
	if reading.By != want || len(reading.Targets) != 8 {
		t.Errorf("Interpret() found %d skills, signed %+v; want 8, signed %+v", len(reading.Targets), reading.By, want)
	}

	// Rules with nothing to add leave the reason as it is.
	reading, err = f.Interpret(t.Context(), project)
	want.Notice = "No language model is configured, so this comes from the catalog's rules."
	if err != nil || reading.By != want {
		t.Errorf("Interpret() is signed %+v, %v; want %+v", reading.By, err, want)
	}
}

func TestFallbackDoesNotAnswerARequestThatIsOver(t *testing.T) {
	t.Parallel()

	t.Run("the person closed the page", func(t *testing.T) {
		t.Parallel()
		rules := &model{}
		f := advisor.NewFallback(&model{hang: true}, rules, limit, quiet)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := f.Interpret(ctx, project); !errors.Is(err, context.Canceled) {
			t.Errorf("Interpret() error = %v, want context.Canceled", err)
		}
		if _, err := f.Brief(ctx, learning.BriefRequest{}); !errors.Is(err, context.Canceled) {
			t.Errorf("Brief() error = %v, want context.Canceled", err)
		}
		if rules.calls != 0 {
			t.Errorf("the rules were asked %d times for a request that was over", rules.calls)
		}
	})

	// A panic on the way out is a mistake like any other. Nobody waits for
	// the answer, and the log still gets the panic and the place it came
	// from.
	t.Run("the model panics as the person leaves", func(t *testing.T) {
		t.Parallel()
		var out bytes.Buffer
		rules := &model{}
		f := advisor.NewFallback(&model{panics: "index out of range"}, rules, limit, slog.New(slog.NewTextHandler(&out, nil)))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := f.Interpret(ctx, project); !errors.Is(err, context.Canceled) {
			t.Errorf("Interpret() error = %v, want context.Canceled", err)
		}
		if rules.calls != 0 {
			t.Errorf("the rules were asked %d times for a request that was over", rules.calls)
		}
		line := out.String()
		if strings.Count(line, "\n") != 1 {
			t.Fatalf("the log has %d lines for one call that panicked, want 1:\n%s", strings.Count(line, "\n"), line)
		}
		for _, want := range []string{"level=ERROR", "call=interpret", "panicked: index out of range", "stack=", "helpers_test.go"} {
			if !strings.Contains(line, want) {
				t.Errorf("the log line has no %q in it:\n%s", want, line)
			}
		}
	})

	// A request with less time than the model is given ends on its own
	// deadline. That is the request running out, not the model.
	t.Run("the request ran out of time", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			rules := &model{}
			f := advisor.NewFallback(&model{hang: true}, rules, limit, quiet)

			ctx, cancel := context.WithTimeout(t.Context(), limit/2)
			defer cancel()

			if _, err := f.Interpret(ctx, project); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Interpret() error = %v, want context.DeadlineExceeded", err)
			}
			if _, err := f.Brief(ctx, learning.BriefRequest{}); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Brief() error = %v, want context.DeadlineExceeded", err)
			}
			if rules.calls != 0 {
				t.Errorf("the rules were asked %d times for a request that was over", rules.calls)
			}
		})
	})
}

// The time limit is the model's. The rules answer within the request, which
// goes on after the model has used its time up.
func TestFallbackGivesTheRulesTheRequestItself(t *testing.T) {
	t.Parallel()
	c := load(t)
	synctest.Test(t, func(t *testing.T) {
		rules := &model{
			reading:  learning.Interpretation{Targets: []learning.Target{{Skill: id(t, c, "Redis"), Level: catalog.Intermediate}}},
			briefing: learning.Briefing{Focus: "From the rules."},
		}
		f := advisor.NewFallback(&model{hang: true}, rules, limit, quiet)

		if _, err := f.Interpret(t.Context(), project); err != nil || rules.over != nil {
			t.Errorf("Interpret(): error %v, and the rules were asked with a context that said %v", err, rules.over)
		}
		if _, err := f.Brief(t.Context(), learning.BriefRequest{}); err != nil || rules.over != nil {
			t.Errorf("Brief(): error %v, and the rules were asked with a context that said %v", err, rules.over)
		}
		if rules.calls != 2 {
			t.Errorf("the rules were asked %d times, want once for each question", rules.calls)
		}
	})
}

// An answer with nothing in it is no answer: the rules get to try.
func TestFallbackTakesAnEmptyAnswerForAFailure(t *testing.T) {
	t.Parallel()
	c := load(t)
	by := learning.Provenance{Source: learning.FromModel, Model: "a-model"}
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}

	var out bytes.Buffer
	m := &model{
		reading:  learning.Interpretation{Title: "A title and no skills", By: by},
		briefing: learning.Briefing{Focus: " \n", By: by},
	}
	f := advisor.NewFallback(m, advisor.NewRules(c), limit, slog.New(slog.NewTextHandler(&out, nil)))

	reading, err := f.Interpret(t.Context(), project)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	if len(reading.Targets) != 2 || reading.By.Source != learning.FromRules || !strings.Contains(reading.By.Notice, "could not be used") {
		t.Errorf("Interpret() = %+v, want the two skills the rules find and a notice that says why", reading)
	}
	briefing, err := f.Brief(t.Context(), learning.BriefRequest{Step: step})
	if err != nil {
		t.Fatalf("Brief() error: %v", err)
	}
	if briefing.Focus == "" || briefing.By.Source != learning.FromRules || !strings.Contains(briefing.By.Notice, "could not be used") {
		t.Errorf("Brief() = %+v, want the advice of the rules and a notice that says why", briefing)
	}
	if got := strings.Count(out.String(), "reason=unusable"); got != 2 {
		t.Errorf("%d log lines name the reason, want 2:\n%s", got, out.String())
	}

	// White space, empty lines and bytes that are no text are nothing as
	// well: the service would turn such an answer down.
	for _, empty := range []learning.Briefing{
		{Practice: []string{" ", ""}, By: by},
		{DoneWhen: []string{"\n"}, By: by},
		{Focus: "\x00\xff", Practice: []string{"\t"}, By: by},
	} {
		m.briefing = empty
		got, err := f.Brief(t.Context(), learning.BriefRequest{Step: step})
		if err != nil || got.Focus == "" || got.By.Source != learning.FromRules || !strings.Contains(got.By.Notice, "could not be used") {
			t.Errorf("Brief() after the answer %+v = %+v, %v, want the advice of the rules", empty, got, err)
		}
	}

	// One line of advice is an answer.
	for _, briefing := range []learning.Briefing{
		{Practice: []string{"Build a command-line tool."}, By: by},
		{DoneWhen: []string{"Your tests pass."}, By: by},
	} {
		m.briefing = briefing
		if got, err := f.Brief(t.Context(), learning.BriefRequest{Step: step}); err != nil || got.By != by {
			t.Errorf("Brief() = %+v, %v, want the model's short answer as it was", got, err)
		}
	}
}

func TestNewFallback(t *testing.T) {
	t.Parallel()
	c := load(t)

	t.Run("without a log", func(t *testing.T) {
		t.Parallel()
		f := advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(c), limit, nil)
		if _, err := f.Interpret(t.Context(), project); err != nil {
			t.Errorf("Interpret() error: %v", err)
		}
	})

	// A service that cannot answer its first question is stopped while it
	// is being put together.
	refused := func(t *testing.T, what string, build func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("NewFallback() %s did not panic", what)
			}
		}()
		build()
	}
	t.Run("without time for the model", func(t *testing.T) {
		t.Parallel()
		for _, timeout := range []time.Duration{0, -time.Second} {
			refused(t, "with a timeout of "+timeout.String(), func() {
				advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(c), timeout, quiet)
			})
		}
	})
	t.Run("without a model or without rules", func(t *testing.T) {
		t.Parallel()
		refused(t, "without a model", func() { advisor.NewFallback(nil, advisor.NewRules(c), limit, quiet) })
		refused(t, "without rules", func() { advisor.NewFallback(advisor.Unconfigured{}, nil, limit, quiet) })
	})

	t.Run("a limit shorter than a second is named as it is", func(t *testing.T) {
		t.Parallel()
		short := 400 * time.Millisecond
		f := advisor.NewFallback(&model{err: context.DeadlineExceeded}, advisor.NewRules(c), short, quiet)
		reading, err := f.Interpret(t.Context(), project)
		if err != nil || !strings.Contains(reading.By.Notice, "did not answer within 400ms") {
			t.Errorf("Interpret() notice = %q, %v, want the limit of 400ms in it", reading.By.Notice, err)
		}
	})
}

func TestFallbackReportsWhatTheRulesCannotDo(t *testing.T) {
	t.Parallel()
	c := load(t)
	f := advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(c), limit, quiet)

	// The rules have no advice for a step that leads to no level.
	briefing, err := f.Brief(t.Context(), learning.BriefRequest{})
	if err == nil {
		t.Error("Brief() for a step the rules cannot explain: no error")
	}
	if !reflect.DeepEqual(briefing, learning.Briefing{}) {
		t.Errorf("Brief() returned %+v with its error, want nothing", briefing)
	}

	// Rules that fail where these cannot: nothing of what they returned,
	// and nothing of the note that was to go out with it, comes back.
	broken := &model{
		err:      errors.New("the rules broke"),
		reading:  learning.Interpretation{Title: "Half an answer"},
		briefing: learning.Briefing{Focus: "Half an answer."},
	}
	f = advisor.NewFallback(advisor.Unconfigured{}, broken, limit, quiet)
	reading, err := f.Interpret(t.Context(), project)
	if !errors.Is(err, broken.err) || !reflect.DeepEqual(reading, learning.Interpretation{}) {
		t.Errorf("Interpret() = %+v, %v, want the error of the rules and nothing else", reading, err)
	}
	briefing, err = f.Brief(t.Context(), learning.BriefRequest{})
	if !errors.Is(err, broken.err) || !reflect.DeepEqual(briefing, learning.Briefing{}) {
		t.Errorf("Brief() = %+v, %v, want the error of the rules and nothing else", briefing, err)
	}
}

// A service that was started without a key has a model that says so, for
// both questions: the reason decides what the person is told and whether
// the log warns.
func TestUnconfigured(t *testing.T) {
	t.Parallel()
	_, err := advisor.Unconfigured{}.Interpret(t.Context(), project)
	if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.NotConfigured {
		t.Errorf("Interpret() error = %v, want a Failure that says no model is configured", err)
	}
	_, err = advisor.Unconfigured{}.Brief(t.Context(), learning.BriefRequest{})
	if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.NotConfigured {
		t.Errorf("Brief() error = %v, want a Failure that says no model is configured", err)
	}
}

func TestFallbackLogsAFailureOnceWithoutTheQuestion(t *testing.T) {
	t.Parallel()
	c := load(t)
	var out bytes.Buffer
	log := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	secret := learning.Project{Title: "Project Nightjar", Description: "Golang for the Nightjar launch."}

	f := advisor.NewFallback(&model{err: &advisor.Failure{Reason: advisor.RateLimited, Err: errors.New("status 429")}}, advisor.NewRules(c), limit, log)
	if _, err := f.Interpret(t.Context(), secret); err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	line := out.String()
	for _, want := range []string{"level=WARN", "call=interpret", "reason=rate_limited", "status 429"} {
		if !strings.Contains(line, want) {
			t.Errorf("the log line %q, want %q in it", line, want)
		}
	}
	if strings.Contains(line, "Nightjar") {
		t.Errorf("the log line %q repeats what the person wrote", line)
	}
	if n := strings.Count(line, "\n"); n != 1 {
		t.Errorf("%d log lines for one failure, want 1", n)
	}

	// The line says which of the two questions failed.
	out.Reset()
	if _, err := f.Brief(t.Context(), learning.BriefRequest{Goal: "Project Nightjar", Step: planner.Step{Skill: id(t, c, "Golang"), To: catalog.Beginner}}); err != nil {
		t.Fatalf("Brief() error: %v", err)
	}
	line = out.String()
	for _, want := range []string{"level=WARN", "call=brief", "reason=rate_limited", "status 429"} {
		if !strings.Contains(line, want) {
			t.Errorf("the log line %q, want %q in it", line, want)
		}
	}
	if strings.Contains(line, "Nightjar") || strings.Count(line, "\n") != 1 {
		t.Errorf("the log of a failed Brief() is %q, want one line without the person's words", line)
	}

	// Not in parallel: it writes to the log its parent reads.
	t.Run("a service without a key does not warn on every question", func(t *testing.T) {
		out.Reset()
		f := advisor.NewFallback(advisor.Unconfigured{}, advisor.NewRules(c), limit, log)
		if _, err := f.Interpret(t.Context(), secret); err != nil {
			t.Fatalf("Interpret() error: %v", err)
		}
		if _, err := f.Brief(t.Context(), learning.BriefRequest{Step: planner.Step{Skill: id(t, c, "Golang"), To: catalog.Beginner}}); err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if len(lines) != 2 {
			t.Fatalf("%d log lines for two questions, want 2:\n%s", len(lines), out.String())
		}
		for i, call := range []string{"call=interpret", "call=brief"} {
			if !strings.Contains(lines[i], "level=DEBUG") || !strings.Contains(lines[i], "reason=not_configured") || !strings.Contains(lines[i], call) {
				t.Errorf("the log line %q, want a debug line with %s that names the reason", lines[i], call)
			}
		}
	})
}

func TestFailure(t *testing.T) {
	t.Parallel()
	cause := errors.New("status 529")
	err := error(&advisor.Failure{Reason: advisor.Overloaded, Err: cause})

	if !errors.Is(err, cause) {
		t.Error("a Failure does not unwrap to its cause")
	}
	if got, want := err.Error(), "advisor: the model gave no answer (overloaded): status 529"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if got, want := (&advisor.Failure{Reason: advisor.Refused}).Error(), "advisor: the model gave no answer (refused)"; got != want {
		t.Errorf("Error() without a cause = %q, want %q", got, want)
	}
}

func TestFaults(t *testing.T) {
	t.Parallel()
	by := learning.Provenance{Source: learning.FromModel, Model: "a-model"}
	m := &model{reading: learning.Interpretation{Title: "Rate limiter", By: by}, briefing: learning.Briefing{Focus: "Interfaces.", By: by}}
	faults := advisor.NewFaults(m)

	if r := faults.Simulating(); r != "" {
		t.Fatalf("a new Faults simulates %q, want nothing", r)
	}
	if got, err := faults.Interpret(t.Context(), project); err != nil || got.Title != "Rate limiter" {
		t.Errorf("Interpret() = %+v, %v, want the model's answer", got, err)
	}
	if got, err := faults.Brief(t.Context(), learning.BriefRequest{}); err != nil || got.Focus != "Interfaces." {
		t.Errorf("Brief() = %+v, %v, want the model's answer", got, err)
	}

	faults.Simulate(advisor.TimedOut)
	if r := faults.Simulating(); r != advisor.TimedOut {
		t.Errorf("Simulating() = %q, want %q", r, advisor.TimedOut)
	}
	// The cause says the failure was made up, so that nobody goes looking
	// for it at the provider.
	const made = "advisor: the model gave no answer (timeout): simulated for a demonstration"
	_, err := faults.Interpret(t.Context(), project)
	if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.TimedOut || err.Error() != made {
		t.Errorf("Interpret() error = %v, want %q", err, made)
	}
	_, err = faults.Brief(t.Context(), learning.BriefRequest{})
	if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.TimedOut || err.Error() != made {
		t.Errorf("Brief() error = %v, want %q", err, made)
	}
	if m.calls != 2 {
		t.Errorf("the model was asked %d times, want 2: a simulated failure must not reach it", m.calls)
	}

	faults.Simulate("")
	if _, err := faults.Interpret(t.Context(), project); err != nil {
		t.Errorf("Interpret() after the simulation ended error: %v", err)
	}
}

// The demo controls and the requests they change run at the same time. The
// race detector is what this test is for.
func TestFaultsWhileRequestsRun(t *testing.T) {
	t.Parallel()
	by := learning.Provenance{Source: learning.FromModel, Model: "a-model"}
	faults := advisor.NewFaults(&hands{briefing: learning.Briefing{Focus: "Interfaces.", By: by}})

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				faults.Simulate(advisor.Overloaded)
				faults.Simulate("")
			}
		})
		wg.Go(func() {
			for range 50 {
				_ = faults.Simulating()
				if _, err := faults.Brief(t.Context(), learning.BriefRequest{}); err != nil {
					if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.Overloaded {
						t.Errorf("Brief() error = %v, want the simulated failure or none", err)
					}
				}
				if _, err := faults.Interpret(t.Context(), project); err != nil {
					if f, ok := errors.AsType[*advisor.Failure](err); !ok || f.Reason != advisor.Overloaded {
						t.Errorf("Interpret() error = %v, want the simulated failure or none", err)
					}
				}
			}
		})
	}
	wg.Wait()
}

func TestFaultsBehindAFallback(t *testing.T) {
	t.Parallel()
	c := load(t)
	by := learning.Provenance{Source: learning.FromModel, Model: "a-model"}
	faults := advisor.NewFaults(&model{reading: learning.Interpretation{
		Title:   "From the model",
		Targets: []learning.Target{{Skill: id(t, c, "Redis"), Level: catalog.Advanced}},
		By:      by,
	}})
	f := advisor.NewFallback(faults, advisor.NewRules(c), limit, quiet)

	faults.Simulate(advisor.Overloaded)
	got, err := f.Interpret(t.Context(), project)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	if got.By.Source != learning.FromRules || !strings.Contains(got.By.Notice, "having trouble") {
		t.Errorf("Interpret() is signed %+v, want the rules and a notice about the provider", got.By)
	}

	faults.Simulate("")
	got, err = f.Interpret(t.Context(), project)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	if got.By != by {
		t.Errorf("Interpret() is signed %+v, want the model again", got.By)
	}
}
