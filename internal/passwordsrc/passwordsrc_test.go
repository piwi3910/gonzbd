package passwordsrc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/redact"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// fakeFetch answers FetchFeed with a body or an error and records the requests.
type fakeFetch struct {
	mu    sync.Mutex
	body  string
	err   error
	calls []intake.FeedRequest
}

func (f *fakeFetch) FetchFeed(_ context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r)
	if f.err != nil {
		return intake.FeedResponse{}, f.err
	}
	return intake.FeedResponse{Body: []byte(f.body)}, nil
}

func (f *fakeFetch) set(body string, err error) {
	f.mu.Lock()
	f.body, f.err = body, err
	f.mu.Unlock()
}

type rig struct {
	t      *testing.T
	st     *store.Store
	svc    *Service
	fetch  *fakeFetch
	dir    string
	now    time.Time
	events []Event
	logs   *bytes.Buffer
}

func newRig(t *testing.T, mod func(*Options)) *rig {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	r := &rig{t: t, st: st, fetch: &fakeFetch{}, dir: t.TempDir(), now: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC), logs: &bytes.Buffer{}}
	o := Options{
		Repo: NewRepo(st), Fetcher: r.fetch, Settings: settings.New(st), ConfigDir: r.dir,
		Logger: slog.New(redact.NewHandler(r.logs, "text", slog.LevelDebug)),
		Now:    func() time.Time { return r.now },
		OnEvent: func(e Event) {
			r.events = append(r.events, e)
		},
	}
	if mod != nil {
		mod(&o)
	}
	r.svc = New(o)
	return r
}

func (r *rig) addURL(name, raw string) Source {
	r.t.Helper()
	s, err := r.svc.Repo().Create(context.Background(), Source{Name: name, Kind: KindURL, URL: raw, Interval: IntervalDaily, Enabled: true}, r.now)
	if err != nil {
		r.t.Fatal(err)
	}
	return s
}

func (r *rig) copyOf(id string) []string {
	r.t.Helper()
	l, err := r.svc.Repo().Copy(context.Background(), id)
	if err != nil {
		r.t.Fatal(err)
	}
	return l
}

// GONZBD-235.2 (TestPasswordSourceParse). A list is plain text, one password a
// line; # comments and blank lines are ignored, spaces inside a password are
// kept, duplicates drop, and an answer that is not text is refused with the
// reason.
// Fails if a comment or blank line becomes a password, a password is trimmed,
// CRLF or a byte order mark leaks into a password, or binary data or a web
// page is taken for a list.
func TestPasswordSourceParse(t *testing.T) {
	good := "\xef\xbb\xbf# my list\r\nhunter2\r\n\r\n  # indented comment\r\nwith space  \r\nhunter2\r\n   \r\nlast"
	got, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hunter2", "with space  ", "last"}; !slices.Equal(got, want) {
		t.Fatalf("Parse = %q, want %q", got, want)
	}
	for name, body := range map[string]string{
		"binary":          "pass\x00word\nmore",
		"not utf-8":       "caf\xe9\n",
		"a web page":      "<!DOCTYPE html><html><body>Sign in</body></html>",
		"an html answer":  "<html><head></head><body>403</body></html>",
		"only comments":   "# nothing\n\n# here\n",
		"empty":           "",
		"a gzip stream":   "\x1f\x8b\x08\x00\x00\x00\x00\x00",
		"a very long row": strings.Repeat("x", settings.MaxPasswordLen+1),
	} {
		_, err := Parse([]byte(body))
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Reason == "" {
			t.Errorf("%s: err = %v, want a refusal with a reason", name, err)
		}
	}
}

