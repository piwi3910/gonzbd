package intake

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// zipOf builds a zip with the given entries (name, content); a name ending in
// "/" is a folder.
func zipOf(t *testing.T, entries ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(e[1]))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func archiveEnv(t *testing.T, mod func(*Options)) *env {
	t.Helper()
	e := newEnv(t, mod)
	if err := e.cats.Put(context.Background(), categoriesTV()); err != nil {
		t.Fatal(err)
	}
	return e
}

func jobsByName(t *testing.T, e *env) map[string]job.Job {
	t.Helper()
	jobs, err := e.jobs.List(context.Background(), job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]job.Job{}
	for _, j := range jobs {
		out[j.Name] = j
	}
	return out
}

// TestWatchArchiveOfNZBs covers GONZBD-186.1.
// Fails if an archive of several NZBs (zip or 7z) does not become one job per
// NZB with the sub-folder's category, a nested folder or a non-NZB file
// changes that, a password-protected, nested, traversing, oversized or
// over-long archive is accepted (or loses its file instead of moving it to
// .failed with a reason), or a replay of the same archive after a crash adds
// the jobs a second time.
func TestWatchArchiveOfNZBs(t *testing.T) {
	ctx := context.Background()
	e := archiveEnv(t, nil)
	watch := filepath.Join(t.TempDir(), "watch")
	w := NewWatcher(WatchOptions{Dir: watch, Submit: e.svc, Logger: e.svc.log})

	writeFile(t, filepath.Join(watch, "tv", "Pack.zip"), zipOf(t,
		[2]string{"Show.A.S01E01.nzb", string(nzbXML("a.bin", 100, "arc-a@x"))},
		[2]string{"season/Show.A.S01E02.nzb", string(nzbXML("b.bin", 100, "arc-b@x"))},
		[2]string{"readme.txt", "not an NZB: ignored"},
	))
	seven, err := os.ReadFile(filepath.Join("testdata", "nzbs-two-and-readme.7z")) //nolint:gosec // a fixture
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(watch, "Pack.7z"), seven)
	scanTwice(t, w)

	byName := jobsByName(t, e)
	for _, n := range []string{"Show.A.S01E01", "Show.A.S01E02", "Show.One", "Show.Two"} {
		if _, ok := byName[n]; !ok {
			t.Fatalf("no job %q among %v", n, byName)
		}
	}
	if len(byName) != 4 {
		t.Fatalf("%d jobs, want 4", len(byName))
	}
	if c := byName["Show.A.S01E01"].Category; c != "tv" {
		t.Fatalf("category of an entry of tv/Pack.zip is %q, want tv", c)
	}
	if c := byName["Show.One"].Category; c != "" {
		t.Fatalf("category of an entry of a top-level archive is %q, want none", c)
	}
	if !exists(filepath.Join(watch, ProcessedDir, "Pack.zip")) || !exists(filepath.Join(watch, ProcessedDir, "Pack.7z")) {
		t.Fatal("the archives were not moved to .processed")
	}

	// A crash between recording the jobs and moving the file aside: the same
	// archive comes back and adds nothing.
	writeFile(t, filepath.Join(watch, "tv", "Pack.zip"), zipOf(t,
		[2]string{"Show.A.S01E01.nzb", string(nzbXML("a.bin", 100, "arc-a@x"))},
		[2]string{"season/Show.A.S01E02.nzb", string(nzbXML("b.bin", 100, "arc-b@x"))},
		[2]string{"readme.txt", "not an NZB: ignored"},
	))
	subs := []Submission{{NZB: zipOf(t,
		[2]string{"Show.A.S01E01.nzb", string(nzbXML("a.bin", 100, "arc-a@x"))},
		[2]string{"season/Show.A.S01E02.nzb", string(nzbXML("b.bin", 100, "arc-b@x"))},
		[2]string{"readme.txt", "not an NZB: ignored"},
	), Filename: "Pack.zip", Category: "tv"}}
	again, err := e.svc.SubmitBatch(ctx, subs)
	if err != nil || len(again) != 2 {
		t.Fatalf("replay: %d jobs, %v; want the two existing ones", len(again), err)
	}
	if n := len(jobsByName(t, e)); n != 4 {
		t.Fatalf("a replayed archive left %d jobs, want 4", n)
	}

	// Refused archives.
	nz := string(nzbXML("x.bin", 100, "bad-x@x"))
	nz2 := string(nzbXML("y.bin", 100, "bad-y@x"))
	bad := map[string]struct {
		data []byte
		want string
	}{
		"nested.zip": {zipOf(t, [2]string{"a.nzb", nz}, [2]string{"b.nzb", nz2}, [2]string{"inner.zip", "PK\x03\x04junk"}), "nested archive"},
		"nzbarc.zip": {zipOf(t, [2]string{"a.nzb", nz}, [2]string{"b.nzb", nz2}, [2]string{"c.nzb", "PK\x03\x04junk"}), "nested archive"},
		"trav.zip":   {zipOf(t, [2]string{"a.nzb", nz}, [2]string{"b.nzb", nz2}, [2]string{"../../evil.nzb", nz}), "unsafe archive"},
		"abs.zip":    {zipOf(t, [2]string{"a.nzb", nz}, [2]string{"b.nzb", nz2}, [2]string{"/etc/evil.nzb", nz}), "unsafe archive"},
	}
	for name, b := range bad {
		writeFile(t, filepath.Join(watch, name), b.data)
	}
	scanTwice(t, w)
	for name, b := range bad {
		reason, err := os.ReadFile(filepath.Join(watch, FailedDir, name+".reason.txt")) //nolint:gosec // the test's own folder
		if err != nil {
			t.Fatalf("%s was not moved to .failed with a reason: %v", name, err)
		}
		if !strings.Contains(string(reason), b.want) {
			t.Fatalf("%s: reason %q lacks %q", name, reason, b.want)
		}
	}
	if n := len(jobsByName(t, e)); n != 4 {
		t.Fatalf("refused archives left %d jobs, want 4", n)
	}
}

