package backup

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// fakeBackupKey and fakeOtherKey are obviously fake keys for tests.
func fakeKey(b byte) []byte { return bytes.Repeat([]byte{b}, KeyBytes) }

func newKeyedService(t *testing.T, st *store.Store, key []byte) *Service {
	t.Helper()
	svc, err := NewService(ServiceOptions{Store: st, Dir: filepath.Join(t.TempDir(), "backups"), TempDir: t.TempDir(), Key: key})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

// TestBackupKeyCreated: the first start makes a 32 byte backup key in the
// state directory, mode 0600, and later starts read the same key. A file that
// is not a key is refused and left alone.
// Fails if no key is created, it is not 32 random bytes, the mode is looser
// than 0600, a second call makes a different key, a loose mode is kept, or a
// damaged key file is overwritten.
func TestBackupKeyCreated(t *testing.T) {
	dir := t.TempDir()
	k1, err := LoadOrCreateKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(k1) != KeyBytes || bytes.Equal(k1, make([]byte, KeyBytes)) {
		t.Fatalf("key = %x, want 32 random bytes", k1)
	}
	path := filepath.Join(dir, KeyFile)
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o, want 600", fi.Mode().Perm())
	}
	// A restart reads the same key, and tightens a mode someone loosened.
	if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // loosening the mode on purpose
		t.Fatal(err)
	}
	k2, err := LoadOrCreateKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(k1, k2) {
		t.Error("the key changed across a restart")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode after a restart = %o, want 600", fi.Mode().Perm())
	}
	if len(KeyID(k1)) != 16 || KeyID(k1) == KeyID(fakeKey(1)) {
		t.Errorf("key id %q", KeyID(k1))
	}
	// A damaged file is an error and stays as it is.
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, KeyFile), []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateKey(bad); err == nil {
		t.Error("a 5 byte key file was accepted")
	}
	if b, _ := os.ReadFile(filepath.Join(bad, KeyFile)); string(b) != "short" { //nolint:gosec // test temp path
		t.Error("a damaged key file was overwritten")
	}
	// Pasted keys: hex, either case, and nothing else.
	if p, err := ParseKey("  " + strings.ToUpper(FormatKey(k1)) + "\n"); err != nil || !bytes.Equal(p, k1) {
		t.Errorf("ParseKey = %x, %v", p, err)
	}
	for _, s := range []string{"", "zz", FormatKey(k1)[:60]} {
		if _, err := ParseKey(s); err == nil {
			t.Errorf("ParseKey(%q) accepted", s)
		}
	}
}