// GONZBD-235.2 (TestPasswordSourceLimits). A list larger than 1 MiB or with
// more than 10,000 entries is refused with the reason, at the limit it is
// accepted, and the refusal of a fetched answer leaves the copy alone.
// Fails if the size or the count is unbounded or off by one, the reason does
// not say which limit, or an oversized answer replaces the copy.
func TestPasswordSourceLimits(t *testing.T) {
	lines := func(n int) []byte {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "pw-%05d\n", i)
		}
		return []byte(b.String())
	}
	if got, err := Parse(lines(MaxEntries)); err != nil || len(got) != MaxEntries {
		t.Fatalf("a list of exactly %d entries: %d, %v", MaxEntries, len(got), err)
	}
	if _, err := Parse(lines(MaxEntries + 1)); err == nil || !strings.Contains(err.Error(), "10000") {
		t.Fatalf("one entry too many: %v", err)
	}
	big := bytes.Repeat([]byte("a\n"), MaxBytes/2+1)
	if _, err := Parse(big); err == nil || !strings.Contains(err.Error(), "larger than 1024 KiB") {
		t.Fatalf("an oversized list: %v", err)
	}

	r := newRig(t, nil)
	src := r.addURL("big", "https://lists.example/pw.txt")
	r.fetch.set("keep-me\nkeep-me-too\n", nil)
	if _, err := r.svc.Refresh(context.Background(), src.ID); err != nil {
		t.Fatal(err)
	}
	// The fetcher refuses a body over the limit with its own words; the source says it in ours.
	r.fetch.set("", fmt.Errorf("the feed is larger than the %d byte limit", MaxBytes))
	got, err := r.svc.Refresh(context.Background(), src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.LastError, "larger than 1024 KiB") {
		t.Fatalf("last error = %q", got.LastError)
	}
	if c := r.copyOf(src.ID); !slices.Equal(c, []string{"keep-me", "keep-me-too"}) {
		t.Fatalf("the copy after an oversized answer = %q", c)
	}
	if r.fetch.calls[0].MaxBytes != MaxBytes {
		t.Fatalf("the fetch was not capped at %d bytes: %d", MaxBytes, r.fetch.calls[0].MaxBytes)
	}
}

