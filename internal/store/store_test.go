package store

import (
	"context"
	"database/sql"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func tableExists(t *testing.T, s *Store, name string) bool {
	t.Helper()
	var n int
	err := s.Read().QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestMigrationsUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	migs := []migration{
		{1, "a", `CREATE TABLE a (x INTEGER)`},
		{2, "b", `CREATE TABLE b (x INTEGER)`},
	}

	// Fails if migrations stop being applied in order on a fresh database.
	s, err := open(ctx, path, migs[:1], "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := s.SchemaVersion(ctx); v != 1 || !tableExists(t, s, "a") || tableExists(t, s, "b") {
		t.Fatalf("fresh db wrong, version %d", v)
	}
	_ = s.Close()

	// Fails if an upgrade re-applies or skips migrations.
	s, err = open(ctx, path, migs, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := s.SchemaVersion(ctx); v != 2 || !tableExists(t, s, "b") {
		t.Fatalf("upgrade wrong, version %d", v)
	}
	_ = s.Close()

	// Fails if re-opening an up-to-date database is not a no-op (CREATE TABLE would error).
	s, err = open(ctx, path, migs, "NORMAL")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("schema_migrations rows = %d, %v", n, err)
	}
	_ = s.Close()

	// Fails if a database newer than the binary is accepted.
	if _, err := open(ctx, path, migs[:1], "NORMAL"); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("want newer-version refusal, got %v", err)
	}

	// Fails if the embedded 0001 migration no longer creates the jobs schema.
	s, err = Open(ctx, filepath.Join(t.TempDir(), "real.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if !tableExists(t, s, "jobs") || !tableExists(t, s, "job_history") {
		t.Fatal("jobs schema missing")
	}
}

func TestMigrationFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	good := migration{1, "a", `CREATE TABLE a (x INTEGER)`}
	s, err := open(ctx, path, []migration{good}, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	// Fails if a failing migration is not rolled back (table c would survive) or Open swallows the error.
	bad := migration{2, "bad", `CREATE TABLE c (x INTEGER); INSERT INTO nonexistent VALUES (1)`}
	if _, err := open(ctx, path, []migration{good, bad}, "NORMAL"); err == nil || !strings.Contains(err.Error(), "0002_bad") {
		t.Fatalf("want migration error, got %v", err)
	}
	s, err = open(ctx, path, []migration{good}, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if v, _ := s.SchemaVersion(ctx); v != 1 {
		t.Fatalf("version = %d, want 1", v)
	}
	if tableExists(t, s, "c") {
		t.Fatal("partial migration left table c behind")
	}
	if !tableExists(t, s, "a") {
		t.Fatal("previous schema damaged")
	}
}

func TestTxRollbackAndReadOnly(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	boom := errors.New("boom")

	// Fails if Tx commits when fn returns an error.
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO schema_migrations VALUES (99,'x','x')`); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	if v, _ := s.SchemaVersion(ctx); v == 99 {
		t.Fatal("rolled-back write visible")
	}

	// Fails if Tx does not roll back on panic (the single connection would stay locked).
	func() {
		defer func() { _ = recover() }()
		_ = s.Tx(ctx, func(tx *sql.Tx) error {
			_, _ = tx.Exec(`INSERT INTO schema_migrations VALUES (99,'x','x')`)
			panic("x")
		})
	}()
	if err := s.Tx(ctx, func(*sql.Tx) error { return nil }); err != nil {
		t.Fatalf("tx after panic: %v", err)
	}
	if v, _ := s.SchemaVersion(ctx); v == 99 {
		t.Fatal("panicked write visible")
	}

	// Fails if the read pool is writable.
	if _, err := s.Read().Exec(`DELETE FROM schema_migrations`); err == nil {
		t.Fatal("read pool accepted a write")
	}
}

func TestOnlyStoreImportsDriver(t *testing.T) {
	// Fails if any package outside internal/store imports the SQLite driver.
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	storeDir := filepath.Join(root, "internal", "store")
	seen := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".git", ".claude", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		seen++
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == "github.com/mattn/go-sqlite3" && filepath.Dir(p) != storeDir {
				t.Errorf("%s imports the SQLite driver; only internal/store may", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("walked no Go files")
	}
	if _, err := os.Stat(storeDir); err != nil {
		t.Fatal(err)
	}
}

func TestOpenWithSynchronous(t *testing.T) {
	ctx := context.Background()
	// pragma synchronous values: 1 = NORMAL, 2 = FULL.
	for _, tc := range []struct {
		mode string
		want int
	}{{"", 2}, {"normal", 1}, {"NORMAL", 1}, {"FULL", 2}, {"full", 2}} {
		s, err := OpenWith(ctx, filepath.Join(t.TempDir(), "t.db"), Options{Synchronous: tc.mode})
		if err != nil {
			t.Fatalf("mode %q: %v", tc.mode, err)
		}
		var got int
		// Fails if the option is not applied to the writer connection.
		err = s.Tx(ctx, func(tx *sql.Tx) error { return tx.QueryRow(`PRAGMA synchronous`).Scan(&got) })
		_ = s.Close()
		if err != nil || got != tc.want {
			t.Fatalf("mode %q: synchronous=%d err=%v, want %d", tc.mode, got, err, tc.want)
		}
	}
	// Fails if an unknown mode is silently accepted (OFF would drop durability).
	if _, err := OpenWith(ctx, filepath.Join(t.TempDir(), "t.db"), Options{Synchronous: "OFF"}); err == nil {
		t.Fatal("OFF accepted")
	}
}

func TestOpenWithFullFsync(t *testing.T) {
	ctx := context.Background()
	for _, on := range []bool{false, true} {
		s, err := OpenWith(ctx, filepath.Join(t.TempDir(), "t.db"), Options{FullFsync: on})
		if err != nil {
			t.Fatal(err)
		}
		var got bool
		// Fails if the pragma is not set on the connection that writes.
		err = s.Tx(ctx, func(tx *sql.Tx) error { return tx.QueryRow(`PRAGMA fullfsync`).Scan(&got) })
		_ = s.Close()
		if err != nil || got != on {
			t.Fatalf("FullFsync=%v: pragma=%v err=%v", on, got, err)
		}
	}
}

// TestConcurrentReadersKeepTheirConnections: the read pool keeps enough idle connections for the
// readers a busy instance has at once (API polls, the engine, the workers). With database/sql's
// default of two, every burst closed the others and the next burst opened them again, each a
// sqlite3_open with its PRAGMAs. Fails if a connection is closed for being over the idle limit.
func TestConcurrentReadersKeepTheirConnections(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for range 20 {
		var wg sync.WaitGroup
		for range 6 {
			wg.Go(func() {
				var n int
				_ = s.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master`).Scan(&n)
			})
		}
		wg.Wait()
	}
	if st := s.Read().Stats(); st.MaxIdleClosed != 0 {
		t.Fatalf("%d read connections were closed for exceeding the idle limit; %d open", st.MaxIdleClosed, st.OpenConnections)
	}
}

