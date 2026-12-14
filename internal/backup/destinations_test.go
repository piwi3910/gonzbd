package backup

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/store"
)

// destFixture is an instance with a backup service on a clock that moves one
// minute per backup, and an uploader that records what it was asked to do.
type destFixture struct {
	t     *testing.T
	st    *store.Store
	svc   *Service
	dests *Destinations
	up    *Uploader
	clock time.Time
	logs  *bytes.Buffer

	mu      sync.Mutex
	reports []Report
	opens   int
	// failOpen, when set, decides whether the nth Open (from 1) of the
	// destination at that config fails.
	failOpen func(c remote.Config, n int) error
	counts   map[string]int
}

func newDestFixture(t *testing.T, key []byte) *destFixture {
	t.Helper()
	f := &destFixture{t: t, clock: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), logs: &bytes.Buffer{}}
	f.st = openStore(t, t.TempDir())
	log := slog.New(slog.NewTextHandler(f.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc, err := NewService(ServiceOptions{
		Store: f.st, Dir: filepath.Join(t.TempDir(), "backups"), TempDir: t.TempDir(), Logger: log, Key: key,
		Now: func() time.Time { f.clock = f.clock.Add(time.Minute); return f.clock },
	})
	if err != nil {
		t.Fatal(err)
	}
	f.svc = svc
	f.dests = NewDestinations(f.st)
	f.dests.now = func() time.Time { return f.clock }
	f.up = NewUploader(UploaderOptions{
		Service: svc, Dests: f.dests, Logger: log, Now: func() time.Time { return f.clock },
		Backoff: []time.Duration{time.Millisecond, time.Millisecond}, Every: time.Minute,
		Open: func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Backend, error) {
			f.mu.Lock()
			f.opens++
			if f.counts == nil {
				f.counts = map[string]int{}
			}
			f.counts[c.Path]++
			n, fail := f.counts[c.Path], f.failOpen
			f.mu.Unlock()
			if fail != nil {
				if err := fail(c, n); err != nil {
					return nil, err
				}
			}
			return remote.Open(ctx, kind, c, s, env)
		},
		Report: func(_ context.Context, r Report) { f.mu.Lock(); f.reports = append(f.reports, r); f.mu.Unlock() },
	})
	return f
}

func (f *destFixture) folderDest(name string, mod func(*Destination)) (Destination, string) {
	f.t.Helper()
	dir := filepath.Join(f.t.TempDir(), "remote")
	f.clock = f.clock.Add(time.Minute) // a destination is older than the backups made after it
	d := Destination{Name: name, Kind: remote.KindFolder, Enabled: true, Config: remote.Config{Path: dir}}
	if mod != nil {
		mod(&d)
	}
	if err := f.dests.Save(context.Background(), &d); err != nil {
		f.t.Fatal(err)
	}
	return d, dir
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	es, _ := os.ReadDir(dir)
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out
}

func (f *destFixture) reportsFor(name string) []Report {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Report
	for _, r := range f.reports {
		if r.Destination.Name == name {
			out = append(out, r)
		}
	}
	return out
}

