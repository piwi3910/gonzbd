package engine

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/par2"
	"github.com/piwi3910/gonzo/internal/par2state"
)

const testSlice = 40_000

type p2File struct {
	name string
	size int
}

// p2Release is a release with a PAR2 set built from the original data.
type p2Release struct {
	rel     nntptest.Release
	ids     map[string][]string // file name -> message ids in order
	vols    []string            // recovery volume names
	index   string
	orig    map[string][]byte
	damaged map[string]bool // files whose posted content differs from orig
}

// newP2Release creates data files, protects them with PAR2 (one volume per
// entry of volBlocks) and builds a release from the files. corrupt, when set,
// may alter a data file's bytes after the PAR2 set was made (so the posted
// file is damaged); obfuscate renames the posted data files.
func newP2Release(t testing.TB, seed int64, files []p2File, volBlocks []int, artSize int,
	corrupt func(name string, data []byte), obfuscate func(string) string) p2Release {
	t.Helper()
	dir := t.TempDir()
	rng := rand.New(rand.NewPCG(uint64(seed), 7)) //nolint:gosec // test data
	var paths []string
	orig := map[string][]byte{}
	for _, f := range files {
		b := make([]byte, f.size)
		for i := range b {
			b[i] = byte(rng.IntN(256)) //nolint:gosec // value is below 256
		}
		if err := os.WriteFile(filepath.Join(dir, f.name), b, 0o644); err != nil { //nolint:gosec // test
			t.Fatal(err)
		}
		paths = append(paths, filepath.Join(dir, f.name))
		orig[f.name] = b
	}
	total := 0
	for _, n := range volBlocks {
		total += n
	}
	pdir := t.TempDir()
	if err := par2.Create(par2.CreateOptions{
		Files: paths, SliceSize: testSlice, RecoveryBlocks: total, VolumeBlocks: volBlocks,
		OutDir: pdir, BaseName: "rel",
	}, par2.ReferenceGF16); err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(pdir)
	if err != nil {
		t.Fatal(err)
	}
	pr := p2Release{orig: orig, damaged: map[string]bool{}, ids: map[string][]string{}}
	var specs []nntptest.FileSpec
	for _, f := range files {
		data := bytes.Clone(orig[f.name])
		if corrupt != nil {
			corrupt(f.name, data)
			pr.damaged[f.name] = !bytes.Equal(data, orig[f.name])
		}
		name := f.name
		if obfuscate != nil {
			name = obfuscate(name)
		}
		specs = append(specs, nntptest.FileSpec{Name: name, Data: data})
	}
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join(pdir, e.Name())) //nolint:gosec // test
		if err != nil {
			t.Fatal(err)
		}
		specs = append(specs, nntptest.FileSpec{Name: e.Name(), Data: b})
		if _, _, ok := par2.ParseVolumeName(e.Name()); ok {
			pr.vols = append(pr.vols, e.Name())
		} else {
			pr.index = e.Name()
		}
	}
	pr.rel = nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{Name: "rel", Files: specs, ArticleSize: artSize})
	docs, err := nzb.Open("x.nzb", bytes.NewReader(pr.rel.NZB))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		for _, f := range d.Files {
			for _, s := range f.Segments {
				pr.ids[f.Filename] = append(pr.ids[f.Filename], s.MessageID)
			}
		}
	}
	return pr
}

func (p p2Release) bodyCount(srv *nntptest.Server, name string) int {
	n := 0
	st := srv.Stats().BodyRequests
	for _, id := range p.ids[name] {
		n += st[id]
	}
	return n
}

func (p p2Release) volRequests(srv *nntptest.Server) map[string]int {
	out := map[string]int{}
	for _, v := range p.vols {
		if n := p.bodyCount(srv, v); n > 0 {
			out[v] = n
		}
	}
	return out
}

// flip damages one byte at off.
func flip(data []byte, off int) { data[off] ^= 0xFF }

// p2Env is an engine with a par2 recorder and a hand-off capture.
type p2Env struct {
	v      *env
	e      *Engine
	handed chan par2state.State
	repo   *par2state.Repo
}

