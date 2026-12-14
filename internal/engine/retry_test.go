package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// retrySetup fails a job on a server that lacks two articles and returns what
// a retry needs: the release, the missing ids, that server, one that has
// everything and the job. notes collects the retry notes the job shows.
func retrySetup(t *testing.T, v *env, seed int64) (rel nntptest.Release, gone []string, a, b *nntptest.Server, j job.Job, notes func() []string) {
	t.Helper()
	rel = smallRelease(seed)
	ids := sortedIDs(rel)
	gone = []string{ids[0], ids[5]}
	a = nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: map[string]bool{gone[0]: true, gone[1]: true}})
	b = nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)})
	j = v.submit("retry", rel)
	var mu sync.Mutex
	var got []string
	v.repo.OnChange(func(c job.Job) {
		if c.ID == j.ID && strings.HasPrefix(c.Explanation, "Retry:") {
			mu.Lock()
			got = append(got, c.Explanation)
			mu.Unlock()
		}
	})
	return rel, gone, a, b, j, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), got...)
	}
}

// TestRetryMissingOnly: GONZBD-182. A retry reuses the files and checkpoints
// of the failed run and fetches only the segments that failed, asking every
// server again.
// Fails if: a retry downloads an article already written, leaves a server out
// for the missing ones, or does not say how many articles it kept.
func TestRetryMissingOnly(t *testing.T) {
	v := newEnv(t)
	rel, gone, a, b, j, notes := retrySetup(t, v, 41)
	stop := v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Failed {
		t.Fatalf("first run: %s %q, want failed", d.State, d.Explanation)
	}
	for _, id := range gone {
		if n := a.Stats().BodyRequests[id]; n != 1 {
			t.Fatalf("first run asked a for %s %d times, want 1", id, n)
		}
	}
	stop()

	// The retry: a server that has everything joins; a still lacks them.
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	v.advance(j.ID, job.Queued)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("retry: %s %q, want completed", d.State, d.Explanation)
	}
	got := b.Stats().BodyRequests
	if len(got) != len(gone) {
		t.Fatalf("the retry fetched %d articles from b (%v), want only the %d that failed", len(got), got, len(gone))
	}
	for _, id := range gone {
		if got[id] != 1 {
			t.Fatalf("b was asked for %s %d times, want 1", id, got[id])
		}
		if n := a.Stats().BodyRequests[id]; n != 2 {
			t.Fatalf("a was asked for %s %d times in all, want 2 (every server again)", id, n)
		}
	}
	checkOutput(t, filepath.Join(v.comp, "retry"), rel)
	total := len(sortedIDs(rel))
	want := fmt.Sprintf("Retry: %d of %d articles are kept", total-len(gone), total)
	if n := notes(); len(n) == 0 || !strings.HasPrefix(n[0], want) {
		t.Fatalf("retry notes %q, want one starting %q", n, want)
	}
}

// TestRetryFallsBackToFull: GONZBD-182. When the partial files were removed
// the retry cannot reuse anything: it downloads the whole job again and the
// job says so.
// Fails if: the retry trusts checkpoints of files that are gone, or the
// fallback is silent.
func TestRetryFallsBackToFull(t *testing.T) {
	v := newEnv(t)
	rel, _, _, b, j, notes := retrySetup(t, v, 42)
	stop := v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Failed {
		t.Fatalf("first run: %s %q, want failed", d.State, d.Explanation)
	}
	stop()
	dir := filepath.Join(v.inc, j.ID)
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) == 0 {
		t.Fatalf("the failed run left %v (%v), want its partial files", ents, err)
	}
	for _, e := range ents {
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}

	v.servers.set(dl.Server{ID: "b", Slots: 2, Fetcher: newConnFetcher(t, b.Addr(), 2)})
	v.advance(j.ID, job.Queued)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("retry: %s %q, want completed", d.State, d.Explanation)
	}
	total := len(sortedIDs(rel))
	if got := len(b.Stats().BodyRequests); got != total {
		t.Fatalf("the retry fetched %d articles, want all %d", got, total)
	}
	checkOutput(t, filepath.Join(v.comp, "retry"), rel)
	want := fmt.Sprintf("Retry: the earlier partial files are gone or unusable, so all %d articles download again", total)
	if n := notes(); len(n) == 0 || n[0] != want {
		t.Fatalf("retry notes %q, want %q", n, want)
	}
}
