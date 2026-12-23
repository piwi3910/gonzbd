package backup

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/remotedl"
)

// TestRemoteSourceSecretsSealed fails if the password of a saved remote source is in a backup in the
// clear (in the archive or its database snapshot), is not in the sealed secrets entry (so a restore
// loses it), or is not back after a restore.
func TestRemoteSourceSecretsSealed(t *testing.T) {
	const secret = "FAKE-REMOTE-SOURCE-PASSWORD-0001" //nolint:gosec // obviously fake
	ctx := context.Background()
	f := newDestFixture(t, bytes.Repeat([]byte{3}, 32))
	srcs := remotedl.NewSources(f.st)
	src := remotedl.Source{Name: "Seedbox", Kind: remote.KindFTP, Config: remote.Config{Host: "seed.example.net", Username: "me"}, Secrets: remote.Secrets{Password: secret}}
	if err := srcs.Save(ctx, &src); err != nil {
		t.Fatal(err)
	}
	it, err := f.svc.Create(ctx, KindManual)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(f.svc.Dir(), it.Name)
	raw, _ := os.ReadFile(p) //nolint:gosec // test
	if bytes.Contains(raw, []byte(secret)) {
		t.Error("the archive holds the password in the clear")
	}
	for name, content := range entries(t, p) {
		if name != secretsName && bytes.Contains(content, []byte(secret)) {
			t.Errorf("entry %s holds the password", name)
		}
	}
	snap := filepath.Join(t.TempDir(), DBFile)
	if _, err := Extract(p, snap); err != nil {
		t.Fatal(err)
	}
	snapDB := openStore(t, filepath.Dir(snap))
	var inSnap string
	if err := snapDB.Read().QueryRow(`SELECT secret FROM remote_sources WHERE id = ?`, src.ID).Scan(&inSnap); err != nil || inSnap != "" {
		t.Errorf("snapshot secret = %q, %v; want blank", inSnap, err)
	}
	if err := f.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE remote_sources SET secret = '' WHERE id = ?`, src.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Restore(ctx, it.Name); err != nil {
		t.Fatal(err)
	}
	back, err := srcs.Get(ctx, src.ID)
	if err != nil || back.Secrets.Password != secret {
		t.Errorf("restored password = %q, %v", back.Secrets.Password, err)
	}
}
