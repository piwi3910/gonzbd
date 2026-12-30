package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/par2"
	"github.com/piwi3910/gonzo/internal/par2state"
	"github.com/piwi3910/gonzo/internal/postproc"
	"github.com/piwi3910/gonzo/internal/stages"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/worker"
)

// ppEnv is the real pipeline: a store, the real stages and a supervisor that
// re-execs the test binary as `gonzod repair|extract`.
type ppEnv struct {
	t         *testing.T
	st        *store.Store
	jobs      *job.Repo
	par2      *par2state.Repo
	sup       *worker.Supervisor
	set       *stages.Set
	pipe      *postproc.Pipeline
	inc, comp string
	logs      *bytes.Buffer
}

func newPPEnv(t *testing.T, mod func(*stages.Options)) *ppEnv {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &ppEnv{
		t: t, st: st, jobs: job.NewRepo(st), par2: par2state.NewRepo(st),
		inc: filepath.Join(dir, "incomplete"), comp: filepath.Join(dir, "complete"), logs: &bytes.Buffer{},
	}
	logger := slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	e.sup = worker.NewSupervisor(worker.Options{
		Exe: os.Args[0], Env: []string{"GONZO_TEST_AS_GONZO=1"}, Logger: logger,
		Limits: map[string]int{"repair": 1, "extract": 2},
	})
	so := stages.Options{
		Jobs: e.jobs, Store: st, Par2: e.par2, Supervisor: e.sup,
		IncompleteDir: e.inc, CompleteDir: e.comp, MaxExtractDepth: 1, CleanupArchives: true, Logger: logger,
	}
	if mod != nil {
		mod(&so)
	}
	e.set = stages.New(so)
	e.pipe = postproc.New(postproc.Options{
		Jobs: e.jobs, Store: st, Supervisor: e.sup, Stages: e.set.Stages(), Finalize: e.set.Finalize,
		Backoff: 5 * time.Millisecond, Logger: logger,
	})
	return e
}

// addJob creates a job in the downloading state with its downloaded files in
// the incomplete directory, as the engine leaves it on hand-off.
func (e *ppEnv) addJob(name, password string, nzb []byte, files map[string][]byte) job.Job {
	e.t.Helper()
	ctx := context.Background()
	j, err := e.jobs.Create(ctx, job.NewJob{Name: name, Password: password, NZB: nzb})
	if err != nil {
		e.t.Fatal(err)
	}
	for _, to := range []job.State{job.Queued, job.Downloading} {
		if err := e.jobs.Transition(ctx, j.ID, to, ""); err != nil {
			e.t.Fatal(err)
		}
	}
	dir := e.jobDir(j.ID)
	for n, b := range files {
		writeTo(e.t, dir, n, b)
	}
	return j
}

func (e *ppEnv) jobDir(id string) string { return filepath.Join(e.inc, id) }

