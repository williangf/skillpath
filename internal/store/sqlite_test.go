package store_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
	"github.com/williangf/skillpath/internal/store"
)

// open returns a store in a database file of its own.
func open(t *testing.T) *store.SQLite {
	t.Helper()
	s, _ := openFile(t)
	return s
}

// openFile returns a store and the path of its database file.
func openFile(t *testing.T) (*store.SQLite, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profiles.db")
	return openAt(t, path), path
}

func openAt(t *testing.T, path string) *store.SQLite {
	t.Helper()
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open(%s) error: %v", filepath.Base(path), err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})
	return s
}

// morning is a moment with a fraction of a second, which a store must keep.
var morning = time.Date(2026, time.December, 7, 9, 30, 0, 123456789, time.UTC)

var (
	alex = uuid.MustParse("018f4e3a-7b1c-7d2e-9f30-1a2b3c4d5e6f")
	sam  = uuid.MustParse("018f4e3a-7b1c-7d2e-9f30-000000000002")
	kim  = uuid.MustParse("018f4e3a-7b1c-7d2e-9f30-000000000003")
)

// bare returns a profile with nothing on it yet.
func bare(id uuid.UUID, name string) learning.Profile {
	return learning.Profile{ID: id, Name: name, Created: morning, Updated: morning}
}

// full returns a profile that uses every field a store has to keep.
//
// Its lists come back in the order they went in, and that is not the order
// of any column a query could sort by instead, forwards or backwards: every
// list has three items, with the middle one out of line. Two sessions share
// a day and two events share an instant.
func full() learning.Profile {
	day := planner.Date(2026, time.December, 7)
	return learning.Profile{
		ID:       alex,
		Name:     "Alex Rivers",
		Headline: "Front-end developer, eight years of JavaScript",
		Skills: []learning.Known{
			{Skill: 12, Level: catalog.Expert, Years: 8},
			{Skill: 7, Level: catalog.Beginner, Years: 0.5},
			{Skill: 30, Level: catalog.Advanced},
		},
		Goal: &learning.Goal{
			Kind:        learning.ProjectGoal,
			Preset:      "go-backend-developer",
			Title:       "A rate limiter for our API gateway",
			Description: "Line one.\nLine two, with \"quotes\" and an apostrophe's worth of trouble.",
			Set:         morning.Add(time.Minute),
			Targets: []learning.Target{
				{Skill: 41, Level: catalog.Intermediate, Reason: "The service is written in it."},
				{Skill: 5, Level: catalog.Advanced, Added: true},
				{Skill: 20, Level: catalog.Beginner, Reason: "It runs in a container."},
			},
			Dropped:  []catalog.SkillID{9, 3},
			First:    []catalog.SkillID{5},
			Pace:     planner.Pace{PerDay: 90 * time.Minute, Days: planner.WeekdaysOf(time.Monday, time.Wednesday, time.Sunday)},
			Deadline: day.AddDays(120),
			By: learning.Provenance{
				Source: learning.FromRules,
				Model:  "a-model",
				Notice: "The model did not answer in time, so the skills were picked by matching words.",
			},
			Sessions: []learning.Session{
				{Day: day, Skill: 41, Spent: 45 * time.Minute, Note: "Tour of Go, second half"},
				{Day: day.AddDays(1), Skill: 41, Spent: 16 * time.Hour},
				{Day: day, Skill: 5, Spent: 30 * time.Minute, Note: "Tour of Go, first half"},
			},
			Done: []learning.Completion{
				{Skill: 41, From: catalog.None, To: catalog.Beginner, Day: day.AddDays(1), Spent: 16*time.Hour + 45*time.Minute, Planned: 20 * time.Hour},
				{Skill: 5, From: catalog.Intermediate, To: catalog.Advanced, Day: day.AddDays(2), Planned: 90 * time.Hour},
				{Skill: 20, From: catalog.None, To: catalog.Beginner, Day: day, Spent: 3 * time.Hour, Planned: 12 * time.Hour},
			},
			Briefs: []learning.Briefing{
				{
					Skill:    41,
					From:     catalog.Beginner,
					To:       catalog.Intermediate,
					Focus:    "Interfaces and errors.",
					Practice: []string{"Write a small HTTP service.", "Read the standard library's net/http."},
					DoneWhen: []string{"You can explain when a method needs a pointer receiver."},
					Basis:    "why=prerequisite:5,20 effort=21h30m0s carries-over=12@expert,30@advanced+planned goal=A rate limiter for our API gateway",
					By:       learning.Provenance{Source: learning.FromModel, Model: "a-model", Notice: "The answer was cut short."},
					At:       morning.Add(2 * time.Minute),
				},
				{
					Skill:    5,
					From:     catalog.Intermediate,
					To:       catalog.Advanced,
					DoneWhen: []string{"You can read a query plan."},
					By:       learning.Provenance{Source: learning.FromRules},
					At:       morning.Add(3 * time.Minute),
				},
				{
					Skill: 20,
					From:  catalog.None,
					To:    catalog.Beginner,
					Focus: "Images, containers and what a layer is.",
					By:    learning.Provenance{Source: learning.FromRules},
					At:    morning.Add(time.Minute),
				},
			},
			Plan: planner.Snapshot{
				Steps:  []planner.StepKey{{Skill: 41, To: catalog.Intermediate}, {Skill: 5, To: catalog.Advanced}},
				Left:   110*time.Hour + 30*time.Minute,
				Finish: day.AddDays(200),
			},
			Planned: day.AddDays(1),
			Events: []learning.Event{
				{At: morning.Add(2 * time.Minute), Kind: learning.CalendarMoved, Summary: "1 day went by", Details: []string{"The finish moves 1 day later."}},
				{At: morning.Add(3 * time.Minute), Kind: learning.GoalSet, Summary: "Goal set", Details: []string{"2 steps, 131h of study.", "It ends in June."}},
				{At: morning.Add(2 * time.Minute), Kind: learning.StepFinished, Summary: "Finished a step"},
			},
		},
		Created: morning,
		Updated: morning.Add(3 * time.Minute),
	}
}

