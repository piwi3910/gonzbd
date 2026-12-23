package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Obviously fake values: none of them is a real credential.
const (
	fakeServerPass = "FAKE-SERVER-PASSWORD-0001"
	fakeAPIKey     = "FAKE-API-KEY-0000000000000000" //nolint:gosec // obviously fake
	fakePhrase     = "fake backup passphrase"
)

func seedSecrets(t *testing.T, st *store.Store, serverName, pass, key string) {
	t.Helper()
	ctx := context.Background()
	if _, err := servers.NewRepo(st).Create(ctx, servers.Server{Name: serverName, Host: "news.example.invalid", Port: 563, TLS: true, Username: "u", Password: pass, MaxConns: 5, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := apikeys.NewRepo(st).Set(ctx, apikeys.ScopeMain, key); err != nil {
		t.Fatal(err)
	}
}

func serverPassword(t *testing.T, st *store.Store, name string) (string, bool) {
	t.Helper()
	var p string
	err := st.Read().QueryRow(`SELECT password FROM servers WHERE name = ?`, name).Scan(&p)
	return p, err == nil
}

// entries returns the decompressed content of every archive entry.
func entries(t *testing.T, path string) map[string][]byte {
	t.Helper()
	f, err := os.Open(path) //nolint:gosec // test temp path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		out[h.Name] = b
	}
}

// TestBackupSecretsEncrypted: with include-secrets on, no secret is in the
// archive in the clear (not in the database snapshot, not in the secrets
// entry, not in the manifest); the secrets entry is argon2id + AES-GCM with
// a fresh salt and nonce per backup; with the passphrase the secrets come
// back; without include-secrets there is no secrets entry at all.
// Fails if the snapshot still holds a password (also in freed pages), the
// secrets are written unencrypted, a salt or nonce repeats, a flipped bit in
// the secrets entry is accepted, or a short passphrase is allowed.
func TestBackupSecretsEncrypted(t *testing.T) {
	ctx := context.Background()
	src := openStore(t, t.TempDir())
	seedSecrets(t, src, "Alpha", fakeServerPass, fakeAPIKey)

	plain := filepath.Join(t.TempDir(), "plain.tar.gz")
	mp, err := WriteFile(ctx, src, plain, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if mp.Secrets != nil || mp.ContainsSecrets || mp.SecretsState() != SecretsNone {
		t.Fatalf("default backup manifest = %+v, want no secrets", mp)
	}
	if _, ok := entries(t, plain)[secretsName]; ok {
		t.Fatal("a backup made without include-secrets has a secrets entry")
	}

	a, b := filepath.Join(t.TempDir(), "a.tar.gz"), filepath.Join(t.TempDir(), "b.tar.gz")
	ma, err := WriteFile(ctx, src, a, Options{Passphrase: fakePhrase})
	if err != nil {
		t.Fatal(err)
	}
	mb, err := WriteFile(ctx, src, b, Options{Passphrase: fakePhrase})
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"plain": plain, "a": a, "b": b} {
		for entry, data := range entries(t, path) {
			for _, secret := range []string{fakeServerPass, fakeAPIKey, fakePhrase} {
				if bytes.Contains(data, []byte(secret)) {
					t.Errorf("%s: %q appears in the clear in entry %s", name, secret, entry)
				}
			}
		}
	}
	if ma.Secrets == nil || ma.Secrets.KDF != "argon2id" || ma.Secrets.Cipher != "aes-256-gcm" || ma.Secrets.Format != SecretsFormat ||
		ma.Secrets.MemoryKiB < 19*1024 || ma.FormatVersion != 3 || ma.SecretsState() != SecretsEncrypted {
		t.Fatalf("manifest = %+v", ma)
	}
	if ma.Secrets.Salt == mb.Secrets.Salt || ma.Secrets.Nonce == mb.Secrets.Nonce {
		t.Error("two backups share a salt or a nonce")
	}

	// With the passphrase the secrets come back.
	db := filepath.Join(t.TempDir(), DBFile)
	m, sealed, err := ExtractAll(a, db)
	if err != nil {
		t.Fatal(err)
	}
	items, err := openSecrets(sealed, *m.Secrets, Unlock{Passphrase: fakePhrase}, m.DBSHA256)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, it := range items {
		got[it.Table+"."+it.Column] = it.Value
	}
	if got["servers.password"] != fakeServerPass || got["api_keys.key"] != fakeAPIKey {
		t.Fatalf("decrypted secrets = %v", got)
	}
	// The snapshot itself holds blanks.
	snap := openStore(t, filepath.Dir(db))
	if p, ok := serverPassword(t, snap, "Alpha"); !ok || p != "" {
		t.Errorf("the snapshot's server password = %q (%v), want blank", p, ok)
	}

	// A flipped bit, or secrets moved to another database, do not open.
	bad := append([]byte(nil), sealed...)
	bad[len(bad)/2] ^= 1
	if _, err := openSecrets(bad, *m.Secrets, Unlock{Passphrase: fakePhrase}, m.DBSHA256); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("a flipped bit in the secrets entry: %v", err)
	}
	if _, err := openSecrets(sealed, *m.Secrets, Unlock{Passphrase: fakePhrase}, strings.Repeat("0", 64)); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("secrets bound to another database: %v", err)
	}
	// Hostile derivation parameters are refused, not run.
	hostile := *m.Secrets
	hostile.MemoryKiB = 1 << 30
	if _, err := openSecrets(sealed, hostile, Unlock{Passphrase: fakePhrase}, m.DBSHA256); err == nil || errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("hostile kdf parameters: %v", err)
	}

	// No usable passphrase, no secrets backup.
	for _, ph := range []string{"short"} {
		if _, err := WriteFile(ctx, src, filepath.Join(t.TempDir(), "x.tar.gz"), Options{Passphrase: ph}); !errors.Is(err, ErrPassphraseRequired) {
			t.Errorf("include-secrets with passphrase %q: %v", ph, err)
		}
	}
}