// TestBackupUploadsToDestinations: a backup written locally reaches every
// enabled destination, once; a disabled one gets nothing; the backup before
// an upgrade goes only where asked; a backup older than the destination is
// left alone; a failing destination is retried with backoff and reported; and
// the last result of each destination is stored.
func TestBackupUploadsToDestinations(t *testing.T) {
	ctx := context.Background()
	f := newDestFixture(t, nil)

	older, err := f.svc.Create(ctx, KindManual) // before any destination exists
	if err != nil {
		t.Fatal(err)
	}
	_, dirA := f.folderDest("Folder A", nil)
	_, dirOff := f.folderDest("Disabled", func(d *Destination) { d.Enabled = false })
	_, dirUp := f.folderDest("With upgrade", func(d *Destination) { d.BeforeUpgrade = true })

	nightly, err := f.svc.Create(ctx, KindNightly)
	if err != nil {
		t.Fatal(err)
	}
	f.up.Round(ctx)
	if got := names(t, dirA); !slices.Equal(got, []string{nightly.Name}) {
		t.Fatalf("destination A holds %v, want only %s (the older %s predates it)", got, nightly.Name, older.Name)
	}
	if got := names(t, dirOff); len(got) != 0 {
		t.Errorf("a disabled destination received %v", got)
	}

	// Uploaded once: another round sends nothing.
	before := f.opens
	f.up.Round(ctx)
	if f.opens != before {
		t.Errorf("a second round opened %d more connections; everything was uploaded already", f.opens-before)
	}

	pre, err := f.svc.Create(ctx, KindBeforeUpgrade)
	if err != nil {
		t.Fatal(err)
	}
	f.up.Round(ctx)
	if got := names(t, dirA); slices.Contains(got, pre.Name) {
		t.Errorf("the before-upgrade backup went to a destination that did not ask for it: %v", got)
	}
	if got := names(t, dirUp); !slices.Contains(got, pre.Name) || !slices.Contains(got, nightly.Name) {
		t.Errorf("destination with before-upgrade holds %v", got)
	}

	// The file is byte for byte the local backup.
	local, _ := os.ReadFile(filepath.Join(f.svc.Dir(), nightly.Name)) //nolint:gosec // test
	remoteCopy, _ := os.ReadFile(filepath.Join(dirA, nightly.Name))   //nolint:gosec // test
	if !bytes.Equal(local, remoteCopy) {
		t.Error("the uploaded file differs from the local backup")
	}
	ds, _ := f.dests.List(ctx)
	for _, d := range ds {
		if d.Name == "Folder A" && (d.Last.Status != ResultOK || d.Last.File != nightly.Name || d.Last.Bytes != nightly.Size || d.Last.At.IsZero()) {
			t.Errorf("last result of A = %+v", d.Last)
		}
		if d.Name == "Disabled" && d.Last.Status != "" {
			t.Errorf("a disabled destination has a result: %+v", d.Last)
		}
	}

	// Retry with backoff: the destination refuses twice, then works.
	_, dirFlaky := f.folderDest("Flaky", nil)
	f.mu.Lock()
	f.failOpen = func(c remote.Config, n int) error {
		if c.Path == dirFlaky && n <= 2 {
			return errors.New("connection reset by peer")
		}
		return nil
	}
	f.mu.Unlock()
	nightly2, _ := f.svc.Create(ctx, KindNightly)
	f.up.Round(ctx)
	if !slices.Contains(names(t, dirFlaky), nightly2.Name) {
		t.Fatalf("the flaky destination never received the backup: %v", names(t, dirFlaky))
	}
	if r := f.reportsFor("Flaky"); len(r) != 1 || r[0].Err != nil || r[0].Attempts < 3 {
		t.Errorf("flaky reports = %+v, want one success after at least 3 attempts", r)
	}

	// A destination that stays down: a failed result with the reason, one
	// report (not one per round), and no retry before its backoff passes.
	_, dirDown := f.folderDest("Down", nil)
	f.mu.Lock()
	f.failOpen = func(c remote.Config, _ int) error {
		if c.Path == dirDown {
			return errors.New("no route to host")
		}
		return nil
	}
	f.mu.Unlock()
	nightly3, _ := f.svc.Create(ctx, KindNightly)
	f.up.Round(ctx)
	f.up.Round(ctx)
	rs := f.reportsFor("Down")
	if len(rs) != 1 || rs[0].Err == nil || rs[0].File != nightly3.Name {
		t.Fatalf("down reports = %+v, want one failure for %s", rs, nightly3.Name)
	}
	ds, _ = f.dests.List(ctx)
	for _, d := range ds {
		if d.Name == "Down" && (d.Last.Status != ResultFailed || !strings.Contains(d.Last.Error, "no route to host")) {
			t.Errorf("last result of Down = %+v", d.Last)
		}
	}
	// It comes back: the next round after the backoff sends it, and reports success.
	f.mu.Lock()
	f.failOpen = nil
	f.mu.Unlock()
	f.clock = f.clock.Add(2 * time.Hour)
	f.up.Round(ctx)
	rs = f.reportsFor("Down")
	if len(rs) != 2 || rs[1].Err != nil {
		t.Errorf("after recovery: %+v", rs)
	}

	// An explicit upload sends a backup even when it is older than the destination.
	f.up.UploadNow(mustID(t, f, "Folder A"), older.Name)
	f.up.Round(ctx)
	if got := names(t, dirA); !slices.Contains(got, older.Name) {
		t.Errorf("UploadNow did not send %s: %v", older.Name, got)
	}
}

func mustID(t *testing.T, f *destFixture, name string) string {
	t.Helper()
	ds, _ := f.dests.List(context.Background())
	for _, d := range ds {
		if d.Name == name {
			return d.ID
		}
	}
	t.Fatalf("no destination %q", name)
	return ""
}