func create(t *testing.T, s *store.SQLite, p learning.Profile) {
	t.Helper()
	if err := s.Create(t.Context(), p); err != nil {
		t.Fatalf("Create(%s) error: %v", p.Name, err)
	}
}

func read(t *testing.T, s *store.SQLite, id uuid.UUID) learning.Profile {
	t.Helper()
	p, err := s.Profile(t.Context(), id)
	if err != nil {
		t.Fatalf("Profile(%s) error: %v", id, err)
	}
	return p
}

// same fails the test when a profile is not what it should be.
func same(t *testing.T, got, want learning.Profile) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	if got.Goal != nil && want.Goal != nil && !reflect.DeepEqual(*got.Goal, *want.Goal) {
		t.Errorf("the goal came back different:\n got: %+v\nwant: %+v", *got.Goal, *want.Goal)
		return
	}
	t.Errorf("the profile came back different:\n got: %+v\nwant: %+v", got, want)
}

func TestAProfileComesBackAsItWentIn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		profile learning.Profile
	}{
		{"with everything on it", full()},
		{"with nothing on it", bare(sam, "Sam Field")},
		{"with an empty goal", func() learning.Profile {
			p := bare(kim, "Kim Vale")
			p.Goal = &learning.Goal{Kind: learning.RoleGoal, Title: "Go Backend Developer", Set: morning, Pace: planner.DefaultPace}
			return p
		}()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := open(t)
			create(t, s, tt.profile)
			same(t, read(t, s, tt.profile.ID), tt.profile)
		})
	}
}

func TestADatabaseKeepsItsProfilesWhenItIsReopened(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "profiles.db")
	first, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	create(t, first, full())
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}

	// Opening again must find the schema in place and leave it alone.
	second := openAt(t, path)
	same(t, read(t, second, alex), full())
}

