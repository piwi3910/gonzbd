package backup

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/settings"
)

// TestACMEDNSSecretSealed: GONZBD-351. The DNS provider credential of the HTTPS certificate is in no
// entry of a backup in the clear, and comes back on restore from the encrypted entry only.
// Fails if settings.KeyACMEDNSSecret is left out of secretSpecs: the token would travel in the
// database snapshot.
func TestACMEDNSSecretSealed(t *testing.T) {
	ctx := context.Background()
	const token = "FAKE-DNS-PROVIDER-TOKEN-7731" //nolint:gosec // obviously fake
	src := openStore(t, t.TempDir())
	if err := settings.New(src).Set(ctx, settings.KeyACMEDNSSecret, token); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "d.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	for entry, data := range entries(t, out) {
		if bytes.Contains(data, []byte(token)) {
			t.Errorf("the DNS credential is in the clear in entry %s", entry)
		}
	}
	db := filepath.Join(t.TempDir(), DBFile)
	m, sealed, err := ExtractAll(out, db)
	if err != nil {
		t.Fatal(err)
	}
	items, err := openSecrets(sealed, *m.Secrets, Unlock{Passphrase: fakePhrase}, m.DBSHA256)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it.Table == "settings" && it.Key == settings.KeyACMEDNSSecret {
			found = it.Value == token
		}
	}
	if !found {
		t.Fatalf("the DNS credential is not in the sealed secrets: %v", items)
	}
	if left, _ := settings.New(openStore(t, filepath.Dir(db))).String(ctx, settings.KeyACMEDNSSecret, ""); left != "" {
		t.Fatalf("the snapshot still holds the credential: %q", left)
	}
}

// TestRestoreSettingsSecrets: every secret that lives in a row of the settings table comes back on
// restore. Fails if applySecrets writes back only one of them (the specs of those rows share a
// table and a column), which lost the proxy addresses, the password list and the DNS credential.
func TestRestoreSettingsSecrets(t *testing.T) {
	ctx := context.Background()
	want := map[string]string{
		settings.KeyACMEDNSSecret: "FAKE-DNS-PROVIDER-TOKEN-7731",
		settings.KeyOutboundProxy: "socks5://u:FAKE-PW-1@p1.lan:1080",
		settings.KeyNewsProxy:     "socks5://u:FAKE-PW-2@p2.lan:1080",
	}
	src := openStore(t, t.TempDir())
	for k, v := range want {
		if err := settings.New(src).Set(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(t.TempDir(), "d.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	held, err := LockState(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreWith(ctx, held, state, out, fakePhrase); err != nil {
		t.Fatal(err)
	}
	_ = held.Unlock()
	got := settings.New(openStore(t, state))
	for k, v := range want {
		if have, _ := got.String(ctx, k, ""); have != v {
			t.Errorf("%s restored as %q, want %q", k, have, v)
		}
	}
}
