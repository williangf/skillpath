// Package store keeps profiles in a SQLite database: one file, and no
// server to run beside the service.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"uuid"

	"modernc.org/sqlite" // the database driver, in pure Go
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/williangf/skillpath/internal/learning"
)

// The schema, one file for each step it has grown by. A file is never
// edited once a database may have run it; a change is a new file.
//
//go:embed migrations/*.sql
var migrations embed.FS

// ErrNewer reports a database file whose schema has steps this program
// does not know: a newer version of it wrote the file.
var ErrNewer = errors.New("store: the database was written by a newer version of this program")

// SQLite is a [learning.Store] in a SQLite database file.
type SQLite struct {
	db *sql.DB
}

var _ learning.Store = (*SQLite)(nil)

// Open opens the database file at path. It creates the file when it is not
// there and brings its schema up to date.
func Open(ctx context.Context, path string) (*SQLite, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("store: locating %s: %w", path, err)
	}
	file := filepath.ToSlash(abs)
	if !strings.HasPrefix(file, "/") {
		file = "/" + file // a Windows path starts with its drive: C:/...
	}
	dsn := url.URL{
		Scheme: "file",
		Path:   file,
		RawQuery: url.Values{
			"_pragma": {
				"busy_timeout(5000)",  // wait for another program that has the file open
				"foreign_keys(1)",     // deleting a profile takes what hangs off it
				"journal_mode(WAL)",   // a crash never leaves half a write behind
				"synchronous(NORMAL)", // safe with WAL, and much faster than FULL
			},
			// A transaction takes the write lock when it begins, unless it
			// says it only reads. One that began by reading could not wait
			// for the lock later: when another program has written in
			// between, SQLite refuses the step up from reader to writer at
			// once, whatever the timeout.
			"_txlock": {"immediate"},
		}.Encode(),
	}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("store: opening %s: %w", path, err)
	}
	// SQLite lets one connection write at a time. With a single connection
	// the requests of this process wait for each other in database/sql,
	// where the wait honours the context of a request. This service has no
	// load that would miss the readers a pool could add.
	db.SetMaxOpenConns(1)

	s := &SQLite{db: db}
	if err := s.setUp(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return s, nil
}

// How often Open looks at a file that another program is setting up, and
// how long it waits before the second look. Each wait is twice the one
// before it.
const (
	openAttempts = 6
	openPause    = 20 * time.Millisecond
)

// setUp brings the schema up to date, and tries again when the file is busy.
//
// Everything else a connection does waits its turn under busy_timeout. The
// exception is the first move of a new file to its write-ahead log: SQLite
// does not wait for that lock, so programs that create the file at the same
// moment can find it busy. The move happens once in the life of a file, and
// a second look finds it done.
func (s *SQLite) setUp(ctx context.Context) error {
	pause := openPause
	for attempt := 1; ; attempt++ {
		err := s.migrate(ctx)
		if err == nil || attempt == openAttempts || !busy(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
		pause *= 2
	}
}

// busy reports whether SQLite refused something because another connection
// holds a lock on the file.
func busy(err error) bool {
	e, ok := errors.AsType[*sqlite.Error](err)
	return ok && e.Code()&0xff == sqlite3.SQLITE_BUSY // the low byte is the kind of error
}

// Close releases the database file.
func (s *SQLite) Close() error {
	return s.db.Close()
}

// migrate runs the schema files this database has not seen. SQLite keeps a
// number for the application in the file's header, and that number is how
// many of them have run.
func (s *SQLite) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("store: listing the schema files: %w", err)
	}
	slices.Sort(files) // they are numbered, and run in that order

	for {
		done, err := s.migrateOne(ctx, files)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

// migrateOne runs the next schema file, if one is left to run. The version
// is read in the transaction that changes it: two programs that open a new
// file at the same moment take turns, and the second finds the work done.
func (s *SQLite) migrateOne(ctx context.Context, files []string) (done bool, err error) {
	err = s.transact(ctx, nil, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return fmt.Errorf("store: reading the schema version: %w", err)
		}
		switch {
		case version > len(files):
			return fmt.Errorf("%w: its schema is at step %d, and this one knows %d", ErrNewer, version, len(files))
		case version == len(files):
			done = true
			return nil
		}

		name := files[version]
		script, err := migrations.ReadFile(name)
		if err != nil {
			return fmt.Errorf("store: reading %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("store: applying %s: %w", name, err)
		}
		// A pragma takes no parameters; the number is this function's own.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version+1)); err != nil {
			return fmt.Errorf("store: recording %s: %w", name, err)
		}
		return nil
	})
	return done, err
}