// The first schema kept advice without what the adviser had been told about
// the step. A file from then gets the column when it is opened, and the
// advice in it matches no step: it is asked for again before it is shown to
// someone it may not fit.
func TestOpenBringsAnOlderDatabaseUpToDate(t *testing.T) {
	t.Parallel()
	current, newer := openFile(t)
	newest := ask[int](t, newer, "PRAGMA user_version")
	create(t, current, full())

	path := filepath.Join(t.TempDir(), "profiles.db")
	older(t, path, 1, newer)
	if got := ask[int](t, path, "SELECT count(*) FROM pragma_table_info('briefings') WHERE name = 'basis'"); got != 0 {
		t.Fatal("the file made from the first schema keeps what the adviser was told: it is no older file")
	}

	second := openAt(t, path)
	if got := ask[int](t, path, "PRAGMA user_version"); got != newest || newest < 2 {
		t.Errorf("the schema of the older file is at step %d, want %d as in a new file", got, newest)
	}
	want := full()
	for i := range want.Goal.Briefs {
		want.Goal.Briefs[i].Basis = ""
	}
	same(t, read(t, second, alex), want)

	// And it keeps what the adviser is told from now on.
	const told = "why=goal effort=30h0m0s carries-over= goal=A rate limiter for our API gateway"
	want.Goal.Briefs[1].Basis = told
	err := second.Update(t.Context(), alex, func(p *learning.Profile) error {
		p.Goal.Briefs[1].Basis = told
		return nil
	})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	same(t, read(t, second, alex), want)
}

// older writes a database file the way an earlier version of the program
// left it: the schema as far as one of its steps, made from the schema
// files themselves, holding the rows of a newer file in the columns that
// schema has.
func older(t *testing.T, path string, step int, newer string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("migrations", "*.sql"))
	if err != nil || len(files) < step {
		t.Fatalf("the schema has %d files (%v), want at least %d", len(files), err, step)
	}
	slices.Sort(files)

	db := direct(t, path)
	defer db.Close()
	db.SetMaxOpenConns(1) // a file is attached to one connection, not to the pool
	run := func(statement string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(t.Context(), statement, args...); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	list := func(query string, args ...any) []string {
		t.Helper()
		rows, err := db.QueryContext(t.Context(), query, args...)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("%s: %v", query, err)
			}
			out = append(out, name)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}

	for _, file := range files[:step] {
		script, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("reading %s: %v", file, err)
		}
		run(string(script))
	}
	run(fmt.Sprintf("PRAGMA user_version = %d", step))

	run("ATTACH DATABASE ? AS newer", newer)
	tables := list("SELECT name FROM main.sqlite_schema WHERE type = 'table' ORDER BY rowid")
	if len(tables) == 0 {
		t.Fatal("the schema files made no table")
	}
	for _, table := range tables {
		columns := strings.Join(list("SELECT name FROM pragma_table_info(?)", table), ", ")
		run(fmt.Sprintf("INSERT INTO main.%s (%s) SELECT %s FROM newer.%s", table, columns, columns, table))
	}
	run("DETACH DATABASE newer")
}

func TestOpenRefusesADatabaseFromANewerProgram(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "profiles.db")
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}
	// One step more than this program knows is enough to be from a newer one.
	raw(t, path, fmt.Sprintf("PRAGMA user_version = %d", ask[int](t, path, "PRAGMA user_version")+1))

	s, err = store.Open(t.Context(), path)
	if err == nil {
		s.Close()
		t.Fatal("Open() of a database with a later schema: no error")
	}
	if !errors.Is(err, store.ErrNewer) {
		t.Errorf("Open() error = %v, want ErrNewer", err)
	}
}

