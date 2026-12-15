package sabapi

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// stateWant is where SABnzbd shows a job in each gonzbd state and with which
// status. Every state in job.AllStates must be listed.
var stateWant = map[job.State]struct {
	list   string // "queue", "history" or "" (listed nowhere)
	status string
}{
	job.Submitted:       {"queue", "Queued"},
	job.FetchingNZB:     {"queue", "Grabbing"},
	job.Queued:          {"queue", "Queued"},
	job.Downloading:     {"queue", "Downloading"},
	job.Paused:          {"queue", "Paused"},
	job.WaitingForSpace: {"queue", "Paused"},
	job.Verifying:       {"history", "Verifying"},
	job.Repairing:       {"history", "Repairing"},
	job.Extracting:      {"history", "Extracting"},
	job.Finalizing:      {"history", "Moving"},
	job.Completed:       {"history", "Completed"},
	job.Failed:          {"history", "Failed"},
	job.Cancelled:       {"", "Deleted"},
}

func TestSabAPIQueueHistory(t *testing.T) {
	// Fails if queue/history JSON stops matching Sonarr v4's and Radarr v5's response
	// classes, a gonzbd state loses its status mapping, or storage/fail_message go missing.
	h := newHarness(t)
	ctx := context.Background()

	byState := map[job.State]job.Job{}
	for _, s := range job.AllStates {
		cat := "tv"
		if s == job.Queued {
			cat = "" // the default category
		}
		byState[s] = h.mkJob("job-"+string(s), cat, s)
	}
	out := h.complete + "/job-completed"
	mustMkdir(t, out)
	h.setOutput(byState[job.Completed].ID, out)

	q := decode[queueResp](t, h.call(vals("mode", "queue", "start", "0", "limit", "0")))
	hist := decode[historyResp](t, h.call(vals("mode", "history", "start", "0", "limit", "0")))
	inQ, inH := map[string]queueItem{}, map[string]historyItem{}
	for _, s := range q.Queue.Slots {
		inQ[s.NzoID] = s
	}
	for _, s := range hist.History.Slots {
		inH[s.NzoID] = s
	}

	for _, s := range job.AllStates {
		want, ok := stateWant[s]
		if !ok {
			t.Fatalf("state %s has no mapping in this test: add it, and to QueueStatus/HistoryStatus", s)
		}
		id := nzoID(byState[s].ID)
		qi, hi := inQ[id], inH[id]
		switch want.list {
		case "queue":
			if qi.NzoID == "" || hi.NzoID != "" || qi.Status != want.status || QueueStatus(s) != want.status {
				t.Errorf("%s: queue slot %+v / history %+v, want queue status %s", s, qi, hi, want.status)
			}
		case "history":
			if hi.NzoID == "" || qi.NzoID != "" || hi.Status != want.status || HistoryStatus(s) != want.status {
				t.Errorf("%s: history slot %+v / queue %+v, want history status %s", s, hi, qi, want.status)
			}
		default:
			if qi.NzoID != "" || hi.NzoID != "" {
				t.Errorf("%s is listed but SABnzbd shows removed jobs nowhere", s)
			}
		}
		if !sonarrStatuses[want.status] || !sonarrStatuses[HistoryStatus(s)] || !sonarrStatuses[QueueStatus(s)] {
			t.Errorf("%s maps to a status Sonarr's enum does not have", s)
		}
	}
	if q.Queue.Total != 6 || len(q.Queue.Slots) != 6 {
		t.Fatalf("queue holds %d/%d slots, want 6", len(q.Queue.Slots), q.Queue.Total)
	}

	t.Run("queue slot fields", func(t *testing.T) {
		for i, s := range q.Queue.Slots {
			if s.Index != i || !sonarrPriorities[s.Priority] || s.Filename == "" || s.Cat == "" {
				t.Errorf("slot %d = %+v", i, s)
			}
			_ = decimal(t, s.MB)
			_ = decimal(t, s.MBLeft)
			_ = decimal(t, s.Percentage)
			parseTimeLeft(t, s.Timeleft)
		}
		if s := inQ[nzoID(byState[job.Queued].ID)]; s.Cat != "*" || s.MB != "100.00" || s.Priority != "Normal" {
			t.Errorf("default-category queued slot = %+v", s)
		}
		if s := inQ[nzoID(byState[job.Paused].ID)]; s.Cat != "tv" || s.Timeleft != "0:00:00" {
			t.Errorf("paused slot = %+v", s)
		}
	})

	t.Run("progress", func(t *testing.T) {
		h.prog[byState[job.Downloading].ID] = ProgressInfo{BytesDone: 25 << 20, BytesTotal: 100 << 20, Speed: 1 << 20, ETA: 75 * time.Second}
		defer delete(h.prog, byState[job.Downloading].ID)
		s := decode[queueResp](t, h.call(vals("mode", "queue")))
		for _, sl := range s.Queue.Slots {
			if sl.NzoID != nzoID(byState[job.Downloading].ID) {
				continue
			}
			if sl.MBLeft != "75.00" || sl.Percentage != "25" || parseTimeLeft(t, sl.Timeleft) != 75 {
				t.Fatalf("downloading slot = %+v", sl)
			}
			if s.Queue.Status != "Downloading" || s.Queue.Speed == "" {
				t.Fatalf("queue = %+v", s.Queue)
			}
			return
		}
		t.Fatal("downloading job missing")
	})

	t.Run("global pause", func(t *testing.T) {
		if err := h.set.SetDownloadsPaused(ctx, true); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = h.set.SetDownloadsPaused(ctx, false) }()
		if s := decode[queueResp](t, h.call(vals("mode", "queue"))); !s.Queue.Paused || s.Queue.Status != "Paused" {
			t.Fatalf("queue = %+v", s.Queue)
		}
	})

	t.Run("queue filters and paging", func(t *testing.T) {
		tv := decode[queueResp](t, h.call(vals("mode", "queue", "category", "tv")))
		if len(tv.Queue.Slots) != 5 {
			t.Fatalf("category=tv: %d slots, want 5", len(tv.Queue.Slots))
		}
		def := decode[queueResp](t, h.call(vals("mode", "queue", "category", "*")))
		if len(def.Queue.Slots) != 1 || def.Queue.Slots[0].Cat != "*" {
			t.Fatalf("category=*: %+v", def.Queue.Slots)
		}
		page := decode[queueResp](t, h.call(vals("mode", "queue", "start", "1", "limit", "2")))
		if len(page.Queue.Slots) != 2 || page.Queue.Total != 6 || page.Queue.Slots[0].Index != 1 {
			t.Fatalf("page = %+v", page.Queue)
		}
	})

	t.Run("history fields", func(t *testing.T) {
		done := inH[nzoID(byState[job.Completed].ID)]
		if done.Storage != out || done.Status != "Completed" || done.Bytes != 100<<20 || done.Category != "tv" || done.Name != "job-completed" {
			t.Errorf("completed slot = %+v", done)
		}
		failed := inH[nzoID(byState[job.Failed].ID)]
		if failed.FailMessage != "Download failed: not enough articles [download.failed]" || failed.Storage != "" {
			t.Errorf("failed slot = %+v", failed)
		}
		if running := inH[nzoID(byState[job.Extracting].ID)]; running.Storage != "" || running.FailMessage != "" {
			t.Errorf("post-processing slot = %+v", running)
		}
		if hist.History.NoOfSlots != 6 {
			t.Errorf("noofslots = %d, want 6", hist.History.NoOfSlots)
		}
		failOnly := decode[historyResp](t, h.call(vals("mode", "history", "failed_only", "1")))
		if len(failOnly.History.Slots) != 1 || failOnly.History.Slots[0].Status != "Failed" {
			t.Errorf("failed_only = %+v", failOnly.History.Slots)
		}
		page := decode[historyResp](t, h.call(vals("mode", "history", "start", "1", "limit", "2")))
		if len(page.History.Slots) != 2 || page.History.NoOfSlots != 6 {
			t.Errorf("page = %+v", page.History)
		}
		if tv := decode[historyResp](t, h.call(vals("mode", "history", "category", "tv"))); len(tv.History.Slots) != 6 {
			t.Errorf("category=tv: %d", len(tv.History.Slots))
		}
	})
}
