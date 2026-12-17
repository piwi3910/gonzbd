package main

import (
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/worker"
	"github.com/piwi3910/gonzbd/test/compare/corpus"
)

// concRelease builds the two jobs of the benchmark's concurrent scenario at
// a small scale: A is a RAR5 set with PAR2 (needs verify and extract), B is
// plain files.
func concRelease(t *testing.T, aBytes, bBytes int) (a, b nntptest.Release) {
	t.Helper()
	rnd := func(seed byte, n int) []byte {
		buf := make([]byte, n)
		var s [32]byte
		s[0] = seed
		_, _ = rand.NewChaCha8(s).Read(buf)
		return buf
	}
	files := []corpus.RARFile{
		{Name: "Show.S01E01.mkv", Data: rnd(1, aBytes/2)},
		{Name: "Show.S01E02.mkv", Data: rnd(2, aBytes-aBytes/2)},
	}
	vol := aBytes/6 + aBytes/300
	set := corpus.BuildRAR5("conc.a", files, vol)
	spec := nntptest.ReleaseSpec{Name: "conc.a", ArticleSize: 384000}
	for n, d := range set {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: n, Data: d})
	}
	a, err := nntptest.ReleaseWithPar2(11, spec, nntptest.Par2Options{RecoveryPercent: 5, SliceSize: 384000, Volumes: 2})
	if err != nil {
		t.Fatal(err)
	}
	bs := nntptest.ReleaseSpec{Name: "conc.b", ArticleSize: 384000}
	for i := range 6 {
		bs.Files = append(bs.Files, nntptest.FileSpec{Name: fmt.Sprintf("b%d.bin", i), Data: rnd(byte(10+i), bBytes/6)})
	}
	return a, nntptest.GenerateRelease(12, bs)
}

type concRun struct {
	bStart, bDownload, aSyncEnd, aLeft, aDone, wall time.Duration
	aDoneAt                                         time.Time // when A was seen completed
}

// concWorkerDelay, when set, makes every worker process of the instance
// runConcurrentOpts starts wait that long before it begins (see TestMain). A's
// verify and extract take milliseconds at this size; on a real release they
// run for minutes, so the delay stands in for a long post-processing stage
// that overlaps the download of the next job.
var concWorkerDelay time.Duration

// slowSync models a busy disk: the first fsync of job A's files takes delay.
type slowSync struct {
	delay time.Duration
	t0    time.Time
	mu    sync.Mutex
	done  bool
	end   time.Duration
}

func (s *slowSync) sync(f *os.File) error {
	if strings.HasPrefix(filepath.Base(f.Name()), "conc.a") {
		s.mu.Lock()
		first := !s.done
		s.done = true
		s.mu.Unlock()
		if first {
			time.Sleep(s.delay)
			s.mu.Lock()
			s.end = time.Since(s.t0)
			s.mu.Unlock()
		}
	}
	return f.Sync()
}

// runConcurrent starts a fresh instance, submits the jobs (A first when
// withA) and reports when B's download started and how long it took.
func runConcurrent(t *testing.T, a, b nntptest.Release, withA bool) concRun {
	t.Helper()
	return runConcurrentOpts(t, a, b, withA, true, nil)
}