// The file is kept with a write-ahead log: a program that reads it, such as
// a SQLite shell someone opens to look inside, does not hold the service up.
func TestOpenPutsTheFileOnAWriteAheadLog(t *testing.T) {
	t.Parallel()
	_, path := openFile(t)

	if mode := ask[string](t, path, "PRAGMA journal_mode"); mode != "wal" {
		t.Errorf("the journal mode of the file is %q, want wal", mode)
	}
}

func TestOpenReportsAFileItCannotUse(t *testing.T) {
	t.Parallel()
	// A directory is not a database file.
	s, err := store.Open(t.Context(), t.TempDir())
	if err == nil {
		s.Close()
		t.Fatal("Open() of a directory: no error")
	}
}

// Programs that open a new file at the same moment take turns at setting it
// up: the first builds the schema, and the others find it built.
func TestANewDatabaseOpenedBySeveralProgramsAtOnce(t *testing.T) {
	t.Parallel()
	// Who gets in whose way depends on the moment, and one round proves
	// little. In twenty, the unlucky moment comes up with near certainty.
	const rounds, programs = 20, 8
	for range rounds {
		path := filepath.Join(t.TempDir(), "profiles.db")
		var (
			wg     sync.WaitGroup
			stores = make([]*store.SQLite, programs)
			errs   = make([]error, programs)
		)
		for i := range programs {
			wg.Go(func() { stores[i], errs[i] = store.Open(t.Context(), path) })
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatalf("Open() error: %v", err)
		}

		// Each of them can use the schema it found.
		for i, s := range stores {
			create(t, s, bare(uuid.New(), strconv.Itoa(i)))
		}
		list, err := stores[0].Profiles(t.Context())
		if err != nil {
			t.Fatalf("Profiles() error: %v", err)
		}
		if len(list) != programs {
			t.Fatalf("%d profiles in the file, want the %d that were created", len(list), programs)
		}
		for _, s := range stores {
			if err := s.Close(); err != nil {
				t.Fatalf("Close() error: %v", err)
			}
		}
	}
}

func TestUpdate(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	want := full()
	want.Name = "Alex R."
	want.Updated = morning.Add(time.Hour)
	want.Skills = want.Skills[1:]
	want.Goal.Sessions = append(want.Goal.Sessions, learning.Session{Day: planner.Date(2026, time.December, 9), Skill: 5, Spent: time.Hour})
	want.Goal.Dropped = nil
	want.Goal.Deadline = 0

	err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
		same(t, *p, full()) // the change starts from what is stored
		*p = want
		return nil
	})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	same(t, read(t, s, alex), want)

	t.Run("taking the goal away takes its history too", func(t *testing.T) {
		err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
			p.Goal = nil
			return nil
		})
		if err != nil {
			t.Fatalf("Update() error: %v", err)
		}
		want.Goal = nil
		same(t, read(t, s, alex), want)

		// A goal set afterwards starts clean.
		fresh := &learning.Goal{Kind: learning.StackGoal, Title: "Golang", Set: morning, Pace: planner.DefaultPace}
		err = s.Update(t.Context(), alex, func(p *learning.Profile) error {
			p.Goal = fresh
			return nil
		})
		if err != nil {
			t.Fatalf("Update() error: %v", err)
		}
		want.Goal = fresh
		same(t, read(t, s, alex), want)
	})
}

func TestUpdateSavesNothingWhenTheChangeFails(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	refused := errors.New("no")
	err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
		p.Name = "Someone else"
		p.Skills = nil
		p.Goal = nil
		return refused
	})
	// The contract is the error of the change itself, not one that wraps it,
	// so this compares the values and does not use errors.Is.
	if err != refused {
		t.Errorf("Update() error = %v, want the error of the change itself", err)
	}
	same(t, read(t, s, alex), full())
}

func TestUpdateSavesNothingWhenAWriteFails(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	// The schema refuses a level that does not exist. The rows written
	// before that one must not stay.
	err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
		p.Name = "Someone else"
		p.Goal.Targets[1].Level = catalog.Level(42)
		return nil
	})
	if err == nil {
		t.Fatal("Update() with a level that does not exist: no error")
	}
	if errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Update() error = %v, which blames a missing profile", err)
	}
	same(t, read(t, s, alex), full())
}

