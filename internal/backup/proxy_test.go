package backup

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestProxyCredentialsSealed: GONZBD-183. The SOCKS5 proxy addresses carry
// credentials, so no entry of a backup holds them in the clear.
// Fails if the per-server proxy or the news proxy setting is left out of
// secretSpecs: the password would travel in the database snapshot.
func TestProxyCredentialsSealed(t *testing.T) {
	ctx := context.Background()
	const perServer, global = "socks5://u:FAKE-PROXY-PW-AAAA@p1.lan:1080", "socks5://u:FAKE-PROXY-PW-BBBB@p2.lan:1080"
	src := openStore(t, t.TempDir())
	if err := src.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO servers (id, name, host, port, max_conns, proxy, created_at, updated_at)
			VALUES ('s1','n','h',119,1,?,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, perServer)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := settings.New(src).Set(ctx, settings.KeyNewsProxy, global); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "p.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	for entry, data := range entries(t, out) {
		for _, secret := range []string{"FAKE-PROXY-PW-AAAA", "FAKE-PROXY-PW-BBBB"} {
			if bytes.Contains(data, []byte(secret)) {
				t.Errorf("%q appears in the clear in entry %s", secret, entry)
			}
		}
	}
}
