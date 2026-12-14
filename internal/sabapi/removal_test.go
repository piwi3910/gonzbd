package sabapi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

func ok1(t *testing.T, b []byte) {
	t.Helper()
	if e := decode[struct{ Status bool }](t, b); !e.Status {
		t.Fatalf("expected status true, got %s", b)
	}
}

func TestSabAPIRemoval(t *testing.T) {
	// Fails if queue/history delete stop honouring del_files, touch files of other jobs
	// or outside the completed folders, or pause/resume/priority stop mapping onto gonzbd.
	h := newHarness(t)
	ctx := context.Background()
	state := func(id string) job.State {
		j, err := h.jobs.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return j.State
	}
	gone := func(id string) bool { _, err := h.jobs.Get(ctx, id); return errors.Is(err, job.ErrNotFound) }
	incomplete := func(id string) string {
		d := filepath.Join(h.incomplete, id)
		mustMkdir(t, d)
		return d
	}

	t.Run("queue delete keeps files", func(t *testing.T) {
		j := h.mkJob("q1", "tv", job.Downloading)
		dir := incomplete(j.ID)
		ok1(t, h.call(vals("mode", "queue", "name", "delete", "value", nzoID(j.ID), "del_files", "0")))
		if state(j.ID) != job.Cancelled || !exists(dir) {
			t.Fatalf("state %s, incomplete dir kept: %v", state(j.ID), exists(dir))
		}
		if c := h.ctl.cancels[len(h.ctl.cancels)-1]; c.ID != j.ID || c.DeleteData {
			t.Fatalf("cancel call = %+v", c)
		}
	})

	t.Run("queue delete with del_files", func(t *testing.T) {
		j, other := h.mkJob("q2", "tv", job.Queued), h.mkJob("q2-other", "tv", job.Queued)
		dir, otherDir := incomplete(j.ID), incomplete(other.ID)
		got := decode[addResp](t, h.call(vals("mode", "queue", "name", "delete", "value", nzoID(j.ID), "del_files", "1")))
		if !got.Status || len(got.IDs) != 1 || got.IDs[0] != nzoID(j.ID) {
			t.Fatalf("response %+v", got)
		}
		if state(j.ID) != job.Cancelled || exists(dir) || !exists(otherDir) || state(other.ID) != job.Queued {
			t.Fatal("del_files=1 must delete this job's incomplete files and nothing else")
		}
	})

	t.Run("queue delete ignores non-queue and unknown ids", func(t *testing.T) {
		done := h.mkJob("done", "tv", job.Completed)
		got := decode[addResp](t, h.call(vals("mode", "queue", "name", "delete", "value", nzoID(done.ID)+",SABnzbd_nzo_0000000000000000", "del_files", "1")))
		if !got.Status || len(got.IDs) != 0 || state(done.ID) != job.Completed {
			t.Fatalf("response %+v, state %s", got, state(done.ID))
		}
	})

	t.Run("queue delete all", func(t *testing.T) {
		a, b := h.mkJob("all-a", "tv", job.Queued), h.mkJob("all-b", "tv", job.Paused)
		hist := h.mkJob("all-hist", "tv", job.Failed)
		ok1(t, h.call(vals("mode", "queue", "name", "delete", "value", "all")))
		if state(a.ID) != job.Cancelled || state(b.ID) != job.Cancelled || state(hist.ID) != job.Failed {
			t.Fatal("value=all must cancel the queue and only the queue")
		}
	})

	t.Run("history delete without del_files keeps files", func(t *testing.T) {
		j := h.mkJob("h1", "tv", job.Completed)
		out := filepath.Join(h.complete, "h1")
		mustMkdir(t, out)
		h.setOutput(j.ID, out)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(j.ID), "del_files", "0", "archive", "0")))
		if !gone(j.ID) || !exists(out) {
			t.Fatalf("row gone: %v, output kept: %v", gone(j.ID), exists(out))
		}
	})

	t.Run("history delete with del_files", func(t *testing.T) {
		j, sibling := h.mkJob("h2", "tv", job.Completed), h.mkJob("h2-sibling", "tv", job.Completed)
		out, sibOut := filepath.Join(h.complete, "tv", "h2"), filepath.Join(h.complete, "tv", "h2-sibling")
		mustMkdir(t, out)
		mustMkdir(t, sibOut)
		h.setOutput(j.ID, out)
		h.setOutput(sibling.ID, sibOut)
		inc := incomplete(j.ID)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(j.ID), "del_files", "1")))
		if !gone(j.ID) || exists(out) || exists(inc) {
			t.Fatalf("row gone %v, output exists %v, incomplete exists %v", gone(j.ID), exists(out), exists(inc))
		}
		if !exists(sibOut) || gone(sibling.ID) || !exists(filepath.Join(h.complete, "tv")) {
			t.Fatal("del_files removed something that belongs to another job")
		}
	})

	t.Run("history delete refuses paths outside the completed folders", func(t *testing.T) {
		victim := t.TempDir()
		mustMkdir(t, victim)
		for name, path := range map[string]string{"outside": victim, "root": h.complete, "relative": "relative/dir", "dotdot": h.complete + "/../" + filepath.Base(victim)} {
			j := h.mkJob("evil-"+name, "tv", job.Completed)
			h.setOutput(j.ID, path)
			wantError(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(j.ID), "del_files", "1")), errUnsafeOutput.Error())
			if gone(j.ID) || !exists(victim) || !exists(h.complete) {
				t.Fatalf("%s: unsafe output path %q was acted on", name, path)
			}
		}
	})

	t.Run("history delete never follows a symlinked output", func(t *testing.T) {
		target := t.TempDir()
		mustMkdir(t, target)
		link := filepath.Join(h.complete, "linked")
		if err := os.Symlink(target, link); err != nil {
			t.Skip("symlinks unavailable")
		}
		j := h.mkJob("sym", "tv", job.Completed)
		h.setOutput(j.ID, link)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(j.ID), "del_files", "1")))
		if exists(link) || !exists(filepath.Join(target, "file.mkv")) || !gone(j.ID) {
			t.Fatal("the link must go and its target must stay")
		}
	})

	t.Run("history delete failed and all", func(t *testing.T) {
		f1, f2 := h.mkJob("f1", "tv", job.Failed), h.mkJob("f2", "movies", job.Failed)
		c1 := h.mkJob("c1", "tv", job.Completed)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", "failed", "category", "tv")))
		if !gone(f1.ID) || gone(f2.ID) || gone(c1.ID) {
			t.Fatal("value=failed&category=tv must delete only failed tv jobs")
		}
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", "all")))
		if !gone(f2.ID) || !gone(c1.ID) {
			t.Fatal("value=all must delete finished jobs")
		}
		if q := h.mkJob("still-queued", "tv", job.Queued); state(q.ID) != job.Queued {
			t.Fatal("unexpected state")
		}
	})

	t.Run("history delete stops a job still post-processing", func(t *testing.T) {
		j := h.mkJob("pp", "tv", job.Extracting)
		dir := incomplete(j.ID)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(j.ID), "del_files", "1")))
		if !gone(j.ID) || exists(dir) {
			t.Fatal("job must be cancelled, its files removed and its row deleted")
		}
	})

	t.Run("history delete leaves queued jobs", func(t *testing.T) {
		j := h.mkJob("queued-stays", "tv", job.Queued)
		ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(j.ID), "del_files", "1")))
		if gone(j.ID) || state(j.ID) != job.Queued {
			t.Fatal("history delete removed a queued job")
		}
	})

	t.Run("pause and resume a single job", func(t *testing.T) {
		j := h.mkJob("single", "tv", job.Queued)
		ok1(t, h.call(vals("mode", "queue", "name", "pause", "value", nzoID(j.ID))))
		if state(j.ID) != job.Paused {
			t.Fatalf("state %s", state(j.ID))
		}
		ok1(t, h.call(vals("mode", "queue", "name", "resume", "value", nzoID(j.ID))))
		if state(j.ID) != job.Queued {
			t.Fatalf("state %s", state(j.ID))
		}
		wantError(t, h.call(vals("mode", "queue", "name", "pause", "value", "SABnzbd_nzo_ffffffffffffffff")), "Unknown nzo_id")
	})

	t.Run("pause and resume the whole queue", func(t *testing.T) {
		ok1(t, h.call(vals("mode", "pause")))
		if p, _ := h.set.DownloadsPaused(ctx); !p || !h.ctl.paused {
			t.Fatalf("persisted %v, engine %v", p, h.ctl.paused)
		}
		if q := decode[queueResp](t, h.call(vals("mode", "queue"))); !q.Queue.Paused {
			t.Fatal("queue does not report paused")
		}
		ok1(t, h.call(vals("mode", "resume")))
		if p, _ := h.set.DownloadsPaused(ctx); p || h.ctl.paused {
			t.Fatalf("persisted %v, engine %v", p, h.ctl.paused)
		}
	})

	t.Run("priority", func(t *testing.T) {
		j := h.mkJob("prio", "tv", job.Queued)
		for _, c := range []struct {
			v    string
			want int
			st   job.State
		}{{"2", 2, job.Queued}, {"-1", -1, job.Queued}, {"-100", 0, job.Queued}, {"1", 1, job.Queued}, {"-2", 1, job.Paused}} {
			ok1(t, h.call(vals("mode", "queue", "name", "priority", "value", nzoID(j.ID), "value2", c.v)))
			got, _ := h.jobs.Get(ctx, j.ID)
			if got.Priority != c.want || got.State != c.st {
				t.Fatalf("priority %s: job %+v, want priority %d state %s", c.v, got, c.want, c.st)
			}
			if c.st == job.Paused {
				_ = h.jobs.Resume(ctx, j.ID)
			}
		}
	})

	t.Run("switch moves a job", func(t *testing.T) {
		first, last := h.mkJob("sw1", "tv", job.Queued), h.mkJob("sw2", "tv", job.Queued)
		if r := decode[struct{ Result struct{ Position int } }](t, h.call(vals("mode", "switch", "value", nzoID(last.ID), "value2", "0"))); r.Result.Position != 0 {
			t.Fatalf("switch result %+v", r)
		}
		js, _ := h.jobs.List(ctx, job.ListFilter{States: job.QueueStates})
		if js[0].ID != last.ID {
			t.Fatalf("queue head = %s, want %s (first was %s)", js[0].Name, last.Name, first.Name)
		}
	})

	t.Run("retry", func(t *testing.T) {
		j := h.mkJob("retry", "tv", job.Failed)
		got := decode[struct {
			Status bool
			NzoID  string `json:"nzo_id"`
		}](t, h.call(vals("mode", "retry", "value", nzoID(j.ID))))
		if !got.Status || got.NzoID != nzoID(j.ID) || state(j.ID) != job.Queued {
			t.Fatalf("response %+v, state %s", got, state(j.ID))
		}
		wantError(t, h.call(vals("mode", "retry", "value", nzoID(j.ID))), "job is not failed")
	})
}