// Which profile an update saves is decided by the caller of Update.
func TestAChangeCannotMoveToAnotherProfile(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())
	create(t, s, bare(sam, "Sam Field"))

	err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
		p.ID = sam
		p.Name = "Alex R."
		return nil
	})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	want := full()
	want.Name = "Alex R."
	same(t, read(t, s, alex), want)
	same(t, read(t, s, sam), bare(sam, "Sam Field"))
}

// A change that panics takes its transaction with it. The store has one
// connection, and it has to be free for the next caller.
func TestAPanicInAChangeLeavesTheStoreUsable(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic of the change did not reach the caller")
			}
		}()
		_ = s.Update(t.Context(), alex, func(p *learning.Profile) error {
			p.Name = "Half done"
			panic("the change went wrong")
		})
	}()

	// A store that kept the connection would let this wait for good.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	got, err := s.Profile(ctx, alex)
	if err != nil {
		t.Fatalf("Profile() after the panic: error = %v", err)
	}
	same(t, got, full())
}

// Text that is not valid UTF-8 has no place in a JSON column. It is refused,
// not stored as an empty list.
func TestTextThatCannotBeStoredIsRefused(t *testing.T) {
	t.Parallel()
	const noText = "a byte that is no character: \xff"
	tests := []struct {
		name  string
		spoil func(*learning.Profile)
	}{
		{"the details of an event", func(p *learning.Profile) { p.Goal.Events[0].Details = []string{"first line", noText} }},
		{"what to practise", func(p *learning.Profile) { p.Goal.Briefs[0].Practice = []string{noText} }},
		{"when a step is done", func(p *learning.Profile) { p.Goal.Briefs[0].DoneWhen = []string{"first line", noText} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := open(t)

			p := full()
			tt.spoil(&p)
			if err := s.Create(t.Context(), p); err == nil {
				t.Fatal("Create() with text that is not UTF-8 in a list: no error")
			}
			if _, err := s.Profile(t.Context(), alex); !errors.Is(err, learning.ErrNotFound) {
				t.Errorf("Profile() after the refused Create(): error = %v, want ErrNotFound", err)
			}

			create(t, s, full())
			err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
				tt.spoil(p)
				return nil
			})
			if err == nil {
				t.Fatal("Update() with text that is not UTF-8 in a list: no error")
			}
			same(t, read(t, s, alex), full())
		})
	}
}

func TestAProfileThatIsNotThere(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, bare(sam, "Sam Field"))

	if _, err := s.Profile(t.Context(), alex); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Profile() error = %v, want ErrNotFound", err)
	}
	err := s.Update(t.Context(), alex, func(*learning.Profile) error {
		t.Error("Update() ran the change for a profile that is not there")
		return nil
	})
	if !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
	if err := s.Delete(t.Context(), alex); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}

func TestCreateRefusesAnIDThatIsTaken(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	if err := s.Create(t.Context(), bare(alex, "Another Alex")); err == nil {
		t.Fatal("Create() with an ID that is taken: no error")
	}
	same(t, read(t, s, alex), full())
}

func TestProfilesListsTheNewestChangeFirst(t *testing.T) {
	t.Parallel()
	s := open(t)
	if list, err := s.Profiles(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("Profiles() of an empty store = %v, %v, want nothing and no error", list, err)
	}

	old := bare(sam, "Sam Field")
	old.Updated = morning.Add(-time.Hour)
	newest := bare(kim, "Kim Vale")
	newest.Updated = morning.Add(24 * time.Hour)
	create(t, s, old)
	create(t, s, full()) // updated three minutes after morning
	create(t, s, newest)

	got, err := s.Profiles(t.Context())
	if err != nil {
		t.Fatalf("Profiles() error: %v", err)
	}
	want := []learning.Summary{
		{ID: kim, Name: "Kim Vale", Updated: newest.Updated},
		{ID: alex, Name: "Alex Rivers", Headline: full().Headline, Skills: 3, Goal: full().Goal.Title, Updated: full().Updated},
		{ID: sam, Name: "Sam Field", Updated: old.Updated},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Profiles() =\n%+v\nwant\n%+v", got, want)
	}
}

