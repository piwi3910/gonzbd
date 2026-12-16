package engine

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/syshealth"
)

func (v *env) setOutput(id, path string) {
	v.t.Helper()
	err := v.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE jobs SET output_path = ? WHERE id = ?`, path, id)
		return err
	})
	if err != nil {
		v.t.Fatal(err)
	}
}

// TestStartupReconciliation: GONZBD-30 (and the "never completed with partial
// output" half of GONZBD-20). Interrupted jobs are requeued or failed with an
// explanation depending on their data, and nothing becomes completed without
// published output.
// Fails if: a finalizing job without output is completed, data-less post-download jobs are requeued, or explanations are empty.
func TestStartupReconciliation(t *testing.T) {
	v := newEnv(t)
	publish := filepath.Join(v.comp, "published")
	if err := os.MkdirAll(publish, 0o750); err != nil {
		t.Fatal(err)
	}

	dlData := v.seed("dl-data", true, job.Queued, job.Downloading)
	v.mkdata(dlData.ID)
	dlNone := v.seed("dl-none", true, job.Queued, job.Downloading)
	fetchOK := v.seed("fetch-ok", true, job.FetchingNZB)
	fetchBad := v.seed("fetch-bad", false, job.FetchingNZB)
	verData := v.seed("ver-data", true, job.Queued, job.Downloading, job.Verifying)
	v.mkdata(verData.ID)
	repNone := v.seed("rep-none", true, job.Queued, job.Downloading, job.Verifying, job.Repairing)
	extData := v.seed("ext-data", true, job.Queued, job.Downloading, job.Verifying, job.Extracting)
	v.mkdata(extData.ID)
	finDone := v.seed("fin-done", true, job.Queued, job.Downloading, job.Finalizing)
	v.setOutput(finDone.ID, publish)
	finData := v.seed("fin-data", true, job.Queued, job.Downloading, job.Finalizing)
	v.mkdata(finData.ID)
	finGone := v.seed("fin-gone", true, job.Queued, job.Downloading, job.Finalizing)
	v.setOutput(finGone.ID, filepath.Join(v.comp, "never-renamed"))
	complOK := v.seed("compl-ok", true, job.Queued, job.Downloading, job.Finalizing, job.Completed)
	v.setOutput(complOK.ID, publish)
	complGone := v.seed("compl-gone", true, job.Queued, job.Downloading, job.Finalizing, job.Completed)
	v.setOutput(complGone.ID, filepath.Join(v.comp, "deleted-by-user"))
	paused := v.seed("paused", true, job.Queued, job.Paused)

	rep, err := v.engine(nil).Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]job.State{
		dlData.ID: job.Queued, dlNone.ID: job.Queued, fetchOK.ID: job.Queued, fetchBad.ID: job.Failed,
		verData.ID: job.Queued, repNone.ID: job.Failed, extData.ID: job.Queued,
		finDone.ID: job.Completed, finData.ID: job.Queued, finGone.ID: job.Failed,
		complOK.ID: job.Completed, complGone.ID: job.Completed, paused.ID: job.Paused,
	}
	for id, st := range want {
		got := v.state(id)
		if got.State != st {
			t.Errorf("job %s: state %s (%q), want %s", id, got.State, got.Explanation, st)
		}
		if got.State == job.Failed && got.Explanation == "" {
			t.Errorf("job %s failed without explanation", id)
		}
	}
	// Completed implies published output, for every job that was interrupted.
	for _, id := range []string{dlData.ID, dlNone.ID, verData.ID, repNone.ID, extData.ID, finData.ID, finGone.ID} {
		if v.state(id).State == job.Completed {
			t.Errorf("job %s completed without output", id)
		}
	}
	if !slices.Contains(rep.Recovered, finDone.ID) || !slices.Contains(rep.Failed, finGone.ID) || !slices.Contains(rep.Requeued, finData.ID) {
		t.Errorf("report %+v", rep)
	}
	if !slices.Equal(rep.MissingOutput, []string{complGone.ID}) {
		t.Errorf("MissingOutput %v, want only %s", rep.MissingOutput, complGone.ID)
	}
	if v.state(complGone.ID).State != job.Completed {
		t.Error("completed job with missing output must be left completed")
	}
}

// TestReconcileReportsOrphans: GONZBD-30. Directories that belong to no job
// are reported and never deleted.
// Fails if: orphans are deleted, or a known job's directory is reported.
func TestReconcileReportsOrphans(t *testing.T) {
	v := newEnv(t)
	known := v.seed("known", true, job.Queued)
	v.mkdata(known.ID)
	orphanDir := filepath.Join(v.inc, "nzo_deadbeef")
	orphanFile := filepath.Join(v.inc, "stray.tmp")
	if err := os.MkdirAll(orphanDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orphanDir, "data"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphanFile, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := v.engine(nil).Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(rep.Orphans)
	if want := []string{orphanDir, orphanFile}; !slices.Equal(rep.Orphans, want) {
		t.Fatalf("orphans %v, want %v", rep.Orphans, want)
	}
	for _, p := range []string{orphanDir, orphanFile, filepath.Join(v.inc, known.ID)} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s was removed: %v", p, err)
		}
	}
}

// TestReconcileCleansPublishedJobData: a kill between the atomic publish and
// the removal of the job's incomplete directory leaves the job's source
// files behind. Once the output is confirmed published those files belong to
// a finished job, so reconciliation removes them (and only them).
// Fails if: a published job's incomplete data survives reconciliation, or an
// unpublished job's data is touched.
func TestReconcileCleansPublishedJobData(t *testing.T) {
	v := newEnv(t)
	publish := filepath.Join(v.comp, "published")
	if err := os.MkdirAll(publish, 0o750); err != nil {
		t.Fatal(err)
	}
	finDone := v.seed("fin-done", true, job.Queued, job.Downloading, job.Finalizing)
	v.setOutput(finDone.ID, publish)
	v.mkdata(finDone.ID)
	complDone := v.seed("compl-done", true, job.Queued, job.Downloading, job.Finalizing, job.Completed)
	v.setOutput(complDone.ID, publish)
	v.mkdata(complDone.ID)
	complGone := v.seed("compl-gone", true, job.Queued, job.Downloading, job.Finalizing, job.Completed)
	v.setOutput(complGone.ID, filepath.Join(v.comp, "deleted-by-user"))
	v.mkdata(complGone.ID)
	finData := v.seed("fin-data", true, job.Queued, job.Downloading, job.Finalizing)
	v.mkdata(finData.ID)

	rep, err := v.engine(nil).Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{finDone.ID, complDone.ID} {
		if _, err := os.Stat(filepath.Join(v.inc, id)); !os.IsNotExist(err) {
			t.Errorf("published job %s still has incomplete data (err %v)", id, err)
		}
	}
	// Output missing: the data may be the only copy left, keep it.
	for _, id := range []string{complGone.ID, finData.ID} {
		if _, err := os.Stat(filepath.Join(v.inc, id)); err != nil {
			t.Errorf("unpublished job %s lost its data: %v", id, err)
		}
	}
	slices.Sort(rep.Cleaned)
	want := []string{finDone.ID, complDone.ID}
	slices.Sort(want)
	if !slices.Equal(rep.Cleaned, want) {
		t.Errorf("Cleaned %v, want %v", rep.Cleaned, want)
	}
}

// TestReconcileRemovesKilledWriteProbe: a process killed during the health
// check's write probe leaves a ".gonzbd-health-*" file in the incomplete
// directory. gonzbd made it, so reconciliation removes it (and only files of
// that name: a stray file of another name is still reported, never removed).
// Fails if: the probe file survives startup reconciliation or is reported as an
// orphan, or a file of another name is removed.
func TestReconcileRemovesKilledWriteProbe(t *testing.T) {
	v := newEnv(t)
	probe := filepath.Join(v.inc, syshealth.ProbePrefix+"2803710076")
	stray := filepath.Join(v.inc, "stray.tmp")
	if err := os.MkdirAll(v.inc, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{probe, stray} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := v.engine(nil).Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(probe); !os.IsNotExist(err) {
		t.Fatalf("the probe file survived: %v", err)
	}
	if _, err := os.Stat(stray); err != nil {
		t.Fatalf("a stray file was removed: %v", err)
	}
	if !slices.Equal(rep.Orphans, []string{stray}) {
		t.Fatalf("orphans %v, want only the stray file", rep.Orphans)
	}
}
