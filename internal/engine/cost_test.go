package engine

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	statsvc "github.com/piwi3910/gonzbd/internal/stats"
)

// jobServerRows reads what the engine saved per server for a job.
func jobServerRows(t *testing.T, v *env, id string) map[string][5]int64 {
	t.Helper()
	rows, err := v.st.Read().QueryContext(context.Background(),
		`SELECT server_id, bytes, articles, missing, pushed_failed, pushed_missing FROM job_servers WHERE job_id = ?`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][5]int64{}
	for rows.Next() {
		var sid string
		var r [5]int64
		if err := rows.Scan(&sid, &r[0], &r[1], &r[2], &r[3], &r[4]); err != nil {
			t.Fatal(err)
		}
		out[sid] = r
	}
	return out
}

// failing is a fetcher that fails ids with an error that is neither a missing
// article nor a transient one, as a server that answered with an error.
type failing struct {
	dl.Fetcher
	ids map[string]bool
}

func (f failing) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	if f.ids[id] {
		return nil, errors.New("server error")
	}
	return f.Fetcher.Body(ctx, id, dst)
}

// gated is a fetcher that holds every request until open is closed, so a test
// can observe a job while it is certainly still downloading.
type gated struct {
	dl.Fetcher
	open <-chan struct{}
}

func (g gated) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	select {
	case <-g.open:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return g.Fetcher.Body(ctx, id, dst)
}

// TestJobCostRecorded: the bytes each server fetched for a job are saved at
// the engine's bounded checkpoints, while the job runs and not per article,
// and the job's cost follows from each server's price.
// Fails if: per-server bytes are only written when the job ends (a crash
// loses them), a row is written per article, the saved bytes differ from
// what the servers delivered, or the cost is not bytes over the block's
// quota times its price.
func TestJobCostRecorded(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(52)
	ids := sortedIDs(rel)
	// The primary lacks 6 articles; the block has everything.
	missing := map[string]bool{}
	for _, id := range ids[:6] {
		missing[id] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing, Latency: 10 * time.Millisecond})
	block := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	// The block answers only once the test has seen the primary's bytes saved,
	// so the job cannot finish before that: the 6 articles the primary lacks
	// wait for the block.
	release := make(chan struct{})
	var once sync.Once
	open := func() { once.Do(func() { close(release) }) }
	t.Cleanup(open)
	v.servers.set(
		dl.Server{ID: "s1", Name: "Alpha", Slots: 2, Fetcher: newConnFetcher(t, primary.Addr(), 2)},
		dl.Server{ID: "s2", Name: "Charlie block", Slots: 2, Fallback: true, Fetcher: gated{newConnFetcher(t, block.Addr(), 2), release}},
	)
	j := v.submit("Cost", rel)
	e := v.engine(func(o *Options) { o.CheckpointInterval = 40 * time.Millisecond })
	v.start(e)

	// A checkpoint saves the bytes before the job is done.
	waitFor(t, wait, "bytes saved during the run", func() bool {
		return jobServerRows(t, v, j.ID)["s1"][0] > 0
	})
	if st := v.state(j.ID).State; st != job.Downloading {
		t.Fatalf("state %s when the bytes were saved, want downloading", st)
	}
	open()
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}

	rows := jobServerRows(t, v, j.ID)
	total := int64(7 + 3 + 11)
	if rows["s1"][1]+rows["s2"][1] != total || rows["s2"][1] != 6 || rows["s1"][2] != 6 {
		t.Fatalf("articles by server: %+v, want the block to deliver the 6 the primary lacked", rows)
	}
	wantBlock := rows["s2"][0]
	if wantBlock <= 0 || wantBlock > 6*100_000 {
		t.Fatalf("block bytes %d, want between 1 and %d", wantBlock, 6*100_000)
	}
	if got := e.ckptWrites.Load(); got >= total {
		t.Fatalf("%d checkpoints for %d articles: bytes must be saved at bounded intervals, not per article", got, total)
	}
	// 6 articles went to the block because the primary answered missing.
	if rows["s1"][4] != 6 || rows["s1"][3] != 0 {
		t.Fatalf("pushed from s1: failed %d missing %d, want 0 and 6", rows["s1"][3], rows["s1"][4])
	}

	// The cost: this block buys 500 GB for 15.50.
	svc := statsvc.New(statsvc.Options{Store: v.st, Servers: func() []statsvc.ServerInfo {
		return []statsvc.ServerInfo{
			{ID: "s1", Name: "Alpha"},
			{ID: "s2", Name: "Charlie block", Fallback: true, QuotaBytes: 500_000_000,
				Cost: &statsvc.Cost{Amount: 15.5, Currency: "USD", Per: "block"}},
		}
	}})
	costs, err := svc.JobCosts(context.Background(), []string{j.ID})
	if err != nil {
		t.Fatal(err)
	}
	c := costs[j.ID]
	want := float64(rows["s2"][0]) * 15.5 / 500_000_000
	if c.Cost == nil || *c.Cost < want*0.999 || *c.Cost > want*1.001 || c.Currency != "USD" {
		t.Fatalf("cost %+v, want %.6f USD for %d block bytes", c, want, rows["s2"][0])
	}
}