// An instant is the same instant in every time zone. It is stored in UTC
// with every digit of its fraction, so that the text in the file sorts by
// time.
func TestInstantsAreKeptInUTC(t *testing.T) {
	t.Parallel()
	s := open(t)
	west := time.FixedZone("three hours behind", -3*60*60)

	// Read off the clock on its own wall, the first is the earliest of the
	// three. In time it is the latest.
	late := bare(alex, "Late")
	late.Updated = time.Date(2026, time.December, 7, 8, 0, 0, 0, west) // 11:00 in UTC
	half := bare(sam, "Half a second")
	half.Updated = time.Date(2026, time.December, 7, 9, 30, 0, 500_000_000, time.UTC)
	whole := bare(kim, "On the second")
	whole.Updated = time.Date(2026, time.December, 7, 9, 30, 0, 0, time.UTC)
	for _, p := range []learning.Profile{whole, late, half} {
		create(t, s, p)
	}

	got := read(t, s, alex).Updated
	if !got.Equal(late.Updated) || got.Location() != time.UTC {
		t.Errorf("updated = %v, want the instant %v, in UTC", got, late.Updated)
	}
	list, err := s.Profiles(t.Context())
	if err != nil {
		t.Fatalf("Profiles() error: %v", err)
	}
	var names []string
	for _, summary := range list {
		names = append(names, summary.Name)
	}
	if want := []string{"Late", "Half a second", "On the second"}; !slices.Equal(names, want) {
		t.Errorf("Profiles() lists %q, want %q", names, want)
	}
}

func TestDeleteTakesEverythingWithIt(t *testing.T) {
	t.Parallel()
	s, path := openFile(t)
	create(t, s, full())
	create(t, s, bare(sam, "Sam Field"))

	if err := s.Delete(t.Context(), alex); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if _, err := s.Profile(t.Context(), alex); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Profile() after Delete() error = %v, want ErrNotFound", err)
	}
	same(t, read(t, s, sam), bare(sam, "Sam Field"))

	// Skills, goal and history hang off the profile's ID. None of them may
	// stay behind: the row of the other profile is all that is left.
	want := map[string]int{"profiles": 1}
	for _, table := range []string{"profiles", "profile_skills", "goals", "goal_targets", "sessions", "completions", "events", "briefings"} {
		// The table names are this test's own.
		if got := ask[int](t, path, "SELECT COUNT(*) FROM "+table); got != want[table] {
			t.Errorf("%d rows are left in %s, want %d", got, table, want[table])
		}
	}
}

