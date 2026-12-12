package intake

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestStartPaused fails if a paused submission can start before the user
// resumes it: an uploaded NZB is stored paused, and a fetched one is paused
// when its fetch completes, with no moment where it is queued.
func TestStartPaused(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(nzbXML("u.bin", 500, "p3@x", "p4@x"))
	}))
	defer srv.Close()
	e := newEnv(t, tlsOpts(srv))
	ids, err := e.svc.Submit(ctx, Submission{NZB: nzbXML("a.bin", 500, "p1@x"), Filename: "a.nzb", StartPaused: true})
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := e.jobs.Get(ctx, ids[0]); j.State != job.Paused {
		t.Fatalf("uploaded job is %s, want paused", j.State)
	}
	ids, err = e.svc.Submit(ctx, Submission{URL: srv.URL + "/get/b.nzb", StartPaused: true})
	if err != nil {
		t.Fatal(err)
	}
	waitState(t, e.jobs, ids[0], job.Paused)
	hs, _ := e.jobs.History(ctx, ids[0])
	var states []job.State
	for _, h := range hs {
		states = append(states, h.To)
	}
	want := []job.State{job.Submitted, job.FetchingNZB, job.Queued, job.Paused}
	if len(states) != len(want) {
		t.Fatalf("history %v, want %v", states, want)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("history %v, want %v", states, want)
		}
	}
	if err := e.jobs.Resume(ctx, ids[0]); err != nil {
		t.Fatalf("resume: %v", err)
	}
}

// TestNormalizeName fails if releases that differ only in separators, case,
// extension or a password suffix stop matching, or different releases match.
func TestNormalizeName(t *testing.T) {
	same := []string{"Spring.Blender_Studio-4K.nzb", "spring blender studio 4k", "SPRING.BLENDER.STUDIO.4K.nzb.gz", "Spring  Blender+Studio 4K{{secret}}"}
	for _, n := range same {
		if got := NormalizeName(n); got != "spring blender studio 4k" {
			t.Errorf("%q -> %q", n, got)
		}
	}
	if NormalizeName("Spring.Blender.Studio.8K") == NormalizeName(same[0]) {
		t.Error("different releases normalise alike")
	}
	if NormalizeName("") != "" || NormalizeName(".nzb") != "" {
		t.Error("an empty name must not match anything")
	}
}