// runConcurrentOpts is runConcurrent with job B optional and a hook that
// adjusts the engine options after the slow fsync of job A is installed
// (extra may replace SyncFile).
func runConcurrentOpts(t *testing.T, a, b nntptest.Release, withA, withB bool, extra func(o *engine.Options)) concRun {
	t.Helper()
	workerOptionsHook = func(o *worker.Options) {
		o.Exe, o.Env = os.Args[0], []string{"GONZBD_TEST_AS_GONZBD=1"}
		if concWorkerDelay > 0 {
			o.Env = append(o.Env, "GONZBD_TEST_WORKER_DELAY="+concWorkerDelay.String())
		}
	}
	ss := &slowSync{delay: 1500 * time.Millisecond}
	engineOptionsHook = func(o *engine.Options) {
		o.SyncFile = ss.sync
		if extra != nil {
			extra(o)
		}
	}
	defer func() { workerOptionsHook, engineOptionsHook = nil, nil }()
	arts := map[string][]byte{}
	if withB {
		for k, v := range b.Articles {
			arts[k] = v
		}
	}
	if withA {
		for k, v := range a.Articles {
			arts[k] = v
		}
	}
	// 6 MB/s per connection and 4 connections (the server's ceiling below; it
	// starts there): B alone takes about 2 s. The test judges B's download and
	// the totals against a run of B alone, so B has to be long against the
	// fixed costs of A's post-processing (the 1.5 s fsync, verify, extract).
	// With 20 connections B alone took 0.5 s, those costs set the ratio of the
	// totals, and a few hundred ms of noise on a slow runner moved it by half.
	news := nntptest.NewServer(t, nntptest.Options{Articles: arts, Username: "u", Password: "p", BytesPerSec: 6 << 20})
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	r := startServe(t)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
	body := map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 4, "pipeline_depth": 2, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}

	start := time.Now()
	ss.t0 = start
	var aID string
	if withA {
		aID = submitNZB(c, "conc.a", a.NZB)
	}
	var bID string
	if withB {
		bID = submitNZB(c, "conc.b", b.NZB)
	}

	state := func(id string) string {
		var d struct {
			Job struct {
				State string `json:"state"`
			} `json:"job"`
		}
		c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
		return d.Job.State
	}
	var out concRun
	bSeen, bLeft, aSeen, aLeft, aDone, bDone := false, false, false, false, !withA, !withB
	for deadline := time.Now().Add(120 * time.Second); time.Now().Before(deadline) && (!aDone || !bDone); time.Sleep(25 * time.Millisecond) {
		el := time.Since(start)
		bs := "completed"
		if withB {
			bs = state(bID)
		}
		if bs == "downloading" && !bSeen {
			bSeen, out.bStart = true, el
		}
		if bSeen && !bLeft && bs != "downloading" {
			bLeft, out.bDownload = true, el-out.bStart
		}
		if bs == "failed" {
			t.Fatalf("job B failed\n%s", r.logs)
		}
		bDone = bs == "completed"
		if !aDone {
			s := state(aID)
			if s == "downloading" {
				aSeen = true
			}
			// A leaves "downloading" when its final flush (the fsync of its
			// files and the checkpoint commit) and the close are over.
			if aSeen && !aLeft && s != "downloading" {
				aLeft, out.aLeft = true, el
			}
			if s == "failed" {
				t.Fatalf("job A failed\n%s", r.logs)
			}
			if s == "completed" {
				aDone, out.aDoneAt, out.aDone = true, time.Now(), el
			}
		}
	}
	if !aDone || !bDone {
		t.Fatalf("jobs did not finish\n%s", r.logs)
	}
	out.wall = time.Since(start)
	ss.mu.Lock()
	out.aSyncEnd = ss.end
	ss.mu.Unlock()
	return out
}

