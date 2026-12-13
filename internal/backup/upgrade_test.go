package backup

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// TestBeforeUpgradeBackup covers GONZBD-154.3: the first start of a new
// version writes a "before upgrade" backup of the old database, named for the
// version that made it, and later starts of the same version do not.
// Fails if: no backup is written when the version changed, one is written for
// a new database or for a restart of the same version, the manifest does not
// name the old version, the backup is not of kind before_upgrade, or a
// database that never recorded a version is not treated as an upgrade.
func TestBeforeUpgradeBackup(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, DBFile)
	opts := ServiceOptions{Dir: filepath.Join(dir, "backups"), TempDir: dir}
	open := func(version string) *store.Store {
		t.Helper()
		st, err := store.OpenWith(ctx, dbPath, store.Options{BeforeMigrate: BeforeUpgrade(opts, version)})
		if err != nil {
			t.Fatal(err)
		}
		if err := settings.New(st).Set(ctx, settings.KeyLastVersion, version); err != nil {
			t.Fatal(err)
		}
		return st
	}
	list := func(st *store.Store) []Item {
		t.Helper()
		o := opts
		o.Store = st
		svc, err := NewService(o)
		if err != nil {
			t.Fatal(err)
		}
		items, err := svc.List()
		if err != nil {
			t.Fatal(err)
		}
		return items
	}

	st := open("1.0.0") // a new database: nothing to back up
	if n := len(list(st)); n != 0 {
		t.Fatalf("a new database got %d backups, want none", n)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	st = open("1.0.0") // a restart of the same version
	if n := len(list(st)); n != 0 {
		t.Fatalf("a restart got %d backups, want none", n)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	st = open("1.1.0") // the first start of a new version
	items := list(st)
	if len(items) != 1 {
		t.Fatalf("an upgrade left %d backups, want 1", len(items))
	}
	if it := items[0]; it.Kind != KindBeforeUpgrade || it.AppVersion != "1.0.0" || it.SchemaVersion == 0 {
		t.Fatalf("backup = %+v, want a before_upgrade backup made by 1.0.0", it)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	st = open("1.1.0") // restarted after the upgrade
	if n := len(list(st)); n != 1 {
		t.Fatalf("restart after the upgrade: %d backups, want still 1", n)
	}
	// A database from before versions were recorded counts as an upgrade.
	err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, settings.KeyLastVersion)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st = open("1.1.0")
	defer func() { _ = st.Close() }()
	items = list(st)
	if len(items) != 2 {
		t.Fatalf("a database without a recorded version left %d backups, want 2", len(items))
	}
	if items[0].AppVersion != "unknown" {
		t.Errorf("newest backup made by %q, want unknown", items[0].AppVersion)
	}
}