func newP2Env(t *testing.T, v *env, mod func(*Options)) *p2Env {
	pe := &p2Env{v: v, handed: make(chan par2state.State, 1), repo: par2state.NewRepo(v.st)}
	pe.e = v.engine(func(o *Options) {
		o.Par2State = pe.repo
		o.OnDownloaded = func(ctx context.Context, id string) {
			st, err := pe.repo.Load(ctx, id)
			if err != nil {
				t.Errorf("no par2 state at hand-off: %v", err)
			}
			pe.handed <- st
		}
		if mod != nil {
			mod(o)
		}
	})
	return pe
}

func (pe *p2Env) wait(t *testing.T, id string) par2state.State {
	t.Helper()
	select {
	case st := <-pe.handed:
		return st
	case <-time.After(30 * time.Second):
		j := pe.v.state(id)
		t.Fatalf("no hand-off; job %s: %s", j.State, j.Explanation)
	}
	return par2state.State{}
}

func serversFor(v *env, t *testing.T, rel nntptest.Release, o nntptest.Options, slots int, wrap func(dl.Fetcher) dl.Fetcher) *nntptest.Server {
	o.Articles = rel.Articles
	srv := nntptest.NewServer(t, o)
	var f dl.Fetcher = newConnFetcher(t, srv.Addr(), slots)
	if wrap != nil {
		f = wrap(f)
	}
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: slots, Fetcher: f})
	return srv
}

func slicesOf(size int) int { return (size + testSlice - 1) / testSlice }

var threeFiles = []p2File{{"a.bin", 250_000}, {"b.bin", 170_000}, {"c.bin", 333_333}}

func totalSlices(files []p2File) int {
	n := 0
	for _, f := range files {
		n += slicesOf(f.size)
	}
	return n
}

// TestInlinePar2Verify: GONZBD-98 (1). A healthy release with a PAR2 set
// reaches the hand-off already proven healthy, with no recovery volume
// fetched and no data file read back (only the index is parsed).
// Fails if: inline verification is not fed from the decode path, the state
// is recorded after the hand-off, recovery volumes are fetched anyway, or a
// verification pass re-reads the downloaded files.
func TestInlinePar2Verify(t *testing.T) {
	v := newEnv(t)
	pr := newP2Release(t, 71, threeFiles, []int{2, 4, 8}, 30_000, nil, nil)
	srv := serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
	j := v.submit("healthy", pr.rel)
	var mu sync.Mutex
	var read []string
	pe := newP2Env(t, v, nil)
	pe.e.par2Parse = func(paths ...string) (*par2.Set, error) {
		mu.Lock()
		read = append(read, paths...)
		mu.Unlock()
		return par2.ParseFiles(paths...)
	}
	v.start(pe.e)
	st := pe.wait(t, j.ID)
	if !st.Healthy() || st.BadBlocks != 0 || !st.InlineComplete {
		t.Fatalf("state %+v, want healthy and inline complete", st)
	}
	if st.TotalBlocks != totalSlices(threeFiles) || st.RecoveryAvailable != 14 || st.RecoveryFetched != 0 {
		t.Fatalf("state %+v: want %d total blocks, 14 recovery available, 0 fetched", st, totalSlices(threeFiles))
	}
	if got := pe.v.state(j.ID).State; got != job.Downloading {
		t.Fatalf("state %s after hand-off", got)
	}
	if vr := pr.volRequests(srv); len(vr) != 0 {
		t.Fatalf("recovery volumes fetched for a healthy job: %v", vr)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(read) != 1 || filepath.Base(read[0]) != pr.index {
		t.Fatalf("files read for verification: %v, want only the index %s", read, pr.index)
	}
	dir := filepath.Join(v.inc, j.ID)
	for name, want := range pr.orig {
		got, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // test
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: content differs (err %v)", name, err)
		}
	}
}

// jitter delays every fetch by a deterministic pseudo-random time so articles
// complete in a different order than they were requested.
type jitter struct {
	inner dl.Fetcher
	n     atomic.Uint64
}

func (j *jitter) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	k := j.n.Add(1) * 2654435761
	time.Sleep(time.Duration(k%7) * time.Millisecond)
	return j.inner.Body(ctx, id, dst)
}

