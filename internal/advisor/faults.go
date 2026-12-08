package advisor

import (
	"context"
	"errors"
	"sync"

	"github.com/williangf/skillpath/internal/learning"
)

// Faults stands in front of a model and makes its calls fail on request.
//
// It is there to show and to test what the service does when a model call
// fails. Only the failure is made up: what happens after it is the code
// that runs when a real call fails.
type Faults struct {
	next learning.Advisor

	mu     sync.Mutex
	reason Reason // empty when calls go through
}

var _ learning.Advisor = (*Faults)(nil)

// errSimulated marks a failure that [Faults] made up.
var errSimulated = errors.New("simulated for a demonstration")

// NewFaults returns an advisor that passes every call on to next until it
// is told to fail.
func NewFaults(next learning.Advisor) *Faults {
	return &Faults{next: next}
}

// Simulate makes every call fail with a reason from now on. An empty reason
// lets calls through again.
func (f *Faults) Simulate(r Reason) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reason = r
}

// Simulating returns the reason calls fail with, or an empty one when they
// go through.
func (f *Faults) Simulating() Reason {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reason
}

// Interpret fails when a failure is being simulated and asks the model
// otherwise.
func (f *Faults) Interpret(ctx context.Context, project learning.Project) (learning.Interpretation, error) {
	if r := f.Simulating(); r != "" {
		return learning.Interpretation{}, &Failure{Reason: r, Err: errSimulated}
	}
	return f.next.Interpret(ctx, project)
}

// Brief fails when a failure is being simulated and asks the model
// otherwise.
func (f *Faults) Brief(ctx context.Context, req learning.BriefRequest) (learning.Briefing, error) {
	if r := f.Simulating(); r != "" {
		return learning.Briefing{}, &Failure{Reason: r, Err: errSimulated}
	}
	return f.next.Brief(ctx, req)
}