// TestTxLazy: a lazy transaction commits without syncing the log, and the
// shared writer connection is back at its configured mode afterwards, also
// when the transaction failed.
// Fails if: TxLazy runs at FULL (the periodic checkpoint then pays a log sync
// each), leaves the connection at NORMAL (every later commit, a submission
// among them, would lose its power-loss guarantee), or loses a committed row.
func TestTxLazy(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	mode := func(fn func(context.Context, func(*sql.Tx) error) error) (got int) {
		t.Helper()
		if err := fn(ctx, func(tx *sql.Tx) error { return tx.QueryRow(`PRAGMA synchronous`).Scan(&got) }); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := mode(s.TxLazy); got != 1 {
		t.Fatalf("inside TxLazy synchronous=%d, want 1 (NORMAL)", got)
	}
	if got := mode(s.Tx); got != 2 {
		t.Fatalf("after TxLazy synchronous=%d, want 2 (FULL)", got)
	}
	boom := errors.New("boom")
	if err := s.TxLazy(ctx, func(tx *sql.Tx) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("error %v, want boom", err)
	}
	if got := mode(s.Tx); got != 2 {
		t.Fatalf("after a failed TxLazy synchronous=%d, want 2 (FULL)", got)
	}
	if err := s.TxLazy(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`CREATE TABLE lazy_t(v INTEGER)`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO lazy_t VALUES (7)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT v FROM lazy_t`).Scan(&v); err != nil || v != 7 {
		t.Fatalf("row %d err %v", v, err)
	}
	if total, lazy := s.Commits(); lazy != 2 || total < 4 {
		t.Fatalf("commits total=%d lazy=%d, want lazy 2 (the failed one does not count)", total, lazy)
	}
}

// TestEveryConnectionKeepsTempFilesInMemory: SQLite opens a temporary file for a statement journal,
// a sorter or a temporary table, in SQLITE_TMPDIR, TMPDIR, /var/tmp, /usr/tmp, /tmp or the working
// directory. The image runs with a read-only root filesystem and no tmpfs (see the Dockerfile), so
// none of them can be written and the statement failed with "disk I/O error: permission denied".
// Fails if a connection of the writer or the read pool does not have temp_store = MEMORY, which
// keeps that scratch space off the disk.
func TestEveryConnectionKeepsTempFilesInMemory(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	const memory = 2 // PRAGMA temp_store: 0 default, 1 file, 2 memory
	check := func(what string, db *sql.DB, n int) {
		t.Helper()
		// Hold several connections at once so the pool opens more than one.
		var conns []*sql.Conn
		for range n {
			c, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			conns = append(conns, c)
		}
		for i, c := range conns {
			var got int
			if err := c.QueryRowContext(ctx, `PRAGMA temp_store`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != memory {
				t.Errorf("%s connection %d: temp_store = %d, want %d (memory)", what, i, got, memory)
			}
			_ = c.Close()
		}
	}
	check("read", s.Read(), 4)
	check("write", s.write, 1) // the writer is one connection
}
