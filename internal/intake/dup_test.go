package intake

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestDuplicateDetection covers GONZBD-74.1 and 74.2 (the SABnzbd API submits
// through the same Service.Submit).
// Fails if: the same NZB is accepted twice without an override, a renamed or
// re-ordered copy of the same content is not recognised, the error does not
// name the existing job, the override does not work, a failed job blocks a
// resubmission, or two concurrent submissions of one NZB both succeed.
func TestDuplicateDetection(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, nil)
	orig := nzbXML("a.bin", 1000, "m1@x", "m2@x", "m3@x")

	ids, err := e.svc.Submit(ctx, Submission{NZB: orig, Filename: "Show.S01E01.nzb"})
	if err != nil || len(ids) != 1 {
		t.Fatalf("first submit: %v %v", ids, err)
	}
	first := ids[0]

	var dup *ErrDuplicate
	if _, err := e.svc.Submit(ctx, Submission{NZB: orig, Filename: "Show.S01E01.nzb"}); !errors.As(err, &dup) || dup.ExistingID != first {
		t.Fatalf("same NZB again: %v, want a duplicate of %s", err, first)
	}

	// Renamed: other file name, other subject, article ids in another order
	// and in angle brackets. The content is the same.
	renamed := nzbXML("totally-different.bin", 1000, "&lt;m3@x&gt;", "m1@x", "m2@x")
	if _, err := e.svc.Submit(ctx, Submission{NZB: renamed, Filename: "Other.Name.nzb"}); !errors.As(err, &dup) || dup.ExistingID != first {
		t.Fatalf("renamed copy: %v, want a duplicate of %s", err, first)
	}

	// Same name and size, different articles: also the same download.
	sameNameSize := nzbXML("a.bin", 1000, "z1@x", "z2@x", "z3@x")
	if _, err := e.svc.Submit(ctx, Submission{NZB: sameNameSize, Filename: "Show.S01E01.nzb"}); !errors.As(err, &dup) {
		t.Fatalf("same name and size: %v, want a duplicate", err)
	}
	// Different name and different articles is a different download, even at the same size.
	if _, err := e.svc.Submit(ctx, Submission{NZB: sameNameSize, Filename: "Show.S01E02.nzb"}); err != nil {
		t.Fatalf("different name, same size: %v", err)
	}

	// The explicit override.
	ids, err = e.svc.Submit(ctx, Submission{NZB: orig, Filename: "Show.S01E01.nzb", AllowDuplicate: true})
	if err != nil || len(ids) != 1 {
		t.Fatalf("override: %v %v", ids, err)
	}

	// A duplicate inside one batch rejects the batch and stores nothing.
	before, _ := e.jobs.Count(ctx, job.ListFilter{})
	fresh := nzbXML("n.bin", 10, "n1@x")
	_, err = e.svc.SubmitBatch(ctx, []Submission{{NZB: fresh, Filename: "n1.nzb"}, {NZB: fresh, Filename: "n2.nzb"}})
	if !errors.As(err, &dup) {
		t.Fatalf("duplicate inside a batch: %v", err)
	}
	if after, _ := e.jobs.Count(ctx, job.ListFilter{}); after != before {
		t.Fatalf("a rejected batch stored %d jobs", after-before)
	}

	// Failed and cancelled jobs do not count; completed ones do.
	third := nzbXML("f.bin", 77, "f1@x")
	ids, err = e.svc.Submit(ctx, Submission{NZB: third, Filename: "F.nzb"})
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []job.State{job.Downloading, job.Failed} {
		if err := e.jobs.Transition(ctx, ids[0], to, "boom"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.svc.Submit(ctx, Submission{NZB: third, Filename: "F.nzb"}); err != nil {
		t.Fatalf("resubmitting a failed job: %v", err)
	}
	if err := e.jobs.Transition(ctx, first, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	for _, to := range []job.State{job.Finalizing, job.Completed} {
		if err := e.jobs.Transition(ctx, first, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.svc.Submit(ctx, Submission{NZB: orig, Filename: "again.nzb"}); !errors.As(err, &dup) {
		t.Fatalf("a completed job must still count as a duplicate: %v", err)
	}
}

// TestDuplicateConcurrent: the check and the insert are one step.
// Fails if: concurrent submissions of one NZB can both pass the check.
func TestDuplicateConcurrent(t *testing.T) {
	e := newEnv(t, nil)
	raw := nzbXML("c.bin", 5, "c1@x", "c2@x")
	var ok, dups atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.svc.Submit(context.Background(), Submission{NZB: raw, Filename: "c.nzb"})
			var dup *ErrDuplicate
			switch {
			case err == nil:
				ok.Add(1)
			case errors.As(err, &dup):
				dups.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 1 || dups.Load() != 11 {
		t.Fatalf("%d accepted, %d refused, want 1 and 11", ok.Load(), dups.Load())
	}
}

// TestSubmitInputErrors: bad input is a typed InputError, not a stored job.
// Fails if: garbage or an empty submission creates a job or is not an InputError.
func TestSubmitInputErrors(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.MaxNZBBytes = 4096 })
	for name, sub := range map[string]Submission{
		"garbage": {NZB: []byte("not an nzb"), Filename: "g.nzb"},
		"empty":   {},
		"huge":    {NZB: append(nzbXML("h.bin", 1, "h@x"), make([]byte, 8192)...), Filename: "h.nzb"},
	} {
		_, err := e.svc.Submit(context.Background(), sub)
		var in *InputError
		if !errors.As(err, &in) || !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want an InputError", name, err)
		}
	}
	if n, _ := e.jobs.Count(context.Background(), job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs stored", n)
	}
}
