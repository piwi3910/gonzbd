package backup

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestPasswordListStored: GONZBD-174. The archive password list is a secret:
// no entry of a backup holds it in the clear, the snapshot has it blanked,
// and the sealed secrets entry brings it back.
// Fails if the list is left out of secretSpecs: it would then travel in the
// database snapshot of every backup.
func TestPasswordListStored(t *testing.T) {
	ctx := context.Background()
	const a, b = "FAKE-LIST-PASSWORD-AAAA", "FAKE-LIST-PASSWORD-BBBB"
	src := openStore(t, t.TempDir())
	if err := settings.New(src).SetPasswords(ctx, []string{a, b}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "p.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	for entry, data := range entries(t, out) {
		for _, secret := range []string{a, b} {
			if bytes.Contains(data, []byte(secret)) {
				t.Errorf("%q appears in the clear in entry %s", secret, entry)
			}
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
		if it.Table == "settings" && it.Key == settings.KeyPasswordList {
			found = it.Value == a+"\n"+b
		}
	}
	if !found {
		t.Fatalf("the password list is not in the sealed secrets: %v", items)
	}
	left, err := settings.New(openStore(t, filepath.Dir(db))).Passwords(ctx)
	if err != nil || len(left) != 0 {
		t.Fatalf("the snapshot still holds the password list: %v (%v)", left, err)
	}
}
