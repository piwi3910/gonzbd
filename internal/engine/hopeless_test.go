package engine

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// firstIDs returns the first n message ids of rel in the order the engine
// queues them (file by file, part by part).
func firstIDs(rel nntptest.Release, n int) map[string]bool {
	out := map[string]bool{}
	for _, f := range rel.Files {
		for _, id := range rel.IDs[f.Name] {
			if len(out) < n {
				out[id] = true
			}
		}
	}
	return out
}

// TestHopelessJobFailsEarly: a job without recovery data whose first articles
// are missing everywhere (a 430 and a 451 server) is failed as soon as more
// than five of them are gone, with download.cannot_complete, instead of
// downloading the rest.
// Fails if: the job runs on to the end of its articles, fails with another
// reason, or counts the missing articles of a server that is merely down.
func TestHopelessJobFailsEarly(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(5)
	gone := firstIDs(rel, 8)
	total := len(sortedIDs(rel))
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone, Latency: 200 * time.Millisecond})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Removed: gone, Latency: 200 * time.Millisecond})
	v.servers.set(
		dlServer("a", 2, newConnFetcher(t, a.Addr(), 2), false),
		dlServer("b", 2, newConnFetcher(t, b.Addr(), 2), true),
	)
	j := v.submit("hopeless", rel)
	v.start(v.engine(nil))
	d := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if d.State != job.Failed || d.Reason.Code != job.ReasonCannotComplete {
		t.Fatalf("state %s reason %s (%q), want failed %s", d.State, d.Reason.Code, d.Explanation, job.ReasonCannotComplete)
	}
	if got := totalBodyRequests(a); got >= total {
		t.Fatalf("%d of %d articles requested: the job was not stopped early", got, total)
	}
	if sab := d.Reason.SabMessage(); sab != "Aborted, cannot be completed [download.cannot_complete]" {
		t.Fatalf("SABnzbd message %q", sab)
	}
}

// TestHopelessSettingOff: with the setting off the same job downloads to the
// end and fails the ordinary way, with the articles missing on all servers.
// Fails if: the engine stops early although the setting is off.
func TestHopelessSettingOff(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(5)
	gone := firstIDs(rel, 8)
	total := len(sortedIDs(rel))
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	v.servers.set(dlServer("a", 2, newConnFetcher(t, a.Addr(), 2), false))
	j := v.submit("hopeless-off", rel)
	v.start(v.engine(func(o *Options) { o.FailHopeless = func() bool { return false } }))
	d := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if d.State != job.Failed || d.Reason.Code != job.ReasonArticlesMissing {
		t.Fatalf("state %s reason %s (%q), want failed %s", d.State, d.Reason.Code, d.Explanation, job.ReasonArticlesMissing)
	}
	if got := totalBodyRequests(a); got != total {
		t.Fatalf("%d of %d articles requested, want all", got, total)
	}
}

// TestHopelessRespectsPar2: articles missing everywhere in files that PAR2
// covers never make a job hopeless while the recovery blocks can repair them.
// Eight data articles are missing (more than the five SABnzbd tolerates), but
// they lie in six slices and the NZB offers fourteen recovery blocks.
// Fails if: the count of missing articles alone stops the job.
func TestHopelessRespectsPar2(t *testing.T) {
	v := newEnv(t)
	pr := newP2Release(t, 76, threeFiles, []int{2, 4, 8}, 30_000, nil, nil)
	gone := map[string]bool{}
	for _, id := range pr.ids["a.bin"][:8] {
		gone[id] = true
	}
	serversFor(v, t, pr.rel, nntptest.Options{Missing: gone}, 4, nil)
	j := v.submit("repairable", pr.rel)
	pe := newP2Env(t, v, nil)
	v.start(pe.e)
	st := pe.wait(t, j.ID)
	if st.BadBlocks < 6 || st.RecoveryFetched < st.BadBlocks {
		t.Fatalf("state %+v, want the bad blocks covered by fetched recovery blocks", st)
	}
	if s := v.state(j.ID); s.Reason.Code == job.ReasonCannotComplete {
		t.Fatalf("job failed as hopeless: %+v", s.Reason)
	}
}

// dlServer is a test server entry; priority 1 (or a fallback) ranks it after
// the others.
func dlServer(id string, slots int, f dl.Fetcher, second bool) dl.Server {
	s := dl.Server{ID: id, Name: id, Slots: slots, Fetcher: f}
	if second {
		s.Priority = 1
	}
	return s
}

// TestHopelessCountsPerArticleAcrossServers: availability is the union of the
// servers. Server a lacks the first eight articles and server b lacks eight
// others, so every article is on one of them and the job completes.
// Fails if: an article counts as lost because one server (or each server) has
// gaps, instead of only when every eligible server lacks the same article.
func TestHopelessCountsPerArticleAcrossServers(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(5)
	ids := sortedIDs(rel)
	goneA := firstIDs(rel, 8)
	goneB := map[string]bool{}
	for i := len(ids) - 1; i >= 0 && len(goneB) < 8; i-- {
		if !goneA[ids[i]] {
			goneB[ids[i]] = true
		}
	}
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: goneA})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: goneB})
	v.servers.set(
		dlServer("a", 2, newConnFetcher(t, a.Addr(), 2), false),
		dlServer("b", 2, newConnFetcher(t, b.Addr(), 2), true),
	)
	j := v.submit("split", rel)
	v.start(v.engine(nil))
	d := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if d.State != job.Completed {
		t.Fatalf("state %s reason %s (%q), want completed: every article is on one server", d.State, d.Reason.Code, d.Explanation)
	}
}
