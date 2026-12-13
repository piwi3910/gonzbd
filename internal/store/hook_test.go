package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// TestBeforeUpgradeBackup covers GONZBD-154.3 at the store: the BeforeMigrate
// hook runs on an existing database before a pending migration, sees the
// schema the previous version left, is not called for a
// new database, and an error from it stops the open without migrating.
// Fails if: the hook runs after the migrations, runs for a fresh database, or
// a failing hook lets the migration through.
func TestBeforeUpgradeBackup(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "hook.db")
	migs := []migration{
		{1, "a", `CREATE TABLE a (x INTEGER)`},
		{2, "b", `CREATE TABLE b (x INTEGER)`},
	}
	called := 0
	hook := func(ctx context.Context, st *Store) error {
		called++
		v, err := st.SchemaVersion(ctx)
		if err != nil || v != 1 {
			t.Errorf("hook saw schema version %d (%v), want 1: the migration must not have run", v, err)
		}
		return nil
	}
	s, err := openHook(ctx, path, migs[:1], "NORMAL", hook)
	if err != nil {
		t.Fatal(err)
	}
	if called != 0 {
		t.Fatal("the hook ran for a new database")
	}
	_ = s.Close()

	s, err = openHook(ctx, path, migs, "NORMAL", hook)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := s.SchemaVersion(ctx); called != 1 || v != 2 {
		t.Fatalf("hook calls = %d, schema = %d; want 1 and 2", called, v)
	}
	_ = s.Close()

	path2 := filepath.Join(dir, "fail.db")
	s, err = openHook(ctx, path2, migs[:1], "NORMAL", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	boom := errors.New("no space left")
	if _, err := openHook(ctx, path2, migs, "NORMAL", func(context.Context, *Store) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("open with a failing hook = %v, want the hook's error", err)
	}
	s, err = openHook(ctx, path2, migs[:1], "NORMAL", nil)
	if err != nil {
		t.Fatalf("the failed open must leave the old schema usable: %v", err)
	}
	defer func() { _ = s.Close() }()
	if tableExists(t, s, "b") {
		t.Error("the migration ran although the hook failed")
	}
}
