package sabapi

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestCompatQueueUnchangedWithSeedingRows fails if a seeding torrent (GONZBD-309: a row of the native
// queue only when asked for with ?include=seeding) shows up in the SABnzbd-compatible queue or history,
// or changes what they answer for the other jobs.
func TestCompatQueueUnchangedWithSeedingRows(t *testing.T) {
	h := newHarness(t)
	h.disk = func(string) (uint64, uint64, error) { return 3 << 30, 10 << 30, nil } // the real free space moves
	h.mkJob("Queued job", "tv", job.Queued)
	h.mkJob("Finished job", "tv", job.Completed)
	queue := func() (q, hist string) {
		return string(h.call(vals("mode", "queue"))), string(h.call(vals("mode", "history")))
	}
	q0, h0 := queue()

	ctx := context.Background()
	src := job.TorrentSource{Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: "abc"}
	js, err := h.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "Seeding torrent", Bytes: 5000, Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
		if err := h.jobs.Transition(ctx, js[0].ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.jobs.StartSeed(ctx, js[0].ID, t.TempDir(), 5000); err != nil {
		t.Fatal(err)
	}
	if err := h.jobs.SetSeedUploaded(ctx, js[0].ID, 2500); err != nil {
		t.Fatal(err)
	}
	q1, h1 := queue()
	if q0 != q1 {
		t.Errorf("the SABnzbd queue changed with a seeding torrent:\nbefore %s\nafter  %s", q0, q1)
	}
	if h0 != h1 {
		t.Errorf("the SABnzbd history changed with a seeding torrent:\nbefore %s\nafter  %s", h0, h1)
	}
}