func writeTo(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// process runs the pipeline for the job and returns it afterwards.
func (e *ppEnv) process(j job.Job) job.Job {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := e.pipe.Process(ctx, j.ID); err != nil {
		e.t.Fatalf("Process: %v", err)
	}
	got, err := e.jobs.Get(ctx, j.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return got
}

// rerun is what POST /jobs/{id}/postprocess does for a failed job.
func (e *ppEnv) rerun(j job.Job) job.Job {
	e.t.Helper()
	if err := e.jobs.Transition(context.Background(), j.ID, job.Verifying, ""); err != nil {
		e.t.Fatal(err)
	}
	return e.process(j)
}

func (e *ppEnv) attempts(id, stage string) int {
	e.t.Helper()
	as, err := e.pipe.Attempts(context.Background(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	n := 0
	for _, a := range as {
		if a.Stage == stage {
			n++
		}
	}
	return n
}

func (e *ppEnv) stageLog(id, stage string) string {
	e.t.Helper()
	b, err := e.pipe.Log(context.Background(), id, stage)
	if err != nil {
		e.t.Fatal(err)
	}
	return string(b)
}

func (e *ppEnv) visited(id string, s job.State) bool {
	e.t.Helper()
	hs, err := e.jobs.History(context.Background(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, h := range hs {
		if h.To == s {
			return true
		}
	}
	return false
}

// output returns the single published directory.
func (e *ppEnv) output() string {
	e.t.Helper()
	ents, err := os.ReadDir(e.comp)
	if err != nil {
		e.t.Fatal(err)
	}
	if len(ents) != 1 {
		e.t.Fatalf("complete dir has %d entries, want 1", len(ents))
	}
	return filepath.Join(e.comp, ents[0].Name())
}

// tree returns relative path -> sha256 of every file under dir.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p) //nolint:gosec // test output
		if err != nil {
			return err
		}
		h := sha256.Sum256(b)
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(h[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func names(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func fixtureFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../testdata/archives", name)) //nolint:gosec // fixed fixture names
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func randBytes(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // test data
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.UintN(256)) //nolint:gosec // below 256
	}
	return b
}

// par2Release writes three files and a PAR2 set (recovery blocks over two
// volume files) into the job's directory and returns the original contents.
func par2Release(t *testing.T, dir string, recoveryBlocks int) map[string][]byte {
	t.Helper()
	orig := map[string][]byte{
		"movie.part.bin": randBytes(1, 40000),
		"extras.bin":     randBytes(2, 23000),
		"readme.txt":     randBytes(3, 5000),
	}
	var paths []string
	for n, b := range orig {
		writeTo(t, dir, n, b)
		paths = append(paths, filepath.Join(dir, n))
	}
	sort.Strings(paths)
	err := par2.Create(par2.CreateOptions{
		Files: paths, SliceSize: 4096, RecoveryBlocks: recoveryBlocks, Volumes: 2, OutDir: dir, BaseName: "release",
	}, par2.ReferenceGF16)
	if err != nil {
		t.Fatal(err)
	}
	return orig
}

func damage(t *testing.T, path string, offsets ...int) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range offsets {
		b[o] ^= 0xa5
	}
	if err := os.WriteFile(path, b, 0o600); err != nil { //nolint:gosec // test file
		t.Fatal(err)
	}
}

func wantTree(t *testing.T, got string, orig map[string][]byte) {
	t.Helper()
	have := tree(t, got)
	if len(have) != len(orig) {
		t.Fatalf("output has %v, want %d files %v", names(have), len(orig), keys(orig))
	}
	for n, b := range orig {
		h := sha256.Sum256(b)
		if have[n] != hex.EncodeToString(h[:]) {
			t.Fatalf("%s differs from the original (output files %v)", n, names(have))
		}
	}
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestPar2RepairAndRename (GONZBD-45.1, GONZBD-46.1): a damaged, partly
// obfuscated release is repaired by the repair worker and the output is byte
// identical to the source files with their original names.
// Fails if: the repair stage is skipped or runs outside the worker, repair
// does not restore content, obfuscated names are not restored from the PAR2
// metadata, or the PAR2 files leak into the output with cleanup on.
func TestPar2RepairAndRename(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	e := newPPEnv(t, nil)
	j := e.addJob("Damaged.Release", "", nil, nil)
	dir := e.jobDir(j.ID)
	orig := par2Release(t, dir, 8)

	damage(t, filepath.Join(dir, "movie.part.bin"), 100, 9000, 30000) // three slices
	if err := os.Rename(filepath.Join(dir, "extras.bin"), filepath.Join(dir, "a1b2c3d4e5")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "readme.txt")); err != nil { // missing entirely
		t.Fatal(err)
	}

	got := e.process(j)
	if got.State != job.Completed {
		t.Fatalf("state %s: %s\nstage log: %s", got.State, got.Explanation, e.stageLog(j.ID, "repair"))
	}
	wantTree(t, e.output(), orig)
	if n := e.sup.HighWater("repair"); n < 1 {
		t.Fatalf("no repair worker ran (high-water %d)", n)
	}
	if !e.visited(j.ID, job.Repairing) {
		t.Fatal("job never entered repairing")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("job directory still exists after publish: %v", err)
	}
}

// TestHealthyJobSkipsRepair (GONZBD-46.2): inline verification proved the job
// healthy, so no file is verified again and no repair worker starts, even
// when an obfuscated name has to be restored.
// Fails if: Verify ignores par2state.Healthy, a repair worker is started for
// a healthy job, or the obfuscated name is not restored.
func TestHealthyJobSkipsRepair(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	e := newPPEnv(t, nil)
	j := e.addJob("Healthy.Release", "", nil, nil)
	dir := e.jobDir(j.ID)
	orig := par2Release(t, dir, 4)
	if err := os.Rename(filepath.Join(dir, "extras.bin"), filepath.Join(dir, "x9y8z7")); err != nil {
		t.Fatal(err)
	}
	if err := e.par2.Save(context.Background(), j.ID, par2state.State{
		HasPar2: true, InlineComplete: true, TotalBlocks: 20, RecoveryAvailable: 4,
	}); err != nil {
		t.Fatal(err)
	}

	got := e.process(j)
	if got.State != job.Completed {
		t.Fatalf("state %s: %s", got.State, got.Explanation)
	}
	wantTree(t, e.output(), orig)
	if n := e.sup.HighWater("repair"); n != 0 {
		t.Fatalf("a repair worker started for a healthy job (high-water %d)", n)
	}
	if e.visited(j.ID, job.Repairing) {
		t.Fatal("a healthy job entered repairing")
	}
	if l := e.stageLog(j.ID, "verify"); !strings.Contains(l, "verified inline") {
		t.Fatalf("verify log does not say it verified inline: %q", l)
	}
}

// TestInlineHintRepairsWithoutVerifyPass: the download's inline verification
// left a per-slice report for a damaged release, so the verify stage starts no
// worker and the repair worker completes the verification from the report
// instead of reading every file, then restores the release byte for byte.
// Fails if: a verify worker is run in spite of the report, the repair does not
// use the report, a bad slice the report marks good is not rebuilt, or the
// output differs from the source files.
func TestInlineHintRepairsWithoutVerifyPass(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	e := newPPEnv(t, nil)
	j := e.addJob("Hinted.Release", "", nil, nil)
	dir := e.jobDir(j.ID)
	orig := par2Release(t, dir, 8)
	damage(t, filepath.Join(dir, "movie.part.bin"), 100, 9000, 30000)
	if err := os.Remove(filepath.Join(dir, "readme.txt")); err != nil {
		t.Fatal(err)
	}
	set, err := par2.ParseDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	in := par2.NewInline(set)
	for _, f := range set.RecoveryFiles() {
		b, err := os.ReadFile(filepath.Join(dir, f.Name)) //nolint:gosec // test file
		if err != nil {
			continue // the missing file is never fed: its slices stay incomplete
		}
		if err := in.FeedByName(f.Name, 0, b); err != nil {
			t.Fatal(err)
		}
	}
	hint := in.Result()
	if hint.Damaged == 0 || hint.Incomplete == 0 {
		t.Fatalf("setup: report %+v", hint)
	}
	if err := e.par2.Save(context.Background(), j.ID, par2state.State{
		HasPar2: true, InlineComplete: true, TotalBlocks: set.BlockCount(), BadBlocks: hint.Damaged + hint.Incomplete,
		RecoveryAvailable: 8, Inline: &hint,
	}); err != nil {
		t.Fatal(err)
	}

	got := e.process(j)
	if got.State != job.Completed {
		t.Fatalf("state %s: %s\nstage log: %s", got.State, got.Explanation, e.stageLog(j.ID, "repair"))
	}
	wantTree(t, e.output(), orig)
	if l := e.stageLog(j.ID, "verify"); !strings.Contains(l, "verified inline") {
		t.Fatalf("verify log %q does not say it used the inline report", l)
	}
	if l := e.stageLog(j.ID, "repair"); !strings.Contains(l, "completing the inline verification") || strings.Contains(l, "verifying ") {
		t.Fatalf("repair log %q: want the inline report used, not a full verify", l)
	}
	if n := e.attempts(j.ID, "repair"); n != 1 {
		t.Fatalf("repair attempts %d, want 1", n)
	}
}

// TestRepairFailureKeepsFiles (GONZBD-46.3): too few recovery blocks fail the
// job with the explanation and keep every file for a re-run.
// Fails if: the failure is retried as if transient, the explanation loses the
// block counts, or files are removed or published.
func TestRepairFailureKeepsFiles(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	e := newPPEnv(t, nil)
	j := e.addJob("Hopeless.Release", "", nil, nil)
	dir := e.jobDir(j.ID)
	par2Release(t, dir, 2)
	damage(t, filepath.Join(dir, "movie.part.bin"), 10, 5000, 9000, 13000, 20000) // five slices, two recovery blocks
	before := tree(t, dir)

	got := e.process(j)
	if got.State != job.Failed {
		t.Fatalf("state %s, want failed", got.State)
	}
	if !strings.Contains(got.Explanation, "blocks are damaged or missing but only 2 recovery blocks are available") {
		t.Fatalf("explanation %q does not carry the tool's explanation", got.Explanation)
	}
	after := tree(t, dir)
	if len(after) != len(before) {
		t.Fatalf("files changed: before %v after %v", names(before), names(after))
	}
	for n, h := range before {
		if after[n] != h {
			t.Fatalf("%s was modified by a failed repair", n)
		}
	}
	if ents, _ := os.ReadDir(e.comp); len(ents) != 0 {
		t.Fatalf("a failed job published output: %v", ents)
	}
	if n := e.attempts(j.ID, "repair"); n != 1 {
		t.Fatalf("repair attempts %d, want 1 (an unrecoverable set is not retried)", n)
	}
}

// matrixRow is one fixture of docs/archive-formats.md as a downloaded job.
type matrixRow struct {
	name     string
	files    []string // every file of the set
	password string
}

func supportedRows() []matrixRow {
	return []matrixRow{
		{"rar5-single", []string{"rar5-single.rar"}, ""},
		{"rar5-stored", []string{"rar5-stored.rar"}, ""},
		{"rar5-solid", []string{"rar5-solid.rar"}, ""},
		{"rar5-multivolume", []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"}, ""},
		{"rar5-encrypted-data", []string{"rar5-enc-data.rar"}, "secret-pass"},
		{"rar5-encrypted-headers", []string{"rar5-enc-headers.rar"}, "secret-pass"},
		{"rar5-recovery-record", []string{"rar5-recovery.rar"}, ""},
		{"rar4-single", []string{"rar4-single.rar"}, ""},
		{"rar4-solid", []string{"rar4-solid.rar"}, ""},
		{"rar4-multivolume", []string{"rar4-multivolume.rar", "rar4-multivolume.r00", "rar4-multivolume.r01"}, ""},
		{"rar4-encrypted-data", []string{"rar4-enc-data.rar"}, "secret-pass"},
		{"rar4-encrypted-headers", []string{"rar4-enc-headers.rar"}, "secret-pass"},
		{"rar4-recovery-record", []string{"rar4-recovery.rar"}, ""},
		{"zip-stored", []string{"zip-stored.zip"}, ""},
		{"zip-deflate", []string{"zip-deflate.zip"}, ""},
		{"zip-zip64", []string{"zip-zip64.zip"}, ""},
		{"zip-bzip2", []string{"zip-method-bzip2.zip"}, ""},
		{"zip-lzma", []string{"zip-method-lzma.zip"}, ""},
		{"zip-zstd", []string{"zip-method-zstd.zip"}, ""},
		{"zip-xz", []string{"zip-method-xz.zip"}, ""},
		{"zip-zipcrypto-deflate", []string{"zip-encrypted.zip"}, "secret-pass"},
		{"zip-zipcrypto-stored", []string{"zip-zipcrypto-stored.zip"}, "secret-pass"},
		{"zip-aes-128", []string{"zip-aes-128.zip"}, "secret-pass"},
		{"zip-aes-192", []string{"zip-aes-192.zip"}, "secret-pass"},
		{"zip-aes-256", []string{"zip-aes-256.zip"}, "secret-pass"},
		{"7z-single", []string{"7z-single.7z"}, ""},
		{"7z-multivolume", []string{"7z-multivolume.7z.001", "7z-multivolume.7z.002", "7z-multivolume.7z.003"}, ""},
		{"7z-encrypted-data", []string{"7z-enc-data.7z"}, "secret-pass"},
		{"7z-encrypted-headers", []string{"7z-enc-headers.7z"}, "secret-pass"},
		{"tar-plain", []string{"tar-plain.tar"}, ""},
		{"tar-gzip", []string{"tar-gzip.tar.gz"}, ""},
		{"tar-xz", []string{"tar-xz.tar.xz"}, ""},
		{"tar-bzip2", []string{"tar-bzip2.tar.bz2"}, ""},
		{"tar-zstd", []string{"tar-zstd.tar.zst"}, ""},
	}
}

func fixtureFiles(t *testing.T, names ...string) map[string][]byte {
	t.Helper()
	m := map[string][]byte{}
	for _, n := range names {
		m[n] = fixtureFile(t, n)
	}
	return m
}

// TestExtractionMatrixPipeline (GONZBD-50.3): every supported archive of the
// matrix extracts through the extract stage into a published tree equal to
// the source files, with the archives left out; a plain-file job never starts
// an extract worker or enters extracting.
// Fails if: discovery misses a first volume or treats a later volume as a
// first one, a row is not extracted, archives leak into the output, or a job
// without archives runs the extract stage.
func TestExtractionMatrixPipeline(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	for _, row := range supportedRows() {
		t.Run(row.name, func(t *testing.T) {
			e := newPPEnv(t, nil)
			j := e.addJob("Matrix "+row.name, row.password, nil, fixtureFiles(t, row.files...))
			got := e.process(j)
			if got.State != job.Completed {
				t.Fatalf("state %s: %s\nlog: %s", got.State, got.Explanation, e.stageLog(j.ID, "extract"))
			}
			have := tree(t, e.output())
			if len(have) != len(want) {
				t.Fatalf("output files %v, want %d files", names(have), len(want))
			}
			for n, h := range want {
				if have[n] != h {
					t.Fatalf("%s: checksum differs from the fixture source (output %v)", n, names(have))
				}
			}
		})
	}

	t.Run("plain files", func(t *testing.T) {
		e := newPPEnv(t, nil)
		files := map[string][]byte{"movie.mkv": randBytes(7, 30000), "movie.nfo": []byte("info")}
		j := e.addJob("Plain.Release", "", nil, files)
		if got := e.process(j); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		wantTree(t, e.output(), files)
		if n := e.sup.HighWater("extract"); n != 0 {
			t.Fatalf("an extract worker ran for a plain-file job (high-water %d)", n)
		}
		if e.visited(j.ID, job.Extracting) {
			t.Fatal("a plain-file job entered extracting")
		}
	})

	t.Run("unsupported fails clearly", func(t *testing.T) {
		e := newPPEnv(t, nil)
		j := e.addJob("Split.Zip", "", nil, fixtureFiles(t, "zip-method-deflate64.zip"))
		got := e.process(j)
		if got.State != job.Failed || !strings.Contains(got.Explanation, "cannot be extracted") {
			t.Fatalf("state %s explanation %q, want failed with a clear reason", got.State, got.Explanation)
		}
	})
}

// TestSelfExtractingRARPipeline: a job whose release is a self-extracting RAR
// (an .exe with the archive behind its stub) is extracted by the extract stage
// without running the stub, and the .exe stays out of the output with the other
// archives. Fails if discovery skips the .exe, the stub is published, or the
// extracted files differ from the sources.
func TestSelfExtractingRARPipeline(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	e := newPPEnv(t, nil)
	stub := append([]byte("MZ"), bytes.Repeat([]byte{0x90}, 50000)...)
	files := map[string][]byte{"Release.Setup.exe": append(stub, fixtureFile(t, "rar5-single.rar")...)}
	j := e.addJob("Sfx.Release", "", nil, files)
	got := e.process(j)
	if got.State != job.Completed {
		t.Fatalf("state %s: %s\nlog: %s", got.State, got.Explanation, e.stageLog(j.ID, "extract"))
	}
	have := tree(t, e.output())
	if len(have) != len(want) {
		t.Fatalf("output files %v, want %d files and no stub", names(have), len(want))
	}
	for n, h := range want {
		if have[n] != h {
			t.Fatalf("%s: checksum differs from the fixture source (output %v)", n, names(have))
		}
	}
}

// TestSplitZIPPipeline: spanned (.z01, .z02, .zip), password-protected spanned
// and byte-split (.zip.001, ...) archives are found as one set by discovery and
// extracted, the parts stay out of the output, and a set with a part missing
// fails the job as a missing volume. Fails if a part is taken for an archive of
// its own, discovery misses the set, or the parts leak into the output.
func TestSplitZIPPipeline(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	want["big.bin"] = "0937e426c1b97cc09ee8259b4ce241fca7fd3272b5dff2b1afdaf296f0578134"
	for _, row := range []struct {
		name, password string
		files          []string
	}{
		{"spanned", "", []string{"zip-split-tree.z01", "zip-split-tree.z02", "zip-split-tree.zip"}},
		{"spanned-encrypted", "secret-pass", []string{"zip-split-enc.z01", "zip-split-enc.z02", "zip-split-enc.zip"}},
		{"byte-split", "", []string{"zip-bytesplit.zip.001", "zip-bytesplit.zip.002", "zip-bytesplit.zip.003"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			e := newPPEnv(t, nil)
			j := e.addJob("Split "+row.name, row.password, nil, fixtureFiles(t, row.files...))
			got := e.process(j)
			if got.State != job.Completed {
				t.Fatalf("state %s: %s\nlog: %s", got.State, got.Explanation, e.stageLog(j.ID, "extract"))
			}
			have := tree(t, e.output())
			if len(have) != len(want) {
				t.Fatalf("output files %v, want %d files", names(have), len(want))
			}
			for n, h := range want {
				if have[n] != h {
					t.Fatalf("%s differs from the source (output %v)", n, names(have))
				}
			}
		})
	}
	t.Run("a part missing", func(t *testing.T) {
		e := newPPEnv(t, nil)
		j := e.addJob("Split.Gap", "", nil, fixtureFiles(t, "zip-split-tree.z01", "zip-split-tree.zip"))
		got := e.process(j)
		if got.State != job.Failed {
			t.Fatalf("state %s, want failed for a set with a part missing", got.State)
		}
	})
}

// zipOf builds a stored zip holding the given entries.
func zipOf(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	var ns []string
	for n := range entries {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	for _, n := range ns {
		f, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(entries[n]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestNestedArchiveDepth (GONZBD-50.4): archives inside an extracted archive
// are extracted only up to max_extract_depth; deeper ones are published as
// they are.
// Fails if: depth is ignored (always or never extracts nested archives) or a
// nested archive that was extracted is published next to its content.
func TestNestedArchiveDepth(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	inner := fixtureFile(t, "rar5-single.rar")
	mid := zipOf(t, map[string][]byte{"inner.rar": inner})
	outer := zipOf(t, map[string][]byte{"mid.zip": mid})

	for _, tc := range []struct {
		depth int
		files []string // expected output file names (or "*" for the matrix tree)
	}{
		{0, []string{"mid.zip"}},
		{1, []string{"inner.rar"}},
		{2, nil},
	} {
		t.Run("depth"+strconv.Itoa(tc.depth), func(t *testing.T) {
			e := newPPEnv(t, func(o *stages.Options) { o.MaxExtractDepth = tc.depth })
			j := e.addJob("Nested", "", nil, map[string][]byte{"outer.zip": outer})
			if got := e.process(j); got.State != job.Completed {
				t.Fatalf("state %s: %s", got.State, got.Explanation)
			}
			have := tree(t, e.output())
			if tc.files != nil {
				if strings.Join(names(have), ",") != strings.Join(tc.files, ",") {
					t.Fatalf("depth %d output %v, want %v", tc.depth, names(have), tc.files)
				}
				return
			}
			if len(have) != len(want) {
				t.Fatalf("depth %d output %v, want the fully extracted tree", tc.depth, names(have))
			}
			for n, h := range want {
				if have[n] != h {
					t.Fatalf("%s differs after full extraction", n)
				}
			}
		})
	}
}

// TestExtractionFailureKeepsSources (GONZBD-50.5): a damaged archive fails the
// job with a plain message and leaves the source archive in place.
// Fails if: sources are deleted or published on failure, the failure is
// retried, or the message hides that the archive is damaged.
func TestExtractionFailureKeepsSources(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	e := newPPEnv(t, nil)
	bad := fixtureFile(t, "rar5-single.rar")[:15000]
	j := e.addJob("Broken.Archive", "", nil, map[string][]byte{"broken.rar": bad, "broken.nfo": []byte("hello")})
	got := e.process(j)
	if got.State != job.Failed {
		t.Fatalf("state %s, want failed", got.State)
	}
	if !strings.Contains(got.Explanation, "the archive is damaged (broken.rar)") {
		t.Fatalf("explanation %q", got.Explanation)
	}
	dir := e.jobDir(j.ID)
	b, err := os.ReadFile(filepath.Join(dir, "broken.rar")) //nolint:gosec // test file
	if err != nil || !bytes.Equal(b, bad) {
		t.Fatalf("source archive was not kept intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "broken.nfo")); err != nil {
		t.Fatalf("other downloaded file was not kept: %v", err)
	}
	if ents, _ := os.ReadDir(e.comp); len(ents) != 0 {
		t.Fatalf("a failed job published output: %v", ents)
	}
	if n := e.attempts(j.ID, "extract"); n != 1 {
		t.Fatalf("extract attempts %d, want 1", n)
	}
}

// nzbWithMeta inserts <meta type="password"> into a generated NZB.
func nzbWithMeta(t *testing.T, pw string) []byte {
	t.Helper()
	rel := nntptest.GenerateRelease(1, nntptest.ReleaseSpec{Name: "m", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 100}}})
	s := strings.Replace(string(rel.NZB), `<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">`,
		`<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><head><meta type="password">`+pw+`</meta></head>`, 1)
	if s == string(rel.NZB) {
		t.Fatal("meta not inserted")
	}
	return []byte(s)
}

// TestArchivePasswords (GONZBD-51.1): a password from each source extracts
// the encrypted archives, and explicit input wins over the name and the NZB.
// Fails if: a source is not consulted, the precedence is not explicit > name >
// meta, or the "{{password}}" part leaks into the output name.
func TestArchivePasswords(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	const right = "secret-pass"
	want := sums(t)
	for _, archive := range []string{"rar5-enc-data.rar", "rar5-enc-headers.rar", "rar4-enc-data.rar", "rar4-enc-headers.rar"} {
		for _, tc := range []struct {
			name, jobName, explicit string
			nzb                     []byte
		}{
			{"explicit", "Pw.Explicit", right, nil},
			{"name", "Pw.Name{{" + right + "}}", "", nil},
			{"meta", "Pw.Meta", "", nzbWithMeta(t, right)},
			{"explicit beats name and meta", "Pw.All{{wrong-from-name}}", right, nzbWithMeta(t, "wrong-from-meta")},
			{"name beats meta", "Pw.NameMeta{{" + right + "}}", "", nzbWithMeta(t, "wrong-from-meta")},
		} {
			t.Run(archive+"/"+tc.name, func(t *testing.T) {
				e := newPPEnv(t, nil)
				j := e.addJob(tc.jobName, tc.explicit, tc.nzb, fixtureFiles(t, archive))
				got := e.process(j)
				if got.State != job.Completed {
					t.Fatalf("state %s: %s", got.State, got.Explanation)
				}
				out := e.output()
				if strings.Contains(filepath.Base(out), "{{") {
					t.Fatalf("output name %q still carries the password", filepath.Base(out))
				}
				have := tree(t, out)
				for n, h := range want {
					if have[n] != h {
						t.Fatalf("%s differs or is missing (output %v)", n, names(have))
					}
				}
				if strings.Contains(e.logs.String(), right) || strings.Contains(e.stageLog(j.ID, "extract"), right) {
					t.Fatal("the password appears in the logs")
				}
			})
		}
	}
}

// TestWrongPasswordExplained (GONZBD-51.2): a wrong or missing password fails
// the job in plain words, and no password reaches a log or the explanation.
// Fails if: the wrong and missing cases are not told apart, the job is
// retried, or any password text is found in the captured logs or explanation.
func TestWrongPasswordExplained(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	const wrong = "hunter2-wrong-0xC0FFEE"
	for _, tc := range []struct{ name, password, want string }{
		{"wrong", wrong, "the archive password is wrong"},
		{"missing", "", "the archive needs a password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newPPEnv(t, nil)
			j := e.addJob("Pw.Bad", tc.password, nil, fixtureFiles(t, "rar5-enc-data.rar"))
			got := e.process(j)
			if got.State != job.Failed || !strings.Contains(got.Explanation, tc.want) {
				t.Fatalf("state %s explanation %q, want failed with %q", got.State, got.Explanation, tc.want)
			}
			stageLog := e.stageLog(j.ID, "extract")
			for what, text := range map[string]string{"explanation": got.Explanation, "stage log": stageLog, "process log": e.logs.String()} {
				if strings.Contains(text, wrong) {
					t.Fatalf("the password leaked into the %s: %q", what, text)
				}
			}
			if n := e.attempts(j.ID, "extract"); n != 1 {
				t.Fatalf("extract attempts %d, want 1", n)
			}
			if _, err := os.Stat(filepath.Join(e.jobDir(j.ID), "rar5-enc-data.rar")); err != nil {
				t.Fatalf("source archive not kept: %v", err)
			}
		})
	}
}

// TestCleanupAfterPublishOnly (GONZBD-52.1): archives and PAR2 files leave the
// job only after the output was published; a failed publish keeps them, and
// with cleanup disabled they are published too.
// Fails if: anything is deleted before the publish succeeded, a re-run lacks
// the archives, or cleanup=false still drops them.
func TestCleanupAfterPublishOnly(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	var failPublish atomic.Bool
	failPublish.Store(true)
	mod := func(o *stages.Options) {
		o.Publish.BeforeCommit = func(string) error {
			if failPublish.Load() {
				return os.ErrPermission
			}
			return nil
		}
	}
	e := newPPEnv(t, mod)
	j := e.addJob("Cleanup.Release", "", nil, fixtureFiles(t, "rar5-single.rar"))
	got := e.process(j)
	if got.State != job.Failed {
		t.Fatalf("state %s, want failed while publishing is broken", got.State)
	}
	dir := e.jobDir(j.ID)
	if _, err := os.Stat(filepath.Join(dir, "rar5-single.rar")); err != nil {
		t.Fatalf("archive deleted although publishing failed: %v", err)
	}
	if ents, _ := os.ReadDir(e.comp); len(ents) != 0 {
		t.Fatalf("output exists after a failed publish: %v", ents)
	}

	failPublish.Store(false)
	if got := e.rerun(j); got.State != job.Completed {
		t.Fatalf("re-run state %s: %s", got.State, got.Explanation)
	}
	have := tree(t, e.output())
	if _, ok := have["rar5-single.rar"]; ok {
		t.Fatal("the archive was published although cleanup is on")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("job directory not removed after publish: %v", err)
	}

	t.Run("cleanup off", func(t *testing.T) {
		e := newPPEnv(t, func(o *stages.Options) { o.CleanupArchives = false })
		files := fixtureFiles(t, "rar5-single.rar")
		j := e.addJob("Keep.Archives", "", nil, files)
		if got := e.process(j); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		have := tree(t, e.output())
		if _, ok := have["rar5-single.rar"]; !ok {
			t.Fatalf("archive missing with cleanup off: %v", names(have))
		}
		if _, ok := have["a.bin"]; !ok {
			t.Fatalf("extracted files missing: %v", names(have))
		}
	})
}

// TestWorkerProgressReported (GONZBD-141): the verify, repair and extract
// workers report how far they are while they run, and the main process gets
// it through stages.Options.OnProgress.
// Fails if: a worker only reports at its end, a stage's report carries the
// wrong stage name or goes down, or a stage never reaches its end.
func TestWorkerProgressReported(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	type report struct {
		stage string
		f     float64
	}
	var mu sync.Mutex
	var reports []report
	e := newPPEnv(t, func(so *stages.Options) {
		so.OnProgress = func(_ job.Job, stage string, f float64) {
			mu.Lock()
			reports = append(reports, report{stage, f})
			mu.Unlock()
		}
	})
	j := e.addJob("Progress.Release", "", nil, nil)
	dir := e.jobDir(j.ID)
	orig := par2Release(t, dir, 8)
	damage(t, filepath.Join(dir, "movie.part.bin"), 100, 9000) // two slices to repair
	orig["Progress.zip"] = zipOf(t, map[string][]byte{"inside.bin": randBytes(9, 300000)})
	writeTo(t, dir, "Progress.zip", orig["Progress.zip"])

	got := e.process(j)
	if got.State != job.Completed {
		t.Fatalf("state %s: %s", got.State, got.Explanation)
	}
	mu.Lock()
	defer mu.Unlock()
	last := map[string]float64{}
	for _, r := range reports {
		if r.f < last[r.stage] {
			t.Fatalf("%s went back from %v to %v (%v)", r.stage, last[r.stage], r.f, reports)
		}
		last[r.stage] = r.f
	}
	for _, st := range []string{"verify", "repair", "extract"} {
		if last[st] != 1 {
			t.Fatalf("%s ended at %v, want 1 (reports %v)", st, last[st], reports)
		}
	}
	if len(reports) > 40 {
		t.Fatalf("%d reports for a small job: they are not coalesced", len(reports))
	}
}

// TestNestedTarDepth: tar and 7z archives inside an archive follow
// max_extract_depth like any other nested archive, and the extracted nested
// archive is not published next to its content.
// Fails if: depth is ignored for them, or a nested archive that was extracted
// stays in the output.
func TestNestedTarDepth(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	inner := fixtureFile(t, "tar-gzip.tar.gz")
	mid := zipOf(t, map[string][]byte{"inner.tar.gz": inner})
	outer := zipOf(t, map[string][]byte{"mid.zip": mid})
	for _, tc := range []struct {
		depth int
		files []string // expected output file names; nil is the full tree
	}{
		{0, []string{"mid.zip"}},
		{1, []string{"inner.tar.gz"}},
		{2, nil},
	} {
		t.Run("depth"+strconv.Itoa(tc.depth), func(t *testing.T) {
			e := newPPEnv(t, func(o *stages.Options) { o.MaxExtractDepth = tc.depth })
			j := e.addJob("Nested.Tar", "", nil, map[string][]byte{"outer.zip": outer})
			if got := e.process(j); got.State != job.Completed {
				t.Fatalf("state %s: %s", got.State, got.Explanation)
			}
			have := tree(t, e.output())
			if tc.files != nil {
				if strings.Join(names(have), ",") != strings.Join(tc.files, ",") {
					t.Fatalf("depth %d output %v, want %v", tc.depth, names(have), tc.files)
				}
				return
			}
			if len(have) != len(want) {
				t.Fatalf("depth %d output %v, want the fully extracted tree", tc.depth, names(have))
			}
			for n, h := range want {
				if have[n] != h {
					t.Fatalf("%s differs after full extraction", n)
				}
			}
		})
	}
}

// TestWrongPassword7zExplained: a wrong or missing 7z password fails the job
// in plain words, as for RAR, and the password reaches no log.
func TestWrongPassword7zExplained(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	const wrong = "hunter2-wrong-0xC0FFEE"
	for _, tc := range []struct{ name, password, want string }{
		{"wrong", wrong, "the archive password is wrong"},
		{"missing", "", "the archive needs a password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newPPEnv(t, nil)
			j := e.addJob("Pw.Bad7z", tc.password, nil, fixtureFiles(t, "7z-enc-headers.7z"))
			got := e.process(j)
			if got.State != job.Failed || !strings.Contains(got.Explanation, tc.want) {
				t.Fatalf("state %s explanation %q, want failed with %q", got.State, got.Explanation, tc.want)
			}
			for what, text := range map[string]string{"explanation": got.Explanation, "stage log": e.stageLog(j.ID, "extract"), "process log": e.logs.String()} {
				if strings.Contains(text, wrong) {
					t.Fatalf("the password leaked into the %s", what)
				}
			}
		})
	}
}
