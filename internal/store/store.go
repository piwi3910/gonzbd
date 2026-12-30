// Package store owns the SQLite database. It is the only package allowed to
// import the SQLite driver (GONZBD-ADR-9). The main process is the only
// writer: writes go through one connection (Tx), reads through a separate
// read-only pool (Read).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"

	sqlite3 "github.com/mattn/go-sqlite3" // the one allowed driver
)

// DriverName is the database/sql driver every SQLite connection of Gonzo is opened with. It is
// the SQLite driver plus PRAGMA temp_store = MEMORY on each new connection.
//
// SQLite opens a temporary file whenever a statement needs scratch space it keeps outside the
// database: a statement journal (an INSERT ... SELECT, an upsert, a multi-row UPDATE), a sorter,
// a temporary table or index. It looks for the file in SQLITE_TMPDIR, TMPDIR, /var/tmp,
// /usr/tmp, /tmp and the working directory. The image runs with a read-only root filesystem and
// no tmpfs, where none of those can be written, so the statement failed with "disk I/O error:
// permission denied" (a torrent submitted with its client, once its row grew past a page).
// Keeping that scratch space in memory means no write of SQLite depends on the container's
// temporary directories; only /config (and the download directories) have to be writable.
const DriverName = "sqlite3_gonzo"

func init() {
	sql.Register(DriverName, &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		observeQueries(c)
		_, err := c.Exec(`PRAGMA temp_store = MEMORY`, nil)
		return err
	}})
}

// Store is a handle on the Gonzo database.
type Store struct {
	write *sql.DB
	read  *sql.DB
	mode  string // the writer's synchronous mode

	bt       batcher     // the batching writer, started by the first TxGroup or TxAsync
	ids      idAllocator // reserved row ids (ids.go)
	batchCap int         // the writer queue's size; 0 is batchQueue (tests set it)

	commits, lazy atomic.Int64 // write transactions committed, and those by TxLazy
}

// Open opens (creating if needed) the database at path and applies pending
// migrations before returning.
//
// Writer DSN: foreign keys on, 5s busy timeout, WAL journal, synchronous
// FULL, immediate write transactions. FULL syncs the WAL on every commit, so
// an acknowledged submission survives power loss as well as a process crash
// (GONZBD-5 spike; NORMAL could lose the last commits on power loss).
// The writer pool is capped at one connection, which serialises all writes
// inside the process. The reader pool opens the same file with mode=ro.
func Open(ctx context.Context, path string) (*Store, error) {
	return OpenWith(ctx, path, Options{})
}

// Options tunes how the database is opened. The zero value is what Open uses.
type Options struct {
	// Synchronous is the writer connection's synchronous pragma: "FULL"
	// (the default when empty) or "NORMAL", case-insensitive.
	Synchronous string
	// FullFsync sets PRAGMA fullfsync=ON on the writer connection. It only
	// matters on macOS, where plain fsync(2) does not flush the drive cache and
	// SQLite then uses F_FULLFSYNC. Production is Linux, where it is a no-op.
	FullFsync bool
	// BeforeMigrate, when set, runs on a database that already has applied
	// migrations, before any pending one is applied. The Store it gets can
	// read and snapshot the database as the previous version left it. An
	// error stops the open.
	BeforeMigrate func(ctx context.Context, st *Store) error
}

// OpenWith is Open with explicit options. It exists for the durability spike
// (GONZBD-5) and for choosing the synchronous mode.
func OpenWith(ctx context.Context, path string, o Options) (*Store, error) {
	mode, err := o.synchronous()
	if err != nil {
		return nil, err
	}
	s, err := openHook(ctx, path, builtinMigrations, mode, o.BeforeMigrate)
	if err != nil {
		return nil, err
	}
	if o.FullFsync {
		// One writer connection that is never recycled, so this sticks.
		if _, err := s.write.ExecContext(ctx, `PRAGMA fullfsync=ON`); err != nil {
			_ = s.Close()
			return nil, fmt.Errorf("store: fullfsync: %w", err)
		}
	}
	return s, nil
}

func (o Options) synchronous() (string, error) {
	switch m := strings.ToUpper(o.Synchronous); m {
	case "":
		return "FULL", nil
	case "NORMAL", "FULL":
		return m, nil
	default:
		return "", fmt.Errorf("store: unsupported synchronous mode %q (want NORMAL or FULL)", o.Synchronous)
	}
}

func open(ctx context.Context, path string, migs []migration, mode string) (*Store, error) {
	return openHook(ctx, path, migs, mode, nil)
}

// readIdleConns is how many read connections are kept open while idle.
const readIdleConns = 8

