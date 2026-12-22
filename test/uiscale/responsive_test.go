package uiscale_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/test/uiscale/harness"
)

// Latency limits proposed for GONZBD-ADR-11. Neither spec section 17 nor the
// benchmark ADR draft sets a UI latency target (both leave it open), so these
// are the figures this test establishes: the 95th percentile of every API
// response and of the index page stays below apiP95Limit while PAR2 repair and
// archive extraction run, and the live event stream never goes quiet for longer
// than maxEventGap (the metrics digest is pushed every 2 s).
const (
	apiP95Limit = 250 * time.Millisecond
	maxEventGap = 6 * time.Second
	// minWindow guards against a vacuous pass: the repair and extract workers
	// must have run for at least this long, measured from their own stage
	// records (see windows), not from the job states. CI runners are
	// slower than a developer machine, so with the default size it runs well
	// past 20 s there.
	minWindow = 15 * time.Second
)

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

type sample struct {
	endpoint string
	start    time.Time
	took     time.Duration
	status   int
}

func percentile(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[max(0, int(float64(len(s))*p+0.9999999)-1)]
}

// TestResponsiveUnderPostProcessing (GONZBD-96.2) starts the real binary with
// real repair and extract workers, a 5,000-job queue and 2,000 finished jobs,
// runs a PAR2 repair of a damaged set and the extraction of a large RAR at the
// same time, and meanwhile hammers /api/v1/queue, /api/v1/history,
// /api/v1/metrics, the index page and an event-stream subscription. It fails
// if any endpoint's p95 reaches apiP95Limit or the stream stalls.
//
// It is heavy (it builds gonzbd, generates a few hundred MiB of release data
// and runs about a minute), so it only runs with GONZBD_UISCALE=1; the uiscale
// workflow sets that. UISCALE_SIZE_MB (default 160) and UISCALE_ARCHIVE_MB (default 200) scale the
// two releases and UISCALE_REPEAT (default 8) says how often each is processed at first; the test submits more of each (up to six times as many) until the workers have run for minWindow.
func TestResponsiveUnderPostProcessing(t *testing.T) {
	if os.Getenv("GONZBD_UISCALE") == "" {
		t.Skip("set GONZBD_UISCALE=1 to run (builds gonzbd and runs about a minute)")
	}
	sizeMB := envInt("UISCALE_SIZE_MB", 160)
	archiveMB := envInt("UISCALE_ARCHIVE_MB", 200)
	repeat := envInt("UISCALE_REPEAT", 8)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	dir := t.TempDir()

	bin, err := harness.Build(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Release A: a damaged PAR2 set. Release B: a stored RAR5 of several files.
	t.Logf("generating %d MiB of repair data and %d MiB of archive", sizeMB, archiveMB)
	genStart := time.Now()
	const slice = 32 << 10
	relA, err := nntptest.ReleaseWithPar2(961, nntptest.ReleaseSpec{
		Name:        "Repair.Heavy.2160p",
		Files:       []nntptest.FileSpec{{Name: "a1.mkv", Size: sizeMB << 19}, {Name: "a2.mkv", Size: sizeMB << 19}},
		ArticleSize: 384000,
	}, nntptest.Par2Options{RecoveryPercent: 10, SliceSize: slice, Volumes: 4})
	if err != nil {
		t.Fatal(err)
	}
	// About 4% of each file's articles are lost; PAR2 has to rebuild them.
	missing := map[string]bool{}
	for _, f := range []string{"a1.mkv", "a2.mkv"} {
		n := len(relA.IDs[f])
		var parts []int
		for p := 3; p < n; p += 25 {
			parts = append(parts, p)
		}
		for k, v := range nntptest.DropArticles(relA, f, parts...) {
			missing[k] = v
		}
	}
	rng := rand.NewChaCha8([32]byte{9, 6})
	var rf []harness.RAR5File
	for i := range 4 {
		b := make([]byte, archiveMB<<20/4)
		_, _ = rng.Read(b)
		rf = append(rf, harness.RAR5File{Name: fmt.Sprintf("Extract.Heavy.part%d.mkv", i+1), Data: b})
	}
	relB := nntptest.ReleaseFromFiles("Extract.Heavy.2160p", map[string][]byte{"Extract.Heavy.2160p.rar": harness.StoredRAR5(rf)})
	t.Logf("generated in %s", time.Since(genStart).Round(time.Millisecond))

	articles := map[string][]byte{}
	for _, r := range []nntptest.Release{relA, relB} {
		for k, v := range r.Articles {
			articles[k] = v
		}
	}
	news, err := nntptest.Listen(nntptest.Options{Articles: articles, Missing: missing, Username: "u", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	defer news.Close()

	// Seed the queue and the history before gonzbd opens the database.
	state := harness.StateDir(dir)
	if err := os.MkdirAll(state, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := harness.Seed(ctx, state, harness.SeedSpec{Queued: 5000, PauseQueued: true, History: 2000}); err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	inst, err := harness.Start(harness.Options{
		Binary: bin, Dir: dir, Log: logs,
		Env: []string{"GONZBD_REPAIR_WORKERS=1", "GONZBD_EXTRACT_WORKERS=2", "GONZBD_DIRECT_UNPACK=false"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := inst.Stop(); err != nil {
			t.Error(err)
		}
	}()

	c := harness.NewClient(inst.BaseURL())
	if err := c.Setup(); err != nil {
		t.Fatal(err)
	}
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	if _, err := c.AddServer(host, port, 8); err != nil {
		t.Fatal(err)
	}

	// A browser-like client: the session cookie, no overall timeout (the event
	// stream is long-lived) and enough keep-alive connections for the load.
	hc := &http.Client{Jar: c.HTTP.Jar, Transport: &http.Transport{MaxIdleConnsPerHost: 64}}
	defer hc.CloseIdleConnections()

	// Idle baseline of each endpoint, for the log.
	idle := hammer(ctx, inst.BaseURL(), hc, 2*time.Second)
	logLatency(t, "idle (5,000 queued, 2,000 finished)", idle, 0, time.Time{}, time.Time{})

	// The same release is submitted several times (allow_duplicate) so the
	// workers stay busy long enough without generating more data. How long
	// that takes depends on the machine, so the watcher below tops the queue up
	// until the workers' own records show minWindow of work.
	var ids []queued
	pairs := 0
	addPair := func() (q [2]queued, err error) {
		pairs++
		r, err := submitJob(c, fmt.Sprintf("Repair.Heavy.2160p.%d", pairs), relA.NZB)
		if err != nil {
			return q, err
		}
		x, err := submitJob(c, fmt.Sprintf("Extract.Heavy.2160p.%d", pairs), relB.NZB)
		return [2]queued{{"repair", r}, {"extract", x}}, err
	}
	posted := map[string]map[string][]byte{"repair": {}, "extract": {}}
	for _, f := range relA.Files {
		if !strings.HasSuffix(f.Name, ".par2") {
			posted["repair"][f.Name] = f.Data
		}
	}
	for _, f := range rf {
		posted["extract"][f.Name] = f.Data
	}
	for range repeat {
		q, err := addPair()
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, q[:]...)
	}

	// Watch the job states, hammer the API until the jobs are done and keep an
	// event-stream subscriber open throughout.
	var (
		mu        sync.Mutex
		stateAt   = map[string][2]time.Time{} // "<job>/<state>" -> first, last seen
		recs      = map[string]jobRec{}       // finished jobs' post-processing records
		allDone   = make(chan struct{})
		stopLoad  = make(chan struct{})
		loadDone  = make(chan []sample, 1)
		sseGapsCh = make(chan []time.Duration, 1)
	)
	sseCtx, sseCancel := context.WithCancel(ctx)
	go func() { sseGapsCh <- subscribe(sseCtx, inst.BaseURL(), hc) }()
	go func() {
		samples := hammerUntil(ctx, inst.BaseURL(), hc, stopLoad)
		loadDone <- samples
	}()
	go func() {
		defer close(allDone)
		final := map[string]string{}
		for ctx.Err() == nil {
			mu.Lock()
			snapshot := append([]queued(nil), ids...)
			mu.Unlock()
			for _, q := range snapshot {
				name, id := q.kind, q.id
				if _, ok := final[id]; ok {
					continue
				}
				var d struct {
					Job struct {
						State       string `json:"state"`
						Explanation string `json:"explanation"`
					} `json:"job"`
				}
				if _, err := c.Do("GET", "/api/v1/jobs/"+id, "", nil, &d); err != nil {
					continue
				}
				now := time.Now()
				mu.Lock()
				k := name + "/" + d.Job.State
				cur := stateAt[k]
				if cur[0].IsZero() {
					cur[0] = now
				}
				cur[1] = now
				stateAt[k] = cur
				mu.Unlock()
				if d.Job.State == "completed" || d.Job.State == "failed" {
					final[id] = name + " " + d.Job.State + ": " + d.Job.Explanation
					if rec, err := fetchRec(c, q); err != nil {
						t.Errorf("%s job %s: %v", name, id, err)
					} else {
						// The files are checked now and removed, so a run that
						// tops the queue up many times does not fill the disk.
						checkOutput(t, q, rec.OutputPath, posted[name])
						mu.Lock()
						recs[id] = rec
						mu.Unlock()
					}
				}
			}
			mu.Lock()
			unfinished := len(ids) - len(final)
			enough := workerBusy(recs, ids) >= minWindow
			mu.Unlock()
			if unfinished == 0 && enough {
				break
			}
			// Keep the workers fed until they have run for minWindow.
			if !enough && unfinished < repeat && pairs < repeat*6 {
				q, err := addPair()
				if err != nil {
					t.Errorf("topping up the queue: %v", err)
					break
				}
				mu.Lock()
				ids = append(ids, q[:]...)
				mu.Unlock()
			}
			if unfinished == 0 && pairs >= repeat*6 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		for _, st := range final {
			if !strings.Contains(st, " completed") {
				t.Errorf("job ended %s", st)
			}
		}
	}()
	<-allDone
	close(stopLoad)
	samples := <-loadDone
	sseCancel()
	gaps := <-sseGapsCh

	mu.Lock()
	t.Logf("hardware: %s/%s, %d CPUs, %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version())
	for _, name := range []string{"repair", "extract"} {
		for _, s := range []string{"downloading", "verifying", "repairing", "extracting", "finalizing"} {
			if v, ok := stateAt[name+"/"+s]; ok {
				t.Logf("  %-8s %-12s %6s (job state seen for)", name, s, v[1].Sub(v[0]).Round(100*time.Millisecond))
			}
		}
	}
	mu.Unlock()

	// Whether the workers really ran is read from their stage records, not
	// from the job states: post-processing starts ahead of the download's
	// final checkpoint (GONZBD-ADR-22) while the job still says downloading,
	// so a poll of the state sees "repairing" or "extracting" only when the
	// stage outlasts that checkpoint, which it usually does not.
	checkStages(t, ids, recs)
	repairWin, extractWin, all := windows(recs, ids)
	overlap := earlier(repairWin.end, extractWin.end).Sub(later(repairWin.start, extractWin.start))
	t.Logf("repair workers: %d stages over %s, %s busy; extract workers: %d stages over %s, %s busy; running together for %s",
		repairWin.n, repairWin.span().Round(time.Millisecond), repairWin.busy.Round(time.Millisecond),
		extractWin.n, extractWin.span().Round(time.Millisecond), extractWin.busy.Round(time.Millisecond), overlap.Round(time.Millisecond))
	t.Logf("post-processing window: %s, workers busy %s (%d x %d MiB repair + %d x %d MiB archive)",
		all.span().Round(time.Millisecond), all.busy.Round(time.Millisecond), pairs, sizeMB, pairs, archiveMB)

	logLatency(t, "during post-processing", samples, apiP95Limit, all.start, all.end)
	if overlap <= 0 {
		t.Errorf("the repair and extract workers never ran at the same time; logs:\n%s", logs)
	}
	if all.busy < minWindow {
		t.Errorf("the repair and extract workers ran for only %s in %d rounds; raise UISCALE_SIZE_MB or UISCALE_ARCHIVE_MB so the window is at least %s", all.busy, pairs, minWindow)
	}

	// Event stream freshness while the workers run.
	var maxGap time.Duration
	for _, g := range gaps {
		maxGap = max(maxGap, g)
	}
	t.Logf("event stream: %d events, gap p95 %s, max %s (limit %s)", len(gaps)+1, percentile(gaps, 0.95).Round(time.Millisecond), maxGap.Round(time.Millisecond), maxEventGap)
	if len(gaps) < 5 {
		t.Errorf("only %d events arrived on the stream", len(gaps)+1)
	}
	if maxGap > maxEventGap {
		t.Errorf("the event stream went quiet for %s (limit %s)", maxGap, maxEventGap)
	}
}

// submitJob posts an NZB (allow_duplicate) and returns the job id.
func submitJob(c *harness.Client, name string, nzb []byte) (string, error) {
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	_ = w.WriteField("allow_duplicate", "true")
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(nzb)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if _, err := c.Do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); err != nil || len(sub.IDs) != 1 {
		return "", fmt.Errorf("submit %s: %w %v", name, err, sub.IDs)
	}
	return sub.IDs[0], nil
}

type target struct {
	name string
	path string
	auth bool
}

var targets = []target{
	{"queue", "/api/v1/queue?limit=50", true},
	{"history", "/api/v1/history?limit=50", true},
	{"metrics", "/api/v1/metrics", true},
	{"index", "/", false},
}

// hammer runs hammerUntil for d.
func hammer(ctx context.Context, base string, hc *http.Client, d time.Duration) []sample {
	stop := make(chan struct{})
	time.AfterFunc(d, func() { close(stop) })
	return hammerUntil(ctx, base, hc, stop)
}

// hammerUntil requests every target from 4 concurrent browser-like clients
// (keep-alive connections, session cookie) with a 10 ms pause between requests
// until stop is closed.
func hammerUntil(ctx context.Context, base string, hc *http.Client, stop <-chan struct{}) []sample {
	var mu sync.Mutex
	var out []sample
	var wg sync.WaitGroup
	for _, tg := range targets {
		for w := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				n := w
				for {
					select {
					case <-stop:
						return
					case <-ctx.Done():
						return
					default:
					}
					path := tg.path
					if tg.name == "queue" {
						// Page through the queue like a user would.
						path = fmt.Sprintf("/api/v1/queue?limit=50&offset=%d", (n*50)%5000)
						n += 7
					}
					start := time.Now()
					status := get(ctx, hc, base+path)
					took := time.Since(start)
					mu.Lock()
					out = append(out, sample{endpoint: tg.name, start: start, took: took, status: status})
					mu.Unlock()
					time.Sleep(10 * time.Millisecond)
				}
			}()
		}
	}
	wg.Wait()
	return out
}

func get(ctx context.Context, hc *http.Client, url string) int {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// subscribe holds one event-stream connection until ctx ends and returns the
// gaps between consecutive events.
func subscribe(ctx context.Context, base string, hc *http.Client) []time.Duration {
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/api/v1/events", nil)
	if err != nil {
		return nil
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var gaps []time.Duration
	var last time.Time
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if sc.Text() != "event: batch" {
			continue
		}
		now := time.Now()
		if !last.IsZero() {
			gaps = append(gaps, now.Sub(last))
		}
		last = now
	}
	return gaps
}

// logLatency prints p50/p95/max per endpoint for the samples that started in
// [from, to] (all samples when from is zero) and, when limit > 0, fails the
// test for any endpoint whose p95 reaches the limit or that returned errors.
func logLatency(t *testing.T, label string, samples []sample, limit time.Duration, from, to time.Time) {
	t.Helper()
	t.Logf("API latency %s (limit p95 < %s):", label, limit)
	for _, tg := range targets {
		var d []time.Duration
		bad := 0
		for _, s := range samples {
			if s.endpoint != tg.name || (!from.IsZero() && (s.start.Before(from) || s.start.After(to))) {
				continue
			}
			d = append(d, s.took)
			if s.status != http.StatusOK {
				bad++
			}
		}
		t.Logf("  %-8s n=%-6d p50=%-8s p95=%-8s p99=%-8s max=%-8s errors=%d", tg.name, len(d),
			percentile(d, 0.5).Round(100*time.Microsecond), percentile(d, 0.95).Round(100*time.Microsecond),
			percentile(d, 0.99).Round(100*time.Microsecond), percentile(d, 1).Round(100*time.Microsecond), bad)
		if limit == 0 {
			continue
		}
		if len(d) < 100 {
			t.Errorf("%s: only %d samples", tg.name, len(d))
		}
		if bad > 0 {
			t.Errorf("%s: %d responses were not 200", tg.name, bad)
		}
		if p := percentile(d, 0.95); p >= limit {
			t.Errorf("%s: p95 %s is not under %s", tg.name, p, limit)
		}
	}
}

// queued is a submitted job: kind is "repair" or "extract".
type queued struct{ kind, id string }

type stageRec struct {
	Stage      string     `json:"stage"`
	OK         bool       `json:"ok"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Error      string     `json:"error"`
	Log        string     `json:"log"`
}

// jobRec is what a finished job recorded: where its output went and the
// post-processing attempts the workers made.
type jobRec struct {
	OutputPath string     `json:"output_path"`
	Stages     []stageRec `json:"stages"`
}

func fetchRec(c *harness.Client, q queued) (jobRec, error) {
	var rec jobRec
	if _, err := c.Do("GET", "/api/v1/jobs/"+q.id+"/logs", "", nil, &rec); err != nil {
		return rec, fmt.Errorf("logs: %w", err)
	}
	return rec, nil
}

// stageWindow is when the workers ran: the first attempt started, the last one
// finished, and the time at least one attempt was running in between (the union
// of the attempts).
type stageWindow struct {
	start, end time.Time
	busy       time.Duration
	n          int
}

func (w stageWindow) span() time.Duration { return w.end.Sub(w.start) }

// workerBusy is how long the repair and extract workers have run so far.
func workerBusy(recs map[string]jobRec, ids []queued) time.Duration {
	_, _, all := windows(recs, ids)
	return all.busy
}

type interval struct{ from, to time.Time }

// windows folds the repair stages of the repair jobs and the extract stages of
// the extract jobs into when each kind of worker ran, and both together.
func windows(recs map[string]jobRec, ids []queued) (repair, extract, all stageWindow) {
	var rs, es []interval
	for _, q := range ids {
		for _, s := range recs[q.id].Stages {
			if s.Stage != q.kind || s.FinishedAt == nil {
				continue
			}
			iv := interval{s.StartedAt, *s.FinishedAt}
			if q.kind == "repair" {
				rs = append(rs, iv)
			} else {
				es = append(es, iv)
			}
		}
	}
	return fold(rs), fold(es), fold(append(append([]interval(nil), rs...), es...))
}

func fold(sp []interval) (w stageWindow) {
	if len(sp) == 0 {
		return w
	}
	sort.Slice(sp, func(i, j int) bool { return sp[i].from.Before(sp[j].from) })
	w.n = len(sp)
	w.start, w.end = sp[0].from, sp[0].to
	cur := sp[0]
	for _, x := range sp[1:] {
		w.end = later(w.end, x.to)
		if x.from.After(cur.to) {
			w.busy += cur.to.Sub(cur.from)
			cur = x
		} else if x.to.After(cur.to) {
			cur.to = x.to
		}
	}
	w.busy += cur.to.Sub(cur.from)
	return w
}

var damagedLine = regexp.MustCompile(`(\d+) blocks good, (\d+) damaged, (\d+) missing`)

// checkStages checks what the workers did to every job: each repair job must
// have run a successful repair stage that found damaged or missing blocks and
// rebuilt them, each extract job a successful extract stage. A stage that is
// skipped (a healthy PAR2 state wrongly recorded, extraction that never ran)
// fails here instead of letting the test pass without any worker load.
func checkStages(t *testing.T, ids []queued, recs map[string]jobRec) {
	t.Helper()
	for _, q := range ids {
		rec, ok := recs[q.id]
		if !ok {
			t.Errorf("%s job %s: no post-processing record", q.kind, q.id)
			continue
		}
		ran := false
		var seen []string
		for _, s := range rec.Stages {
			seen = append(seen, s.Stage)
			if s.Stage != q.kind || s.FinishedAt == nil {
				continue
			}
			ran = true
			if !s.OK {
				t.Errorf("%s job %s: stage %s failed: %s", q.kind, q.id, s.Stage, s.Error)
			}
			if q.kind == "repair" {
				m := damagedLine.FindStringSubmatch(s.Log)
				if m == nil || (m[2] == "0" && m[3] == "0") || !strings.Contains(s.Log, "repair ") {
					t.Errorf("repair job %s: the repair stage did not rebuild damaged blocks; its log:\n%s", q.id, s.Log)
				}
			}
		}
		if !ran {
			t.Errorf("%s job %s: no %s stage ran (stages: %v)", q.kind, q.id, q.kind, seen)
		}
	}
}

// checkOutput compares the files a finished job published under dir with the
// posted ones (the damaged articles were rebuilt, the archive was unpacked)
// and then removes dir.
func checkOutput(t *testing.T, q queued, dir string, posted map[string][]byte) {
	t.Helper()
	got := 0
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		want, ok := posted[d.Name()]
		if !ok {
			return nil
		}
		b, rerr := os.ReadFile(path) //nolint:gosec // the test's own output tree
		if rerr != nil || !bytes.Equal(b, want) {
			t.Errorf("%s job %s: %s differs from the posted file (read: %v)", q.kind, q.id, path, rerr)
		}
		got++
		return nil
	})
	if got != len(posted) {
		t.Errorf("%s job %s: %d of %d output files found under %q", q.kind, q.id, got, len(posted), dir)
	}
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
