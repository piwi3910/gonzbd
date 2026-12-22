package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/schedule"
)

type storageEnv struct {
	*env
	inc, comp, tmp string
}

type recordedEvent struct {
	topic, key string
	data       storageEvent
}

type recorder struct {
	mu  sync.Mutex
	evs []recordedEvent
}

func (r *recorder) Publish(topic, key string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ev, ok := data.(storageEvent); ok {
		r.evs = append(r.evs, recordedEvent{topic, key, ev})
	}
}

func newStorageEnv(t *testing.T, incFloor int64) *storageEnv {
	t.Helper()
	e := newEnv(t, 0)
	root := t.TempDir()
	se := &storageEnv{env: e, inc: filepath.Join(root, "incomplete"), comp: filepath.Join(root, "complete"), tmp: filepath.Join(root, "temp")}
	for _, d := range []string{se.inc, se.comp, se.tmp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Schedule: sched,
		StorageDirs: []StorageDir{
			{Role: "temp", Path: se.tmp},
			{Role: "incomplete", Path: se.inc, MinFree: incFloor},
			{Role: "complete", Path: se.comp},
		},
		StorageProgress: func(id string) (int64, int64, bool) { return 0, 0, false },
	})
	e.api.Routes(e.mux)
	return se
}

func (se *storageEnv) queued(t *testing.T, name string, bytes int64) job.Job {
	t.Helper()
	j, err := se.jobs.Create(context.Background(), job.NewJob{Name: name, Bytes: bytes, NZB: []byte(sampleNZB)})
	if err != nil {
		t.Fatal(err)
	}
	if err := se.jobs.Transition(context.Background(), j.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	return j
}

// Fails if the forecast stops reporting the pause line and its crossing, stops
// following queue order and speed, or the storage endpoint stops carrying the
// projected need and the threshold per volume.
func TestStorageForecast(t *testing.T) {
	se := newStorageEnv(t, 7500)
	const free = 10000
	se.api.stor.free = func(string) (uint64, error) { return free, nil }
	se.api.stor.total = func(string) (uint64, error) { return 50000, nil }
	a := se.queued(t, "first", 2000)
	se.queued(t, "second", 4000)
	// "first" is half downloaded at 1000 B/s; "second" has not started.
	se.api.stor.progress = func(id string) (int64, int64, bool) {
		if id == a.ID {
			return 1000, 1000, true
		}
		return 0, 0, false
	}
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	se.api.stor.now = func() time.Time { return now }

	var fc struct {
		Start          time.Time `json:"start"`
		StepSeconds    int       `json:"step_seconds"`
		HorizonSeconds int       `json:"horizon_seconds"`
		Speed          int64     `json:"speed_bytes_per_sec"`
		Volumes        []struct {
			ID        string     `json:"id"`
			Roles     []string   `json:"roles"`
			Free      int64      `json:"free_bytes"`
			Threshold int64      `json:"pause_threshold_bytes"`
			Need      int64      `json:"projected_need_bytes"`
			Series    []int64    `json:"free_series"`
			Paused    bool       `json:"intake_paused"`
			CrossesAt *time.Time `json:"crosses_at"`
		} `json:"volumes"`
	}
	se.json(t, "GET", "/api/v1/storage/forecast?horizon=60s&step=1s", "", 200, &fc)
	if len(fc.Volumes) != 1 || fc.Speed != 1000 || fc.StepSeconds != 1 || fc.HorizonSeconds != 60 {
		t.Fatalf("forecast %+v", fc)
	}
	// temp is on the same filesystem as incomplete and complete in this test.
	v := fc.Volumes[0]
	if v.ID != "temp+incomplete+complete" {
		t.Fatalf("volume id %q", v.ID)
	}
	if v.Free != free || v.Threshold != 7500 || len(v.Series) != 61 || v.Series[0] != free {
		t.Fatalf("volume %+v", v)
	}
	// First job: 1000 left at 1000 B/s: after 1 s the download is done and
	// extraction (2200 bytes) starts, so free falls to 9000 and then keeps
	// falling; the pause line (7500) is crossed once it is extracting.
	if v.Series[1] > 9100 || v.Series[2] >= v.Series[1] {
		t.Fatalf("series %v", v.Series[:6])
	}
	if v.CrossesAt == nil || v.CrossesAt.Before(now) || v.CrossesAt.After(now.Add(10*time.Second)) || v.Paused {
		t.Fatalf("crossing %v", v.CrossesAt)
	}
	if v.Need < 3200 {
		t.Fatalf("need %d: at least the first job's extraction peak", v.Need)
	}

	// GET /storage carries the same need and threshold.
	var st struct {
		Dirs []struct {
			Role   string `json:"role"`
			Volume string `json:"volume"`
			Need   int64  `json:"projected_need_bytes"`
			Pause  int64  `json:"pause_threshold_bytes"`
			Free   *int64 `json:"free_bytes"`
			Total  *int64 `json:"total_bytes"`
		} `json:"dirs"`
		Volumes []struct {
			ID    string `json:"id"`
			Need  int64  `json:"projected_need_bytes"`
			Pause int64  `json:"pause_threshold_bytes"`
		} `json:"volumes"`
	}
	se.json(t, "GET", "/api/v1/storage", "", 200, &st)
	if len(st.Dirs) != 3 || len(st.Volumes) != 1 || st.Volumes[0].Need != v.Need || st.Volumes[0].Pause != 7500 {
		t.Fatalf("storage %+v", st)
	}
	for _, d := range st.Dirs {
		if d.Need != v.Need || d.Pause != 7500 || d.Volume != "temp+incomplete+complete" || d.Free == nil || d.Total == nil || *d.Total != 50000 {
			t.Fatalf("dir %+v", d)
		}
	}

	// Bad parameters are rejected with the field named.
	for _, q := range []string{"horizon=5s", "horizon=2d", "horizon=abc", "step=0s"} {
		var bad errorBody
		se.json(t, "GET", "/api/v1/storage/forecast?"+q, "", 400, &bad)
		if bad.Field == "" {
			t.Errorf("%s: no field in %+v", q, bad)
		}
	}
}

// Fails if the monitor announces what was already true when it started, or
// misses a pause, a resume or the forecast starting and ceasing to cross.
func TestStorageMonitorEvents(t *testing.T) {
	se := newStorageEnv(t, 5000)
	free := uint64(20000)
	se.api.stor.free = func(string) (uint64, error) { return free, nil }
	rec := &recorder{}
	se.api.stor.pub = rec
	se.api.stor.progress = func(string) (int64, int64, bool) { return 0, 1000, true }
	ctx := context.Background()
	kinds := func() []string {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		var k []string
		for _, e := range rec.evs {
			if e.topic != "storage" || e.key != "temp+incomplete+complete" {
				t.Fatalf("event %+v", e)
			}
			k = append(k, e.data.Kind)
		}
		return k
	}
	se.api.stor.check(ctx) // seeds
	se.api.stor.check(ctx)
	if got := kinds(); len(got) != 0 {
		t.Fatalf("events without a change: %v", got)
	}
	// A queued job whose extraction would push free space under the line.
	se.queued(t, "big", 1_000_000_000_000)
	clk := &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	se.api.stor.now = clk.now
	se.api.stor.check(ctx)
	clk.advance(forecastHold)
	se.api.stor.check(ctx)
	free = 4000 // below the 5000 floor
	se.api.stor.check(ctx)
	free = 20000
	se.api.stor.check(ctx)
	got := strings.Join(kinds(), ",")
	if got != "forecast_crossing,intake_paused,intake_resumed" {
		t.Fatalf("events = %s", got)
	}
	if ev := rec.evs[1].data; ev.FreeBytes != 4000 || ev.PauseThresholdBytes != 5000 || ev.Volume == "" {
		t.Fatalf("pause event %+v", ev)
	}
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

// hoverEnv is a volume with a floor of 5000 and a queued job whose forecast
// crosses the floor when free space is below 10500, is clear (with the 5 %
// margin) from 10750 up, and is in between at 10600.
type hoverEnv struct {
	se   *storageEnv
	free uint64
	clk  *fakeClock
	rec  *recorder
}

const (
	hoverCross = 10000
	hoverBand  = 10600
	hoverClear = 12000
)

func newHoverEnv(t *testing.T, free uint64) *hoverEnv {
	t.Helper()
	h := &hoverEnv{se: newStorageEnv(t, 5000), free: free, clk: &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}, rec: &recorder{}}
	st := h.se.api.stor
	st.free = func(string) (uint64, error) { return h.free, nil }
	st.now = h.clk.now
	st.pub = h.rec
	st.progress = func(string) (int64, int64, bool) { return 0, 1000, true }
	h.se.queued(t, "job", 5000)
	st.check(context.Background()) // seeds
	return h
}

// step sets the free space, moves the clock and runs one check.
func (h *hoverEnv) step(free uint64, d time.Duration) {
	h.free = free
	h.clk.advance(d)
	h.se.api.stor.check(context.Background())
}

func (h *hoverEnv) kinds() string {
	h.rec.mu.Lock()
	defer h.rec.mu.Unlock()
	var k []string
	for _, e := range h.rec.evs {
		k = append(k, e.data.Kind)
	}
	return strings.Join(k, ",")
}

// Fails if a projection that hovers around the pause threshold toggles the
// forecast events on every check, as it did every 30 s in production.
func TestForecastHysteresisNoFlap(t *testing.T) {
	h := newHoverEnv(t, hoverClear)
	for i := 0; i < 40; i++ { // 20 minutes of checks every 30 s, crossing and clear alternating
		free := uint64(hoverCross)
		if i%2 == 1 {
			free = hoverClear
		}
		h.step(free, 30*time.Second)
	}
	if got := h.kinds(); got != "" {
		t.Fatalf("a flapping forecast announced %q", got)
	}
	// Hovering inside the margin band after a crossing does not clear it.
	for range 8 {
		h.step(hoverCross, 30*time.Second)
	}
	for i := 0; i < 40; i++ {
		free := uint64(hoverBand)
		if i%2 == 1 {
			free = hoverCross
		}
		h.step(free, 30*time.Second)
	}
	if got := h.kinds(); got != "forecast_crossing" {
		t.Fatalf("events = %q, want one crossing", got)
	}
}

// Fails if a held crossing is announced more than once, or is announced before
// it held for the hold time, or a clear comes without the margin and hold.
func TestForecastCrossingAnnouncedOnce(t *testing.T) {
	h := newHoverEnv(t, hoverClear)
	h.step(hoverCross, 10*time.Second)
	h.step(hoverCross, forecastHold-20*time.Second)
	if got := h.kinds(); got != "" {
		t.Fatalf("announced before the hold time: %q", got)
	}
	for range 30 {
		h.step(hoverCross, 10*time.Second)
	}
	if got := h.kinds(); got != "forecast_crossing" {
		t.Fatalf("events = %q", got)
	}
	// Above the threshold but inside the margin: not clear, however long.
	for range 30 {
		h.step(hoverBand, 10*time.Second)
	}
	if got := h.kinds(); got != "forecast_crossing" {
		t.Fatalf("cleared inside the margin: %q", got)
	}
	// Clear by the margin, but not yet for the hold time.
	h.step(hoverClear, 10*time.Second)
	h.step(hoverClear, forecastHold-20*time.Second)
	if got := h.kinds(); got != "forecast_crossing" {
		t.Fatalf("cleared before the hold time: %q", got)
	}
	h.step(hoverClear, 20*time.Second)
	h.step(hoverClear, 10*time.Second)
	if got := h.kinds(); got != "forecast_crossing,forecast_cleared" {
		t.Fatalf("events = %q", got)
	}
}

// Fails if a real crossing is announced later than the hold time plus one
// check interval, or never.
func TestForecastCrossingStillTimely(t *testing.T) {
	h := newHoverEnv(t, hoverClear)
	start := h.clk.t
	var at time.Time
	for h.clk.t.Sub(start) < 10*time.Minute {
		h.step(hoverCross, storageEvery)
		if h.kinds() != "" {
			at = h.clk.t
			break
		}
	}
	if at.IsZero() {
		t.Fatal("a held crossing was never announced")
	}
	if late := at.Sub(start) - forecastHold; late > storageEvery+storageEvery {
		t.Fatalf("announced %v after the hold time", late)
	}
}

// Fails if the hysteresis delays the real low-space pause or resume, which
// must follow the actual free space at once.
func TestIntakePauseUnchanged(t *testing.T) {
	h := newHoverEnv(t, hoverClear)
	h.step(4000, storageEvery) // below the floor
	if got := h.kinds(); got != "intake_paused" {
		t.Fatalf("events = %q", got)
	}
	h.step(hoverClear, storageEvery)
	if got := h.kinds(); got != "intake_paused,intake_resumed" {
		t.Fatalf("events = %q", got)
	}
}

// Fails if a volume that crosses, clears and crosses again within the
// re-notify interval is announced again, or its muted crossing leaves a
// dangling clear.
func TestForecastNotifyRateLimited(t *testing.T) {
	h := newHoverEnv(t, hoverClear)
	cycle := func(cross uint64, d time.Duration) {
		h.step(cross, 10*time.Second)
		h.step(cross, forecastHold)
		h.step(cross, d)
	}
	cycle(hoverCross, 0) // crossing announced
	cycle(hoverClear, 0) // cleared
	cycle(hoverCross, 0) // crossing again within forecastRenotify: muted
	cycle(hoverClear, 0) // its clear is muted too
	if got := h.kinds(); got != "forecast_crossing,forecast_cleared" {
		t.Fatalf("events = %q", got)
	}
	h.step(hoverClear, forecastRenotify)
	cycle(hoverCross, 0) // after the interval it is announced again
	if got := h.kinds(); got != "forecast_crossing,forecast_cleared,forecast_crossing" {
		t.Fatalf("events = %q", got)
	}
}

type cleanupBody struct {
	DryRun     bool `json:"dry_run"`
	TotalBytes int64
	Orphans    []struct {
		Path  string `json:"path"`
		Kind  string `json:"kind"`
		Bytes int64  `json:"bytes"`
	} `json:"orphans"`
	Removed []struct {
		Path string `json:"path"`
	} `json:"removed"`
	FreedBytes int64 `json:"freed_bytes"`
	Skipped    []struct {
		Path   string `json:"path"`
		Reason string `json:"reason"`
	} `json:"skipped"`
}

func (c cleanupBody) paths() []string {
	var p []string
	for _, o := range c.Orphans {
		p = append(p, o.Path)
	}
	return p
}

// Fails if cleanup ever lists or removes what a job owns (in any state),
// anything outside the managed directories, the target of a symlink, or
// anything in the apply request that the dry run did not list.
func TestCleanupOnlyOrphans(t *testing.T) {
	se := newStorageEnv(t, 0)
	owned := se.queued(t, "owned", 1000)
	failed := se.queued(t, "failed", 1000)
	if err := se.jobs.Transition(context.Background(), failed.ID, job.Failed, "x"); err != nil {
		t.Fatal(err)
	}
	put := func(p, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(se.inc, owned.ID, "a.bin"), "keep")
	put(filepath.Join(se.inc, failed.ID, "a.bin"), "kept for a retry")
	put(filepath.Join(se.inc, "nzo_deadbeef", "a.bin"), "orphan!")
	put(filepath.Join(se.inc, "stray.nzb"), "xx")
	put(filepath.Join(se.comp, "Movie (2020)", "movie.mkv"), "published output")
	outside := filepath.Join(filepath.Dir(se.inc), "elsewhere")
	put(filepath.Join(outside, "precious.txt"), "not ours")
	if err := os.Symlink(outside, filepath.Join(se.inc, "nzo_link")); err != nil {
		t.Fatal(err)
	}

	var dry cleanupBody
	se.json(t, "POST", "/api/v1/storage/cleanup", `{}`, 200, &dry) // dry run is the default
	want := map[string]bool{
		filepath.Join(se.inc, "nzo_deadbeef"): true, filepath.Join(se.inc, "stray.nzb"): true, filepath.Join(se.inc, "nzo_link"): true,
	}
	if !dry.DryRun || len(dry.Orphans) != len(want) {
		t.Fatalf("dry run %+v", dry)
	}
	for _, o := range dry.Orphans {
		if !want[o.Path] {
			t.Errorf("unexpected orphan %s", o.Path)
		}
		if o.Path == filepath.Join(se.inc, "nzo_deadbeef") && o.Bytes != 7 {
			t.Errorf("size = %d", o.Bytes)
		}
	}
	if _, err := os.Stat(filepath.Join(se.inc, "nzo_deadbeef")); err != nil {
		t.Fatal("a dry run removed something")
	}
	se.json(t, "POST", "/api/v1/storage/cleanup", `{"dry_run":true}`, 200, nil)

	// Applying needs paths.
	var bad errorBody
	se.json(t, "POST", "/api/v1/storage/cleanup", `{"dry_run":false}`, 400, &bad)
	if bad.Field != "paths" {
		t.Fatalf("%+v", bad)
	}
	for _, p := range []string{filepath.Join(se.inc, owned.ID), filepath.Join(se.inc, failed.ID)} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal("applying without paths removed", p)
		}
	}

	// Apply the dry run's list plus things that must not go.
	sel := append(dry.paths(),
		filepath.Join(se.inc, owned.ID), filepath.Join(se.inc, failed.ID),
		filepath.Join(se.comp, "Movie (2020)"), filepath.Join(outside, "precious.txt"), "/etc/passwd")
	body, _ := json.Marshal(map[string]any{"dry_run": false, "paths": sel})
	var done cleanupBody
	se.json(t, "POST", "/api/v1/storage/cleanup", string(body), 200, &done)
	if done.DryRun || len(done.Removed) != 3 || len(done.Skipped) != 5 || done.FreedBytes != 9 || len(done.Orphans) != 0 {
		t.Fatalf("apply %+v", done)
	}
	for p := range want {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s is still there", p)
		}
	}
	for _, p := range []string{
		filepath.Join(se.inc, owned.ID, "a.bin"), filepath.Join(se.inc, failed.ID, "a.bin"),
		filepath.Join(se.comp, "Movie (2020)", "movie.mkv"), filepath.Join(outside, "precious.txt"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed: %v", p, err)
		}
	}
}