// TestInlineVerifyOutOfOrderArticles: GONZBD-98 (2). Slices spanning several
// articles are verified correctly when articles complete out of order, both
// for intact data and for damage that straddles an article boundary.
// Fails if: pieces are merged in arrival order instead of by offset, a slice
// is judged before all its articles arrived, or damage in one article of a
// multi-article slice is missed or blamed on the neighbouring slice.
func TestInlineVerifyOutOfOrderArticles(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corrupt func(string, []byte)
		bad     int
	}{
		{"intact", nil, 0},
		// Bytes 75_000 (slice 1) and 160_000 (slice 4): the articles are
		// 30_000 bytes and the slices 40_000, so every slice spans two or
		// three articles.
		{"damaged", func(name string, d []byte) {
			if name == "a.bin" {
				flip(d, 75_000)
				flip(d, 160_000)
			}
		}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newEnv(t)
			pr := newP2Release(t, 72, threeFiles, []int{2, 4, 8}, 30_000, tc.corrupt, nil)
			serversFor(v, t, pr.rel, nntptest.Options{}, 8, func(f dl.Fetcher) dl.Fetcher { return &jitter{inner: f} })
			j := v.submit("ooo", pr.rel)
			pe := newP2Env(t, v, nil)
			v.start(pe.e)
			st := pe.wait(t, j.ID)
			if st.BadBlocks != tc.bad || st.Healthy() != (tc.bad == 0) {
				t.Fatalf("state %+v, want %d bad blocks", st, tc.bad)
			}
			if !st.InlineComplete {
				t.Fatalf("inline verification incomplete: %+v", st)
			}
			if tc.bad > 0 && st.RecoveryFetched < tc.bad {
				t.Fatalf("fetched %d recovery blocks for %d bad", st.RecoveryFetched, tc.bad)
			}
		})
	}
}

// TestRecoveryFetchedOnlyWhenNeeded: GONZBD-46 (engine side). A damaged
// release downloads exactly the recovery volumes that cover its bad blocks at
// the fewest bytes; a healthy one downloads none.
// Fails if: all volumes are fetched, volumes are picked by name order rather
// than by bytes, or fewer blocks than bad are fetched.
func TestRecoveryFetchedOnlyWhenNeeded(t *testing.T) {
	damage := func(offs ...int) func(string, []byte) {
		return func(name string, d []byte) {
			if name == "b.bin" {
				for _, o := range offs {
					flip(d, o)
				}
			}
		}
	}
	for _, tc := range []struct {
		name    string
		corrupt func(string, []byte)
		bad     int
		fetched []string // volume names by block count
	}{
		{"healthy", nil, 0, nil},
		{"one", damage(5_000), 1, []string{"+01"}},
		{"two", damage(5_000, 45_000), 2, []string{"+02"}},
		{"three", damage(5_000, 45_000, 85_000), 3, []string{"+01", "+02"}},
		{"five", damage(5_000, 45_000, 85_000, 125_000, 165_000), 5, []string{"+04", "+01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newEnv(t)
			pr := newP2Release(t, 73, threeFiles, []int{1, 2, 4, 8}, 30_000, tc.corrupt, nil)
			srv := serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
			j := v.submit("recovery", pr.rel)
			pe := newP2Env(t, v, nil)
			v.start(pe.e)
			st := pe.wait(t, j.ID)
			got := pr.volRequests(srv)
			if st.BadBlocks != tc.bad {
				t.Fatalf("bad blocks %d, want %d (%+v)", st.BadBlocks, tc.bad, st)
			}
			want := map[string]int{}
			blocks := 0
			for _, suffix := range tc.fetched {
				for _, vn := range pr.vols {
					if strings.Contains(vn, suffix+".par2") {
						want[vn] = len(pr.ids[vn])
						var c int
						_, _ = fmt.Sscanf(suffix, "+%d", &c)
						blocks += c
					}
				}
			}
			if len(got) != len(want) {
				t.Fatalf("volumes requested %v, want %v", got, want)
			}
			for vn, n := range want {
				if got[vn] != n {
					t.Fatalf("volumes requested %v, want %v", got, want)
				}
			}
			if st.RecoveryFetched != blocks {
				t.Fatalf("recovery fetched %d, want %d", st.RecoveryFetched, blocks)
			}
		})
	}
}