func TestUpdatesOfOneProfileDoNotOverwriteEachOther(t *testing.T) {
	t.Parallel()
	s := open(t)
	p := bare(alex, "0")
	p.Goal = &learning.Goal{Kind: learning.RoleGoal, Title: "Go Backend Developer", Set: morning, Pace: planner.DefaultPace}
	create(t, s, p)

	// Every writer adds a session and writes the new count into the name,
	// which is kept in another table. A reader that finds the two apart has
	// read half of one state and half of the next.
	const writers, readers = 24, 24
	var (
		wg   sync.WaitGroup
		errs = make([]error, writers+readers)
	)
	for i := range writers {
		wg.Go(func() {
			errs[i] = s.Update(t.Context(), alex, func(p *learning.Profile) error {
				p.Goal.Sessions = append(p.Goal.Sessions, learning.Session{
					Day: planner.Date(2026, time.December, 7), Skill: catalog.SkillID(i + 1), Spent: time.Minute,
				})
				p.Name = strconv.Itoa(len(p.Goal.Sessions))
				return nil
			})
		})
	}
	for i := range readers {
		wg.Go(func() {
			p, err := s.Profile(t.Context(), alex)
			if err == nil && p.Name != strconv.Itoa(len(p.Goal.Sessions)) {
				err = fmt.Errorf("a reader saw the name %q beside %d sessions", p.Name, len(p.Goal.Sessions))
			}
			errs[writers+i] = err
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}

	// Each update read the profile, added one session and wrote it back.
	// Had two of them read the same state, one session would be missing.
	if got := len(read(t, s, alex).Goal.Sessions); got != writers {
		t.Errorf("%d sessions after %d updates, want one for each", got, writers)
	}
}

// An update holds the write lock from its first read on. Another program
// that wants to write in the middle of it has to wait its turn, and one that
// will not wait is turned away. Without the lock that program would get in
// between the read and the write, and it is the update that would fail.
func TestAnUpdateKeepsOtherWritersOut(t *testing.T) {
	t.Parallel()
	s, path := openFile(t)
	create(t, s, full())

	var intruder error
	err := s.Update(t.Context(), alex, func(p *learning.Profile) error {
		intruder = rawErr(t, path, `UPDATE profiles SET headline = 'Written behind the back of an update'`)
		p.Name = "Alex R."
		return nil
	})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if intruder == nil {
		t.Error("another connection wrote to the file in the middle of an update")
	}
	want := full()
	want.Name = "Alex R."
	same(t, read(t, s, alex), want)
}

// Another program that is writing to the file makes an update wait, for as
// long as its context allows. Once that program is done the update goes
// through, and it starts from what the program wrote.
func TestAnUpdateWaitsForAnotherProgram(t *testing.T) {
	t.Parallel()
	s, path := openFile(t)
	create(t, s, full())

	other := direct(t, path)
	defer other.Close()
	tx, err := other.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("the other program, beginning: %v", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(t.Context(), `UPDATE profiles SET headline = 'Written by another program'`); err != nil {
		t.Fatalf("the other program, writing: %v", err)
	}

	rename := func(p *learning.Profile) error {
		p.Name = "Alex R."
		return nil
	}
	// A store that does not wait is turned away at once, with an error of
	// SQLite's own. One that waits is still waiting when its time is up.
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if err := s.Update(ctx, alex, rename); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Update() while another program is writing: error = %v, want it to wait until its context ends", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("the other program, committing: %v", err)
	}
	if err := s.Update(t.Context(), alex, rename); err != nil {
		t.Fatalf("Update() once the other program is done: error = %v", err)
	}
	want := full()
	want.Name, want.Headline = "Alex R.", "Written by another program"
	same(t, read(t, s, alex), want)
}

func TestACancelledRequestStopsAtTheStore(t *testing.T) {
	t.Parallel()
	s := open(t)
	create(t, s, full())

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := s.Profile(ctx, alex); !errors.Is(err, context.Canceled) {
		t.Errorf("Profile() error = %v, want context.Canceled", err)
	}
	if _, err := s.Profiles(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Profiles() error = %v, want context.Canceled", err)
	}
	err := s.Update(ctx, alex, func(*learning.Profile) error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Update() error = %v, want context.Canceled", err)
	}
	if err := s.Delete(ctx, alex); !errors.Is(err, context.Canceled) {
		t.Errorf("Delete() error = %v, want context.Canceled", err)
	}
	same(t, read(t, s, alex), full())
}

// A request can be told to stop at any moment of a delete, also just after
// the row has gone. An error from the store has to mean that nothing was
// changed, because that is what the person is told.
func TestADeleteThatFailsRemovesNothing(t *testing.T) {
	t.Parallel()
	s := open(t)

	const rounds = 400
	failed := 0
	for round := range rounds {
		id := uuid.New()
		create(t, s, bare(id, "Sam Field"))

		// The moment the request is told to stop moves across the time a
		// delete takes, from before it starts to after it is done.
		ctx, cancel := context.WithCancel(t.Context())
		stop := time.AfterFunc(time.Duration(round%200)*5*time.Microsecond, cancel)
		err := s.Delete(ctx, id)
		stop.Stop()
		cancel()

		_, after := s.Profile(t.Context(), id)
		switch gone := errors.Is(after, learning.ErrNotFound); {
		case err != nil && gone:
			t.Fatalf("round %d: Delete() error = %v, and the profile is gone all the same", round, err)
		case err == nil && !gone:
			t.Fatalf("round %d: Delete() reported no error, and the profile is still there (Profile() error = %v)", round, after)
		case err != nil:
			failed++
		}
	}
	t.Logf("%d of %d deletes were told to stop in time", failed, rounds)
}

func TestAProfileThatWasTamperedWithIsReported(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit string
	}{
		{"a date that is not one", `UPDATE goals SET deadline = 'soon'`},
		{"a list that is not JSON", `UPDATE goals SET dropped = 'none'`},
		{"a plan that is not JSON", `UPDATE goals SET plan = '{'`},
		{"a plan with a field of its own", `UPDATE goals SET plan = '{"steps":[],"left_minutes":0,"finish":"","spare":1}'`},
		{"a moment that is not one", `UPDATE profiles SET updated = 'yesterday'`},
		{"details that are not a list", `UPDATE events SET details = '{}'`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, path := openFile(t)
			create(t, s, full())
			raw(t, path, tt.edit)

			_, err := s.Profile(t.Context(), alex)
			if err == nil {
				t.Fatal("Profile() of a damaged row: no error")
			}
			if errors.Is(err, learning.ErrNotFound) {
				t.Errorf("Profile() error = %v, which says the profile is missing", err)
			}
			if !strings.Contains(err.Error(), alex.String()) {
				t.Errorf("Profile() error = %q, want it to name the profile", err)
			}
		})
	}
}