// TestDownloadDuringPostProcessing (GONZBD-106): job A (RAR with PAR2) is
// submitted before the plain job B. B's download must not wait for what A
// does after its last article: the final checkpoint fsync (slow here, as on
// a busy eMMC), verify and extraction. B's download must run at the speed it
// has alone, and the total time must be stable.
// Fails if: the download slot is held through A's final fsync (B then starts
// only after it), or post-processing slows B's fetching. A's real verify and
// extract take milliseconds at this size, so the workers of A are made to
// run 3 s (concWorkerDelay): from A's first volume through most of B's
// download. Without that, a download that stalled for as long as a worker
// ran went unseen (checked with a mutation).
func TestDownloadDuringPostProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 40 s")
	}
	a, b := concRelease(t, 24<<20, 48<<20)
	concWorkerDelay = 3 * time.Second
	t.Cleanup(func() { concWorkerDelay = 0 })
	// Every run with A is judged against a run of B alone made just before it,
	// in the same minute and on the same load: a busy machine slows both, so
	// the comparison does not depend on how fast the machine is.
	//
	// The first run of a fresh process is slower than the rest (CI: B alone
	// took 3.08 s, then 2.37 s, 2.62 s, 2.38 s), and a ratio built on it falls
	// out of line with the others; one unrecorded run of B alone warms up first.
	runConcurrent(t, a, b, false)
	var ratios []float64
	var slow []string
	for i := range 4 {
		alone := runConcurrent(t, a, b, false)
		t.Logf("B alone #%d: download %v, wall %v", i, alone.bDownload, alone.wall)
		got := runConcurrent(t, a, b, true)
		t.Logf("A+B #%d: B starts %v, B download %v, A's slow fsync ends %v, A's final flush ends %v, A done %v, wall %v", i, got.bStart, got.bDownload, got.aSyncEnd, got.aLeft, got.aDone, got.wall)
		if got.aSyncEnd == 0 {
			t.Fatal("job A's checkpoint fsync was never observed")
		}
		if got.bStart > got.aSyncEnd-500*time.Millisecond {
			t.Errorf("run %d: B started at %v, when A's fsync was nearly done (%v): B waited for A", i, got.bStart, got.aSyncEnd)
		}
		// 20% plus the 25 ms poll and one 250 ms engine tick of slack. B's
		// writes wait for A's whole final flush (GONZBD-112: the flush gets
		// the disk), so B loses what is left of it after B started. The flush
		// is the slow fsync of the first file, but also the real fsync of A's
		// other files and the checkpoint commit, which on a disk that B is
		// writing to take as long as the disk takes (CI, arm64: B downloaded in
		// 6.8 s instead of 3.6 s, and A finished as late). A's flush ends when
		// A leaves "downloading", so that is what B is allowed to lose; B's
		// fetching is not held beyond it.
		hold := max(got.aLeft-got.bStart, got.aSyncEnd-got.bStart, 0)
		if limit := alone.bDownload*12/10 + 300*time.Millisecond + hold; got.bDownload > limit {
			slow = append(slow, fmt.Sprintf("run %d: B downloaded in %v while A post-processed, alone %v (limit %v)", i, got.bDownload, alone.bDownload, limit))
		}
		// The flush of A may outlast its slow fsync (see above); what it takes
		// beyond that is the disk's, and it moves the end of A and of B by as
		// much, so it is left out of the total.
		wall := got.wall - max(got.aLeft-got.aSyncEnd, 0)
		ratios = append(ratios, float64(wall)/float64(alone.wall))
		t.Logf("RATIO %.3f", ratios[len(ratios)-1])
	}
	// The total time with A, in units of the paired run without it, is stable
	// (about 2.1 with B alone at 2 s, 4 connections): no run strays from the median by more than half of it, in either
	// direction. The median, not the lowest against the highest, because one
	// noisy run of the baseline moves both ends of that spread.
	sorted := slices.Sorted(slices.Values(ratios))
	med := (sorted[len(sorted)/2-1] + sorted[len(sorted)/2]) / 2
	stray := 0
	for _, r := range ratios {
		if r > med*3/2 || r < med*2/3 {
			stray++
		}
	}
	// A stall of the runner (a disk or a VM that stops for seconds: CI, arm64)
	// hits one run, in A+B or in the B alone it is judged against, and was seen
	// in both. A regression of the product holds B in every run (checked with a
	// mutation: the slot held through A's fsync fails all four). So a single
	// run out of line is logged, and two fail the test.
	if len(slow) > 0 {
		t.Logf("slow runs: %v", slow)
	}
	if len(slow) > 1 {
		t.Errorf("B's download is held while A post-processes in %d of %d runs:\n%s", len(slow), len(ratios), strings.Join(slow, "\n"))
	}
	if stray > 1 {
		t.Errorf("total time is not stable (wall with A over wall without, per run; median %.2f): %.2f", med, ratios)
	}
}
