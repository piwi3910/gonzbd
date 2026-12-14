package engine

import (
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestRequiredServer: GONZBD-179. While a required server is unreachable no
// server is asked for articles and the reason is available; once it answers a
// probe the download resumes and finishes.
// Fails if: the other servers keep downloading while the required one is down,
// the reason is missing, the job fails instead of waiting, or the hold does
// not lift when the server is back.
func TestRequiredServer(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(31)
	req := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	other := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 40 * time.Millisecond})
	rf := &outageFetcher{inner: newConnFetcher(t, req.Addr(), 2)}
	rf.down.Store(true)
	v.servers.set(
		dl.Server{ID: "req", Name: "required-one", Required: true, Slots: 2, Fetcher: rf},
		dl.Server{ID: "other", Name: "other", Priority: 1, Slots: 2, Fetcher: newConnFetcher(t, other.Addr(), 2)},
	)
	j := v.submit("required", rel)
	e := v.engine(func(o *Options) { o.DownBase = 50 * time.Millisecond; o.DownMax = 100 * time.Millisecond })
	v.start(e)

	waitFor(t, 10*time.Second, "the download hold", func() bool { _, held := e.DownloadHold(); return held })
	reason, _ := e.DownloadHold()
	if !strings.Contains(reason, "required-one") || !strings.Contains(reason, "unreachable") {
		t.Errorf("hold reason %q does not name the server and the outage", reason)
	}
	time.Sleep(200 * time.Millisecond) // articles already in flight finish
	before := totalBodyRequests(other)
	time.Sleep(600 * time.Millisecond)
	if after := totalBodyRequests(other); after != before {
		t.Errorf("the other server was asked for %d articles while the required one was down", after-before)
	}
	if st := v.state(j.ID).State; st != job.Downloading {
		t.Fatalf("job is %s while a required server is down, want downloading (paused, not failed)", st)
	}

	rf.down.Store(false)
	if d := v.waitState(j.ID, 30*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "required"), rel)
	if why, held := e.DownloadHold(); held {
		t.Errorf("still held after the server answered: %s", why)
	}
}

