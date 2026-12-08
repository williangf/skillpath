package store

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// querier is what reading takes, from *sql.DB and from *sql.Tx alike.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// collect runs a query and turns every row into a value.
func collect[T any](ctx context.Context, q querier, scan func(*sql.Rows) (T, error), query string, args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// load reads a profile and everything that belongs to it.
func load(ctx context.Context, q querier, id uuid.UUID) (learning.Profile, error) {
	p := learning.Profile{ID: id}
	var created, updated string
	err := q.QueryRowContext(ctx, `SELECT name, headline, created, updated FROM profiles WHERE id = ?`, id.String()).
		Scan(&p.Name, &p.Headline, &created, &updated)
	if err != nil {
		return learning.Profile{}, err
	}
	if p.Created, err = parseInstant(created); err != nil {
		return learning.Profile{}, err
	}
	if p.Updated, err = parseInstant(updated); err != nil {
		return learning.Profile{}, err
	}

	p.Skills, err = collect(ctx, q, scanKnown,
		`SELECT skill_id, level, years FROM profile_skills WHERE profile_id = ? ORDER BY position`, id.String())
	if err != nil {
		return learning.Profile{}, fmt.Errorf("reading skills: %w", err)
	}
	if p.Goal, err = loadGoal(ctx, q, id.String()); err != nil {
		return learning.Profile{}, fmt.Errorf("reading the goal: %w", err)
	}
	return p, nil
}

// loadGoal reads the goal of a profile, or returns nil when it has none.
func loadGoal(ctx context.Context, q querier, id string) (*learning.Goal, error) {
	var (
		g                      learning.Goal
		set, deadline, planned string
		paceMinutes            int64
		paceDays               uint8
		dropped, pinned, plan  string
		kind, source           string
	)
	err := q.QueryRowContext(ctx, `
		SELECT kind, preset, title, description, set_at, pace_minutes, pace_days, deadline,
		       source, model, notice, dropped, pinned, plan, planned
		FROM goals WHERE profile_id = ?`, id).
		Scan(&kind, &g.Preset, &g.Title, &g.Description, &set, &paceMinutes, &paceDays, &deadline,
			&source, &g.By.Model, &g.By.Notice, &dropped, &pinned, &plan, &planned)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	g.Kind, g.By.Source = learning.GoalKind(kind), learning.Source(source)
	g.Pace = planner.Pace{PerDay: minutes(paceMinutes), Days: planner.Weekdays(paceDays)}
	if g.Set, err = parseInstant(set); err != nil {
		return nil, err
	}
	if g.Deadline, err = parseDay(deadline); err != nil {
		return nil, err
	}
	if g.Planned, err = parseDay(planned); err != nil {
		return nil, err
	}
	if g.Dropped, err = decodeList[catalog.SkillID](dropped); err != nil {
		return nil, fmt.Errorf("skills left out: %w", err)
	}
	if g.First, err = decodeList[catalog.SkillID](pinned); err != nil {
		return nil, fmt.Errorf("pinned skills: %w", err)
	}
	if g.Plan, err = decodePlan(plan); err != nil {
		return nil, fmt.Errorf("recorded plan: %w", err)
	}

	g.Targets, err = collect(ctx, q, scanTarget,
		`SELECT skill_id, level, added, reason FROM goal_targets WHERE profile_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("targets: %w", err)
	}
	g.Sessions, err = collect(ctx, q, scanSession,
		`SELECT day, skill_id, minutes, note FROM sessions WHERE profile_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("sessions: %w", err)
	}
	g.Done, err = collect(ctx, q, scanCompletion, `
		SELECT skill_id, from_level, to_level, day, spent_minutes, planned_minutes
		FROM completions WHERE profile_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("finished steps: %w", err)
	}
	g.Events, err = collect(ctx, q, scanEvent,
		`SELECT at, kind, summary, details FROM events WHERE profile_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("history: %w", err)
	}
	g.Briefs, err = collect(ctx, q, scanBriefing, `
		SELECT skill_id, from_level, to_level, focus, practice, done_when, basis, source, model, notice, at
		FROM briefings WHERE profile_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("briefings: %w", err)
	}
	return &g, nil
}

// saveParts writes everything that hangs off a profile's own row.
//
// It replaces what is there. A profile is small and is always read and
// changed as a whole, so writing it as a whole keeps the code free of the
// bookkeeping that tracking each list's changes would take. The cost is a
// few hundred short inserts for a profile with a long history.
func saveParts(ctx context.Context, tx *sql.Tx, p *learning.Profile) error {
	id := p.ID.String()
	if _, err := tx.ExecContext(ctx, `DELETE FROM profile_skills WHERE profile_id = ?`, id); err != nil {
		return err
	}
	// Deleting the goal deletes what refers to it: see ON DELETE CASCADE.
	if _, err := tx.ExecContext(ctx, `DELETE FROM goals WHERE profile_id = ?`, id); err != nil {
		return err
	}

	err := insert(ctx, tx, `INSERT INTO profile_skills (profile_id, position, skill_id, level, years) VALUES (?, ?, ?, ?, ?)`,
		p.Skills, func(i int, k learning.Known) ([]any, error) {
			return []any{id, i, k.Skill, k.Level.String(), k.Years}, nil
		})
	if err != nil || p.Goal == nil {
		return err
	}
	return saveGoal(ctx, tx, id, p.Goal)
}

func saveGoal(ctx context.Context, tx *sql.Tx, id string, g *learning.Goal) error {
	dropped, err := encodeList(g.Dropped)
	if err != nil {
		return err
	}
	pinned, err := encodeList(g.First)
	if err != nil {
		return err
	}
	plan, err := encodePlan(g.Plan)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO goals (profile_id, kind, preset, title, description, set_at, pace_minutes, pace_days, deadline,
		                   source, model, notice, dropped, pinned, plan, planned)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, string(g.Kind), g.Preset, g.Title, g.Description, instant(g.Set),
		wholeMinutes(g.Pace.PerDay), uint8(g.Pace.Days), g.Deadline.String(),
		string(g.By.Source), g.By.Model, g.By.Notice, dropped, pinned, plan, g.Planned.String())
	if err != nil {
		return err
	}

	err = insert(ctx, tx, `INSERT INTO goal_targets (profile_id, position, skill_id, level, added, reason) VALUES (?, ?, ?, ?, ?, ?)`,
		g.Targets, func(i int, t learning.Target) ([]any, error) {
			return []any{id, i, t.Skill, t.Level.String(), t.Added, t.Reason}, nil
		})
	if err != nil {
		return err
	}
	err = insert(ctx, tx, `INSERT INTO sessions (profile_id, position, day, skill_id, minutes, note) VALUES (?, ?, ?, ?, ?, ?)`,
		g.Sessions, func(i int, s learning.Session) ([]any, error) {
			return []any{id, i, s.Day.String(), s.Skill, wholeMinutes(s.Spent), s.Note}, nil
		})
	if err != nil {
		return err
	}
	err = insert(ctx, tx, `
		INSERT INTO completions (profile_id, position, skill_id, from_level, to_level, day, spent_minutes, planned_minutes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Done, func(i int, d learning.Completion) ([]any, error) {
			return []any{id, i, d.Skill, d.From.String(), d.To.String(), d.Day.String(), wholeMinutes(d.Spent), wholeMinutes(d.Planned)}, nil
		})
	if err != nil {
		return err
	}

	err = insert(ctx, tx, `INSERT INTO events (profile_id, position, at, kind, summary, details) VALUES (?, ?, ?, ?, ?, ?)`,
		g.Events, func(i int, e learning.Event) ([]any, error) {
			details, err := encodeList(e.Details)
			return []any{id, i, instant(e.At), string(e.Kind), e.Summary, details}, err
		})
	if err != nil {
		return err
	}
	return insert(ctx, tx, `
		INSERT INTO briefings (profile_id, position, skill_id, from_level, to_level, focus, practice, done_when, basis, source, model, notice, at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Briefs, func(i int, b learning.Briefing) ([]any, error) {
			practice, err := encodeList(b.Practice)
			if err != nil {
				return nil, err
			}
			done, err := encodeList(b.DoneWhen)
			return []any{id, i, b.Skill, b.From.String(), b.To.String(), b.Focus, practice, done, b.Basis,
				string(b.By.Source), b.By.Model, b.By.Notice, instant(b.At)}, err
		})
}

// insert runs one prepared INSERT for every item of a list. row gives the
// values of an item, or says why the item cannot be written.
func insert[T any](ctx context.Context, tx *sql.Tx, query string, items []T, row func(i int, item T) ([]any, error)) error {
	if len(items) == 0 {
		return nil
	}
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, item := range items {
		args, err := row(i, item)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, args...); err != nil {
			return err
		}
	}
	return nil
}

func scanSummary(rows *sql.Rows) (learning.Summary, error) {
	var (
		s           learning.Summary
		id, updated string
	)
	err := rows.Scan(&id, &s.Name, &s.Headline, &updated, &s.Goal, &s.Skills)
	if err != nil {
		return s, err
	}
	if s.ID, err = uuid.Parse(id); err != nil {
		return s, err
	}
	s.Updated, err = parseInstant(updated)
	return s, err
}

func scanKnown(rows *sql.Rows) (learning.Known, error) {
	var (
		k     learning.Known
		level string
	)
	err := rows.Scan(&k.Skill, &level, &k.Years)
	if err != nil {
		return k, err
	}
	k.Level, err = catalog.ParseLevel(level)
	return k, err
}

func scanTarget(rows *sql.Rows) (learning.Target, error) {
	var (
		t     learning.Target
		level string
	)
	err := rows.Scan(&t.Skill, &level, &t.Added, &t.Reason)
	if err != nil {
		return t, err
	}
	t.Level, err = catalog.ParseLevel(level)
	return t, err
}

func scanSession(rows *sql.Rows) (learning.Session, error) {
	var (
		s     learning.Session
		day   string
		spent int64
	)
	err := rows.Scan(&day, &s.Skill, &spent, &s.Note)
	if err != nil {
		return s, err
	}
	s.Spent = minutes(spent)
	s.Day, err = parseDay(day)
	return s, err
}

func scanCompletion(rows *sql.Rows) (learning.Completion, error) {
	var (
		d              learning.Completion
		from, to, day  string
		spent, planned int64
	)
	err := rows.Scan(&d.Skill, &from, &to, &day, &spent, &planned)
	if err != nil {
		return d, err
	}
	d.Spent, d.Planned = minutes(spent), minutes(planned)
	if d.From, err = catalog.ParseLevel(from); err != nil {
		return d, err
	}
	if d.To, err = catalog.ParseLevel(to); err != nil {
		return d, err
	}
	d.Day, err = parseDay(day)
	return d, err
}

func scanEvent(rows *sql.Rows) (learning.Event, error) {
	var (
		e                 learning.Event
		at, kind, details string
	)
	err := rows.Scan(&at, &kind, &e.Summary, &details)
	if err != nil {
		return e, err
	}
	e.Kind = learning.EventKind(kind)
	if e.Details, err = decodeList[string](details); err != nil {
		return e, err
	}
	e.At, err = parseInstant(at)
	return e, err
}

func scanBriefing(rows *sql.Rows) (learning.Briefing, error) {
	var (
		b                                    learning.Briefing
		from, to, practice, done, source, at string
	)
	err := rows.Scan(&b.Skill, &from, &to, &b.Focus, &practice, &done, &b.Basis, &source, &b.By.Model, &b.By.Notice, &at)
	if err != nil {
		return b, err
	}
	b.By.Source = learning.Source(source)
	if b.From, err = catalog.ParseLevel(from); err != nil {
		return b, err
	}
	if b.To, err = catalog.ParseLevel(to); err != nil {
		return b, err
	}
	if b.Practice, err = decodeList[string](practice); err != nil {
		return b, err
	}
	if b.DoneWhen, err = decodeList[string](done); err != nil {
		return b, err
	}
	b.At, err = parseInstant(at)
	return b, err
}

// The plan as it is kept in a column. A duration has no JSON form of its
// own, so the time left is written in minutes.
type planDoc struct {
	Steps       []stepDoc   `json:"steps"`
	LeftMinutes int64       `json:"left_minutes"`
	Finish      planner.Day `json:"finish"`
}

type stepDoc struct {
	Skill catalog.SkillID `json:"skill"`
	To    catalog.Level   `json:"to"`
}

func encodePlan(s planner.Snapshot) (string, error) {
	doc := planDoc{LeftMinutes: wholeMinutes(s.Left), Finish: s.Finish, Steps: make([]stepDoc, len(s.Steps))}
	for i, k := range s.Steps {
		doc.Steps[i] = stepDoc(k)
	}
	text, err := json.Marshal(doc)
	return string(text), err
}

func decodePlan(text string) (planner.Snapshot, error) {
	var doc planDoc
	if err := json.Unmarshal([]byte(text), &doc, json.RejectUnknownMembers(true)); err != nil {
		return planner.Snapshot{}, err
	}
	s := planner.Snapshot{Left: minutes(doc.LeftMinutes), Finish: doc.Finish}
	for _, step := range doc.Steps {
		s.Steps = append(s.Steps, planner.StepKey(step))
	}
	return s, nil
}

// decodeList reads a JSON array. An empty one comes back as nil, the way an
// empty list is everywhere else in the program.
func decodeList[T any](text string) ([]T, error) {
	var list []T
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list, nil
}

// encodeList writes a list as a JSON array. Text that is not valid UTF-8
// has no JSON form, and is an error.
func encodeList[T any](list []T) (string, error) {
	text, err := json.Marshal(list)
	return string(text), err
}

// instantLayout is RFC 3339 with all nine digits of the fraction, always.
// [time.RFC3339Nano] drops trailing zeros, and text of uneven length does
// not sort in time order: 09:30:00Z would come after 09:30:00.5Z.
const instantLayout = "2006-01-02T15:04:05.000000000Z07:00"

// instant writes a moment in UTC, as text that sorts in time order.
func instant(t time.Time) string {
	return t.UTC().Format(instantLayout)
}

func parseInstant(text string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, text)
}

// parseDay reads a date as [planner.Day] writes it: empty for no date.
func parseDay(text string) (planner.Day, error) {
	var d planner.Day
	err := d.UnmarshalText([]byte(text))
	return d, err
}

func wholeMinutes(d time.Duration) int64 { return int64(d / time.Minute) }

func minutes(n int64) time.Duration { return time.Duration(n) * time.Minute }
