package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
)

// TestSmartDuplicate: GONZBD-181.1. The same movie (title and year) or episode
// (series, season and episode, or air date) is one release whatever its
// quality or group; a PROPER or REPACK passes once.
// Fails if: another quality of the same episode or movie is let through, two
// different episodes or years are taken for one, an air date is not
// recognised, a PROPER is refused as a duplicate of the original release or a
// second PROPER is let through, or a name with no episode and no year matches.
func TestSmartDuplicate(t *testing.T) {
	same := [][2]string{
		{"Some.Show.S02E05.720p.HDTV.x264-AAA", "Some Show S02E05 1080p WEB-DL h264-BBB"},
		{"Some.Show.S02E05.720p.HDTV.x264-AAA", "some_show_2x05_dvdrip"},
		{"Some.Show.2019.S02E05.720p-AAA", "Some.Show.S02E05.1080p-BBB"},
		{"Some.Show.2024.03.05.720p-AAA", "Some Show 2024-03-05 1080p-BBB"},
		{"Dune.2021.2160p.UHD.BluRay-AAA", "Dune (2021) 1080p WEB-DL-BBB"},
		{"Some.Show.S02E05.PROPER.720p-AAA", "Some.Show.S02E05.REPACK.1080p-BBB"},
	}
	for _, p := range same {
		a, b := ParseRelease(p[0]), ParseRelease(p[1])
		if a.Key == "" || a.Key != b.Key {
			t.Errorf("%q (%q) and %q (%q) should be the same release", p[0], a.Key, p[1], b.Key)
		}
	}
	different := [][2]string{
		{"Some.Show.S02E05.720p-AAA", "Some.Show.S02E06.720p-AAA"},
		{"Some.Show.S02E05.720p-AAA", "Some.Show.S03E05.720p-AAA"},
		{"Some.Show.S02E05.720p-AAA", "Other.Show.S02E05.720p-AAA"},
		{"Some.Show.2024.03.05-AAA", "Some.Show.2024.03.06-AAA"},
		{"Dune.2021.1080p-AAA", "Dune.1984.1080p-AAA"},
		{"Dune.2021.1080p-AAA", "Dune.Part.Two.2021.1080p-AAA"},
	}
	for _, p := range different {
		a, b := ParseRelease(p[0]), ParseRelease(p[1])
		if a.Key == b.Key {
			t.Errorf("%q and %q must not be the same release (both %q)", p[0], p[1], a.Key)
		}
	}
	for _, n := range []string{"Some.Random.Archive", "2012", "Ubuntu.ISO.x64", "S02E05"} {
		if k := ParseRelease(n).Key; k != "" {
			t.Errorf("%q has the key %q, want none", n, k)
		}
	}
	if !ParseRelease("Some.Show.S02E05.PROPER.720p").Proper || !ParseRelease("Dune.2021.REPACK.1080p").Proper || ParseRelease("Some.Show.S02E05.720p").Proper {
		t.Error("PROPER and REPACK are not recognised")
	}

	// Through the service, with the action "pause" so a duplicate is visible.
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.DuplicateAction = func(context.Context) string { return "pause" } })
	n := 0
	submit := func(name string) job.Job {
		t.Helper()
		n++
		raw := nzbXML(name+".bin", 100+n, name+"@x")
		ids, err := e.svc.Submit(ctx, Submission{NZB: raw, Filename: name + ".nzb"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		j, err := e.jobs.Get(ctx, ids[0])
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	dupOf := func(j job.Job) (job.Dup, bool) {
		t.Helper()
		d, ok, err := e.jobs.DuplicateOf(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		return d, ok
	}
	orig := submit("Some.Show.S02E05.720p.HDTV-AAA")
	if _, ok := dupOf(orig); ok || orig.State != job.Queued {
		t.Fatalf("the first copy is a duplicate: %v %s", ok, orig.State)
	}
	again := submit("Some.Show.S02E05.1080p.WEB-DL-BBB")
	if d, ok := dupOf(again); !ok || d.OriginalID != orig.ID || d.Reason != job.DupBySmart || !strings.Contains(d.Detail, "S02E05") || again.State != job.Paused {
		t.Fatalf("another quality: %+v %v state %s, want a smart duplicate of %s, paused", d, ok, again.State, orig.ID)
	}
	if next := submit("Some.Show.S02E06.720p-AAA"); next.State != job.Queued {
		t.Fatalf("the next episode is %s, want queued", next.State)
	}
	if p1 := submit("Some.Show.S02E05.PROPER.720p-AAA"); p1.State != job.Queued {
		t.Fatalf("the first PROPER is %s, want queued: it passes once", p1.State)
	}
	if p2 := submit("Some.Show.S02E05.REPACK.720p-CCC"); p2.State != job.Paused {
		t.Fatalf("the second PROPER or REPACK is %s, want paused as a duplicate", p2.State)
	}
	movie := submit("Dune.2021.1080p.BluRay-AAA")
	if dm := submit("Dune.2021.2160p.WEB-DL-BBB"); dm.State != job.Paused {
		t.Fatalf("the same movie is %s, want paused", dm.State)
	} else if d, _ := dupOf(dm); d.OriginalID != movie.ID {
		t.Fatalf("original %s, want %s", d.OriginalID, movie.ID)
	}
	if other := submit("Dune.1984.1080p.BluRay-AAA"); other.State != job.Queued {
		t.Fatalf("another year is %s, want queued", other.State)
	}
	// A failed original is no original.
	failed := submit("Gone.Show.S01E01.720p-AAA")
	if err := e.jobs.Transition(ctx, failed.ID, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.Transition(ctx, failed.ID, job.Failed, "missing"); err != nil {
		t.Fatal(err)
	}
	if retry := submit("Gone.Show.S01E01.1080p-BBB"); retry.State != job.Queued {
		t.Fatalf("a copy of a failed job is %s, want queued", retry.State)
	}
}

// TestDuplicateAction: GONZBD-181.2. A duplicate is allowed, paused, failed or
// kept as a backup as the category says, or as the global default says when
// the category does not; the URL path that the SABnzbd addurl uses honours it.
// Fails if: a category's action is ignored or does not beat the default, the
// default "refuse" lets an exact copy in or refuses a similar release, a
// failed duplicate is not in the history with its reason, a paused or backup
// duplicate is queued, allow_duplicate does not override, or a URL submission
// ignores the action.
func TestDuplicateAction(t *testing.T) {
	ctx := context.Background()
	global := atomic.Value{}
	global.Store("refuse")
	body := nzbXML("u.bin", 500, "u1@x", "u2@x")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
	defer srv.Close()
	e := newEnv(t, func(o *Options) {
		tlsOpts(srv)(o)
		o.DuplicateAction = func(context.Context) string { return global.Load().(string) }
	})
	for _, c := range []categories.Category{
		{Name: "pausecat", PostProcess: 3, DuplicateAction: "pause"},
		{Name: "failcat", PostProcess: 3, DuplicateAction: "fail"},
		{Name: "backupcat", PostProcess: 3, DuplicateAction: "backup"},
		{Name: "allowcat", PostProcess: 3, DuplicateAction: "allow"},
		{Name: "follow", PostProcess: 3},
	} {
		if err := e.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	add := func(name, cat string, allow bool) (job.Job, error) {
		n++
		ids, err := e.svc.Submit(ctx, Submission{NZB: nzbXML(name+".bin", 1000+n, name+"@x"), Filename: name + ".nzb", Category: cat, AllowDuplicate: allow})
		if err != nil {
			return job.Job{}, err
		}
		return e.jobs.Get(ctx, ids[0])
	}

	// refuse (the default): an exact copy is refused, a similar release is added.
	if _, err := add("Show.S01E01.720p-A", "follow", false); err != nil {
		t.Fatal(err)
	}
	if j, err := add("Show.S01E01.1080p-B", "follow", false); err != nil || j.State != job.Queued {
		t.Fatalf("similar release under refuse: %v %v, want queued", j.State, err)
	}
	raw := nzbXML("same.bin", 4242, "same@x")
	if _, err := e.svc.Submit(ctx, Submission{NZB: raw, Filename: "Same.Thing.nzb", Category: "follow"}); err != nil {
		t.Fatal(err)
	}
	var dup *ErrDuplicate
	if _, err := e.svc.Submit(ctx, Submission{NZB: raw, Filename: "Same.Thing.nzb", Category: "follow"}); !errors.As(err, &dup) {
		t.Fatalf("an exact copy under refuse: %v, want ErrDuplicate", err)
	}

	for _, tc := range []struct {
		cat   string
		state job.State
		hold  string
	}{
		{"pausecat", job.Paused, job.HoldDuplicate},
		{"failcat", job.Failed, ""},
		{"backupcat", job.Paused, job.HoldBackup},
		{"allowcat", job.Queued, ""},
	} {
		first, err := add("Cat."+tc.cat+".S01E01.720p-A", tc.cat, false)
		if err != nil || first.State != job.Queued {
			t.Fatalf("%s original: %v %v", tc.cat, first.State, err)
		}
		j, err := add("Cat."+tc.cat+".S01E01.1080p-B", tc.cat, false)
		if err != nil {
			t.Fatalf("%s: %v", tc.cat, err)
		}
		d, ok, _ := e.jobs.DuplicateOf(ctx, j.ID)
		hold, _ := e.jobs.HoldOf(ctx, j.ID)
		if j.State != tc.state || hold != tc.hold || !ok || d.OriginalID != first.ID || d.Action != tc.cat[:len(tc.cat)-3] {
			t.Fatalf("%s: state %s hold %q dup %+v %v, want %s, hold %q, a duplicate of %s", tc.cat, j.State, hold, d, ok, tc.state, tc.hold, first.ID)
		}
		if !strings.Contains(j.Explanation, first.Name) {
			t.Fatalf("%s: explanation %q does not name the original %q", tc.cat, j.Explanation, first.Name)
		}
		if tc.state == job.Failed {
			if hs, _ := e.jobs.History(ctx, j.ID); hs[len(hs)-1].To != job.Failed {
				t.Fatalf("the failed duplicate has no failed history row: %+v", hs)
			}
		}
		// The explicit override adds it without a note.
		if o, err := add("Cat."+tc.cat+".S01E01.720p-C", tc.cat, true); err != nil || o.State != job.Queued {
			t.Fatalf("%s allow_duplicate: %v %v", tc.cat, o.State, err)
		}
	}

	// The global default applies to a category that does not say; the category beats it.
	global.Store("pause")
	if _, err := add("Glob.S03E03.720p-A", "follow", false); err != nil {
		t.Fatal(err)
	}
	if j, _ := add("Glob.S03E03.1080p-B", "follow", false); j.State != job.Paused {
		t.Fatalf("global pause: %s", j.State)
	}
	if j, _ := add("Glob.S03E03.2160p-C", "allowcat", false); j.State != job.Queued {
		t.Fatalf("category allow beats global pause: %s", j.State)
	}
	if _, err := add("Glob.S03E04.720p-A", "follow", false); err != nil {
		t.Fatal(err)
	}

	// The URL path (SABnzbd addurl): the fetched NZB is handled by the action as well.
	global.Store("refuse")
	if _, err := e.svc.Submit(ctx, Submission{NZB: body, Filename: "Web.Show.S05E05.720p-A.nzb", Category: "backupcat"}); err != nil {
		t.Fatal(err)
	}
	ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + "/get?apikey=SECRETSECRET", Name: "Web.Show.S05E05.1080p-B", Category: "backupcat"})
	if err != nil {
		t.Fatal(err)
	}
	j := waitPaused(t, e.jobs, ids[0])
	if hold, _ := e.jobs.HoldOf(ctx, j.ID); hold != job.HoldBackup {
		t.Fatalf("a fetched duplicate: hold %q, want backup", hold)
	}
	if d, ok, _ := e.jobs.DuplicateOf(ctx, j.ID); !ok || d.Action != "backup" || !d.Backup {
		t.Fatalf("a fetched duplicate: %+v %v", d, ok)
	}
	if strings.Contains(j.Explanation, "SECRETSECRET") {
		t.Fatalf("the explanation leaks a secret: %q", j.Explanation)
	}
}

func waitPaused(t *testing.T, jobs *job.Repo, id string) job.Job {
	t.Helper()
	return waitState(t, jobs, id, job.Paused)
}

// TestDuplicateBackupReturns: GONZBD-181.3. A backup waits paused and returns
// to the queue when its original fails; it is cancelled when the original
// completes.
// Fails if: a backup starts while its original is alive, stays paused after
// the original failed, or still waits after the original completed.
func TestDuplicateBackupReturns(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.DuplicateAction = func(context.Context) string { return "backup" } })
	submit := func(name string, bytes int) job.Job {
		t.Helper()
		ids, err := e.svc.Submit(ctx, Submission{NZB: nzbXML(name+".bin", bytes, name+"@x"), Filename: name + ".nzb"})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := e.jobs.Get(ctx, ids[0])
		return j
	}
	var seen []string
	e.jobs.OnChange(func(j job.Job) { seen = append(seen, string(j.State)+":"+j.ID) })

	orig := submit("Back.Show.S01E01.720p-A", 100)
	backup := submit("Back.Show.S01E01.1080p-B", 101)
	if backup.State != job.Paused {
		t.Fatalf("backup is %s, want paused", backup.State)
	}
	if err := e.jobs.Transition(ctx, orig.ID, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := e.jobs.Get(ctx, backup.ID); b.State != job.Paused {
		t.Fatalf("backup is %s while the original downloads", b.State)
	}
	if err := e.jobs.Fail(ctx, orig.ID, job.CodeArticlesMissing, "12 of 40 articles missing"); err != nil {
		t.Fatal(err)
	}
	b, _ := e.jobs.Get(ctx, backup.ID)
	if b.State != job.Queued || !strings.Contains(b.Explanation, orig.Name) {
		t.Fatalf("after the original failed the backup is %s (%q), want queued with the reason", b.State, b.Explanation)
	}
	if hold, _ := e.jobs.HoldOf(ctx, backup.ID); hold != "" {
		t.Fatalf("the returned backup still has the hold %q", hold)
	}
	if d, ok, _ := e.jobs.DuplicateOf(ctx, backup.ID); !ok || d.Backup {
		t.Fatalf("the duplicate record after the return: %+v %v, want kept without the backup flag", d, ok)
	}
	if !contains(seen, string(job.Queued)+":"+backup.ID) {
		t.Fatalf("observers were not told the backup returned: %v", seen)
	}
	// Failing the original again later does nothing more to it.
	if err := e.jobs.Transition(ctx, orig.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}

	// An original that completes makes its backup unnecessary.
	o2 := submit("Done.Show.S01E01.720p-A", 200)
	b2 := submit("Done.Show.S01E01.1080p-B", 201)
	for _, to := range []job.State{job.Downloading, job.Finalizing, job.Completed} {
		if err := e.jobs.Transition(ctx, o2.ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := e.jobs.Get(ctx, b2.ID); got.State != job.Cancelled {
		t.Fatalf("backup of a completed original is %s, want cancelled", got.State)
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