// A plan edited by hand is read when it has the fields this program writes,
// and no others. This is the other half of the case above.
func TestAPlanWithTheFieldsItShouldHaveIsRead(t *testing.T) {
	t.Parallel()
	s, path := openFile(t)
	create(t, s, full())
	raw(t, path, `UPDATE goals SET plan = '{"steps":[],"left_minutes":0,"finish":""}'`)

	want := full()
	want.Goal.Plan = planner.Snapshot{}
	same(t, read(t, s, alex), want)
}

// raw runs a statement on the database file, behind the store's back.
func raw(t *testing.T, path, statement string) {
	t.Helper()
	if err := rawErr(t, path, statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

// rawErr is raw for a statement that may be refused. Its connection does not
// wait for a lock.
func rawErr(t *testing.T, path, statement string) error {
	t.Helper()
	db := direct(t, path)
	defer db.Close()
	_, err := db.ExecContext(t.Context(), statement)
	return err
}

// ask returns the one value a statement gives when it is run on the
// database file, behind the store's back.
func ask[T any](t *testing.T, path, statement string) T {
	t.Helper()
	db := direct(t, path)
	defer db.Close()
	var v T
	if err := db.QueryRowContext(t.Context(), statement).Scan(&v); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	return v
}

// direct opens the database file without the store.
func direct(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatalf("opening the file directly: %v", err)
	}
	return db
}

func ExampleOpen() {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "skillpath")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	profiles, err := store.Open(ctx, filepath.Join(dir, "skillpath.db"))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer profiles.Close()

	id := uuid.New()
	now := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	err = profiles.Create(ctx, learning.Profile{ID: id, Name: "Alex Rivers", Created: now, Updated: now})
	if err != nil {
		fmt.Println(err)
		return
	}

	list, err := profiles.Profiles(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(list), list[0].Name)
	// Output: 1 Alex Rivers
}