func openRead(ctx context.Context, path string) (*sql.DB, error) {
	rq := url.Values{}
	rq.Set("mode", "ro")
	rq.Set("_foreign_keys", "on")
	rq.Set("_busy_timeout", "5000")
	r, err := sql.Open(DriverName, dsn(path, rq))
	if err != nil {
		return nil, fmt.Errorf("store: open %q read-only: %w", path, err)
	}
	// database/sql keeps two idle connections by default. The server reads from more places than
	// that at once (the API, the queue summary, the engine's polls, the timers), so connections
	// beyond the second were closed and opened again every second, and each open costs a round of
	// PRAGMAs in C. Keeping more idle trades a few idle connections (an empty page cache each)
	// for that churn; the number of open connections is still not capped.
	r.SetMaxIdleConns(readIdleConns)
	if err := r.PingContext(ctx); err != nil {
		_ = r.Close()
		return nil, fmt.Errorf("store: open %q read-only: %w", path, err)
	}
	return r, nil
}

// hasMigrations reports whether db already carries applied migrations, that
// is whether it is a database an earlier run created.
func hasMigrations(ctx context.Context, db *sql.DB) bool {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`).Scan(&n)
	if err != nil || n == 0 {
		return false
	}
	v, err := schemaVersion(ctx, db)
	return err == nil && v > 0
}

func openHook(ctx context.Context, path string, migs []migration, mode string, before func(context.Context, *Store) error) (*Store, error) {
	wq := url.Values{}
	wq.Set("_foreign_keys", "on")
	wq.Set("_busy_timeout", "5000")
	wq.Set("_journal_mode", "WAL")
	wq.Set("_synchronous", mode)
	wq.Set("_txlock", "immediate")
	w, err := sql.Open(DriverName, dsn(path, wq))
	if err != nil {
		return nil, fmt.Errorf("store: open %q: %w", path, err)
	}
	w.SetMaxOpenConns(1)
	if err := w.PingContext(ctx); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("store: open %q: %w", path, err)
	}
	var r *sql.DB
	if before != nil && hasMigrations(ctx, w) {
		var err error
		if r, err = openRead(ctx, path); err != nil {
			_ = w.Close()
			return nil, err
		}
		if err := before(ctx, &Store{write: w, read: r}); err != nil {
			_ = r.Close()
			_ = w.Close()
			return nil, fmt.Errorf("store: before migrate %q: %w", path, err)
		}
	}
	if err := migrate(ctx, w, migs); err != nil {
		if r != nil {
			_ = r.Close()
		}
		_ = w.Close()
		return nil, fmt.Errorf("store: migrate %q: %w", path, err)
	}
	if r == nil {
		var err error
		if r, err = openRead(ctx, path); err != nil {
			_ = w.Close()
			return nil, err
		}
	}
	return &Store{write: w, read: r, mode: mode}, nil
}

func dsn(path string, q url.Values) string {
	u := url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}
	return u.String()
}

// Tx runs fn in a write transaction, committing if fn returns nil and rolling
// back on error or panic.
func (s *Store) Tx(ctx context.Context, fn func(*sql.Tx) error) (err error) {
	tx, err := s.write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("store: rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	s.commits.Add(1)
	return nil
}

// TxLazy is Tx for a write whose loss on power failure is harmless: the commit
// does not wait for the WAL to reach the disk (synchronous=NORMAL for this one
// transaction). The database stays consistent, the commit is made durable by
// the next ordinary commit, and a power loss before that only drops it, as if
// it had never run. Download checkpoints use it: the bitmap is a hint, and
// resuming from an older one downloads a few segments again. Anything that
// must survive power loss uses Tx.
func (s *Store) TxLazy(ctx context.Context, fn func(*sql.Tx) error) (err error) {
	if s.mode == "NORMAL" {
		return s.Tx(ctx, fn)
	}
	conn, err := s.write.Conn(ctx)
	if err != nil {
		return fmt.Errorf("store: conn: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `PRAGMA synchronous=NORMAL`); err != nil {
		return fmt.Errorf("store: synchronous: %w", err)
	}
	defer func() {
		// The writer connection is shared: it must go back to the configured mode.
		if _, rerr := conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA synchronous=`+s.mode); rerr != nil {
			err = errors.Join(err, fmt.Errorf("store: restore synchronous: %w", rerr))
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("store: rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	s.commits.Add(1)
	s.lazy.Add(1)
	return nil
}

// Commits returns how many write transactions this Store committed, and how
// many of them by TxLazy (without waiting for the log).
func (s *Store) Commits() (total, lazy int64) { return s.commits.Load(), s.lazy.Load() }

// Read returns the read-only pool.
func (s *Store) Read() *sql.DB { return s.read }

// Close closes both pools.
func (s *Store) Close() error {
	s.closeBatcher()
	return errors.Join(s.read.Close(), s.write.Close())
}

// SchemaVersion returns the highest applied migration version.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	return schemaVersion(ctx, s.read)
}
