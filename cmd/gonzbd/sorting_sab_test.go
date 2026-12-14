package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sabapi"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// TestSorterSkipsAPIJobsSAB: a job the SABnzbd API adds, and each NZB out of an archive it
// uploads, is recorded as added through an API, which sorting leaves alone unless a sorter
// opts in. A job added another way is not.
func TestSorterSkipsAPIJobsSAB(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs := job.NewRepo(st)
	a := &app{sup: worker.NewSupervisor(worker.Options{Exe: os.Args[0], Env: []string{"GONZBD_TEST_AS_GONZBD=1"}})}
	svc := intake.New(intake.Options{Jobs: jobs, ArchiveExtract: a.extractNZBArchive, TempDir: t.TempDir()})
	seven, err := os.ReadFile(filepath.Join("..", "..", "internal", "intake", "testdata", "nzbs-two-and-readme.7z"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (sabSubmitter{svc}).Submit(ctx, sabapi.Submission{NZB: seven, Filename: "Pack.7z"}); err != nil {
		t.Fatal(err)
	}
	list, _ := jobs.List(ctx, job.ListFilter{})
	if len(list) != 2 || !list[0].ViaAPI || !list[1].ViaAPI {
		t.Fatalf("jobs of the SABnzbd upload: %+v", list)
	}
	if _, err := jobs.Create(ctx, job.NewJob{Name: "From.The.Gui.S01E01"}); err != nil {
		t.Fatal(err)
	}
	gui, err := jobs.List(ctx, job.ListFilter{Search: "From.The.Gui"})
	if err != nil || len(gui) != 1 || gui[0].ViaAPI {
		t.Fatalf("a job added by hand is recorded as an API job: %+v %v", gui, err)
	}
}