// TestPushedLookupsRecorded: when a fallback server delivers an article, the
// servers that failed it (errors) or answered it missing are credited with
// the push, separately, so block-use advice can tell a timeout from a gap.
// Fails if: a failure is counted as missing or the reverse, a push is counted
// for an article no fallback delivered, or the counts are lost on restart.
func TestPushedLookupsRecorded(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(53)
	ids := sortedIDs(rel)
	missing, failed := map[string]bool{}, map[string]bool{}
	for _, id := range ids[:4] {
		missing[id] = true
	}
	for _, id := range ids[4:9] {
		failed[id] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
	block := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(
		dl.Server{ID: "s1", Name: "Alpha", Slots: 2, Fetcher: failing{newConnFetcher(t, primary.Addr(), 2), failed}},
		dl.Server{ID: "s2", Name: "Block", Slots: 2, Fallback: true, Fetcher: newConnFetcher(t, block.Addr(), 2)},
	)
	j := v.submit("Pushed", rel)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	rows := jobServerRows(t, v, j.ID)
	if rows["s1"][3] != 5 || rows["s1"][4] != 4 {
		t.Fatalf("pushed from s1: failed %d missing %d, want 5 and 4", rows["s1"][3], rows["s1"][4])
	}
	if r := rows["s2"]; r[3] != 0 || r[4] != 0 || r[1] != 9 {
		t.Fatalf("block row %+v: it delivered 9 and was never pushed from", r)
	}
}

// dated returns the release's NZB with every file dated at (0: no date).
func dated(rel nntptest.Release, at int64) nntptest.Release {
	to := []byte(` date="` + strconv.FormatInt(at, 10) + `"`)
	if at == 0 {
		to = nil
	}
	rel.NZB = bytes.ReplaceAll(rel.NZB, []byte(` date="1700000000"`), to)
	return rel
}

// TestRetentionSkipsOldArticles: a server with retention is asked after the
// servers that reach an article posted before it, so old articles go to the
// next server; one the NZB gives no date for, or that is within retention, is
// still asked; when every server is out of retention they are asked in their
// normal order (retention orders, it never forbids); and the check does not
// allocate.
// Fails if: the short-retention server is asked for old articles while another
// reaches them, an article within retention or without a date is deprioritised,
// an article older than every server's retention is treated as missing or
// goes to a later server, or the check allocates per article.
func TestRetentionSkipsOldArticles(t *testing.T) {
	old := time.Now().AddDate(0, 0, -400).Unix()
	cases := []struct {
		name      string
		date      int64 // 0 removes the attribute
		retention int
		wantAsked bool
	}{
		{"older than retention is skipped", old, 100, false},
		{"within retention is asked", old, 1000, true},
		{"no retention is asked", old, 0, true},
		{"no date is asked", 0, 100, true},
		{"today is asked", time.Now().Unix(), 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := newEnv(t)
			rel := dated(smallRelease(54), tc.date)
			short := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
			long := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
			v.servers.set(
				dl.Server{ID: "s1", Name: "Short", Slots: 2, RetentionDays: tc.retention, Fetcher: newConnFetcher(t, short.Addr(), 2)},
				dl.Server{ID: "s2", Name: "Long", Slots: 2, Fallback: true, Fetcher: newConnFetcher(t, long.Addr(), 2)},
			)
			j := v.submit("Retention", rel)
			v.start(v.engine(nil))
			if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
				t.Fatalf("state %s: %s", d.State, d.Explanation)
			}
			asked := 0
			for _, n := range short.Stats().BodyRequests {
				asked += n
			}
			if tc.wantAsked && asked == 0 {
				t.Fatal("the server was never asked, but the articles are within its retention (or undated)")
			}
			if !tc.wantAsked && asked != 0 {
				t.Fatalf("the server was asked for %d articles older than its retention", asked)
			}
			if !tc.wantAsked {
				if n := len(long.Stats().BodyRequests); n != 7+3+11 {
					t.Fatalf("the next server was asked for %d articles, want all %d", n, 7+3+11)
				}
			}
			checkOutput(t, outputPath(t, v, j.ID), rel)
		})
	}

	t.Run("all servers out of retention are asked in their normal order", func(t *testing.T) {
		v := newEnv(t)
		rel := dated(smallRelease(55), old)
		first := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		second := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "s1", Name: "First", Slots: 2, RetentionDays: 100, Fetcher: newConnFetcher(t, first.Addr(), 2)},
			dl.Server{ID: "s2", Name: "Second", Slots: 2, Fallback: true, RetentionDays: 50, Fetcher: newConnFetcher(t, second.Addr(), 2)},
		)
		j := v.submit("Too old", rel)
		v.start(v.engine(nil))
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s; retention orders servers, it must not make articles missing", d.State, d.Explanation)
		}
		if n := len(first.Stats().BodyRequests); n != 7+3+11 {
			t.Fatalf("the first server was asked for %d articles, want all %d", n, 7+3+11)
		}
		if n := len(second.Stats().BodyRequests); n != 0 {
			t.Fatalf("the fallback was asked for %d articles the first server had", n)
		}
		checkOutput(t, outputPath(t, v, j.ID), rel)
	})

	t.Run("no allocation", func(t *testing.T) {
		s := &segState{file: &fileState{date: old}}
		srv := &dl.Server{RetentionDays: 100}
		var skipped bool
		if n := testing.AllocsPerRun(1000, func() { skipped = s.beyondRetention(srv) }); n != 0 {
			t.Fatalf("beyondRetention allocates %v times per call", n)
		}
		if !skipped {
			t.Fatal("a 400 day old file is within 100 days retention")
		}
	})
}