// TestArchiveOfNZBsLimits: the entry count, the total size, the size of one
// NZB and encryption.
// Fails if a limit is not enforced or the refusal does not say what the
// archive did wrong.
func TestArchiveOfNZBsLimits(t *testing.T) {
	ctx := context.Background()
	e := archiveEnv(t, func(o *Options) { o.MaxArchiveEntries = 3; o.MaxArchiveBytes = 4000; o.MaxNZBBytes = 1500 })
	nz := func(i string) string { return string(nzbXML("f.bin", 100, i)) }

	submit := func(entries ...[2]string) error {
		_, err := e.svc.Submit(ctx, Submission{NZB: zipOf(t, entries...), Filename: "x.zip"})
		return err
	}
	var in *InputError
	if err := submit([2]string{"a.nzb", nz("l1@x")}, [2]string{"b.nzb", nz("l2@x")}, [2]string{"c.nzb", nz("l3@x")}, [2]string{"d.nzb", nz("l4@x")}); !errors.As(err, &in) || !strings.Contains(in.Title, "too large") {
		t.Fatalf("four files with a limit of three: %v", err)
	}
	big := nz("l5@x") + strings.Repeat(" ", 1600)
	if err := submit([2]string{"a.nzb", nz("l6@x")}, [2]string{"b.nzb", big}); !errors.As(err, &in) || !strings.Contains(in.Title, "NZB too large") {
		t.Fatalf("an NZB over the per-NZB cap: %v", err)
	}
	pad := nz("l7@x") + strings.Repeat(" ", 1400)
	if err := submit([2]string{"a.nzb", pad}, [2]string{"b.nzb", pad}, [2]string{"c.nzb", pad}); !errors.As(err, &in) || !strings.Contains(in.Title, "too large") {
		t.Fatalf("NZBs over the total cap: %v", err)
	}
	if n := len(jobsByName(t, e)); n != 0 {
		t.Fatalf("refused archives left %d jobs", n)
	}

	// An encrypted zip entry, and an archive without NZBs.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"a.nzb", "b.nzb"} {
		h := &zip.FileHeader{Name: n, Method: zip.Deflate, Flags: 0x1}
		w, _ := zw.CreateRaw(h)
		_, _ = w.Write([]byte("x"))
	}
	_ = zw.Close()
	if _, err := e.svc.Submit(ctx, Submission{NZB: buf.Bytes(), Filename: "enc.zip"}); !errors.As(err, &in) || !strings.Contains(in.Title, "password-protected") {
		t.Fatalf("an encrypted zip: %v", err)
	}
	if _, err := e.svc.Submit(ctx, Submission{NZB: zipOf(t, [2]string{"a.txt", "x"}), Filename: "none.zip"}); err == nil {
		t.Fatal("a zip without NZBs was accepted")
	}
	// A RAR is read by the worker only: a Service without one refuses it.
	if _, err := e.svc.Submit(ctx, Submission{NZB: []byte("Rar!\x1a\x07\x00rest"), Filename: "x.rar"}); !errors.As(err, &in) {
		t.Fatalf("a RAR without a worker: %v", err)
	}
}

// TestUploadArchiveOfNZBs covers GONZBD-186.2 at the service every upload
// path goes through (the dialog's POST /jobs and the SABnzbd addfile).
// Fails if one upload of several NZBs becomes anything but one job per NZB
// with the request's category, or its preview lacks a row per NZB.
func TestUploadArchiveOfNZBs(t *testing.T) {
	ctx := context.Background()
	e := archiveEnv(t, nil)
	data := zipOf(t,
		[2]string{"One.nzb", string(nzbXML("a.bin", 100, "up-a@x"))},
		[2]string{"dir/Two.nzb", string(nzbXML("b.bin", 100, "up-b@x"))},
	)
	p, err := e.svc.Inspect(ctx, Submission{NZB: data, Filename: "Pack.zip"}, nil)
	if err != nil || len(p.Entries) != 2 || p.Entries[0].Name != "One" || p.Entries[1].Name != "Two" || p.Bytes != 200 {
		t.Fatalf("preview %+v, %v; want a row per NZB", p, err)
	}
	ids, err := e.svc.Submit(ctx, Submission{NZB: data, Filename: "Pack.zip", Category: "tv", Name: "ignored for several"})
	if err != nil || len(ids) != 2 {
		t.Fatalf("%v, %v; want two jobs", ids, err)
	}
	by := jobsByName(t, e)
	if by["One"].Category != "tv" || by["Two"].Category != "tv" || len(by) != 2 {
		t.Fatalf("jobs %v", by)
	}
	// One NZB in a zip stays one job whose name the caller may choose.
	one := zipOf(t, [2]string{"Solo.nzb", string(nzbXML("c.bin", 100, "up-c@x"))})
	ids, err = e.svc.Submit(ctx, Submission{NZB: one, Filename: "Solo.zip", Name: "Chosen"})
	if err != nil || len(ids) != 1 {
		t.Fatalf("%v, %v", ids, err)
	}
	if _, ok := jobsByName(t, e)["Chosen"]; !ok {
		t.Fatal("a zip holding one NZB lost the chosen name")
	}
}
