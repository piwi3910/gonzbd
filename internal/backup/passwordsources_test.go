package backup

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/passwordsrc"
)

// GONZBD-235.7 (TestBackupIncludesPasswordSources). The password list sources
// are secrets like the hand-kept list: no entry of a backup holds the
// subscribed passwords, the address of a source with its query string, its
// header value or a password that opened an archive in the clear, the snapshot
// has them blanked, and the sealed secrets entry brings them back.
// Fails if a column of the sources is left out of secretSpecs: it would then
// travel in the database snapshot of every backup.
func TestBackupIncludesPasswordSources(t *testing.T) {
	ctx := context.Background()
	const (
		pwA     = "fake-SUBSCRIBED-PASSWORD-AAAA"
		pwB     = "fake-SUBSCRIBED-PASSWORD-BBBB"
		addr    = "https://lists.example/pw.txt?download=fake-QUERY-TOKEN-CCCC"
		header  = "Bearer fake-HEADER-VALUE-DDDD"
		success = "fake-OPENED-PASSWORD-EEEE"
	)
	src := openStore(t, t.TempDir())
	repo := passwordsrc.NewRepo(src)
	s, err := repo.Create(ctx, passwordsrc.Source{Name: "main", Kind: passwordsrc.KindURL, URL: addr, HeaderName: "Authorization", HeaderValue: header,
		Interval: passwordsrc.IntervalDaily, Enabled: true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveCopy(ctx, s.ID, []string{pwA, pwB}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repo.AddSuccess(ctx, success, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repo.AddSuccess(ctx, success+"-2", time.Now()); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "p.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	for entry, data := range entries(t, out) {
		for _, secret := range []string{pwA, pwB, "fake-QUERY-TOKEN-CCCC", "fake-HEADER-VALUE-DDDD", success} {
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
	found := map[string]string{}
	for _, it := range items {
		if it.Table == "password_sources" && it.Key == s.ID {
			found[it.Column] = it.Value
		}
		if it.Table == "password_successes" && it.Column == "password" && it.Value == success {
			found["success"] = it.Value
		}
	}
	for col, want := range map[string]string{"url": addr, "header_secret": header, "passwords": pwA + "\n" + pwB, "success": success} {
		if found[col] != want {
			t.Errorf("the sealed secrets hold %q for %s, want %q", found[col], col, want)
		}
	}
	// The snapshot has them blanked, and the counts that are no secret stay.
	left := passwordsrc.NewRepo(openStore(t, filepath.Dir(db)))
	got, err := left.Get(ctx, s.ID)
	if err != nil || got.URL != "" || got.HeaderValue != "" || got.Count != 2 {
		t.Fatalf("the snapshot holds %+v (%v)", got, err)
	}
	if c, err := left.Copy(ctx, s.ID); err != nil || len(c) != 0 {
		t.Fatalf("the snapshot still holds the copy: %v (%v)", c, err)
	}
	if n, err := left.Successes(ctx); err != nil || len(n) != 0 && n[success] != 0 {
		// Blanked passwords collapse to the empty string, never the real one.
		t.Fatalf("the snapshot still holds a password that opened an archive: %v (%v)", n, err)
	}
}
