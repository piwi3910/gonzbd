package stats

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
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
