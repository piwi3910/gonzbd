package stats

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

func kindJob(id string, kind job.Kind, state job.State, at time.Time) job.Job {
	j := finished(id, state, "tv", 1000, time.Minute, at, "")
	j.Kind = kind
	return j
}

// TestStatsSplitByProtocol fails if the long-term statistics cannot tell the protocols apart: bytes
// of the Usenet servers must land under nzb, bytes another downloader reports under its own
// protocol, the outcome of a job under the protocol of its kind (a job from before kinds is nzb),
// and the volume by protocol must list them with the zero-filled buckets.
func TestStatsSplitByProtocol(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	var other int64
	e.svc.o.Protocols = func() map[job.Kind]int64 { return map[job.Kind]int64{job.KindTorrent: other} }
	at := e.now
	e.svc.Observe(kindJob("a", job.KindNZB, job.Completed, at))
	e.svc.Observe(kindJob("b", "", job.Completed, at)) // a job that carries no kind is a Usenet job
	e.svc.Observe(kindJob("c", job.KindTorrent, job.Completed, at))
	e.svc.Observe(kindJob("d", job.KindTorrent, job.Failed, at))
	e.svc.Observe(kindJob("e", job.KindHTTP, job.Cancelled, at))

	e.srv = []ServerInfo{{ID: "p", Name: "Alpha", Bytes: 1000}, {ID: "q", Name: "Beta", Bytes: 500}}
	e.svc.Sample() // baseline
	e.srv = []ServerInfo{{ID: "p", Name: "Alpha", Bytes: 3000}, {ID: "q", Name: "Beta", Bytes: 700}}
	other = 40
	e.svc.Sample()
	other = 100
	e.svc.Sample()
	e.flush()

	vol, err := e.svc.Volume(ctx, Range{From: "2026-12-11", To: "2026-12-12"}, BucketDay, ByProtocol)
	if err != nil {
		t.Fatal(err)
	}
	if vol.By != ByProtocol || len(vol.Series) != 2 {
		t.Fatalf("volume by protocol = %+v", vol)
	}
	byKey := map[string]Series{}
	for _, s := range vol.Series {
		byKey[s.Key] = s
	}
	if nzb := byKey["nzb"]; nzb.Total != 2200 || nzb.Values[0] != 0 || nzb.Values[1] != 2200 {
		t.Errorf("nzb = %+v, want 2200 bytes on the last day (the servers' growth: 2000 + 200)", nzb)
	}
	if tor := byKey["torrent"]; tor.Total != 100 {
		t.Errorf("torrent = %+v, want 100 bytes (the growth of the counter the downloader reports)", tor)
	}
	if vol.Totals[1] != 2300 {
		t.Errorf("totals = %v", vol.Totals)
	}
	// The per-server and per-category views are the ones they were: the other protocols are not in them.
	if bs, _ := e.svc.Volume(ctx, Range{From: "2026-12-12", To: "2026-12-12"}, BucketDay, ByServer); bs.Totals[0] != 2200 {
		t.Errorf("by server totals = %v, want the Usenet bytes only", bs.Totals)
	}

	jobs, err := e.svc.Protocols(ctx, Range{From: "2026-12-12", To: "2026-12-12"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ProtocolRow{}
	for _, r := range jobs.Protocols {
		got[r.Protocol] = r
	}
	if r := got["nzb"]; r.Succeeded != 2 || r.Failed != 0 || r.Bytes != 2200 {
		t.Errorf("nzb row = %+v", r)
	}
	if r := got["torrent"]; r.Succeeded != 1 || r.Failed != 1 || r.Bytes != 100 {
		t.Errorf("torrent row = %+v", r)
	}
	if r := got["http"]; r.Failed != 1 || r.Succeeded != 0 {
		t.Errorf("http row = %+v (a cancelled job counts as unsuccessful)", r)
	}

	if err := e.svc.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.count("stats_day_protocol"); n != 0 {
		t.Errorf("a reset left %d protocol rows", n)
	}
}

func ratio(v float64) *float64 { return &v }

func protocolRow(t *testing.T, e *env, from, to, kind string) ProtocolRow {
	t.Helper()
	res, err := e.svc.Protocols(context.Background(), Range{From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Protocols {
		if r.Protocol == kind {
			return r
		}
	}
	t.Fatalf("no row for %s in %+v", kind, res)
	return ProtocolRow{}
}

// TestStatsProtocolsUploadAndRatio fails if /stats/protocols does not carry the bytes the torrent
// client uploaded (the growth of its counter) and the mean ratio of the seeds that ended in the
// range, if another kind gets any, or if the summary does not total the upload over the range only.
func TestStatsProtocolsUploadAndRatio(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	var up int64
	e.svc.o.Uploads = func() map[job.Kind]int64 { return map[job.Kind]int64{job.KindTorrent: up} }
	e.svc.Sample() // baseline
	up = 400
	e.svc.Sample()
	e.now = e.now.AddDate(0, 0, 1)
	up = 1000
	e.svc.Sample()
	e.svc.ObserveSeedEnd(job.SeedEnd{JobID: "a", Uploaded: 1000, Ratio: ratio(2), At: e.now})
	e.svc.ObserveSeedEnd(job.SeedEnd{JobID: "b", Uploaded: 500, Ratio: ratio(1), At: e.now})
	e.flush()

	r := protocolRow(t, e, "2026-12-12", "2026-12-13", "torrent")
	if r.UploadedBytes != 1000 || r.AvgRatio == nil || *r.AvgRatio != 1.5 {
		t.Errorf("torrent row = %+v, want 1000 bytes uploaded and mean ratio 1.5", r)
	}
	if n := protocolRow(t, e, "2026-12-12", "2026-12-13", "nzb"); n.UploadedBytes != 0 || n.AvgRatio != nil {
		t.Errorf("nzb row = %+v, want no upload and no ratio", n)
	}
	if first := protocolRow(t, e, "2026-12-12", "2026-12-12", "torrent"); first.UploadedBytes != 400 || first.AvgRatio != nil {
		t.Errorf("first day = %+v, want 400 bytes and no ratio (no seed ended)", first)
	}
	sum, err := e.svc.Summary(ctx, Range{From: "2026-12-13", To: "2026-12-13"})
	if err != nil || sum.UploadedBytes != 600 {
		t.Errorf("summary of the last day = %+v, %v; want 600 bytes uploaded", sum, err)
	}
	sum, _ = e.svc.Summary(ctx, Range{From: "2026-12-12", To: "2026-12-13"})
	if sum.UploadedBytes != 1000 {
		t.Errorf("summary of both days uploaded %d, want 1000", sum.UploadedBytes)
	}
}

// TestAverageRatioSkipsMissing fails if a seed without a ratio, or a day that holds only rows from
// before the ratio was recorded, counts as a ratio of 0 in the average.
func TestAverageRatioSkipsMissing(t *testing.T) {
	e := newEnv(t)
	// A day from before the ratio was kept: jobs and bytes, no ratio.
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO stats_day_protocol (day, protocol, bytes, jobs_ok) VALUES ('2026-12-10', 'torrent', 500, 3)`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	e.svc.ObserveSeedEnd(job.SeedEnd{JobID: "a", Uploaded: 3000, Ratio: ratio(3), At: e.now})
	e.svc.ObserveSeedEnd(job.SeedEnd{JobID: "b", Uploaded: 10, At: e.now}) // size unknown: no ratio
	e.flush()
	r := protocolRow(t, e, "2026-12-01", "2026-12-31", "torrent")
	if r.AvgRatio == nil || *r.AvgRatio != 3 {
		t.Errorf("average ratio = %+v, want 3 (the rows without a ratio are skipped)", r)
	}
	if old := protocolRow(t, e, "2026-12-10", "2026-12-10", "torrent"); old.AvgRatio != nil {
		t.Errorf("a day without ratios has average %v, want null", *old.AvgRatio)
	}
}

// TestUploadStatsSurviveRestartAndReset fails if the upload counts are lost when the service is
// built again over the same database (a restart), if the new counter then re-counts what the
// client had already uploaded, or if Reset leaves any of them.
func TestUploadStatsSurviveRestartAndReset(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	up := int64(0)
	uploads := func() map[job.Kind]int64 { return map[job.Kind]int64{job.KindTorrent: up} }
	e.svc.o.Uploads = uploads
	e.svc.Sample()
	up = 800
	e.svc.Sample()
	e.svc.ObserveSeedEnd(job.SeedEnd{JobID: "a", Uploaded: 800, Ratio: ratio(2), At: e.now})
	e.flush()

	restarted := New(Options{Store: e.st, Now: func() time.Time { return e.now }, Uploads: uploads})
	e.svc = restarted
	r := protocolRow(t, e, "2026-12-12", "2026-12-12", "torrent")
	if r.UploadedBytes != 800 || r.AvgRatio == nil || *r.AvgRatio != 2 {
		t.Fatalf("after a restart: %+v, want 800 bytes and ratio 2", r)
	}
	restarted.Sample() // the baseline of the new process: nothing is counted twice
	restarted.Sample()
	e.flush()
	if r := protocolRow(t, e, "2026-12-12", "2026-12-12", "torrent"); r.UploadedBytes != 800 {
		t.Errorf("after the first samples of the new process: %d bytes, want 800", r.UploadedBytes)
	}

	if err := restarted.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	up = 900
	restarted.Sample() // takes the new baseline
	e.flush()
	if e.count("stats_day_protocol") != 0 {
		t.Errorf("after a reset the protocol rollup still has %d rows", e.count("stats_day_protocol"))
	}
	if sum, _ := restarted.Summary(ctx, Range{From: "2026-12-12", To: "2026-12-12"}); sum.UploadedBytes != 0 {
		t.Errorf("summary after a reset: %d bytes", sum.UploadedBytes)
	}
}

// TestStatsSeedTimeAndGoalMet fails if /stats/protocols does not count the seeds that ended on the
// ratio or the time limit (and no other reason) as goals met, if the mean seed seconds is not taken
// over all seeds that ended in the range, if a day outside the range counts, if another protocol gets
// any, or if the counts are lost in a restart or kept by a reset.
func TestStatsSeedTimeAndGoalMet(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	end := func(reason string, secs int64, at time.Time) {
		e.svc.ObserveSeedEnd(job.SeedEnd{JobID: reason, Uploaded: 10, Reason: reason, Seconds: secs, At: at})
	}
	end(job.SeedReasonRatio, 1000, e.now)
	end(job.SeedReasonTime, 3000, e.now)
	end(job.SeedReasonUser, 500, e.now)
	end(job.SeedReasonRemoved, 1500, e.now)
	end(job.SeedReasonRatio, 9000, e.now.AddDate(0, 0, 5)) // outside the range below
	e.flush()

	r := protocolRow(t, e, "2026-12-12", "2026-12-12", "torrent")
	if r.GoalMetCount != 2 || r.AvgSeedSeconds == nil || *r.AvgSeedSeconds != 1500 {
		t.Errorf("torrent row = %+v, want 2 goals met and a mean of 1500 s", r)
	}
	if n := protocolRow(t, e, "2026-12-12", "2026-12-12", "nzb"); n.GoalMetCount != 0 || n.AvgSeedSeconds != nil {
		t.Errorf("nzb row = %+v, want none", n)
	}
	e.svc = New(Options{Store: e.st, Now: func() time.Time { return e.now }}) // a restart
	if r := protocolRow(t, e, "2026-12-12", "2026-12-17", "torrent"); r.GoalMetCount != 3 || r.AvgSeedSeconds == nil || *r.AvgSeedSeconds != 3000 {
		t.Errorf("after a restart, over both days: %+v, want 3 goals met and a mean of 3000 s", r)
	}
	if err := e.svc.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.count("stats_day_protocol"); n != 0 {
		t.Errorf("after a reset the protocol rollup has %d rows", n)
	}
}
