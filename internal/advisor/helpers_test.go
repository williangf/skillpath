package advisor_test

import (
	"context"
	"testing"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
)

func load(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error: %v", err)
	}
	return c
}

func id(t *testing.T, c *catalog.Catalog, name string) catalog.SkillID {
	t.Helper()
	s, ok := c.Lookup(name)
	if !ok {
		t.Fatalf("the catalog has no skill called %q", name)
	}
	return s.ID
}

// hands is an advisor that hands out the same answers to any number of
// callers at once. It keeps no count, so it has nothing to guard.
type hands struct {
	reading  learning.Interpretation
	briefing learning.Briefing
}

func (h *hands) Interpret(context.Context, learning.Project) (learning.Interpretation, error) {
	return h.reading, nil
}

func (h *hands) Brief(context.Context, learning.BriefRequest) (learning.Briefing, error) {
	return h.briefing, nil
}

// model is an advisor that does what a test tells it to and counts how
// often it was asked. It is for one caller at a time.
type model struct {
	reading  learning.Interpretation
	briefing learning.Briefing
	err      error
	hang     bool  // wait for the request to end, as a model that never answers does
	cutOff   error // what a model that hangs makes of being cut off; nil for what the context says
	panics   any   // when not nil, what the model panics with

	calls int
	over  error // what the context said when the last question came in
}

func (m *model) Interpret(ctx context.Context, _ learning.Project) (learning.Interpretation, error) {
	if err := m.asked(ctx); err != nil {
		return learning.Interpretation{}, err
	}
	return m.reading, m.err
}

func (m *model) Brief(ctx context.Context, _ learning.BriefRequest) (learning.Briefing, error) {
	if err := m.asked(ctx); err != nil {
		return learning.Briefing{}, err
	}
	return m.briefing, m.err
}

// asked is what happens when a question comes in, before any answer.
func (m *model) asked(ctx context.Context) error {
	m.calls++
	m.over = ctx.Err()
	if m.panics != nil {
		panic(m.panics)
	}
	if !m.hang {
		return nil
	}
	<-ctx.Done()
	if m.cutOff != nil {
		return m.cutOff
	}
	return ctx.Err()
}
