package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sabapi"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// TestUploadArchiveOfNZBsWorker covers GONZBD-186.2 on the real path: the
// SABnzbd addfile adapter hands an archive to intake, which has an extract
// worker subprocess read it (7z and RAR are never read in the main process).
// Fails if a 7z of several NZBs does not become one job per NZB, a RAR
// without NZBs or an encrypted one is accepted, or the worker's failure
// reason does not reach the caller as a clear refusal.
func TestUploadArchiveOfNZBsWorker(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs := job.NewRepo(st)
	a := &app{sup: worker.NewSupervisor(worker.Options{Exe: os.Args[0], Env: []string{"GONZBD_TEST_AS_GONZBD=1"}})}
	svc := intake.New(intake.Options{Jobs: jobs, ArchiveExtract: a.extractNZBArchive, TempDir: t.TempDir()})
	sab := sabSubmitter{svc}

	seven, err := os.ReadFile(filepath.Join("..", "..", "internal", "intake", "testdata", "nzbs-two-and-readme.7z"))
	if err != nil {
		t.Fatal(err)
	}
	ids, err := sab.Submit(ctx, sabapi.Submission{NZB: seven, Filename: "Pack.7z", Category: "tv"})
	if err != nil || len(ids) != 2 {
		t.Fatalf("7z of two NZBs: %v, %v; want two job ids", ids, err)
	}
	list, _ := jobs.List(ctx, job.ListFilter{})
	names := map[string]string{}
	for _, j := range list {
		names[j.Name] = j.Category
	}
	if names["Show.One"] != "tv" || names["Show.Two"] != "tv" || len(names) != 2 {
		t.Fatalf("jobs %v", names)
	}

	for file, want := range map[string]string{
		"rar5-single.rar":    "no NZB in the archive",
		"rar5-enc-data.rar":  "password-protected",
		"rar5-traversal.rar": "unsafe archive",
		"7z-symlink.7z":      "unsafe archive",
	} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "archives", file)) //nolint:gosec // a fixture
		if err != nil {
			t.Fatal(err)
		}
		_, err = sab.Submit(ctx, sabapi.Submission{NZB: raw, Filename: file})
		var re *sabapi.RejectedError
		if !errors.As(err, &re) || !strings.Contains(re.Msg, want) {
			t.Fatalf("%s: %v; want a refusal that says %q", file, err, want)
		}
	}
}
