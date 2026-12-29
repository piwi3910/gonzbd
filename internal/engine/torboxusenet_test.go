package engine

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// torboxEnv wires a fake TorBox, an account, the Usenet cleaner and a category policy into an engine.
type torboxEnv struct {
	v       *env
	fake    *debridtest.Fake
	acct    string
	mode    string
	engine  *Engine
	build   func() *Engine // a new engine on the same store, as after a restart
	handoff chan string
}

func (v *env) torboxEnv(mode string, rel nntptest.Release) *torboxEnv {
	v.t.Helper()
	fake := debridtest.New(v.t, debrid.TorBox)
	for _, f := range rel.Files {
		fake.Files[f.Name] = f.Data
	}
	m, acct := v.debridEnv(debrid.TorBox, fake)
	te := &torboxEnv{v: v, fake: fake, acct: acct, mode: mode, handoff: make(chan string, 4)}
	cleaner := debrid.NewUsenetCleaner(v.repo, m, slog.Default())
	v.repo.OnChange(cleaner.Observe)
	ctx, cancel := context.WithCancel(context.Background())
	v.t.Cleanup(cancel)
	go cleaner.Run(ctx)
	te.build = func() *Engine {
		return v.engine(func(o *Options) {
			v.debridOptions(m, nil)(o)
			o.TorboxUsenet = func(context.Context, job.Job) TorboxPolicy { return TorboxPolicy{Mode: te.mode, AccountID: acct} }
			o.OnTorboxFallback = func(id string) { te.handoff <- id }
		})
	}
	te.engine = te.build()
	return te
}

// ownServers sets two servers that both lack the same two articles of rel.
func (v *env) ownServersMissing(rel nntptest.Release) (*nntptest.Server, *nntptest.Server) {
	ids := sortedIDs(rel)
	gone := map[string]bool{ids[0]: true, ids[5]: true}
	a := nntptest.NewServer(v.t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	b := nntptest.NewServer(v.t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(v.t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(v.t, b.Addr(), 2)},
	)
	return a, b
}

func (te *torboxEnv) waitDeleted(n int) {
	te.v.t.Helper()
	deadline := time.Now().Add(wait)
	for {
		if _, deleted := te.fake.Snapshot(); len(deleted) == n {
			return
		}
		if time.Now().After(deadline) {
			te.v.t.Fatalf("the item was not deleted at TorBox (want %d deletions)", n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (v *env) wantPublished(rel nntptest.Release, name string) {
	v.t.Helper()
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(v.comp, name, f.Name)) //nolint:gosec // test path
		if err != nil || string(got) != string(f.Data) {
			v.t.Errorf("%s: %v, equal %v", f.Name, err, string(got) == string(f.Data))
		}
	}
	entries, _ := os.ReadDir(filepath.Join(v.comp, name))
	if len(entries) != len(rel.Files) {
		v.t.Errorf("published %d files, want %d", len(entries), len(rel.Files))
	}
}

// TestTorboxUsenetFallback: with the fallback on, a job that fails with articles missing on every own
// server is sent to TorBox, its files downloaded into the job's folder and published, all as one job
// that never passes through failed; with the route off nothing is sent and the job fails as before.
// Fails if: the NZB is sent although the route is off, the job is failed on the way, the download or
// the publish skips the normal path, or the item stays at TorBox after the publish.
func TestTorboxUsenetFallback(t *testing.T) {
	t.Run("on", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		a, _ := v.ownServersMissing(rel)
		te := v.torboxEnv(job.TorboxFallback, rel)
		te.fake.DownloadingPolls = 2
		j := v.submit("Fell Back", rel)
		v.start(te.engine)

		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		v.wantPublished(rel, "Fell Back")

		// The own servers were asked first, and one NZB went to TorBox, under the job's name.
		if len(a.Stats().BodyRequests) == 0 {
			t.Error("the own servers were not tried first")
		}
		added := te.fake.UsenetAdded()
		if len(added) != 1 || added[0].Name != "Fell Back" || string(added[0].NZB) != string(rel.NZB) {
			t.Fatalf("TorBox received %d NZBs: %+v", len(added), added)
		}
		if added[0].Fields["post_processing"] != "0" {
			t.Errorf("post_processing = %q, want 0 so the post-processing stays Gonzo's", added[0].Fields["post_processing"])
		}

		// One job: it went downloading -> queued -> downloading, and was never failed.
		hist, err := v.repo.History(context.Background(), j.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hist {
			if h.To == job.Failed {
				t.Errorf("the job was failed on the way: %+v", hist)
			}
		}
		tr, err := v.repo.TorboxRoute(context.Background(), j.ID)
		if err != nil || tr.Route != job.TorboxFallback || tr.OwnReason != job.ReasonArticlesMissing || !strings.Contains(tr.OwnFailure, "articles missing on all servers") {
			t.Errorf("route %+v, %v", tr, err)
		}
		if tr.FileIdx != len(rel.Files) || tr.RemoteStatus != "ready" {
			t.Errorf("progress recorded: idx %d status %q", tr.FileIdx, tr.RemoteStatus)
		}
		select {
		case <-te.handoff:
		default:
			t.Error("the hand-off was not announced")
		}
		// The item is deleted after the publish, never before: the job is completed by now.
		te.waitDeleted(1)
		// The folder of the job is gone after the publish; nothing of ours is left behind.
		if _, err := os.Stat(filepath.Join(v.inc, j.ID)); err == nil {
			t.Error("the job's incomplete folder was left behind")
		}
	})
	t.Run("off", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		v.ownServersMissing(rel)
		te := v.torboxEnv(job.TorboxOff, rel)
		j := v.submit("Stays Failed", rel)
		v.start(te.engine)
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed || d.Reason.Code != job.ReasonArticlesMissing {
			t.Fatalf("state %s reason %s (%q), want failed %s", d.State, d.Reason.Code, d.Explanation, job.ReasonArticlesMissing)
		}
		time.Sleep(100 * time.Millisecond)
		if n := len(te.fake.UsenetAdded()); n != 0 || len(te.fake.CallList()) != 0 {
			t.Errorf("TorBox was called with the route off: %d NZBs, calls %v", n, te.fake.CallList())
		}
		if _, err := v.repo.TorboxRoute(context.Background(), j.ID); err == nil {
			t.Error("a route was recorded with the route off")
		}
	})
	t.Run("no server", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		te := v.torboxEnv(job.TorboxFallback, rel) // no server is set up at all
		j := v.submit("No Servers", rel)
		v.start(te.engine)
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		v.wantPublished(rel, "No Servers")
		tr, err := v.repo.TorboxRoute(context.Background(), j.ID)
		if err != nil || !strings.Contains(tr.OwnFailure, "no Usenet server") {
			t.Errorf("route %+v, %v", tr, err)
		}
	})
	t.Run("fails at TorBox too", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		v.ownServersMissing(rel)
		te := v.torboxEnv(job.TorboxFallback, rel)
		te.fake.FailItems = true
		j := v.submit("Both Fail", rel)
		v.start(te.engine)
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed || !strings.Contains(d.Explanation, "TorBox") || !strings.Contains(d.Explanation, "own servers") {
			t.Fatalf("state %s: %q, want a failure that names both attempts", d.State, d.Explanation)
		}
		if n := len(te.fake.UsenetAdded()); n != 1 {
			t.Errorf("TorBox received %d NZBs, want one (no loop between the attempts)", n)
		}
	})
}