// TestEarlyStopUnrecoverable: GONZBD-47 (1). When the missing blocks exceed
// the recovery blocks the NZB offers, the job fails with an explanation while
// most of its data articles have not been requested.
// Fails if: the decision waits for the download to finish, missing articles
// are not turned into bad blocks, or the explanation lacks the counts.
func TestEarlyStopUnrecoverable(t *testing.T) {
	v := newEnv(t)
	files := []p2File{{"a.bin", 600_000}, {"b.bin", 600_000}, {"c.bin", 600_000}, {"d.bin", 600_000}}
	pr := newP2Release(t, 74, files, []int{2}, 20_000, nil, nil)
	missing := map[string]bool{}
	for _, id := range pr.ids["a.bin"] {
		missing[id] = true
	}
	srv := serversFor(v, t, pr.rel, nntptest.Options{Missing: missing, Latency: 25 * time.Millisecond}, 4, nil)
	j := v.submit("doomed", pr.rel)
	pe := newP2Env(t, v, nil)
	v.start(pe.e)
	done := v.waitState(j.ID, 30*time.Second, job.Failed, job.Completed)
	if done.State != job.Failed {
		t.Fatalf("state %s", done.State)
	}
	for _, want := range []string{"damaged or missing", "only 2 recovery blocks", "stopping early"} {
		if !strings.Contains(done.Explanation, want) {
			t.Fatalf("explanation %q lacks %q", done.Explanation, want)
		}
	}
	dataArticles, requested := 0, 0
	for _, f := range files {
		dataArticles += len(pr.ids[f.name])
		requested += pr.bodyCount(srv, f.name)
	}
	if requested*2 > dataArticles {
		t.Fatalf("%d of %d data articles requested before the stop", requested, dataArticles)
	}
	if len(pr.volRequests(srv)) != 0 {
		t.Fatalf("recovery volumes fetched for an unrecoverable job")
	}
	st, err := pe.repo.Load(context.Background(), j.ID)
	if err != nil || st.BadBlocks <= 2 || st.RecoveryAvailable != 2 || st.Healthy() {
		t.Fatalf("recorded state %+v (%v)", st, err)
	}
	select {
	case <-pe.handed:
		t.Fatal("failed job was handed off")
	default:
	}
}

// transient fails the first attempt of every article whose id hashes into a
// subset with a retryable error.
type transient struct {
	inner dl.Fetcher
	mu    sync.Mutex
	seen  map[string]bool
}

func (f *transient) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	f.mu.Lock()
	first := !f.seen[id]
	f.seen[id] = true
	f.mu.Unlock()
	if first && id[0]%2 == 0 {
		return dst, &nntp.Error{Code: 400, Msg: "try later"}
	}
	return f.inner.Body(ctx, id, dst)
}

// TestNoFalseEarlyStop: GONZBD-47 (2). Missing articles within the recovery
// capacity never stop a job, transient errors are never counted as missing,
// and an article a fallback server can supply is not a bad block.
// Fails if: transient or per-server misses count as bad blocks, the early
// check uses the file size instead of distinct slices, or the job fails
// instead of fetching recovery volumes.
func TestNoFalseEarlyStop(t *testing.T) {
	v := newEnv(t)
	pr := newP2Release(t, 75, threeFiles, []int{2, 4, 8}, 30_000, nil, nil)
	// Missing everywhere: two articles of a.bin (parts 3 and 4: bytes 60k-120k,
	// slices 1 and 2) and the last article of c.bin (slice 8).
	gone := map[string]bool{pr.ids["a.bin"][2]: true, pr.ids["a.bin"][3]: true, pr.ids["c.bin"][len(pr.ids["c.bin"])-1]: true}
	// Missing on the primary only: served by the fallback.
	primaryMiss := map[string]bool{}
	for k, id := range pr.ids["b.bin"] {
		if k%2 == 0 {
			primaryMiss[id] = true
		}
	}
	for id := range gone {
		primaryMiss[id] = true
	}
	arts := pr.rel.Articles
	primary := nntptest.NewServer(t, nntptest.Options{Articles: arts, Missing: primaryMiss})
	fallbackArts := map[string][]byte{}
	for id, b := range arts {
		if !gone[id] {
			fallbackArts[id] = b
		}
	}
	back := nntptest.NewServer(t, nntptest.Options{Articles: fallbackArts})
	v.servers.set(
		dl.Server{ID: "s1", Name: "s1", Slots: 4, Fetcher: &transient{inner: newConnFetcher(t, primary.Addr(), 4), seen: map[string]bool{}}},
		dl.Server{ID: "s2", Name: "s2", Slots: 2, Fallback: true, Fetcher: newConnFetcher(t, back.Addr(), 2)},
	)
	j := v.submit("recoverable", pr.rel)
	pe := newP2Env(t, v, nil)
	v.start(pe.e)
	st := pe.wait(t, j.ID)
	// a.bin parts 3-4 cover bytes 60_000-119_999: slices 1 and 2 (40_000 each).
	// c.bin's last article (333_333 - 3_333 .. end) lies in slice 8 only.
	if st.BadBlocks != 3 {
		t.Fatalf("bad blocks %d, want 3 (%+v)", st.BadBlocks, st)
	}
	if st.RecoveryFetched < 3 || st.RecoveryFetched > 6 {
		t.Fatalf("fetched %d recovery blocks for 3 bad: %+v", st.RecoveryFetched, st)
	}
	if s := pe.v.state(j.ID).State; s != job.Downloading {
		t.Fatalf("job state %s, want downloading at hand-off", s)
	}
}

