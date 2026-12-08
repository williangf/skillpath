package advisor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/williangf/skillpath/internal/learning"
)

// Reason says why a model gave no usable answer.
type Reason string

// The ways a model call can fail, sorted by what can be done about them.
const (
	NotConfigured Reason = "not_configured" // the service was started without a key
	TimedOut      Reason = "timeout"        // no answer within the time limit
	RateLimited   Reason = "rate_limited"   // the provider asks to slow down
	Overloaded    Reason = "overloaded"     // the provider is having trouble
	Rejected      Reason = "rejected"       // the provider turned the request down: the key, the model or the request itself
	Refused       Reason = "refused"        // the model declined to answer
	Unusable      Reason = "unusable"       // the answer was cut short or did not have the agreed shape
	Unreachable   Reason = "unreachable"    // the network, or anything else
)

// Failure is an error from a model together with its [Reason].
type Failure struct {
	Reason Reason
	Err    error // the cause, for the log; may be nil
}

// Error names the reason and, when there is one, the cause. A nil failure
// that found its way into an error names neither, and does not panic: it is
// read by the code that deals with failures.
func (f *Failure) Error() string {
	switch {
	case f == nil:
		return "advisor: the model gave no answer"
	case f.Err == nil:
		return fmt.Sprintf("advisor: the model gave no answer (%s)", f.Reason)
	}
	return fmt.Sprintf("advisor: the model gave no answer (%s): %v", f.Reason, f.Err)
}

// Unwrap returns the cause, which may be nil.
func (f *Failure) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Err
}

// reasonOf sorts an error from a model into a [Reason].
func reasonOf(err error) Reason {
	if f, ok := errors.AsType[*Failure](err); ok {
		if f == nil {
			return Unreachable // a nil pointer in an error says nothing
		}
		return f.Reason
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return TimedOut
	}
	return Unreachable
}

// notice says, in words for the person looking at an answer, why it did not
// come from a model.
func notice(r Reason, limit time.Duration) string {
	const instead = " This comes from the catalog's rules instead."
	switch r {
	case NotConfigured:
		return "No language model is configured, so this comes from the catalog's rules."
	case TimedOut:
		return fmt.Sprintf("The model did not answer within %s.", limit) + instead
	case RateLimited:
		return "The model is rate limited right now." + instead
	case Overloaded:
		return "The model's service is having trouble right now." + instead
	case Rejected:
		return "The model's service turned the request down; the server log says why." + instead
	case Refused:
		return "The model declined to answer." + instead
	case Unusable:
		return "The model's answer could not be used." + instead
	default:
		return "The model could not be reached." + instead
	}
}

// Unconfigured is the model of a service that was started without a key:
// every call fails with [NotConfigured]. Behind a [Fallback] that makes the
// rules answer, and say why, through the same path a real failure takes.
type Unconfigured struct{}

var _ learning.Advisor = Unconfigured{}

// Interpret always fails.
func (Unconfigured) Interpret(context.Context, learning.Project) (learning.Interpretation, error) {
	return learning.Interpretation{}, &Failure{Reason: NotConfigured}
}

// Brief always fails.
func (Unconfigured) Brief(context.Context, learning.BriefRequest) (learning.Briefing, error) {
	return learning.Briefing{}, &Failure{Reason: NotConfigured}
}
