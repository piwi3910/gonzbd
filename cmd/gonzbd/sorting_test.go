package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sorting"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// sortedEnv is the real pipeline with the sorters of the test.
func sortedEnv(t *testing.T, list ...sorting.Sorter) *ppEnv {
	t.Helper()
	var repo *sorting.Repo
	e := newPPEnv(t, func(o *stages.Options) {
		repo = sorting.NewRepo(o.Store)
		o.Sorting = repo
	})
	for _, s := range list {
		if _, err := repo.Add(context.Background(), s); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *ppEnv) addIn(category, dir, name string, viaAPI bool, files map[string][]byte) job.Job {
	e.t.Helper()
	ctx := context.Background()
	j, err := e.jobs.Create(ctx, job.NewJob{Name: name, Category: category, OutputDir: dir, ViaAPI: viaAPI})
	if err != nil {
		e.t.Fatal(err)
	}
	for _, to := range []job.State{job.Queued, job.Downloading} {
		if err := e.jobs.Transition(ctx, j.ID, to, ""); err != nil {
			e.t.Fatal(err)
		}
	}
	for n, b := range files {
		writeTo(e.t, e.jobDir(j.ID), n, b)
	}
	return j
}

func relTree(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for p := range tree(t, dir) {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// TestSorterPublish: sorted jobs share their folder, never overwrite each other and are
// renamed by the format; deleting one takes only its own files.
func TestSorterPublish(t *testing.T) {
	e := sortedEnv(t, sorting.Sorter{Name: "TV", Enabled: true, Categories: []string{"tv"}, Types: []string{"tv"}, MinSize: 10,
		Format: "%sn/Season %s/%sn - S%0sE%0e.%ext"})
	media := randBytes(1, 4096)
	a := e.process(e.addIn("tv", "tv", "Some.Show.S01E01.720p.HDTV.x264-GRP", false,
		map[string][]byte{"a.mkv": media, "a.srt": []byte("subs"), "a.nfo": []byte("nfo")}))
	b := e.process(e.addIn("tv", "tv", "Some.Show.S01E02.720p.HDTV.x264-GRP", false, map[string][]byte{"b.mkv": randBytes(2, 4096)}))
	dup := e.process(e.addIn("tv", "tv", "Some.Show.S01E01.PROPER.720p.HDTV.x264-GRP", false, map[string][]byte{"c.mkv": randBytes(3, 4096)}))
	for _, j := range []job.Job{a, b, dup} {
		if j.State != job.Completed {
			t.Fatalf("%s is %s: %s", j.Name, j.State, j.Explanation)
		}
	}
	folder := filepath.Join(e.comp, "tv", "Some Show", "Season 1")
	want := []string{"Some Show - S01E01 (2).mkv", "Some Show - S01E01.mkv", "Some Show - S01E01.nfo", "Some Show - S01E01.srt", "Some Show - S01E02.mkv"}
	if got := relTree(t, folder); !reflect.DeepEqual(got, want) {
		t.Fatalf("season folder holds %v, want %v", got, want)
	}
	if sum := sha256.Sum256(media); tree(t, folder)["Some Show - S01E01.mkv"] != hex.EncodeToString(sum[:]) {
		t.Fatal("the first episode was overwritten or damaged")
	}
	out, err := e.jobs.OutputPath(context.Background(), a.ID)
	if err != nil || out != folder {
		t.Fatalf("output path %q (%v), want %q", out, err, folder)
	}
	// The job's working files are gone once its output is in place.
	if _, err := os.Stat(e.jobDir(a.ID)); !os.IsNotExist(err) {
		t.Errorf("job dir still there: %v", err)
	}
	// Deleting the first job removes its files and leaves the others.
	files, err := e.jobs.OutputFiles(context.Background(), a.ID)
	if err != nil || len(files) != 3 {
		t.Fatalf("output files %v (%v)", files, err)
	}
	if err := storage.RemoveOutputFiles([]string{e.comp}, out, files); err != nil {
		t.Fatal(err)
	}
	if got := relTree(t, folder); !reflect.DeepEqual(got, []string{"Some Show - S01E01 (2).mkv", "Some Show - S01E02.mkv"}) {
		t.Errorf("after the delete the folder holds %v", got)
	}
}

// TestSorterSkipsAPIJobsPublish: a job another tool added through an API is published as it
// always was, unless a sorter opts in.
func TestSorterSkipsAPIJobsPublish(t *testing.T) {
	e := sortedEnv(t, sorting.Sorter{Name: "TV", Enabled: true, Format: "%sn/Season %s/%sn - S%0sE%0e.%ext", MinSize: 10})
	j := e.process(e.addIn("tv", "tv", "Some.Show.S01E01.720p", true, map[string][]byte{"a.mkv": randBytes(1, 2048)}))
	if j.State != job.Completed {
		t.Fatalf("%s: %s", j.State, j.Explanation)
	}
	if got := relTree(t, filepath.Join(e.comp, "tv", "Some.Show.S01E01.720p")); !reflect.DeepEqual(got, []string{"a.mkv"}) {
		t.Errorf("the API job was sorted: %v", got)
	}
	if _, err := os.Stat(filepath.Join(e.comp, "tv", "Some Show")); !os.IsNotExist(err) {
		t.Errorf("a sorted folder exists: %v", err)
	}
}

// TestSorterPublishFoldersOnly: a format that ends in a folder moves every file with its
// place in the tree into it.
func TestSorterPublishFoldersOnly(t *testing.T) {
	e := sortedEnv(t, sorting.Sorter{Name: "Movies", Enabled: true, Types: []string{"movie"}, Format: "%sn (%y)"})
	j := e.process(e.addIn("movies", "movies", "The.Matrix.1999.1080p.BluRay", false,
		map[string][]byte{"matrix.mkv": randBytes(1, 2048), "extras/trailer.mkv": randBytes(2, 1024)}))
	if j.State != job.Completed {
		t.Fatalf("%s: %s", j.State, j.Explanation)
	}
	got := relTree(t, filepath.Join(e.comp, "movies", "The Matrix (1999)"))
	if !reflect.DeepEqual(got, []string{"extras/trailer.mkv", "matrix.mkv"}) {
		t.Errorf("folder holds %v", got)
	}
}

// TestSorterPublishResumes: a run that stopped after placing some files finishes with the same
// plan, without second copies.
func TestSorterPublishResumes(t *testing.T) {
	e := sortedEnv(t, sorting.Sorter{Name: "TV", Enabled: true, Format: "%sn/%sn - S%0sE%0e.%ext", MinSize: 10})
	media := randBytes(1, 4096)
	j := e.addIn("tv", "tv", "Some.Show.S01E01.720p", false, map[string][]byte{"a.mkv": media, "a.srt": []byte("subs")})
	dest := filepath.Join(e.comp, "tv", "Some Show")
	// What the first run left: the plan recorded and the media file in place.
	if err := os.MkdirAll(dest, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "Some Show - S01E01.mkv"), media, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE jobs SET output_files = ? WHERE id = ?`,
			`[{"from":"a.mkv","to":"Some Show - S01E01.mkv"},{"from":"a.srt","to":"Some Show - S01E01.srt"}]`, j.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got := e.process(j); got.State != job.Completed {
		t.Fatalf("%s: %s", got.State, got.Explanation)
	}
	if got := relTree(t, dest); !reflect.DeepEqual(got, []string{"Some Show - S01E01.mkv", "Some Show - S01E01.srt"}) {
		t.Errorf("folder holds %v", got)
	}
}