// TestRemoteRetentionOwnFilesOnly: retention deletes old gonzbd backups on a
// destination and nothing else: not a file that only looks similar, not a
// directory, not the backup made before an upgrade, not the newest backup.
func TestRemoteRetentionOwnFilesOnly(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	mk := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stamp := func(prefix string, daysAgo int) string {
		return prefix + "-" + now.AddDate(0, 0, -daysAgo).Format("20060102T150405Z") + ".tar.gz"
	}
	ours := []string{stamp("nightly", 1), stamp("nightly", 2), stamp("nightly", 3), stamp("backup", 10), stamp("nightly", 40), stamp("pre-import", 50)}
	for _, n := range ours {
		mk(n)
	}
	preUpgrade := stamp("pre-upgrade", 400)
	foreign := []string{
		"notes.txt", "photos.tar.gz", "nightly-latest.tar.gz", "nightly-20200101T000000Z.tar.gz.bak",
		"Nightly-20200101T000000Z.tar.gz", "nightly-20200101T000000Z.tar", ".nightly-20200101T000000Z.tar.gz.part",
	}
	mk(preUpgrade)
	for _, n := range foreign {
		mk(n)
	}
	if err := os.Mkdir(filepath.Join(dir, "nightly-20190101T000000Z.tar.gz"), 0o700); err != nil { // a directory with a backup's name
		t.Fatal(err)
	}
	b, err := remote.Open(ctx, remote.KindFolder, remote.Config{Path: dir}, remote.Secrets{}, remote.Env{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	left := func() []string {
		var out []string
		for _, n := range names(t, dir) {
			if slices.Contains(ours, n) {
				out = append(out, n)
			}
		}
		return out
	}
	keepAll := func(t *testing.T) {
		t.Helper()
		for _, n := range append([]string{preUpgrade, "nightly-20190101T000000Z.tar.gz"}, foreign...) {
			if _, err := os.Lstat(filepath.Join(dir, n)); err != nil {
				t.Errorf("%s is not gonzbd's backup and must stay: %v", n, err)
			}
		}
	}

	// Nothing set: nothing deleted.
	if n, err := Retain(ctx, b, Destination{}, "", now, nil); err != nil || n != 0 {
		t.Fatalf("no retention deleted %d: %v", n, err)
	}
	// Newest 3.
	n, err := Retain(ctx, b, Destination{KeepCount: 3}, "", now, nil)
	if err != nil || n != 3 {
		t.Fatalf("keep 3 deleted %d: %v", n, err)
	}
	if got := left(); !slices.Equal(got, sortedCopy(ours[:3])) {
		t.Errorf("after keep 3: %v", got)
	}
	keepAll(t)
	// Newer than 2 days, plus the newest always.
	if n, err := Retain(ctx, b, Destination{KeepDays: 2}, "", now, nil); err != nil || n != 2 { // 2 and 3 days old: not newer than 2 days
		t.Fatalf("keep 2 days deleted %d: %v", n, err)
	}
	// Either rule keeps a backup; the file just uploaded is kept whatever its age.
	mk(ours[4]) // the 40 days old one is back
	if n, err := Retain(ctx, b, Destination{KeepDays: 2, KeepCount: 1}, ours[4], now, nil); err != nil || n != 0 {
		t.Fatalf("protected upload: deleted %d: %v", n, err)
	}
	// Everything is older than the limit: the newest still stays.
	later := now.AddDate(0, 1, 0)
	if _, err := Retain(ctx, b, Destination{KeepDays: 1}, "", later, nil); err != nil {
		t.Fatal(err)
	}
	if got := left(); !slices.Equal(got, []string{ours[0]}) {
		t.Errorf("the newest backup must always stay; left %v", got)
	}
	keepAll(t)

	// The same through an upload: retention runs after a successful one.
	f := newDestFixture(t, nil)
	d, rdir := f.folderDest("Keep 2", func(d *Destination) { d.KeepCount = 2 })
	for _, n := range []string{"nightly-20200101T000000Z.tar.gz", "nightly-20200102T000000Z.tar.gz", "backup-20200103T000000Z.tar.gz", "readme.txt"} {
		_ = os.MkdirAll(rdir, 0o700)
		_ = os.WriteFile(filepath.Join(rdir, n), []byte("x"), 0o600)
	}
	it, _ := f.svc.Create(ctx, KindNightly)
	f.up.Round(ctx)
	want := []string{"backup-20200103T000000Z.tar.gz", it.Name, "readme.txt"}
	slices.Sort(want)
	if got := names(t, rdir); !slices.Equal(got, want) {
		t.Errorf("after the upload with keep 2: %v, want %v", got, want)
	}
	if r := f.reportsFor(d.Name); len(r) != 1 || r[0].Removed != 2 {
		t.Errorf("report = %+v, want 2 removed", r)
	}
}

func sortedCopy(s []string) []string {
	c := slices.Clone(s)
	slices.Sort(c)
	return c
}

// TestDestinationSecretsRedacted: the credentials of a destination are sealed
// in a backup (blank in its database snapshot, restored from secrets.enc), and
// never appear in an error shown to the user, a stored result, a report or a
// log line, even when the server echoes them back.
func TestDestinationSecretsRedacted(t *testing.T) {
	ctx := context.Background()
	const secret = "FAKE-S3-SECRET-KEY-aGVsbG8" //nolint:gosec // obviously fake
	key := bytes.Repeat([]byte{7}, 32)
	f := newDestFixture(t, key)

	// A storage that echoes the request's credentials in its error.
	var echoed string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		echoed = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprintf(w, `<Error><Code>AccessDenied</Code><Message>bad credentials, secret was %s</Message></Error>`, secret)
	}))
	defer srv.Close()
	d := Destination{Name: "Cloud", Kind: remote.KindS3, Enabled: true,
		Config:  remote.Config{Endpoint: srv.URL, Bucket: "bk", PathStyle: true, AccessKey: "AKIAFAKE"},
		Secrets: remote.Secrets{SecretKey: secret}}
	if err := f.dests.Save(ctx, &d); err != nil {
		t.Fatal(err)
	}

	// The connection test.
	steps, _, err := f.up.Test(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		if strings.Contains(s.Error, secret) {
			t.Errorf("the test result shows the secret: %q", s.Error)
		}
	}
	if len(steps) == 0 || steps[len(steps)-1].OK {
		t.Errorf("the test should have failed: %+v", steps)
	}
	if echoed == "" || strings.Contains(echoed, secret) {
		t.Errorf("the request carried the secret itself (it must only sign): %q", echoed)
	}

	// An upload that fails: result, report and logs.
	if _, err := f.svc.Create(ctx, KindNightly); err != nil {
		t.Fatal(err)
	}
	f.up.Round(ctx)
	got, _ := f.dests.Get(ctx, d.ID)
	if got.Last.Status != ResultFailed || !strings.Contains(got.Last.Error, "AccessDenied") {
		t.Fatalf("last result = %+v", got.Last)
	}
	if strings.Contains(got.Last.Error, secret) {
		t.Errorf("the stored error holds the secret: %q", got.Last.Error)
	}
	for _, r := range f.reports {
		if r.Err != nil && strings.Contains(r.Err.Error(), secret) {
			t.Errorf("the report holds the secret: %v", r.Err)
		}
	}
	if strings.Contains(f.logs.String(), secret) {
		t.Errorf("the log holds the secret:\n%s", f.logs.String())
	}
	if !strings.Contains(f.logs.String(), "AccessDenied") {
		t.Errorf("the failure is not logged:\n%s", f.logs.String())
	}

	// In a backup: blank in the snapshot, present only sealed, and restored.
	it, err := f.svc.Create(ctx, KindManual)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(f.svc.Dir(), it.Name)
	raw, _ := os.ReadFile(p) //nolint:gosec // test
	if bytes.Contains(raw, []byte(secret)) {
		t.Error("the archive holds the secret in the clear")
	}
	for name, content := range entries(t, p) {
		if name != secretsName && bytes.Contains(content, []byte(secret)) {
			t.Errorf("entry %s holds the secret", name)
		}
	}
	snap := filepath.Join(t.TempDir(), DBFile)
	if _, err := Extract(p, snap); err != nil {
		t.Fatal(err)
	}
	snapDB := openStore(t, filepath.Dir(snap))
	var inSnap string
	if err := snapDB.Read().QueryRow(`SELECT secret FROM backup_destinations WHERE id = ?`, d.ID).Scan(&inSnap); err != nil || inSnap != "" {
		t.Errorf("snapshot secret = %q, %v; want blank", inSnap, err)
	}
	if err := f.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE backup_destinations SET secret = '' WHERE id = ?`, d.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Restore(ctx, it.Name); err != nil {
		t.Fatal(err)
	}
	back, err := f.dests.Get(ctx, d.ID)
	if err != nil || back.Secrets.SecretKey != secret {
		t.Errorf("restored secret key = %q, %v", back.Secrets.SecretKey, err)
	}
}

// TestRestoreFromDestination: backups on a destination can be listed, and
// one is downloaded into the local backup folder, from where the normal
// restore (compare, restore, the backup key for its secrets) takes over.
func TestRestoreFromDestination(t *testing.T) {
	ctx := context.Background()
	keyA := bytes.Repeat([]byte{1}, 32)
	a := newDestFixture(t, keyA)
	seedSecrets(t, a.st, "Alpha", fakeServerPass, fakeAPIKey)
	_, dir := a.folderDest("Shared", nil)
	made, err := a.svc.Create(ctx, KindNightly)
	if err != nil {
		t.Fatal(err)
	}
	a.up.Round(ctx)
	if !slices.Contains(names(t, dir), made.Name) {
		t.Fatal("the backup was not uploaded")
	}
	_ = os.WriteFile(filepath.Join(dir, "unrelated.txt"), []byte("x"), 0o600)

	// Another instance, with another backup key, points at the same place.
	b := newDestFixture(t, bytes.Repeat([]byte{2}, 32))
	dB := Destination{Name: "Shared", Kind: remote.KindFolder, Enabled: false, Config: remote.Config{Path: dir}}
	if err := b.dests.Save(ctx, &dB); err != nil {
		t.Fatal(err)
	}
	list, err := b.up.ListRemote(ctx, dB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != made.Name || list[0].Kind != KindNightly || list[0].Local || list[0].Size != made.Size {
		t.Fatalf("remote list = %+v", list)
	}

	if _, err := b.up.Fetch(ctx, dB.ID, "../../etc/passwd"); !errors.Is(err, ErrBadName) {
		t.Errorf("a path as a name: %v", err)
	}
	it, err := b.up.Fetch(ctx, dB.ID, made.Name)
	if err != nil {
		t.Fatal(err)
	}
	if it.Name != made.Name || it.Size != made.Size || it.Secrets != SecretsEncrypted {
		t.Errorf("fetched %+v", it)
	}
	if got := names(t, b.svc.Dir()); !slices.Equal(got, []string{made.Name}) {
		t.Errorf("the local folder holds %v (a temporary file left?)", got)
	}
	if list, _ = b.up.ListRemote(ctx, dB.ID); !list[0].Local {
		t.Error("the list does not say the backup is local now")
	}
	// Fetching again leaves it as it is.
	if _, err := b.up.Fetch(ctx, dB.ID, made.Name); err != nil {
		t.Errorf("fetching a backup that is local already: %v", err)
	}

	// The normal restore: this instance's key does not open it; the pasted key of the source does.
	p, err := b.svc.DryRunUnlock(ctx, made.Name, Unlock{})
	if err != nil {
		t.Fatal(err)
	}
	if p.SecretsOpen || p.Comparison.Servers.Backup != 1 {
		t.Errorf("preview = %+v", p)
	}
	res, err := b.svc.RestoreUnlock(ctx, made.Name, Unlock{Key: keyA})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Restored || !res.SecretsOutcome.Restored {
		t.Errorf("restore = %+v", res)
	}
	if pw, ok := serverPassword(t, b.st, "Alpha"); !ok || pw != fakeServerPass {
		t.Errorf("the restored server password = %q, %v", pw, ok)
	}

	// A file with a backup's name that is not a backup is refused, and nothing is left.
	dB = Destination{Name: "Shared", Kind: remote.KindFolder, Config: remote.Config{Path: dir}} // the restore replaced B's database with A's
	if err := b.dests.Save(ctx, &dB); err != nil {
		t.Fatal(err)
	}
	bad := "nightly-20250101T000000Z.tar.gz"
	_ = os.WriteFile(filepath.Join(dir, bad), []byte("this is not a gzip archive"), 0o600)
	if _, err := b.up.Fetch(ctx, dB.ID, bad); err == nil || !strings.Contains(err.Error(), "not a usable") {
		t.Errorf("a damaged file: %v", err)
	}
	if got := names(t, b.svc.Dir()); slices.Contains(got, bad) || len(got) != 2 { // made.Name and the pre-restore backup
		t.Errorf("the local folder holds %v", got)
	}
}