// TestObfuscatedNamesMatchedInline: data files posted under names that do not
// match the PAR2 set are tied to their set files by size and the MD5 of
// their first 16 KiB, including two files of identical size.
// Fails if: matching falls back to names only (the job is not Healthy),
// equal-size files are swapped, or damage in an obfuscated file is lost.
func TestObfuscatedNamesMatchedInline(t *testing.T) {
	files := []p2File{{"a.bin", 200_000}, {"b.bin", 200_000}, {"c.bin", 123_456}}
	obf := func(n string) string { return "x9f" + strings.ToUpper(strings.TrimSuffix(n, ".bin")) + ".dat" }
	for _, damaged := range []bool{false, true} {
		t.Run(fmt.Sprintf("damaged=%v", damaged), func(t *testing.T) {
			v := newEnv(t)
			var corrupt func(string, []byte)
			if damaged {
				corrupt = func(name string, d []byte) {
					if name == "b.bin" {
						flip(d, 90_000)
					}
				}
			}
			pr := newP2Release(t, 76, files, []int{4}, 30_000, corrupt, obf)
			serversFor(v, t, pr.rel, nntptest.Options{}, 6, func(f dl.Fetcher) dl.Fetcher { return &jitter{inner: f} })
			j := v.submit("obfuscated", pr.rel)
			pe := newP2Env(t, v, nil)
			v.start(pe.e)
			st := pe.wait(t, j.ID)
			if !st.InlineComplete {
				t.Fatalf("inline verification incomplete: %+v", st)
			}
			if damaged && (st.BadBlocks != 1 || st.RecoveryFetched != 4) {
				t.Fatalf("state %+v, want 1 bad block and the 4-block volume", st)
			}
			if !damaged && !st.Healthy() {
				t.Fatalf("state %+v, want healthy", st)
			}
		})
	}
}

// namesLog records the Par2Names calls and the names files complete under.
type namesLog struct {
	mu        sync.Mutex
	names     []string
	covered   []bool
	completed []string
}

func (l *namesLog) Names(_ string, names []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.names = append(l.names, names...)
}

func (l *namesLog) Covered(_ string, all bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.covered = append(l.covered, all)
}

func (l *namesLog) complete(_, name, _ string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.completed = append(l.completed, name)
}

// TestPar2NamesForObfuscatedFiles: with data files posted under random names the
// engine tells the observer the set's names once the set is known, reports every
// file as complete under the set's name (not the name on disk), and says at the
// end that the set accounts for all files; a file the set does not know, with
// no harmless extension, makes it say no.
// Fails if: Names is not called, a file completes under its obfuscated name,
// or Covered is true while an unknown file is among the downloads.
func TestPar2NamesForObfuscatedFiles(t *testing.T) {
	files := []p2File{{"a.bin", 200_000}, {"b.bin", 150_000}}
	obf := func(n string) string { return "x9f" + strings.ToUpper(strings.TrimSuffix(n, ".bin")) + ".dat" }
	v := newEnv(t)
	pr := newP2Release(t, 77, files, []int{4}, 30_000, nil, obf)
	serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
	j := v.submit("obfuscated", pr.rel)
	var log namesLog
	pe := newP2Env(t, v, func(o *Options) {
		o.Par2Names = &log
		o.OnFileComplete = log.complete
	})
	v.start(pe.e)
	pe.wait(t, j.ID)
	log.mu.Lock()
	defer log.mu.Unlock()
	sort.Strings(log.names)
	if got := strings.Join(log.names, ","); got != "a.bin,b.bin" {
		t.Fatalf("Names got %q, want the set's file names", got)
	}
	var done []string
	for _, n := range log.completed {
		if strings.HasSuffix(n, ".bin") {
			done = append(done, n)
		}
	}
	sort.Strings(done)
	if got := strings.Join(done, ","); got != "a.bin,b.bin" {
		t.Fatalf("files completed as %v, want the set's names", log.completed)
	}
	if len(log.covered) != 1 || !log.covered[0] {
		t.Fatalf("Covered %v, want one call with true", log.covered)
	}
}

