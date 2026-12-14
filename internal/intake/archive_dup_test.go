package intake

import (
	"context"
	"path/filepath"
	"testing"
)

// TestArchiveEntryDuplicates covers GONZBD-186: a duplicate NZB inside an
// archive is judged on its own, by the duplicate action of its category.
// Fails if one exact duplicate rejects the whole archive, the refused entry
// is not reported (and recorded, so a replay does not retry it), the others
// do not become jobs, the watcher loses the note, or the action allow still
// refuses.
func TestArchiveEntryDuplicates(t *testing.T) {
	ctx := context.Background()
	e := archiveEnv(t, nil)
	a, b, c := string(nzbXML("a.bin", 100, "dup-a@x")), string(nzbXML("b.bin", 100, "dup-b@x")), string(nzbXML("c.bin", 100, "dup-c@x"))
	if _, err := e.svc.Submit(ctx, Submission{NZB: []byte(b), Filename: "Existing.nzb"}); err != nil {
		t.Fatal(err)
	}
	data := zipOf(t, [2]string{"A.nzb", a}, [2]string{"B.nzb", b}, [2]string{"C.nzb", c})

	res, err := e.svc.SubmitReport(ctx, []Submission{{NZB: data, Filename: "Pack.zip"}})
	if err != nil {
		t.Fatalf("one duplicate rejected the archive: %v", err)
	}
	if len(res.Refused) != 1 || res.Refused[0].Filename != "B.nzb" || res.Refused[0].ExistingID == "" || res.Refused[0].Index != 1 {
		t.Fatalf("refused %+v; want B.nzb refused as a copy of the existing job", res.Refused)
	}
	if res.Jobs[0].ID == "" || res.Jobs[1].ID != "" || res.Jobs[2].ID == "" {
		t.Fatalf("jobs %+v; want A and C added, B not", res.Jobs)
	}
	if n := len(jobsByName(t, e)); n != 3 { // Existing, A, C
		t.Fatalf("%d jobs, want 3", n)
	}
	// The same archive again, as after a restart: nothing is added, B is refused again.
	res, err = e.svc.SubmitReport(ctx, []Submission{{NZB: data, Filename: "Pack.zip"}})
	if err != nil || len(res.Refused) != 1 || len(jobsByName(t, e)) != 3 {
		t.Fatalf("replay: %+v, %v", res.Refused, err)
	}
	if _, ok, err := e.jobs.ArchiveRefusal(ctx, res.Subs[1].ArchiveKey); err != nil || !ok {
		t.Fatalf("the refusal of B was not recorded: %v", err)
	}

	// With the action allow every entry becomes a job.
	e2 := archiveEnv(t, func(o *Options) { o.DuplicateAction = func(context.Context) string { return "allow" } })
	if _, err := e2.svc.Submit(ctx, Submission{NZB: []byte(b), Filename: "Existing.nzb"}); err != nil {
		t.Fatal(err)
	}
	ids, err := e2.svc.Submit(ctx, Submission{NZB: data, Filename: "Pack.zip"})
	if err != nil || len(ids) != 3 {
		t.Fatalf("allow: %v, %v; want three jobs", ids, err)
	}

	// The watcher moves the archive to .processed with a note and reports it.
	e3 := archiveEnv(t, nil)
	if _, err := e3.svc.Submit(ctx, Submission{NZB: []byte(b), Filename: "Existing.nzb"}); err != nil {
		t.Fatal(err)
	}
	watch := filepath.Join(t.TempDir(), "watch")
	var got []Refusal
	w := NewWatcher(WatchOptions{Dir: watch, Submit: e3.svc, Logger: e3.svc.log, OnRefused: func(_ string, taken int, r []Refusal) {
		if taken != 2 {
			t.Errorf("taken %d, want 2", taken)
		}
		got = r
	}})
	writeFile(t, filepath.Join(watch, "Pack.zip"), data)
	scanTwice(t, w)
	if len(got) != 1 || !exists(filepath.Join(watch, ProcessedDir, "Pack.zip.refused.txt")) {
		t.Fatalf("refused %v, note missing", got)
	}
	// An archive of nothing but copies goes to .failed.
	writeFile(t, filepath.Join(watch, "Copies.zip"), zipOf(t, [2]string{"X.nzb", b}, [2]string{"Y.nzb", a}))
	scanTwice(t, w)
	if !exists(filepath.Join(watch, FailedDir, "Copies.zip.reason.txt")) {
		t.Fatal("an archive of copies only was not moved to .failed")
	}
}