// TestEveryBackupHoldsSecrets: the nightly, before-upgrade, before-import,
// before-restore and manual backups all hold secrets.enc sealed with the
// instance backup key, and the manifest names the key id. No secret is in the
// clear in any of them.
// Fails if any kind of backup lacks secrets.enc, names another key, is sealed
// by a passphrase, or holds a secret in the clear.
func TestEveryBackupHoldsSecrets(t *testing.T) {
	ctx := context.Background()
	key := fakeKey(7)
	st := openStore(t, t.TempDir())
	seedSecrets(t, st, "Alpha", fakeServerPass, fakeAPIKey)
	svc := newKeyedService(t, st, key)

	// Manual, before import, before restore (made by a restore).
	if _, err := svc.Create(ctx, KindManual); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, KindBeforeImport); err != nil {
		t.Fatal(err)
	}
	items, _ := svc.List()
	if _, err := svc.Restore(ctx, items[0].Name); err != nil {
		t.Fatal(err)
	}
	// Nightly: the time has come.
	svc.NightlyOnce(ctx, func(context.Context) (string, int, error) { return "00:00", 30, nil })

	// Before upgrade: the old database is backed up before the migrations.
	dir := t.TempDir()
	up := ServiceOptions{Dir: filepath.Join(dir, "backups"), TempDir: dir, Key: key}
	old, err := store.OpenWith(ctx, filepath.Join(dir, DBFile), store.Options{BeforeMigrate: BeforeUpgrade(up, "1.0.0")})
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.New(old).Set(ctx, settings.KeyLastVersion, "0.9.0"); err != nil {
		t.Fatal(err)
	}
	_ = old.Close()
	old, err = store.OpenWith(ctx, filepath.Join(dir, DBFile), store.Options{BeforeMigrate: BeforeUpgrade(up, "1.0.0")})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = old.Close() }()
	up.Store = old
	upSvc, err := NewService(up)
	if err != nil {
		t.Fatal(err)
	}

	seen := map[Kind]bool{}
	for _, s := range []*Service{svc, upSvc} {
		all, err := s.List()
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range all {
			seen[it.Kind] = true
			p := filepath.Join(s.Dir(), it.Name)
			m, err := ReadManifest(p)
			if err != nil {
				t.Fatal(err)
			}
			if m.FormatVersion != 3 || m.Secrets == nil || !m.Secrets.ByKey() || m.Secrets.KeyID != KeyID(key) || it.Secrets != SecretsEncrypted || it.KeyID != KeyID(key) || it.Sealing != SealKey {
				t.Errorf("%s (%s): manifest %+v item %+v", it.Name, it.Kind, m, it)
			}
			e := entries(t, p)
			if len(e[secretsName]) == 0 {
				t.Errorf("%s (%s) has no secrets.enc", it.Name, it.Kind)
			}
			for name, data := range e {
				for _, secret := range []string{fakeServerPass, fakeAPIKey, FormatKey(key)} {
					if bytes.Contains(data, []byte(secret)) || bytes.Contains(data, key) {
						t.Errorf("%s: %q or the key in the clear in %s", it.Name, secret, name)
					}
				}
			}
		}
	}
	for _, k := range []Kind{KindManual, KindNightly, KindBeforeUpgrade, KindBeforeImport, KindBeforeRestore} {
		if !seen[k] {
			t.Errorf("no %s backup was made", k)
		}
	}
}

// TestBackupWithPassphrase: a backup on request may be sealed with a
// passphrase instead of the key. It opens with the passphrase on another
// instance, never with the wrong key, and the passphrase is in no file, log
// line or manifest. A format 2 archive (no sealing field) still restores.
// Fails if the passphrase backup names a key, is opened by a key, leaks the
// passphrase, or a format 2 archive no longer restores.
func TestBackupWithPassphrase(t *testing.T) {
	ctx := context.Background()
	key := fakeKey(7)
	st := openStore(t, t.TempDir())
	seedSecrets(t, st, "Alpha", fakeServerPass, fakeAPIKey)
	var logs bytes.Buffer
	svc := newTestService(t, st, &logs, nil)
	svc.o.Key = key

	it, err := svc.CreateWith(ctx, KindManual, CreateOptions{Passphrase: fakePhrase})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(svc.Dir(), it.Name)
	m, err := ReadManifest(p)
	if err != nil {
		t.Fatal(err)
	}
	if m.Secrets == nil || m.Secrets.ByKey() || m.Secrets.KeyID != "" || m.Secrets.KDF != "argon2id" || it.Sealing != SealPassphrase {
		t.Fatalf("manifest = %+v", m.Secrets)
	}
	if _, err := svc.CreateWith(ctx, KindManual, CreateOptions{Passphrase: "short"}); !errors.Is(err, ErrPassphraseRequired) {
		t.Errorf("short passphrase: %v", err)
	}
	for name, data := range entries(t, p) {
		if bytes.Contains(data, []byte(fakePhrase)) || bytes.Contains(data, []byte(fakeServerPass)) {
			t.Errorf("secret in the clear in %s", name)
		}
	}
	if strings.Contains(logs.String(), fakePhrase) || strings.Contains(logs.String(), FormatKey(key)) {
		t.Error("a passphrase or key was logged")
	}
	if _, err := svc.RestoreUnlock(ctx, it.Name, Unlock{Key: key}); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("a key opened a passphrase backup: %v", err)
	}
	// Another machine: a new instance, its own key, opens it with the passphrase.
	other := openStore(t, t.TempDir())
	osvc := newKeyedService(t, other, fakeKey(9))
	dst := filepath.Join(osvc.Dir(), it.Name)
	if err := os.MkdirAll(osvc.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)                              //nolint:gosec // test temp path
	if err := os.WriteFile(dst, raw, 0o600); err != nil { //nolint:gosec // test temp path
		t.Fatal(err)
	}
	res, err := osvc.RestoreWith(ctx, it.Name, fakePhrase)
	if err != nil || !res.SecretsOutcome.Restored {
		t.Fatalf("restore with the passphrase: %+v, %v", res, err)
	}
	if pw, ok := serverPassword(t, other, "Alpha"); !ok || pw != fakeServerPass {
		t.Errorf("Alpha password = %q (%v)", pw, ok)
	}

	// A format 2 archive: no sealing field, format_version 2.
	v2 := filepath.Join(svc.Dir(), "backup-20200101T000000Z.tar.gz")
	rewrite(t, p, v2, func(name string, b []byte) []byte {
		if name != manifestName {
			return b
		}
		b = bytes.Replace(b, []byte(`"format_version": 3`), []byte(`"format_version": 2`), 1)
		return bytes.Replace(b, []byte(`"sealing": "passphrase",`), nil, 1)
	})
	if m2, err := ReadManifest(v2); err != nil || m2.FormatVersion != 2 || m2.Secrets.ByKey() {
		t.Fatalf("format 2 manifest: %+v, %v", m2, err)
	}
	if res, err := svc.RestoreWith(ctx, "backup-20200101T000000Z.tar.gz", fakePhrase); err != nil || !res.SecretsOutcome.Restored {
		t.Errorf("format 2 restore: %+v, %v", res, err)
	}
}

