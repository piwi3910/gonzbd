package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/store"
)

func openStore(t *testing.T, dir string) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(dir, DBFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// TestBackupIsConsistentUnderWrites takes backups while a writer commits
// pairs of rows in single transactions. Fails if a backup is a file copy
// that can tear a transaction (the two tables then disagree), or if the
// archive lacks a manifest that says it holds no secrets and the schema version.
func TestBackupIsConsistentUnderWrites(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, t.TempDir())
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE bk_a(n INTEGER); CREATE TABLE bk_b(n INTEGER)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := 0; ; n++ {
			select {
			case <-stop:
				return
			default:
			}
			_ = st.Tx(ctx, func(tx *sql.Tx) error {
				if _, err := tx.ExecContext(ctx, `INSERT INTO bk_a VALUES (?)`, n); err != nil {
					return err
				}
				_, err := tx.ExecContext(ctx, `INSERT INTO bk_b VALUES (?)`, n)
				return err
			})
		}
	}()
	defer func() { close(stop); wg.Wait() }()

	for i := 0; i < 5; i++ {
		time.Sleep(20 * time.Millisecond)
		out := filepath.Join(t.TempDir(), "b.tar.gz")
		m, err := WriteFile(ctx, st, out, Options{AppVersion: "test", TempDir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if m.ContainsSecrets || m.Secrets != nil || m.SchemaVersion != store.LatestSchemaVersion() || m.Format != Format {
			t.Errorf("manifest = %+v", m)
		}
		db := filepath.Join(t.TempDir(), DBFile)
		if _, err := Extract(out, db); err != nil {
			t.Fatal(err)
		}
		rst := openStore(t, filepath.Dir(db))
		var a, b int
		if err := rst.Read().QueryRow(`SELECT (SELECT COUNT(*) FROM bk_a), (SELECT COUNT(*) FROM bk_b)`).Scan(&a, &b); err != nil {
			t.Fatal(err)
		}
		if a != b {
			t.Fatalf("backup %d is torn: %d rows in bk_a, %d in bk_b", i, a, b)
		}
	}
}

// TestRestoreReplacesDatabase fails if restore runs while the state
// directory is locked, loses the previous database, leaves a stale WAL that
// would be replayed onto the restored file, accepts a tampered or foreign
// archive, or loses the encrypted secrets on the way back.
func TestRestoreReplacesDatabase(t *testing.T) {
	ctx := context.Background()
	src := openStore(t, t.TempDir())
	if err := apikeys.NewRepo(src).Set(ctx, apikeys.ScopeMain, "fake-key-for-restore-test"); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "b.tar.gz")
	if _, err := WriteFile(ctx, src, archive, Options{IncludeSecrets: true, Passphrase: "fake passphrase 1"}); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(archive); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("archive mode = %v %v, want 0600", fi, err)
	}

	state := t.TempDir()
	old := openStore(t, state)
	if err := apikeys.NewRepo(old).Set(ctx, apikeys.ScopeMain, "fake-key-previous-state"); err != nil {
		t.Fatal(err)
	}
	_ = old.Close()
	if err := os.WriteFile(filepath.Join(state, DBFile+"-wal"), []byte("stale wal"), 0o600); err != nil {
		t.Fatal(err)
	}

	held, err := LockState(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LockState(state); !errors.Is(err, ErrInUse) {
		t.Fatalf("second lock = %v, want ErrInUse", err)
	}
	m, err := RestoreWith(ctx, held, state, archive, "fake passphrase 1")
	if err != nil {
		t.Fatal(err)
	}
	if m.SecretsState() != SecretsEncrypted {
		t.Errorf("restore reported secrets as %q", m.SecretsState())
	}
	_ = held.Unlock()

	if _, err := os.Stat(filepath.Join(state, DBFile+"-wal")); err == nil {
		t.Error("the stale WAL was left next to the restored database")
	}
	for _, f := range []string{DBFile + ".pre-restore", DBFile + ".pre-restore-wal"} {
		if _, err := os.Stat(filepath.Join(state, f)); err != nil {
			t.Errorf("previous state not kept: %v", err)
		}
	}
	restored := openStore(t, state)
	if k, _ := apikeys.NewRepo(restored).Get(ctx, apikeys.ScopeMain); k != "fake-key-for-restore-test" {
		t.Errorf("restored key = %q", k)
	}
	// The kept previous database is usable and still has the old key.
	prevDir := t.TempDir()
	b, err := os.ReadFile(filepath.Join(state, DBFile+".pre-restore")) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prevDir, DBFile), b, 0o600); err != nil { //nolint:gosec // test temp path
		t.Fatal(err)
	}
	if k, _ := apikeys.NewRepo(openStore(t, prevDir)).Get(ctx, apikeys.ScopeMain); k != "fake-key-previous-state" {
		t.Errorf("previous database key = %q", k)
	}

	// A flipped byte in the database is caught by the checksum.
	bad := filepath.Join(t.TempDir(), "bad.tar.gz")
	rewrite(t, archive, bad, func(name string, b []byte) []byte {
		if name == dbName {
			b[len(b)/2] ^= 0xff
		}
		return b
	})
	l2, _ := LockState(t.TempDir())
	if _, err := Restore(ctx, l2, t.TempDir(), bad); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("tampered archive accepted: %v", err)
	}
	// Foreign content and a future format are refused.
	foreign := filepath.Join(t.TempDir(), "foreign.tar.gz")
	rewrite(t, archive, foreign, func(name string, b []byte) []byte {
		if name == manifestName {
			return bytes.Replace(b, []byte(`"format_version": 2`), []byte(`"format_version": 99`), 1)
		}
		return b
	})
	if _, err := Extract(foreign, filepath.Join(t.TempDir(), "x.db")); err == nil || !strings.Contains(err.Error(), "format version") {
		t.Errorf("future format accepted: %v", err)
	}
	if _, err := Extract(filepath.Join(state, DBFile), filepath.Join(t.TempDir(), "y.db")); err == nil {
		t.Error("a raw database was accepted as an archive")
	}
}

// rewrite copies a backup archive, letting edit change each entry's bytes.
func rewrite(t *testing.T, from, to string, edit func(name string, b []byte) []byte) {
	t.Helper()
	f, err := os.Open(from) //nolint:gosec // test temp path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	var out bytes.Buffer
	gw := gzip.NewWriter(&out)
	tw := tar.NewWriter(gw)
	for {
		h, err := tr.Next()
		if err != nil {
			break
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(tr)
		b := edit(h.Name, buf.Bytes())
		h.Size = int64(len(b))
		_ = tw.WriteHeader(h)
		_, _ = tw.Write(b)
	}
	_ = tw.Close()
	_ = gw.Close()
	if err := os.WriteFile(to, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}