// TestDamagedJobHandsOverInlineReport: a damaged release is handed to
// post-processing with the per-slice report of the inline verification, which
// lists the bad slices; a healthy one carries none.
// Fails if: the report is missing for a damaged job, disagrees with the bad
// block count, or is kept for a healthy one.
func TestDamagedJobHandsOverInlineReport(t *testing.T) {
	for _, damaged := range []bool{false, true} {
		t.Run(fmt.Sprintf("damaged=%v", damaged), func(t *testing.T) {
			v := newEnv(t)
			var corrupt func(string, []byte)
			if damaged {
				corrupt = func(name string, d []byte) {
					if name == "b.bin" {
						flip(d, 90_000)
					}
				}
			}
			pr := newP2Release(t, 78, []p2File{{"a.bin", 200_000}, {"b.bin", 200_000}}, []int{4}, 30_000, corrupt, nil)
			serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
			j := v.submit("report", pr.rel)
			pe := newP2Env(t, v, nil)
			v.start(pe.e)
			st := pe.wait(t, j.ID)
			if !damaged {
				if st.Inline != nil || !st.Healthy() {
					t.Fatalf("healthy job: %+v", st)
				}
				return
			}
			if st.Inline == nil || st.Inline.Damaged != 1 || st.Inline.Incomplete != 0 {
				t.Fatalf("report %+v, want one damaged slice (state %+v)", st.Inline, st)
			}
			if st.Inline.SliceSize == 0 || st.Inline.SetID == ([16]byte{}) {
				t.Fatalf("report does not name its set: %+v", st.Inline)
			}
			for _, f := range st.Inline.Files {
				if f.Disk != f.Name || f.Size <= 0 {
					t.Fatalf("report does not name the file on disk: %+v", f)
				}
			}
		})
	}
}

// TestClassifyVolumeNames: recovery volumes are told from the index by name in
// both naming styles, and a volume whose name has no block count is flagged so
// the health check does not count it as no PAR2.
// Fails if: a range style volume is taken for an index file (it would then be
// fetched at once and offer no blocks), or "vol-01" is not flagged unknown.
func TestClassifyVolumeNames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   fileKind
		blocks int
		unk    bool
	}{
		{"a.vol07+08.par2", kindVolume, 8, false},
		{"a.vol001-003.par2", kindVolume, 2, false},
		{"a.vol-01.par2", kindIndex, 0, true},
		{"a.par2", kindIndex, 0, false},
		{"a.mkv", kindData, 0, false},
	} {
		k, n := classify(tc.name)
		lf := Layout(nzbOfNames(t, tc.name))[0]
		if k != tc.kind || n != tc.blocks || lf.UnknownBlocks != tc.unk {
			t.Errorf("%s: kind %v blocks %d unknown %v, want %v %d %v", tc.name, k, n, lf.UnknownBlocks, tc.kind, tc.blocks, tc.unk)
		}
	}
}

func nzbOfNames(t *testing.T, name string) []*nzb.NZB {
	t.Helper()
	x := `<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="p@e.com" date="1700000000" subject="[1/1] - &quot;` +
		name + `&quot; yEnc (1/1)"><groups><group>alt.test</group></groups><segments><segment bytes="1000" number="1">1@t</segment></segments></file></nzb>`
	docs, err := nzb.OpenBytes("x.nzb", []byte(x))
	if err != nil {
		t.Fatal(err)
	}
	return docs
}
