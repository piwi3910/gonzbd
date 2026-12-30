package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

// submitInCategory submits a unique NZB through intake (as the API and the
// watched folder do) and returns the job moved on to downloading, with files
// in its incomplete directory.
func (e *ppEnv) submitInCategory(svc *intake.Service, name, category string, sub intake.Submission, files map[string][]byte) job.Job {
	e.t.Helper()
	ctx := context.Background()
	raw := []byte(`<?xml version="1.0"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="p" date="1" subject="&quot;` + name +
		`.bin&quot; yEnc (1/1)"><groups><group>g</group></groups><segments><segment bytes="10" number="1">` + name + `@x</segment></segments></file></nzb>`)
	sub.NZB, sub.Filename, sub.Category = raw, name+".nzb", category
	ids, err := svc.Submit(ctx, sub)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.jobs.Transition(ctx, ids[0], job.Downloading, ""); err != nil {
		e.t.Fatal(err)
	}
	for n, b := range files {
		writeTo(e.t, e.jobDir(ids[0]), n, b)
	}
	j, err := e.jobs.Get(ctx, ids[0])
	if err != nil {
		e.t.Fatal(err)
	}
	return j
}

// TestCategories covers GONZBD-70.1: a job in a category is published under
// the category's directory, takes its default priority and honours its
// post-processing level, all recorded on the job at submission.
// Fails if: the output lands outside <complete>/<category dir>/, an explicit
// priority is overridden by the category (or the default is not applied),
// level 0 verifies, repairs or extracts, level 1 extracts, level 2 deletes the
// archives, or level 3 keeps them.
func TestCategories(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	ctx := context.Background()
	rar := fixtureFiles(t, "rar5-single.rar")

	t.Run("destination and priority", func(t *testing.T) {
		e := newPPEnv(t, nil)
		cats := categories.NewRepo(e.st)
		svc := intake.New(intake.Options{Jobs: e.jobs, Categories: cats, CompleteDir: e.comp})
		t.Cleanup(svc.Wait)
		if err := cats.Put(ctx, categories.Category{Name: "tv", Dir: "TV/Shows", Priority: 1, PostProcess: categories.PPUnpackDelete}); err != nil {
			t.Fatal(err)
		}
		j := e.submitInCategory(svc, "Show.S01", "TV", intake.Submission{}, rar) // category matched case-insensitively
		if j.Category != "tv" || j.Priority != 1 || j.OutputDir != filepath.Join("TV", "Shows") {
			t.Fatalf("category options not recorded on the job: %+v", j)
		}
		if got := e.process(j); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		want := filepath.Join(e.comp, "TV", "Shows", "Show.S01")
		if have := tree(t, want); len(have) == 0 {
			t.Fatalf("no output under %s", want)
		} else if _, ok := have["a.bin"]; !ok {
			t.Fatalf("extracted file missing: %v", names(have))
		}
		if ents := tree(t, e.comp); len(ents) != len(tree(t, want)) {
			t.Fatalf("output outside the category directory: %v", names(ents))
		}

		// An explicit priority wins over the category default.
		zero := 0
		j2 := e.submitInCategory(svc, "Show.S02", "tv", intake.Submission{Priority: &zero}, rar)
		if j2.Priority != 0 {
			t.Fatalf("priority %d, want the explicit 0", j2.Priority)
		}
		// No category: the complete dir itself.
		j3 := e.submitInCategory(svc, "Other.Thing", "", intake.Submission{}, rar)
		if got := e.process(j3); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		if have := tree(t, filepath.Join(e.comp, "Other.Thing")); len(have) == 0 {
			t.Fatal("a job without a category was not published directly under the complete dir")
		}
	})

	// post_process levels, each with a damaged PAR2 release next to a RAR.
	for _, tc := range []struct {
		pp                       int
		verify, extract, archive bool // stage expected to run / archive expected in the output
	}{
		{categories.PPNone, false, false, true},
		{categories.PPRepair, true, false, true},
		{categories.PPUnpack, true, true, true},
		{categories.PPUnpackDelete, true, true, false},
	} {
		t.Run("post_process "+strconv.Itoa(tc.pp), func(t *testing.T) {
			e := newPPEnv(t, nil)
			cats := categories.NewRepo(e.st)
			svc := intake.New(intake.Options{Jobs: e.jobs, Categories: cats, CompleteDir: e.comp})
			t.Cleanup(svc.Wait)
			if err := cats.Put(ctx, categories.Category{Name: "pp", Dir: "PP", PostProcess: tc.pp}); err != nil {
				t.Fatal(err)
			}
			j := e.submitInCategory(svc, "Level.Release", "pp", intake.Submission{}, rar)
			if j.PostProcess != tc.pp {
				t.Fatalf("post_process %d recorded, want %d", j.PostProcess, tc.pp)
			}
			orig := par2Release(t, e.jobDir(j.ID), 4)
			damaged := filepath.Join(e.jobDir(j.ID), "extras.bin")
			damage(t, damaged, 100, 5000)

			got := e.process(j)
			if got.State != job.Completed {
				t.Fatalf("state %s: %s", got.State, got.Explanation)
			}
			out := tree(t, filepath.Join(e.comp, "PP", "Level.Release"))
			if _, ok := out["a.bin"]; ok != tc.extract {
				t.Errorf("extracted file present = %v, want %v", ok, tc.extract)
			}
			if _, ok := out["rar5-single.rar"]; ok != tc.archive {
				t.Errorf("archive present = %v, want %v", ok, tc.archive)
			}
			if e.visited(j.ID, job.Verifying) != tc.verify || e.visited(j.ID, job.Repairing) != tc.verify {
				t.Errorf("verify/repair ran = %v/%v, want %v", e.visited(j.ID, job.Verifying), e.visited(j.ID, job.Repairing), tc.verify)
			}
			if e.visited(j.ID, job.Extracting) != tc.extract {
				t.Errorf("extract ran = %v, want %v", e.visited(j.ID, job.Extracting), tc.extract)
			}
			// Repaired exactly when repair ran: the damaged file matches the original or still differs.
			sum := sha256.Sum256(orig["extras.bin"])
			repaired := out["extras.bin"] == hex.EncodeToString(sum[:])
			if repaired != tc.verify {
				t.Errorf("extras.bin repaired = %v, want %v", repaired, tc.verify)
			}
			if n := e.sup.HighWater("repair"); (n > 0) != tc.verify {
				t.Errorf("repair worker high-water %d, want a worker = %v", n, tc.verify)
			}
		})
	}
}