// GONZBD-235.3 (TestPasswordSourceKeepsLastGood). A failed or refused refresh
// keeps the last good copy, shows the error, adds one activity entry per
// source per day, and a good refresh clears the error; the list is never
// emptied.
// Fails if a network error, a web page, an empty answer or a missing file
// empties or replaces the copy, the error is not kept, a second failure the
// same day adds another entry, or the next day adds none.
func TestPasswordSourceKeepsLastGood(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	src := r.addURL("main", "https://lists.example/pw.txt?token=fake-QUERY-TOKEN-AAAA")
	r.fetch.set("alpha\nbeta\n", nil)
	got, err := r.svc.Refresh(ctx, src.ID)
	if err != nil || got.Count != 2 || got.LastError != "" || got.FetchedAt.IsZero() {
		t.Fatalf("first refresh: %+v, %v", got, err)
	}
	fetchedAt := got.FetchedAt
	good := []string{"alpha", "beta"}

	for i, c := range []struct {
		body string
		err  error
		want string
	}{
		{"", errors.New("the server answered 503 Service Unavailable"), "503"},
		{"<html>login</html>", nil, "not plain text"},
		{"# only a comment\n", nil, "no passwords"},
		{"", errors.New("dial tcp: lookup lists.example: no such host"), "no such host"},
	} {
		r.now = r.now.Add(time.Hour) // the same day
		r.fetch.set(c.body, c.err)
		got, err := r.svc.Refresh(ctx, src.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got.LastError, c.want) || got.Count != 2 || !got.FetchedAt.Equal(fetchedAt) {
			t.Fatalf("failure %d: %+v", i, got)
		}
		if l := r.copyOf(src.ID); !slices.Equal(l, good) {
			t.Fatalf("failure %d changed the copy: %q", i, l)
		}
	}
	if n := len(r.events); n != 1 || r.events[0].Type != EventRefreshFailed || !strings.Contains(r.events[0].Detail, "last good copy") {
		t.Fatalf("four failures in one day gave %d activity entries: %+v", n, r.events)
	}
	if pw, err := r.svc.Passwords(ctx, nil); err != nil || !slices.Equal(pw, good) {
		t.Fatalf("the list in use = %q, %v", pw, err)
	}

	r.now = r.now.Add(24 * time.Hour) // the next day
	if _, err := r.svc.Refresh(ctx, src.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.events) != 2 {
		t.Fatalf("the next day's failure was not put in the activity log: %d entries", len(r.events))
	}

	r.fetch.set("gamma\n", nil)
	got, err = r.svc.Refresh(ctx, src.ID)
	if err != nil || got.LastError != "" || got.Count != 1 || !slices.Equal(r.copyOf(src.ID), []string{"gamma"}) {
		t.Fatalf("a good refresh did not replace the copy and clear the error: %+v, %v", got, err)
	}

	// A file source that is gone behaves the same.
	path := filepath.Join(r.dir, "pw.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fs, err := r.svc.Repo().Create(ctx, Source{Name: "file", Kind: KindFile, Path: "pw.txt", Interval: IntervalHourly, Enabled: true}, r.now)
	if err != nil {
		t.Fatal(err)
	}
	if got, err = r.svc.Refresh(ctx, fs.ID); err != nil || got.Count != 2 {
		t.Fatalf("file refresh: %+v, %v", got, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got, err = r.svc.Refresh(ctx, fs.ID)
	if err != nil || !strings.Contains(got.LastError, "does not exist") || got.Count != 2 || !slices.Equal(r.copyOf(fs.ID), []string{"one", "two"}) {
		t.Fatalf("a missing file emptied or hid the copy: %+v, %v", got, err)
	}
}

// GONZBD-235.1 (TestPasswordSourceFilePath). A file source must live inside the
// config folder: a relative path is read from it, an absolute path must lie
// inside it, and "..", a symbolic link out of it and the files gonzbd keeps
// for itself are refused.
// Fails if a path can leave the config folder or the database, backup key or a
// backup is read as a list.
func TestPasswordSourceFilePath(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("outside-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "ok.txt"), []byte("inside-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r.dir, "lists"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "lists", "more.txt"), []byte("nested-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(r.dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(r.dir, "leak.txt")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gonzbd.db", "gonzbd.db-wal", "backup.key", "backups/b.tar.gz", "plugins/p/manifest.json"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(r.dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r.dir, name), []byte("stored-secret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, ok := range []string{"ok.txt", filepath.Join(r.dir, "ok.txt"), "lists/more.txt", "./ok.txt"} {
		if _, err := r.svc.CheckPath(ok); err != nil {
			t.Errorf("%q refused: %v", ok, err)
		}
	}
	for _, bad := range []string{
		"", "../outside.txt", "lists/../../x", "/etc/passwd", filepath.Join(outside, "secret.txt"), r.dir,
		"gonzbd.db", "gonzbd.db-wal", "backup.key", "backups/b.tar.gz", "plugins/p/manifest.json", "ok\x00.txt",
	} {
		if _, err := r.svc.CheckPath(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}

	read := func(path string) (Source, error) {
		s, err := r.svc.Repo().Create(ctx, Source{Name: path, Kind: KindFile, Path: path, Interval: IntervalDaily, Enabled: true}, r.now)
		if err != nil {
			return s, err
		}
		return r.svc.Refresh(ctx, s.ID)
	}
	if got, err := read("lists/more.txt"); err != nil || got.Count != 1 || got.LastError != "" {
		t.Fatalf("a file in a sub-folder: %+v, %v", got, err)
	}
	// A symbolic link that leads out of the folder is never followed.
	for _, p := range []string{"leak.txt", "link/secret.txt"} {
		got, err := read(p)
		if err != nil || got.Count != 0 || got.LastError == "" {
			t.Errorf("%s: a link out of the config folder was followed: %+v, %v", p, got, err)
		}
		if strings.Contains(got.LastError, "outside-password") {
			t.Errorf("%s: the error shows the file", p)
		}
	}
}

// GONZBD-235.4 (TestPasswordOrder). Passwords are tried in this order: the
// job's own, the hand-kept list, then the subscribed lists in source order,
// without duplicates, and the attempt limit counts them all.
// Fails if a subscribed list comes before the hand-kept one, a password
// appears twice, or a disabled source is used.
func TestPasswordOrder(t *testing.T) {
	own := []string{"from-job", "dup"}
	hand := []string{"hand-1", "dup", "hand-2"}
	a := []string{"a-1", "hand-1", "a-2"}
	b := []string{"b-1", "a-1", "from-job"}
	want := []string{"from-job", "dup", "hand-1", "hand-2", "a-1", "a-2", "b-1"}
	if got := Order(nil, own, hand, a, b); !slices.Equal(got, want) {
		t.Fatalf("Order = %q, want %q", got, want)
	}
	if got := Order(nil, nil, nil); len(got) != 0 {
		t.Fatalf("an empty order = %q", got)
	}

	// Through the service: the enabled sources in position order after the hand-kept list.
	ctx := context.Background()
	r := newRig(t, nil)
	s1, s2, off := r.addURL("one", "https://a.example/1"), r.addURL("two", "https://a.example/2"), r.addURL("off", "https://a.example/3")
	for id, body := range map[string]string{s1.ID: "a-1\nhand-1\na-2\n", s2.ID: "b-1\na-1\n", off.ID: "never\n"} {
		r.fetch.set(body, nil)
		if _, err := r.svc.Refresh(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	src, _ := r.svc.Repo().Get(ctx, off.ID)
	src.Enabled = false
	if _, err := r.svc.Repo().Update(ctx, src); err != nil {
		t.Fatal(err)
	}
	r.svc.Invalidate()
	got, err := r.svc.Passwords(ctx, []string{"hand-1", "hand-2"})
	if err != nil || !slices.Equal(got, []string{"hand-1", "hand-2", "a-1", "a-2", "b-1"}) {
		t.Fatalf("Passwords = %q, %v", got, err)
	}
	// The attempt limit of the stages cuts this one list, so subscribed
	// passwords count against it; see the stages test for the cut itself.
}

// GONZBD-235.4 (TestPasswordSuccessFirst). A password that opened an archive
// before moves up within its own list, the one that opened most first, and
// stays behind the lists above it.
// Fails if the success moves a password across lists, ties are reordered, or
// a success is not remembered.
func TestPasswordSuccessFirst(t *testing.T) {
	hand := []string{"h1", "h2", "h3"}
	a := []string{"a1", "a2", "a3", "a4"}
	opened := map[string]int{"h3": 1, "a3": 2, "a4": 1, "h1": 0}
	want := []string{"h3", "h1", "h2", "a3", "a4", "a1", "a2"}
	if got := Order(opened, nil, hand, a); !slices.Equal(got, want) {
		t.Fatalf("Order = %q, want %q", got, want)
	}

	ctx := context.Background()
	r := newRig(t, nil)
	src := r.addURL("main", "https://lists.example/pw.txt")
	r.fetch.set("a1\na2\na3\n", nil)
	if _, err := r.svc.Refresh(ctx, src.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.svc.Passwords(ctx, nil); !slices.Equal(got, []string{"a1", "a2", "a3"}) {
		t.Fatalf("before a success: %q", got)
	}
	r.svc.Opened(ctx, "a3")
	r.svc.Opened(ctx, "a3")
	r.svc.Opened(ctx, "a2")
	r.svc.Opened(ctx, "") // nothing to remember
	if got, _ := r.svc.Passwords(ctx, nil); !slices.Equal(got, []string{"a3", "a2", "a1"}) {
		t.Fatalf("after successes: %q", got)
	}
}

// GONZBD-235.1 (TestPasswordSourceHeader). A url source sends its header with
// the request, and a file source has none.
func TestPasswordSourceHeader(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	s, err := r.svc.Repo().Create(ctx, Source{Name: "tok", Kind: KindURL, URL: "https://lists.example/pw", HeaderName: "Authorization", HeaderValue: "Bearer fake-HEADER-VALUE-BBBB", Interval: Interval6h, Enabled: true}, r.now)
	if err != nil {
		t.Fatal(err)
	}
	r.fetch.set("pw1\n", nil)
	if _, err := r.svc.Refresh(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	if got := r.fetch.calls[0].Header["Authorization"]; got != "Bearer fake-HEADER-VALUE-BBBB" {
		t.Fatalf("header sent = %q", got)
	}
	for name, src := range map[string]Source{
		"http address":      {Name: "x", Kind: KindURL, URL: "http://lists.example/pw", Interval: IntervalDaily},
		"user info":         {Name: "x", Kind: KindURL, URL: "https://u:p@lists.example/pw", Interval: IntervalDaily}, //nolint:gosec // a fake address
		"header w/o value":  {Name: "x", Kind: KindURL, URL: "https://lists.example/pw", HeaderName: "X-Token", Interval: IntervalDaily},
		"bad header name":   {Name: "x", Kind: KindURL, URL: "https://lists.example/pw", HeaderName: "X Token", HeaderValue: "v", Interval: IntervalDaily},
		"header on a file":  {Name: "x", Kind: KindFile, Path: "a.txt", HeaderName: "X-T", HeaderValue: "v", Interval: IntervalDaily},
		"unknown interval":  {Name: "x", Kind: KindURL, URL: "https://lists.example/pw", Interval: "monthly"},
		"no name":           {Kind: KindURL, URL: "https://lists.example/pw", Interval: IntervalDaily},
		"unknown kind":      {Name: "x", Kind: "ftp", Interval: IntervalDaily},
		"line break header": {Name: "x", Kind: KindURL, URL: "https://lists.example/pw", HeaderName: "X-T", HeaderValue: "a\r\nB: c", Interval: IntervalDaily},
	} {
		if fe := src.Validate(); fe == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	for _, d := range []struct {
		interval string
		every    time.Duration
	}{{IntervalHourly, time.Hour}, {Interval6h, 6 * time.Hour}, {IntervalDaily, 24 * time.Hour}, {IntervalWeekly, 7 * 24 * time.Hour}} {
		if Every(d.interval) != d.every {
			t.Errorf("%s is %v", d.interval, Every(d.interval))
		}
	}
}

// GONZBD-235.1 (TestPasswordSourceDue). The refresh loop fetches a source that
// was never tried or whose interval has passed since the last try, not one
// that is switched off or not yet due.
func TestPasswordSourceDue(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	hourly, daily := r.addURL("h", "https://a.example/h"), r.addURL("d", "https://a.example/d")
	h, _ := r.svc.Repo().Get(ctx, hourly.ID)
	h.Interval = IntervalHourly
	if _, err := r.svc.Repo().Update(ctx, h); err != nil {
		t.Fatal(err)
	}
	r.fetch.set("pw\n", nil)
	due := func() func(Source) bool {
		now := r.now
		return func(src Source) bool {
			return src.AttemptedAt.IsZero() || !now.Before(src.AttemptedAt.Add(Every(src.Interval)))
		}
	}
	if res, err := r.svc.refreshWhere(ctx, due()); err != nil || res.Refreshed != 2 {
		t.Fatalf("first pass: %+v, %v", res, err)
	}
	r.now = r.now.Add(90 * time.Minute)
	if res, err := r.svc.refreshWhere(ctx, due()); err != nil || res.Refreshed != 1 {
		t.Fatalf("after 90 minutes only the hourly source is due: %+v, %v", res, err)
	}
	_ = daily
}

// GONZBD-235.6 (TestRetryEncryptedAfterRefresh). With the switch on, a refresh
// that added passwords retries, once, the jobs that failed with
// unpack.encrypted or unpack.password_missing in the last 7 days and still
// have their files; with it off, or when nothing was added, nothing is retried.
// Fails if another failure, an older job, a job whose files are gone or a job
// already retried is retried, the switch is ignored, or a refresh that added
// nothing retries.
func TestRetryEncryptedAfterRefresh(t *testing.T) {
	ctx := context.Background()
	fresh := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	failed := func(id string, code job.ReasonCode, at time.Time) job.Job {
		return job.Job{ID: id, State: job.Failed, Reason: job.NewReason(code), UpdatedAt: at}
	}
	jobs := &fakeJobs{list: []job.Job{
		failed("enc", job.ReasonEncrypted, fresh),
		failed("missing", job.ReasonPasswordMissing, fresh),
		failed("wrong", job.ReasonPasswordWrong, fresh),
		failed("articles", job.ReasonCode("download.articles_missing"), fresh),
		failed("old", job.ReasonEncrypted, fresh.Add(-9*24*time.Hour)),
		failed("gone", job.ReasonEncrypted, fresh),
	}}
	var retried []string
	r := newRig(t, func(o *Options) {
		o.Jobs = jobs
		o.Reprocess = func(_ context.Context, id string) error {
			if id == "gone" {
				return ErrNoFiles
			}
			retried = append(retried, id)
			return nil
		}
	})
	src := r.addURL("main", "https://lists.example/pw.txt")
	r.fetch.set("one\n", nil)

	// Switch off (the default): nothing is retried.
	if _, err := r.svc.Refresh(ctx, src.ID); err != nil || len(retried) != 0 {
		t.Fatalf("the switch is off: %v, %v", retried, err)
	}
	if r.svc.RetryEncrypted(ctx) {
		t.Fatal("the switch is on by default")
	}
	if err := r.svc.SetRetryEncrypted(ctx, true); err != nil {
		t.Fatal(err)
	}
	// Nothing new: nothing is retried.
	if _, err := r.svc.Refresh(ctx, src.ID); err != nil || len(retried) != 0 {
		t.Fatalf("a refresh that added nothing retried %v (%v)", retried, err)
	}
	r.fetch.set("one\ntwo\n", nil)
	res, err := r.svc.RefreshAll(ctx)
	if err != nil || res.Added != 1 || res.Retried != 2 {
		t.Fatalf("refresh: %+v, %v", res, err)
	}
	slices.Sort(retried)
	if !slices.Equal(retried, []string{"enc", "missing"}) {
		t.Fatalf("retried %v, want the encrypted and the password-missing job only", retried)
	}
	if len(r.events) != 1 || r.events[0].Type != EventRetried {
		t.Fatalf("activity = %+v", r.events)
	}

	// Once: another refresh that adds passwords does not retry them again.
	r.fetch.set("one\ntwo\nthree\n", nil)
	if res, err = r.svc.RefreshAll(ctx); err != nil || res.Added != 1 || res.Retried != 0 {
		t.Fatalf("second refresh: %+v, %v", res, err)
	}
	if len(retried) != 2 {
		t.Fatalf("a job was retried twice: %v", retried)
	}
	// "gone" had no files, so it was not marked and is not retried either.
	if done, _ := r.svc.Repo().Retried(ctx, "gone"); done {
		t.Fatal("a job without files was marked as retried")
	}
}

type fakeJobs struct{ list []job.Job }

func (f *fakeJobs) List(_ context.Context, ff job.ListFilter) ([]job.Job, error) {
	var out []job.Job
	for _, j := range f.list {
		if len(ff.States) == 0 || slices.Contains(ff.States, j.State) {
			out = append(out, j)
		}
	}
	return out, nil
}

// GONZBD-235.7 (TestPasswordSourceRedaction). The address of a source, its
// header value and the passwords it fetched never reach a log line, the error
// kept on the source or the activity log, even when the fetcher's error quotes
// the address.
// Fails if the query string, the token in it, the header value or a password
// shows in any of them.
func TestPasswordSourceRedaction(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	const token, header, pw = "fake-QUERY-TOKEN-AAAA", "fake-HEADER-VALUE-BBBB", "fetched-password-xyz" //nolint:gosec // fake values for the redaction test
	addr := "https://lists.example/pw.txt?download=" + token + "&u=" + token
	s, err := r.svc.Repo().Create(ctx, Source{Name: "tok", Kind: KindURL, URL: addr, HeaderName: "X-Auth", HeaderValue: header, Interval: IntervalDaily, Enabled: true}, r.now)
	if err != nil {
		t.Fatal(err)
	}
	r.fetch.set(pw+"\n", nil)
	if _, err := r.svc.Refresh(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	// An error that quotes the whole address and the header, as a transport can.
	r.fetch.set("", fmt.Errorf("Get %q: x509: certificate signed by unknown authority (sent %s)", addr, header))
	got, err := r.svc.Refresh(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	for what, text := range map[string]string{"log": r.logs.String(), "last error": got.LastError, "activity": fmt.Sprint(r.events)} {
		for _, secret := range []string{token, header, pw, "download=", "?u="} {
			if strings.Contains(text, secret) {
				t.Errorf("the %s shows %q:\n%s", what, secret, text)
			}
		}
	}
	if !strings.Contains(r.logs.String(), "https://lists.example/pw.txt?REDACTED") {
		t.Errorf("the log does not name the source's address without its query:\n%s", r.logs.String())
	}
	if got.LastError == "" || !strings.Contains(got.LastError, "certificate") {
		t.Errorf("the error lost its meaning: %q", got.LastError)
	}
	if u := SafeURL("https://user:pw@h.example/p?a=1#frag"); u != "https://h.example/p?REDACTED" {
		t.Errorf("SafeURL = %q", u)
	}
}