// TestTorboxUsenetAlways: "always" sends the NZB straight to TorBox, without asking the own servers,
// and a TorBox error fails the job with the service's reason.
// Fails if: the own servers are asked, or the service's error code and text are lost.
func TestTorboxUsenetAlways(t *testing.T) {
	t.Run("straight to TorBox", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		a, b := v.ownServersMissing(rel)
		te := v.torboxEnv(job.TorboxAlways, rel)
		j := v.submit("Always", rel)
		v.start(te.engine)
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		v.wantPublished(rel, "Always")
		if len(a.Stats().BodyRequests)+len(b.Stats().BodyRequests) != 0 {
			t.Error("the own servers were asked although the route is always")
		}
		if n := len(te.fake.UsenetAdded()); n != 1 {
			t.Errorf("TorBox received %d NZBs, want 1", n)
		}
		tr, err := v.repo.TorboxRoute(context.Background(), j.ID)
		if err != nil || tr.Route != job.TorboxAlways || tr.OwnFailure != "" {
			t.Errorf("route %+v, %v", tr, err)
		}
		te.waitDeleted(1)
	})
	t.Run("TorBox error", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(4)
		v.ownServersMissing(rel)
		te := v.torboxEnv(job.TorboxAlways, rel)
		te.fake.FailUsenet(&debridtest.UsenetFailure{Status: 400, Code: "BOZO_NZB", Detail: "Invalid file type. Please provide a valid nzb file."})
		j := v.submit("Refused", rel)
		v.start(te.engine)
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed || d.Reason.Code != job.ReasonDownloadFailed {
			t.Fatalf("state %s reason %s (%q)", d.State, d.Reason.Code, d.Explanation)
		}
		for _, want := range []string{"TorBox", "BOZO_NZB", "Invalid file type"} {
			if !strings.Contains(d.Explanation, want) {
				t.Errorf("explanation %q lacks %q", d.Explanation, want)
			}
		}
		if strings.Contains(d.Explanation, debridtest.Token) {
			t.Error("the token shows in the explanation")
		}
	})
}

// TestTorboxUsenetResumesAfterRestart: the item's id is recorded before the first poll, so a restart
// continues polling it and does not send the NZB a second time.
func TestTorboxUsenetResumesAfterRestart(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(4)
	v.ownServersMissing(rel)
	te := v.torboxEnv(job.TorboxAlways, rel)
	te.fake.QueuedPolls, te.fake.DownloadingPolls = 1000, 0 // TorBox stays busy
	j := v.submit("Resumed", rel)
	stop := v.start(te.engine)
	deadline := time.Now().Add(wait)
	for {
		if tr, err := v.repo.TorboxRoute(context.Background(), j.ID); err == nil && tr.RemoteID != "" && tr.RemoteStatus != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the item id was not recorded")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	if d := v.state(j.ID); d.State != job.Queued && d.State != job.Downloading {
		t.Fatalf("state after the stop: %s", d.State)
	}
	te.fake.SetQueuedPolls(0)
	v.start(te.build())
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	v.wantPublished(rel, "Resumed")
	if n := len(te.fake.UsenetAdded()); n != 1 {
		t.Errorf("the NZB was sent %d times, want once", n)
	}
}
