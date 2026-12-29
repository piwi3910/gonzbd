package metrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// protoSummary is seriesSummary with the traffic split by protocol: Usenet moves net bytes per second,
// a second protocol moves half of that.
func protoSummary(at time.Time, net float64, other bool) *Summary {
	s := seriesSummary(at, net)
	s.Protocols = []ProtocolSummary{{Protocol: "nzb", NetworkBytesPerSec: net, DecodedBytesPerSec: net * 0.9}}
	if other {
		s.Protocols = append(s.Protocols, ProtocolSummary{Protocol: "torrent", NetworkBytesPerSec: net / 2, DecodedBytesPerSec: net / 2})
	}
	return s
}

// TestSeriesSplitByProtocol fails if the series keeps no per-protocol history (the speed graph then
// cannot be split by protocol), mixes the protocols, loses the byte counters of one, or forgets them
// over a restart.
func TestSeriesSplitByProtocol(t *testing.T) {
	ctx := context.Background()
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "p.db"))
	p := &SeriesStore{St: st}
	t0 := time.Unix(1_700_000_000, 0)
	s := NewSeries()
	for i := 0; i < 600; i += 2 {
		s.Observe(protoSummary(t0.Add(time.Duration(i)*time.Second), 1000, i >= 300))
	}
	check := func(s *Series, label string) {
		t.Helper()
		res, err := s.QueryProtocols(10*time.Minute, 5*time.Minute)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if len(res.Protocols) != 2 || res.Protocols[0].Protocol != "nzb" || res.Protocols[1].Protocol != "torrent" {
			t.Fatalf("%s: protocols = %+v, want nzb then torrent", label, res.Protocols)
		}
		nzb, other := res.Protocols[0], res.Protocols[1]
		if nzb.DecodedBytesPerSec[1] != 900 || nzb.NetworkBytesPerSec[0] != 1000 {
			t.Errorf("%s: nzb rates = %v / %v, want 900 / 1000", label, nzb.DecodedBytesPerSec, nzb.NetworkBytesPerSec)
		}
		if other.DecodedBytesPerSec[1] != 500 {
			t.Errorf("%s: torrent rate = %v, want 500 in the second half", label, other.DecodedBytesPerSec)
		}
		if other.DecodedTotal != 500*300 || nzb.DecodedTotal != 900*600 {
			t.Errorf("%s: totals nzb %v torrent %v, want %v and %v", label, nzb.DecodedTotal, other.DecodedTotal, 900*600, 500*300)
		}
	}
	check(s, "live")
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	s2 := NewSeries()
	if err := p.Load(ctx, s2, t0.Add(600*time.Second)); err != nil {
		t.Fatal(err)
	}
	check(s2, "after a restart")

	// The route answers the same split.
	sm := &Sampler{Series: s}
	mux := http.NewServeMux()
	sm.Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/metrics/series/protocols?window=10m&step=5m", nil))
	var body ProtocolsResult
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body.Protocols) != 2 {
		t.Fatalf("route: %d %s", rec.Code, rec.Body)
	}
}

// TestSummaryCountsEveryProtocol fails if the headline speed and totals count only the Usenet servers: a
// torrent-only run then shows 0 in the speed, the series, the peak and the downloaded total, while the
// protocol split shows the torrent moving.
func TestSummaryCountsEveryProtocol(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	fams := func(torrent, http float64) []Family {
		return []Family{
			Counter(NameDecodedBytes, "", 0), Counter(NameNetworkBytes, "", 0),
			{Name: NameProtocolBytes, Kind: KindCounter, Samples: []Sample{
				{Labels: Labels("protocol", "torrent"), Value: torrent},
				{Labels: Labels("protocol", "http"), Value: http},
			}},
		}
	}
	s := Summarize(fams(20_000_000, 10_000_000), fams(0, 0), at.Add(10*time.Second), at)
	if s.NetworkBytesPerSec != 3_000_000 || s.DecodedBytesPerSec != 3_000_000 {
		t.Errorf("speed = %v network / %v decoded, want 3 MB/s from the torrent and the http transfer", s.NetworkBytesPerSec, s.DecodedBytesPerSec)
	}
	if s.NetworkBytesTotal != 30_000_000 || s.DecodedBytesTotal != 30_000_000 {
		t.Errorf("totals = %v / %v, want 30 MB", s.NetworkBytesTotal, s.DecodedBytesTotal)
	}
	if len(s.Protocols) != 3 || s.Protocols[0].Protocol != "nzb" || s.Protocols[0].DecodedBytesPerSec != 0 {
		t.Errorf("the split keeps nzb at 0 beside the others: %+v", s.Protocols)
	}

	// The series fed with it draws the same figure and the downloaded total of the window.
	ser := NewSeries()
	ser.Observe(&s)
	res, err := ser.Query(time.Hour, time.Minute, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.DecodedBytesTotal != 30_000_000 {
		t.Errorf("series downloaded = %v, want 30 MB", res.DecodedBytesTotal)
	}
}
