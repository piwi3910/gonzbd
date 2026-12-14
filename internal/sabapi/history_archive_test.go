package sabapi

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// slots lists the history as name:status, sorted, with the extra query values.
func (h *harness) slots(t *testing.T, kv ...string) []string {
	t.Helper()
	q := vals("mode", "history", "limit", "100")
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	out := []string{}
	for _, s := range decode[historyResp](t, h.call(q)).History.Slots {
		out = append(out, s.Name+":"+s.Status)
	}
	slices.Sort(out)
	return out
}

func sameSlots(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("history = %v, want %v", got, want)
	}
}

func evalPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestSABMarkAsCompleted: mode=history&name=mark_as_completed turns a failed
// job into a completed one that the history reports as Completed, with the job
// folder as its path when nothing was published; other jobs are left alone and
// the files stay.
// Fails if: the status stays Failed, a job that did not fail changes, the path
// is empty or the folder is touched.
func TestSABMarkAsCompleted(t *testing.T) {
	h := newHarness(t)
	failed, fine := h.mkJob("broken", "tv", job.Failed), h.mkJob("fine", "tv", job.Completed)
	folder := filepath.Join(h.incomplete, failed.ID)
	mustMkdir(t, folder)
	sameSlots(t, h.slots(t), "broken:Failed", "fine:Completed")
	ok1(t, h.call(vals("mode", "history", "name", "mark_as_completed", "value", nzoID(failed.ID)+","+nzoID(fine.ID))))
	sameSlots(t, h.slots(t), "broken:Completed", "fine:Completed")
	for _, s := range decode[historyResp](t, h.call(vals("mode", "history"))).History.Slots {
		if s.Name == "broken" && s.Storage != evalPath(t, folder) {
			t.Errorf("storage = %q, want the job folder %q", s.Storage, evalPath(t, folder))
		}
	}
	if _, err := os.Stat(folder); err != nil {
		t.Fatalf("the job folder was removed: %v", err)
	}
	if j, err := h.jobs.Get(context.Background(), fine.ID); err != nil || j.MarkedCompleted {
		t.Fatalf("a job that did not fail was marked: %+v %v", j, err)
	}
}

// TestSABHistoryArchive: archived jobs are left out of the history unless
// archive=1, which lists only them; delete with archive=1 archives instead of
// deleting; deleting an archived job removes it.
// Fails if: an archived job is listed by default, archive=1 lists the rest,
// delete archive=1 removes rows, or an archived job cannot be deleted.
func TestSABHistoryArchive(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	a := h.mkJob("old-a", "tv", job.Completed)
	h.mkJob("old-b", "tv", job.Failed)
	if _, err := h.jobs.ArchiveBefore(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	sameSlots(t, h.slots(t))
	sameSlots(t, h.slots(t, "archive", "1"), "old-a:Completed", "old-b:Failed")

	// A job finishing later stays in the history; search works on the archive.
	d := h.mkJob("later-d", "tv", job.Completed)
	sameSlots(t, h.slots(t), "later-d:Completed")
	sameSlots(t, h.slots(t, "archive", "1", "search", "old-a"), "old-a:Completed")
	sameSlots(t, h.slots(t, "archive", "true"), "later-d:Completed") // int_conv("true") is 0

	// A delete archives by default, as in SABnzbd; archive=0 deletes for good.
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(d.ID))))
	sameSlots(t, h.slots(t))
	sameSlots(t, h.slots(t, "archive", "1"), "later-d:Completed", "old-a:Completed", "old-b:Failed")

	// Deleting from the archive removes the row; files stay without del_files.
	out := filepath.Join(h.complete, "old-a")
	mustMkdir(t, out)
	h.setOutput(a.ID, out)
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(a.ID)))) // already archived: stays
	sameSlots(t, h.slots(t, "archive", "1"), "later-d:Completed", "old-a:Completed", "old-b:Failed")
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(a.ID), "archive", "0")))
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", "all", "archive", "0")))
	sameSlots(t, h.slots(t, "archive", "1"))
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("delete without del_files removed output: %v", err)
	}

	// The switch Keep deleted jobs in the archive (SABnzbd's disable_archive,
	// inverted): off makes every delete permanent, even without archive=0.
	if err := h.set.SetHistoryKeepDeleted(ctx, false); err != nil {
		t.Fatal(err)
	}
	e := h.mkJob("perm-e", "tv", job.Completed)
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(e.ID))))
	if _, err := h.jobs.Get(ctx, e.ID); err == nil {
		t.Fatal("with the switch off a delete archived the job instead of removing it")
	}
	if err := h.set.SetHistoryKeepDeleted(ctx, true); err != nil {
		t.Fatal(err)
	}
	f := h.mkJob("kept-f", "tv", job.Completed)
	ok1(t, h.call(vals("mode", "history", "name", "delete", "value", nzoID(f.ID))))
	sameSlots(t, h.slots(t, "archive", "1"), "kept-f:Completed")
}