func newTestService(t *testing.T, st *store.Store, log io.Writer, before func(context.Context) (func(context.Context) (RestoreOutcome, error), error)) *Service {
	t.Helper()
	o := ServiceOptions{Store: st, Dir: filepath.Join(t.TempDir(), "backups"), TempDir: t.TempDir(), BeforeRestore: before}
	if log != nil {
		o.Logger = slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	svc, err := NewService(o)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

// TestRestoreWithoutPassphrase: a backup with encrypted secrets restored
// without the passphrase keeps everything except the secrets: the servers,
// categories and history come back, a server both have keeps the password it
// has now, a server only the backup has gets a blank password, and the
// restore does not fail. Fails if the restore is refused, a secret leaks from
// the backup, the live secrets are wiped, or a blank API key is left in place.
func TestRestoreWithoutPassphrase(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, t.TempDir())
	seedSecrets(t, st, "Alpha", fakeServerPass, fakeAPIKey)
	if _, err := servers.NewRepo(st).Create(ctx, servers.Server{Name: "Gone", Host: "gone.example.invalid", Port: 119, Username: "u", Password: "FAKE-GONE-PASSWORD", MaxConns: 2, Enabled: true}); err != nil { //nolint:gosec // fake
		t.Fatal(err)
	}
	svc := newTestService(t, st, nil, nil)
	it, err := svc.CreateWith(ctx, KindManual, CreateOptions{Passphrase: fakePhrase})
	if err != nil {
		t.Fatal(err)
	}
	if it.Secrets != SecretsEncrypted {
		t.Fatalf("item secrets = %q", it.Secrets)
	}
	// The password of Alpha changes after the backup, and Gone is deleted.
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE servers SET password = 'FAKE-NEWER-PASSWORD' WHERE name = 'Alpha'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM servers WHERE name = 'Gone'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := apikeys.NewRepo(st).Set(ctx, apikeys.ScopeNZB, "FAKE-NZB-KEY-NOT-IN-BACKUP"); err != nil {
		t.Fatal(err)
	}

	pv, err := svc.DryRun(ctx, it.Name)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Secrets != SecretsEncrypted || len(pv.Warnings) == 0 {
		t.Errorf("dry run without a passphrase = %+v, want an encrypted-secrets warning", pv)
	}
	res, err := svc.Restore(ctx, it.Name)
	if err != nil {
		t.Fatalf("restore without a passphrase: %v", err)
	}
	if !res.Restored || res.SecretsOutcome.Restored || !res.Kept {
		t.Errorf("result = %+v", res.SecretsOutcome)
	}
	if p, ok := serverPassword(t, st, "Alpha"); !ok || p != "FAKE-NEWER-PASSWORD" {
		t.Errorf("Alpha password = %q (%v), want the one in place before the restore", p, ok)
	}
	if p, ok := serverPassword(t, st, "Gone"); !ok || p != "" {
		t.Errorf("Gone (only in the backup) = %q (%v), want it back with a blank password", p, ok)
	}
	if k, _ := apikeys.NewRepo(st).Get(ctx, apikeys.ScopeMain); k != fakeAPIKey {
		t.Errorf("main key = %q, want the one in place", k)
	}

	// Offline onto a fresh state directory: no secrets exist to keep.
	fresh := t.TempDir()
	lock, err := LockState(fresh)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Unlock() }()
	p, err := svc.Path(it.Name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreWith(ctx, lock, fresh, p, ""); err != nil {
		t.Fatal(err)
	}
	rst := openStore(t, fresh)
	if pw, ok := serverPassword(t, rst, "Alpha"); !ok || pw != "" {
		t.Errorf("fresh restore: Alpha password = %q (%v), want blank", pw, ok)
	}
	var n int
	if err := rst.Read().QueryRow(`SELECT COUNT(*) FROM api_keys WHERE key = ''`).Scan(&n); err != nil || n != 0 {
		t.Errorf("blank API keys after a restore without secrets: %d (%v)", n, err)
	}
	if k, err := apikeys.NewRepo(rst).Get(ctx, apikeys.ScopeMain); err != nil || k == "" || k == fakeAPIKey {
		t.Errorf("main key after a fresh restore = %q (%v), want a newly generated one", k, err)
	}
}

// TestWrongPassphrase: a wrong passphrase fails with a clear error before
// anything is paused, backed up or replaced; the right one still works; and
// neither passphrase is written to the logs or to the backup folder.
// Fails if the restore starts anyway, the error is vague, the passphrase is
// logged or stored, or the state changes.
func TestWrongPassphrase(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, t.TempDir())
	seedSecrets(t, st, "Alpha", fakeServerPass, fakeAPIKey)
	var logs bytes.Buffer
	paused := false
	svc := newTestService(t, st, &logs, func(context.Context) (func(context.Context) (RestoreOutcome, error), error) {
		paused = true
		return func(context.Context) (RestoreOutcome, error) { return RestoreOutcome{}, nil }, nil
	})
	it, err := svc.CreateWith(ctx, KindManual, CreateOptions{Passphrase: fakePhrase})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE servers SET password = 'FAKE-NEWER-PASSWORD' WHERE name = 'Alpha'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	before, _ := svc.List()

	const wrong = "fake WRONG passphrase"
	_, err = svc.RestoreWith(ctx, it.Name, wrong)
	if !errors.Is(err, ErrWrongPassphrase) || !strings.Contains(err.Error(), "passphrase") {
		t.Fatalf("restore with a wrong passphrase = %v, want ErrWrongPassphrase", err)
	}
	if _, err := svc.DryRunWith(ctx, it.Name, wrong); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("dry run with a wrong passphrase = %v", err)
	}
	if paused {
		t.Error("downloads were paused for a restore that could not decrypt its secrets")
	}
	if after, _ := svc.List(); len(after) != len(before) {
		t.Errorf("a failed restore made a backup: %d -> %d", len(before), len(after))
	}
	if p, _ := serverPassword(t, st, "Alpha"); p != "FAKE-NEWER-PASSWORD" {
		t.Errorf("a failed restore changed the state: password %q", p)
	}

	if _, err := svc.RestoreWith(ctx, it.Name, fakePhrase); err != nil {
		t.Fatalf("restore with the right passphrase: %v", err)
	}
	if p, _ := serverPassword(t, st, "Alpha"); p != fakeServerPass {
		t.Errorf("password after the restore = %q, want the backed up one", p)
	}

	if strings.Contains(logs.String(), wrong) || strings.Contains(logs.String(), fakePhrase) {
		t.Errorf("a passphrase is in the logs: %s", logs.String())
	}
	_ = filepath.Walk(svc.Dir(), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		for entry, data := range entries(t, path) {
			if bytes.Contains(data, []byte(fakePhrase)) || bytes.Contains(data, []byte(wrong)) {
				t.Errorf("a passphrase is stored in %s (%s)", path, entry)
			}
		}
		return nil
	})
}