// BenchmarkBeyondRetention is the per-article cost of the retention check on
// the routing path.
func BenchmarkBeyondRetention(b *testing.B) {
	s := &segState{file: &fileState{date: time.Now().AddDate(0, 0, -400).Unix()}}
	srv := &dl.Server{RetentionDays: 3000}
	b.ReportAllocs()
	for range b.N {
		_ = s.beyondRetention(srv)
	}
}

// TestCheckpointsAndTailCommitLazily: the checkpoints a run writes commit
// without a log sync, the final one too (their files are already fsynced and
// the bitmap is only a hint), and so do the move into finalizing and the
// removal of the checkpoint rows. The server totals travel in the same
// transaction as the bitmaps. After the job is queued, only two commits sync
// the log: the one that records the destination before the output is renamed
// into place (it makes the lazy ones before it durable) and the completion.
// Fails if: a checkpoint, the final one included, or a tail transition uses a
// full-sync commit (each then waits for the pool's log commit, which on a busy
// ZFS pool queues behind the data fsyncs), or if the destination record or the
// completion is lazy and a power loss could drop it with the job already
// published.
func TestCheckpointsAndTailCommitLazily(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(52)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 10 * time.Millisecond})
	v.servers.set(dl.Server{ID: "s1", Name: "Alpha", Slots: 2, Fetcher: newConnFetcher(t, srv.Addr(), 2)})
	j := v.submit("Lazy", rel)
	e := v.engine(func(o *Options) { o.CheckpointInterval = 40 * time.Millisecond })
	total0, lazy0 := v.st.Commits()
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	total, lazy := v.st.Commits()
	total, lazy = total-total0, lazy-lazy0
	if n := e.ckptWrites.Load(); lazy < n {
		t.Fatalf("%d lazy commits for %d checkpoints: every checkpoint, the final one too, must skip the log sync", lazy, n)
	}
	// Downloading, the destination record and the completion; Queued came
	// from submit, before the count.
	if synced := total - lazy; synced != 3 {
		t.Fatalf("%d commits sync the log from the start to the completion (%d of %d lazy), want 3: downloading, the destination record, completed", synced, lazy, total)
	}
	if got := jobServerRows(t, v, j.ID)["s1"][1]; got <= 0 {
		t.Fatalf("saved %d articles", got)
	}
}
