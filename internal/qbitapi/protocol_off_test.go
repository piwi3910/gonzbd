package qbitapi

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestCompatAddRefusedForDisabledProtocol: GONZBD-308. With BitTorrent switched off, torrents/add
// answers its usual failure ("Fails.", HTTP 200), records no job and logs the reason code and the
// protocol; with it on again the same add answers "Ok.".
// Fails if: a job is recorded, the answer is not "Fails.", or the log lacks the reason.
func TestCompatAddRefusedForDisabledProtocol(t *testing.T) {
	var logs bytes.Buffer
	h := newHarness(t, func(o *Options) {
		o.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
	ctx := context.Background()
	h.jobs.SetGate(h.set.ProtocolGate)
	if err := h.set.SetProtocolEnabled(ctx, job.KindTorrent, false); err != nil {
		t.Fatal(err)
	}
	c := h.client()
	c.login()
	magnet := "magnet:?xt=urn:btih:" + strings.Repeat("d", 40)
	if r := c.post("/api/v2/torrents/add", "urls", magnet, "category", "tv"); r.Status != 200 || r.Body != "Fails." {
		t.Fatalf("add with bittorrent off = %d %q, want 200 Fails.", r.Status, r.Body)
	}
	if n, _ := h.jobs.Count(ctx, job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs recorded, want none", n)
	}
	if out := logs.String(); !strings.Contains(out, "protocol_disabled") || !strings.Contains(out, "protocol=torrent") {
		t.Errorf("the log does not say why:\n%s", out)
	}
	if err := h.set.SetProtocolEnabled(ctx, job.KindTorrent, true); err != nil {
		t.Fatal(err)
	}
	if r := c.post("/api/v2/torrents/add", "urls", magnet, "category", "tv"); r.Body != "Ok." {
		t.Fatalf("add with bittorrent on again = %q", r.Body)
	}
}