// TestBackupFolderValidation: the folder must be absolute, writable and not
// inside the incomplete or complete folder (symlinks included).
func TestBackupFolderValidation(t *testing.T) {
	root := t.TempDir()
	inc, comp := filepath.Join(root, "incomplete"), filepath.Join(root, "complete")
	for _, d := range []string{inc, comp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(comp, link); err != nil {
		t.Fatal(err)
	}
	prot := []string{inc, comp}
	for name, dir := range map[string]string{
		"empty": "", "relative": "backups/x", "incomplete": inc, "inside complete": filepath.Join(comp, "backups"),
		"through a symlink": filepath.Join(link, "backups"), "nul": "/tmp/a\x00b",
	} {
		if _, err := ValidateFolder(dir, prot); err == nil {
			t.Errorf("%s: %q accepted", name, dir)
		} else if fe := new(FolderError); !errors.As(err, &fe) {
			t.Errorf("%s: error %v is not a FolderError", name, err)
		}
	}
	ok := filepath.Join(root, "backups", "nested")
	got, err := ValidateFolder(ok, prot)
	if err != nil || got != ok {
		t.Fatalf("a good folder: %q %v", got, err)
	}
	if fi, err := os.Stat(ok); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("the folder was not created 0700: %v %v", fi, err)
	}
	ro := filepath.Join(root, "ro")
	if err := os.Mkdir(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if _, err := ValidateFolder(filepath.Join(ro, "x"), prot); err == nil {
			t.Error("a read-only parent was accepted")
		}
	}
	// SetDir moves the service; the new backups land there.
	st := openStore(t, t.TempDir())
	svc, err := NewService(ServiceOptions{Store: st, Dir: filepath.Join(root, "first"), TempDir: t.TempDir(), Protected: func() []string { return prot }})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetDir(filepath.Join(comp, "x")); err == nil {
		t.Error("SetDir accepted a folder inside the complete folder")
	}
	if svc.Dir() != filepath.Join(root, "first") {
		t.Errorf("a refused folder changed the service folder to %s", svc.Dir())
	}
	if err := svc.SetDir(ok); err != nil {
		t.Fatal(err)
	}
	it, err := svc.Create(context.Background(), KindManual)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ok, it.Name)); err != nil {
		t.Errorf("the backup is not in the new folder: %v", err)
	}
}

// TestDebridSecretsAreSealed fails if the token of a debrid account, or what a debrid job sent to its
// service (a magnet link or a hoster link with a passkey or a token, a .torrent file), would stay in
// the database snapshot of a backup instead of the sealed secrets entry (GONZBD-227).
func TestDebridSecretsAreSealed(t *testing.T) {
	sealed := map[string]bool{}
	for _, sp := range secretSpecs {
		sealed[sp.table+"."+sp.col] = true
	}
	for _, want := range []string{"debrid_accounts.token", "job_debrid.source", "job_debrid.torrent"} {
		if !sealed[want] {
			t.Errorf("%s is not sealed in a backup", want)
		}
	}
}