// TestRestoreWithInstanceKey: a restore on the instance that made the backup
// opens its secrets without being given anything, and a dry run says so.
// Fails if the restore keeps the live secrets instead of the backup's, the
// dry run says it needs something, or an offline restore into the same state
// directory does not use the key kept there.
func TestRestoreWithInstanceKey(t *testing.T) {
	ctx := context.Background()
	state := t.TempDir()
	key, err := LoadOrCreateKey(state)
	if err != nil {
		t.Fatal(err)
	}
	st := openStore(t, t.TempDir())
	seedSecrets(t, st, "Alpha", fakeServerPass, fakeAPIKey)
	svc := newKeyedService(t, st, key)
	it, err := svc.Create(ctx, KindNightly)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE servers SET password = 'FAKE-CHANGED-PASSWORD' WHERE name = 'Alpha'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pv, err := svc.DryRun(ctx, it.Name)
	if err != nil {
		t.Fatal(err)
	}
	if !pv.SecretsOpen || pv.Sealing != SealKey || pv.KeyID != KeyID(key) || len(pv.Warnings) != 0 {
		t.Errorf("dry run = %+v, want secrets that open without asking", pv)
	}
	res, err := svc.Restore(ctx, it.Name)
	if err != nil || !res.SecretsOutcome.Restored {
		t.Fatalf("restore: %+v, %v", res, err)
	}
	if pw, _ := serverPassword(t, st, "Alpha"); pw != fakeServerPass {
		t.Errorf("Alpha password = %q, want the backup's", pw)
	}

	// Offline, into the state directory that holds the key.
	p, _ := svc.Path(it.Name)
	lock, err := LockState(state)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Unlock() }()
	if _, err := RestoreWith(ctx, lock, state, p, ""); err != nil {
		t.Fatal(err)
	}
	db, err := openFile(filepath.Join(state, DBFile), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	items, err := readSecrets(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range items {
		found = found || s.Value == fakeServerPass
	}
	if !found {
		t.Error("the offline restore did not bring the secrets back")
	}
}

// TestRestoreWithPastedKey: on another instance a backup sealed with the
// first one's key restores its secrets when that key is pasted, is refused
// with a wrong key before anything changes, and without a key restores
// everything except the secrets.
// Fails if the pasted key does not open the secrets, a wrong key is accepted
// or changes anything, or a restore without the key fails or wipes the
// secrets the instance has.
func TestRestoreWithPastedKey(t *testing.T) {
	ctx := context.Background()
	key := fakeKey(7)
	src := openStore(t, t.TempDir())
	seedSecrets(t, src, "Alpha", fakeServerPass, fakeAPIKey)
	ssvc := newKeyedService(t, src, key)
	it, err := ssvc.Create(ctx, KindManual)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(ssvc.Dir(), it.Name))
	if err != nil {
		t.Fatal(err)
	}

	newInstance := func() (*Service, *store.Store) {
		st := openStore(t, t.TempDir())
		seedSecrets(t, st, "Alpha", "FAKE-LOCAL-PASSWORD", "FAKE-LOCAL-API-KEY-00000000000")
		svc := newKeyedService(t, st, fakeKey(9))
		if err := os.WriteFile(filepath.Join(svc.Dir(), it.Name), raw, 0o600); err != nil { //nolint:gosec // test temp path
			t.Fatal(err)
		}
		return svc, st
	}

	// Without the key: everything but the secrets, which stay as they are.
	svc, st := newInstance()
	pv, err := svc.DryRun(ctx, it.Name)
	if err != nil || pv.SecretsOpen || pv.Sealing != SealKey || len(pv.Warnings) == 0 {
		t.Fatalf("dry run = %+v, %v: want a backup that asks for the key", pv, err)
	}
	res, err := svc.Restore(ctx, it.Name)
	if err != nil || res.SecretsOutcome.Restored || !res.Kept {
		t.Fatalf("restore without the key: %+v, %v", res, err)
	}
	// Servers have their own ids on each instance, so the backup's server
	// comes back with a blank password; the API key of the instance stays.
	if pw, ok := serverPassword(t, st, "Alpha"); !ok || pw != "" {
		t.Errorf("password without the key = %q (%v), want the server back with a blank password", pw, ok)
	}
	if k, _ := apikeys.NewRepo(st).Get(ctx, apikeys.ScopeMain); k != "FAKE-LOCAL-API-KEY-00000000000" {
		t.Errorf("main API key without the key = %q, want the one in place", k)
	}

	// A wrong key, and a wrong passphrase for a key backup: nothing changes.
	svc, st = newInstance()
	for _, u := range []Unlock{{Key: fakeKey(1)}, {Passphrase: fakePhrase}} {
		if _, err := svc.RestoreUnlock(ctx, it.Name, u); !errors.Is(err, ErrWrongKey) {
			t.Errorf("restore with %+v: %v, want ErrWrongKey", u, err)
		}
		if _, err := svc.DryRunUnlock(ctx, it.Name, u); !errors.Is(err, ErrWrongKey) {
			t.Errorf("dry run with %+v: %v, want ErrWrongKey", u, err)
		}
	}
	if pw, _ := serverPassword(t, st, "Alpha"); pw != "FAKE-LOCAL-PASSWORD" {
		t.Errorf("a refused restore changed the password to %q", pw)
	}

	// The right key, as pasted.
	pasted, err := ParseKey(FormatKey(key))
	if err != nil {
		t.Fatal(err)
	}
	pv, err = svc.DryRunUnlock(ctx, it.Name, Unlock{Key: pasted})
	if err != nil || !pv.SecretsOpen {
		t.Fatalf("dry run with the key = %+v, %v", pv, err)
	}
	res, err = svc.RestoreUnlock(ctx, it.Name, Unlock{Key: pasted})
	if err != nil || !res.SecretsOutcome.Restored {
		t.Fatalf("restore with the key: %+v, %v", res, err)
	}
	if pw, _ := serverPassword(t, st, "Alpha"); pw != fakeServerPass {
		t.Errorf("password with the key = %q, want the backup's", pw)
	}
}
