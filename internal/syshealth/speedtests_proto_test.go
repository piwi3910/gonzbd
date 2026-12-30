package syshealth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/servers"
)

func finished(t *testing.T, ts *Tests, req Request) Result {
	t.Helper()
	if _, err := ts.Start(req); err != nil {
		t.Fatalf("start %+v: %v", req, err)
	}
	wait(t, ts)
	snap := ts.Snapshot()
	switch req.Protocol {
	case ProtocolHTTP:
		return *snap.HTTP
	case ProtocolRemote:
		return snap.Remotes[0]
	}
	return snap.Servers[0]
}

// TestSpeedTestPerProtocol: usenet, http and remote each take a target and answer bytes, seconds and speed.
func TestSpeedTestPerProtocol(t *testing.T) {
	body := []byte(strings.Repeat("abcdefghij0123456789\r\n", 5000))
	s := newsServer(t, nntptest.Options{ArticleFunc: func(string) ([]byte, bool) { return body, true }})
	var gotURL, gotSource string
	ts := NewTests(TestDeps{
		Server:   func(context.Context, string) (servers.Server, error) { return s, nil },
		Articles: func(context.Context) ([]string, string, error) { return articleIDs(10), "job", nil },
		HTTPProbe: func(_ context.Context, raw string, _ int64, _ time.Duration) (ProbeFigure, error) {
			gotURL = raw
			return ProbeFigure{Target: "https://files.example/big.bin", Bytes: 4 << 20, Seconds: 2, FirstByteMs: 30}, nil
		},
		RemoteProbe: func(_ context.Context, id string, _ int64, _ time.Duration) (ProbeFigure, error) {
			gotSource = id
			return ProbeFigure{Target: "Seedbox", Bytes: 8 << 20, Seconds: 4}, nil
		},
	})

	u := finished(t, ts, Request{Protocol: "usenet", Target: "s1", Articles: 5})
	if u.State != StateDone || u.Protocol != ProtocolUsenet || u.Bytes <= 0 || u.Seconds <= 0 || u.BytesPerSec <= 0 {
		t.Fatalf("usenet: %+v", u)
	}
	h := finished(t, ts, Request{Protocol: "http", Target: "https://files.example/big.bin"})
	if h.State != StateDone || h.Protocol != ProtocolHTTP || h.Bytes != 4<<20 || h.Seconds != 2 || h.BytesPerSec != float64(2<<20) ||
		h.Probe == nil || h.Probe.Target != "https://files.example/big.bin" || gotURL != "https://files.example/big.bin" {
		t.Fatalf("http: %+v", h)
	}
	r := finished(t, ts, Request{Protocol: "remote", Target: "rs_1"})
	if r.State != StateDone || r.Protocol != ProtocolRemote || r.Bytes != 8<<20 || r.BytesPerSec != float64(2<<20) || gotSource != "rs_1" {
		t.Fatalf("remote: %+v", r)
	}
	// The older request by kind still works and keeps its text.
	if _, err := ts.Start(Request{Kind: KindServer, ServerID: "s1", Articles: 2}); err != nil {
		t.Fatal(err)
	}
	wait(t, ts)
}

// TestSpeedTestUnsupportedProtocol: debrid, torrent and a name nobody knows are refused with the code.
func TestSpeedTestUnsupportedProtocol(t *testing.T) {
	ts := NewTests(TestDeps{})
	for _, p := range []string{"debrid", "torrent", "bittorrent", "ftp"} {
		_, err := ts.Start(Request{Protocol: p, Target: "x"})
		var m *Msg
		if !errors.As(err, &m) || m.Code != CodeNotSupported || m.Params["protocol"] != p {
			t.Fatalf("%s: got %v", p, err)
		}
	}
	if s := ts.Snapshot(); s.Current != nil {
		t.Fatalf("a refused request started a run: %+v", s.Current)
	}
}

