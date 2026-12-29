package sabapi

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestCompatAddRefusedForDisabledProtocol: GONZBD-308. With Usenet switched off, the SABnzbd-compatible
// add answers its usual failure (status false and an error text, no nzo_id), records no job and logs
// the reason code and the protocol; with it on again the same add works.
// Fails if: a job is recorded, the answer is not the usual failure, or the log lacks the reason.
func TestCompatAddRefusedForDisabledProtocol(t *testing.T) {
	var logs bytes.Buffer
	h := newHarness(t, func(o *Options) {
		o.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
	ctx := context.Background()
	h.jobs.SetGate(h.set.ProtocolGate)
	if err := h.set.SetProtocolEnabled(ctx, "nzb", false); err != nil {
		t.Fatal(err)
	}

	got := decode[addResp](t, h.upload("name", "Show.S01E01.nzb", testNZB, vals("mode", "addfile", "cat", "tv")))
	if got.Status || len(got.IDs) != 0 || got.Error == "" {
		t.Fatalf("addfile with usenet off = %+v, want status false, an error and no nzo_id", got)
	}
	h.fetched["http://indexer.test/get/1"] = []byte(testNZB)
	got = decode[addResp](t, h.call(vals("mode", "addurl", "name", "http://indexer.test/get/1", "cat", "tv")))
	if got.Status || len(got.IDs) != 0 {
		t.Fatalf("addurl with usenet off = %+v, want the usual failure", got)
	}
	if n, _ := h.jobs.Count(ctx, job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs recorded, want none", n)
	}
	if out := logs.String(); !strings.Contains(out, "protocol_disabled") || !strings.Contains(out, "protocol=nzb") {
		t.Errorf("the log does not say why:\n%s", out)
	}

	if err := h.set.SetProtocolEnabled(ctx, "nzb", true); err != nil {
		t.Fatal(err)
	}
	got = decode[addResp](t, h.upload("name", "Show.S01E01.nzb", testNZB, vals("mode", "addfile", "cat", "tv")))
	if !got.Status || len(got.IDs) != 1 {
		t.Fatalf("addfile with usenet on again = %+v", got)
	}
}