// TestOptionalServer: GONZBD-179. An optional server that keeps failing to
// connect is skipped for a back-off that grows, nothing waits for it, and it is
// asked again once the back-off is over.
// Fails if: the back-off is not applied or not shown (NextRetry), a sole
// optional server is cut off, the back-off does not grow after a failed probe,
// or a success does not clear it.
func TestOptionalServer(t *testing.T) {
	t.Run("back-off", func(t *testing.T) {
		now := time.Unix(1000, 0)
		h := newHealth(slog.New(slog.NewTextHandler(io.Discard, nil)), 3, time.Second, 2*time.Second, time.Hour)
		h.optBase, h.optMax = time.Minute, 4*time.Minute
		h.now = func() time.Time { return now }
		snap := []dl.Server{{ID: "opt", Optional: true}, {ID: "main"}}

		for range 2 {
			h.failedAs("opt", "opt", nil, roleOptional)
		}
		if h.optSkipped("opt", snap) {
			t.Fatal("skipped after two failures, want three")
		}
		h.failedAs("opt", "opt", nil, roleOptional)
		if !h.optSkipped("opt", snap) {
			t.Fatal("not skipped after three failures")
		}
		if h.optSkipped("opt", snap[:1]) {
			t.Fatal("a sole optional server must not be skipped")
		}
		sh := h.snapshot()[0]
		if !sh.Skipped || !sh.Optional || !sh.NextRetry.Equal(now.Add(time.Minute)) {
			t.Fatalf("snapshot %+v, want skipped until +1m", sh)
		}
		gen := h.gen.Load()
		now = now.Add(61 * time.Second)
		h.expire()
		if h.optSkipped("opt", snap) || h.gen.Load() == gen {
			t.Fatal("back-off over: the server must be routable again and the routes rebuilt")
		}
		h.failedAs("opt", "opt", nil, roleOptional) // the probe fails
		if !h.optSkipped("opt", snap) {
			t.Fatal("not skipped again after a failed probe")
		}
		if got := h.snapshot()[0].NextRetry; !got.Equal(now.Add(2 * time.Minute)) {
			t.Fatalf("second back-off ends %v, want +2m", got.Sub(now))
		}
		h.ok("opt", "opt")
		if h.optSkipped("opt", snap) || len(h.snapshot()) != 0 {
			t.Fatal("a success did not clear the back-off")
		}
	})

	t.Run("download", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(32)
		main := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		of := &outageFetcher{inner: newConnFetcher(t, main.Addr(), 4)}
		of.down.Store(true)
		v.servers.set(
			dl.Server{ID: "opt", Name: "opt", Optional: true, Slots: 4, Fetcher: of},
			dl.Server{ID: "main", Name: "main", Priority: 1, Slots: 4, Fetcher: newConnFetcher(t, main.Addr(), 4)},
		)
		j := v.submit("optional", rel)
		e := v.engine(func(o *Options) { o.OptionalBase = time.Minute; o.DownBase = time.Minute })
		v.start(e)
		if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		checkOutput(t, filepath.Join(v.comp, "optional"), rel)
		if c := of.calls.Load(); c > 3+4 {
			t.Errorf("%d attempts against the skipped optional server, want a small constant", c)
		}
		var got *ServerHealth
		for _, h := range e.ServerHealth() {
			if h.ID == "opt" {
				got = &h
			}
		}
		if got == nil || !got.Skipped || !got.NextRetry.After(time.Now().Add(30*time.Second)) {
			t.Errorf("health %+v, want the optional server skipped for about a minute", got)
		}
		if _, held := e.DownloadHold(); held {
			t.Error("an optional server must never hold downloads")
		}
	})
}

// TestProviderGroupSkipsMissing: GONZBD-179. Entries of one provider group are
// not asked for an article one of them reported missing; entries outside the
// group still are.
// Fails if: the group's second entry is asked for the missing articles, the
// outsider is not, or the release does not come out complete.
func TestProviderGroupSkipsMissing(t *testing.T) {
	run := func(t *testing.T, group string) (second, third *nntptest.Server, missing map[string]bool) {
		v := newEnv(t)
		rel := smallRelease(33)
		ids := sortedIDs(rel)
		missing = map[string]bool{}
		for i := 0; i < len(ids); i += 4 {
			missing[ids[i]] = true
		}
		first := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
		second = nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		third = nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "a", Name: "a", Group: group, Slots: 2, Fetcher: newConnFetcher(t, first.Addr(), 2)},
			dl.Server{ID: "b", Name: "b", Group: group, Priority: 1, Slots: 2, Fetcher: newConnFetcher(t, second.Addr(), 2)},
			dl.Server{ID: "c", Name: "c", Priority: 2, Slots: 2, Fetcher: newConnFetcher(t, third.Addr(), 2)},
		)
		j := v.submit("group", rel)
		v.start(v.engine(nil))
		if d := v.waitState(j.ID, 30*time.Second, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		checkOutput(t, filepath.Join(v.comp, "group"), rel)
		return second, third, missing
	}
	t.Run("grouped", func(t *testing.T) {
		second, third, missing := run(t, "g:provider")
		for id := range missing {
			if n := second.Stats().BodyRequests[id]; n != 0 {
				t.Errorf("group member b was asked %d times for %s, which a had reported missing", n, id)
			}
			if third.Stats().BodyRequests[id] == 0 {
				t.Errorf("server c outside the group was not asked for %s", id)
			}
		}
	})
	t.Run("ungrouped", func(t *testing.T) {
		second, _, missing := run(t, "")
		for id := range missing {
			if second.Stats().BodyRequests[id] == 0 {
				t.Errorf("without a group b was not asked for %s", id)
			}
		}
	})
}