// TestSpeedTestRespectsLimiter: a test never waits for a slot a job holds, takes only what is free and
// gives it back.
func TestSpeedTestRespectsLimiter(t *testing.T) {
	body := []byte(strings.Repeat("abcdefghij0123456789\r\n", 500))
	s := newsServer(t, nntptest.Options{ArticleFunc: func(string) ([]byte, bool) { return body, true }})
	free, taken, given := 0, 0, 0
	deps := TestDeps{
		Server:   func(context.Context, string) (servers.Server, error) { return s, nil },
		Articles: func(context.Context) ([]string, string, error) { return articleIDs(10), "job", nil },
		Slots: func(_ servers.Server, want int) (int, func()) {
			n := min(want, free)
			taken += n
			return n, func() { given += n }
		},
		HTTPProbe: func(context.Context, string, int64, time.Duration) (ProbeFigure, error) {
			return ProbeFigure{}, ErrSlotsBusy
		},
		RemoteProbe: func(context.Context, string, int64, time.Duration) (ProbeFigure, error) {
			return ProbeFigure{}, ErrSlotsBusy
		},
	}
	ts := NewTests(deps)

	free = 0 // jobs hold every connection
	r := finished(t, ts, Request{Protocol: "usenet", Target: "s1"})
	if r.State != StateFailed || r.ErrorCode != CodeSlotsBusy || r.Server == nil || r.Server.Articles != 0 {
		t.Fatalf("no free slot: %+v", r)
	}
	free = 2 // two are free of the three the server allows
	r = finished(t, ts, Request{Protocol: "usenet", Target: "s1"})
	if r.State != StateDone || r.Server.Connections != 2 || taken != 2 || given != 2 {
		t.Fatalf("two free slots: %+v taken=%d given=%d", r, taken, given)
	}
	h := finished(t, ts, Request{Protocol: "http", Target: "https://files.example/x"})
	if h.State != StateFailed || h.ErrorCode != CodeSlotsBusy || h.ErrorParams["protocol"] != "http" {
		t.Fatalf("http: %+v", h)
	}
	rm := finished(t, ts, Request{Protocol: "remote", Target: "rs_1"})
	if rm.State != StateFailed || rm.ErrorCode != CodeSlotsBusy {
		t.Fatalf("remote: %+v", rm)
	}
}

// TestSpeedTestCodesOnly: a test asked for by protocol answers with codes and parameters and no text, in
// every refusal and every failure.
func TestSpeedTestCodesOnly(t *testing.T) {
	ts := NewTests(TestDeps{
		Server: func(context.Context, string) (servers.Server, error) { return servers.Server{}, servers.ErrNotFound },
		HTTPProbe: func(context.Context, string, int64, time.Duration) (ProbeFigure, error) {
			return ProbeFigure{}, errors.New("Get \"https://u:secret@host/f?token=abc\": dial tcp: lookup host: no such host")
		},
		RemoteProbe: func(context.Context, string, int64, time.Duration) (ProbeFigure, error) {
			return ProbeFigure{}, &StatusError{Status: 503}
		},
	})
	for _, req := range []Request{{Protocol: "debrid"}, {Protocol: "http"}, {Protocol: "http", Target: "ftp://x/y"}, {Protocol: "usenet"}} {
		_, err := ts.Start(req)
		var m *Msg
		if !errors.As(err, &m) || !strings.HasPrefix(m.Code, "speedtest_") {
			t.Fatalf("%+v: got %v", req, err)
		}
	}
	cases := []struct {
		req  Request
		code string
	}{
		{Request{Protocol: "usenet", Target: "gone"}, CodeNoSuchTarget},
		{Request{Protocol: "http", Target: "https://u:secret@host/f?token=abc"}, CodeFetchFailed}, //nolint:gosec // a fake address to prove the secret is not echoed
		{Request{Protocol: "remote", Target: "rs_1"}, CodeHTTPStatus},
	}
	for _, c := range cases {
		r := finished(t, ts, c.req)
		if r.State != StateFailed || r.ErrorCode != c.code || r.Error != "" || r.Note != "" {
			t.Fatalf("%+v: %+v", c.req, r)
		}
		raw, _ := json.Marshal(r)
		for _, secret := range []string{"secret", "token=abc", "no such host", "lookup"} {
			if strings.Contains(string(raw), secret) {
				t.Fatalf("%+v: the result carries %q: %s", c.req, secret, raw)
			}
		}
	}
	if r := finished(t, ts, Request{Protocol: "http", Target: "https://x/f"}); r.ErrorParams["reason"] != "dns_failed" {
		t.Fatalf("reason: %+v", r.ErrorParams)
	}
	// The older request by kind keeps its English text next to the code.
	if _, err := ts.Start(Request{Kind: KindServer, ServerID: "gone"}); err != nil {
		t.Fatal(err)
	}
	wait(t, ts)
	if old := ts.Snapshot().Servers[0]; old.Error == "" || old.ErrorCode != CodeNoSuchTarget {
		t.Fatalf("older request: %+v", old)
	}
}