// readOnly asks for a transaction that takes no write lock.
var readOnly = &sql.TxOptions{ReadOnly: true}

// transact runs work in a transaction: all of it is saved, or none of it.
// The error of work comes back as it is.
func (s *SQLite) transact(ctx context.Context, opts *sql.TxOptions, work func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	// Rollback does nothing once Commit has run. Deferred, it also hands
	// the connection back when work panics, and this store has only the one.
	defer func() { _ = tx.Rollback() }()

	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Create saves a new profile.
func (s *SQLite) Create(ctx context.Context, p learning.Profile) error {
	err := s.transact(ctx, nil, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO profiles (id, name, headline, created, updated) VALUES (?, ?, ?, ?, ?)`,
			p.ID.String(), p.Name, p.Headline, instant(p.Created), instant(p.Updated))
		if err != nil {
			return err
		}
		return saveParts(ctx, tx, &p)
	})
	if err != nil {
		return fmt.Errorf("store: creating profile %s: %w", p.ID, err)
	}
	return nil
}

// Profile returns one profile with everything that belongs to it.
func (s *SQLite) Profile(ctx context.Context, id uuid.UUID) (learning.Profile, error) {
	var p learning.Profile
	// The parts of a profile sit in several tables. Reading them in one
	// transaction gives one consistent picture, also while another program
	// writes to the file.
	err := s.transact(ctx, readOnly, func(tx *sql.Tx) (err error) {
		p, err = load(ctx, tx, id)
		return err
	})
	if err != nil {
		return learning.Profile{}, readError(id, err)
	}
	return p, nil
}

// Profiles lists every profile, the most recently changed first.
func (s *SQLite) Profiles(ctx context.Context) ([]learning.Summary, error) {
	list, err := collect(ctx, s.db, scanSummary, `
		SELECT p.id, p.name, p.headline, p.updated, COALESCE(g.title, ''),
		       (SELECT COUNT(*) FROM profile_skills s WHERE s.profile_id = p.id)
		FROM profiles p
		LEFT JOIN goals g ON g.profile_id = p.id
		ORDER BY p.updated DESC, p.id`)
	if err != nil {
		return nil, fmt.Errorf("store: listing profiles: %w", err)
	}
	return list, nil
}

// Update loads a profile, hands it to change and saves what change left of
// it, in one transaction. When change returns an error the transaction is
// rolled back and Update returns that error as it is.
//
// The database has one connection, and Update holds it while change runs:
// change must not call the store, or it waits for itself.
func (s *SQLite) Update(ctx context.Context, id uuid.UUID, change func(*learning.Profile) error) error {
	var refused error // what change said, kept apart from what the database says
	err := s.transact(ctx, nil, func(tx *sql.Tx) error {
		p, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		if refused = change(&p); refused != nil {
			return refused
		}
		p.ID = id // which profile is saved is not for change to decide
		_, err = tx.ExecContext(ctx,
			`UPDATE profiles SET name = ?, headline = ?, updated = ? WHERE id = ?`,
			p.Name, p.Headline, instant(p.Updated), id.String())
		if err != nil {
			return err
		}
		return saveParts(ctx, tx, &p)
	})
	switch {
	case refused != nil:
		return refused
	case err != nil:
		return readError(id, err)
	}
	return nil
}

// Delete removes a profile and everything that belongs to it.
//
// It is one statement, and it still runs in a transaction like every other
// write. By itself it could remove the profile and then report the error of
// a context that ended a moment later, and an error from the store has to
// mean that nothing was changed.
func (s *SQLite) Delete(ctx context.Context, id uuid.UUID) error {
	found := false
	err := s.transact(ctx, nil, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM profiles WHERE id = ?`, id.String())
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		found = n > 0
		return err
	})
	switch {
	case err != nil:
		return fmt.Errorf("store: deleting profile %s: %w", id, err)
	case !found:
		return learning.ErrNotFound
	}
	return nil
}

// readError names the profile an error is about. A profile that is not
// there is reported as [learning.ErrNotFound], which callers test for.
func readError(id uuid.UUID, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return learning.ErrNotFound
	}
	return fmt.Errorf("store: profile %s: %w", id, err)
}
