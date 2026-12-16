package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

// The idle budgets. Idle memory is baseline footprint that every deployment pays, and it grew
// from about 5 MiB to about 20 MiB over a few sprints without a test noticing, so a fresh idle
// `gonzbd serve` is held to two figures, both measured in-process after the same warm-up:
//
//   - idleHeapBudget, the live heap after forced collections. Measured 3.2 MiB on macOS and
//     3.7 MiB on linux/arm64 (the test binary adds a little); a package-level table, a
//     decompressed asset or an eagerly built model on the start-up path shows up here.
//   - idleAllocBudget, everything start-up allocated, live or not. The live heap does not see
//     garbage, and an idle server collects only when the heap doubles, so start-up garbage sits
//     in the resident set for minutes. Measured 7.4 MiB; before the OpenAPI document was read
//     line by line instead of parsed into a model, and the disk probe reused its block, it was 18 MiB.
//
// Each is about 1.6 times its measurement, enough for noise and a few honest features, not for
// a megabyte nobody noticed. Raise one only with a measurement and a reason. They are lower
// bounds of the cgroup anon figure the benchmark reports (goroutine stacks, runtime metadata and
// the C allocator add to it); the figure itself is measured in a container by
// scripts/idle-footprint.sh.
const (
	idleHeapBudget  = 6 << 20
	idleAllocBudget = 12 << 20
)

type idleFigures struct {
	liveHeap, allocated, stacks, goroutines uint64
}

// idleHeap starts the server in-process on a fresh state directory, waits for readiness plus a
// warm-up and returns the figures. With GONZBD_IDLE_PROFILE set to a path it also writes the
// inuse heap profile there and the allocation profile to path+".allocs"; with
// GONZBD_IDLE_CPUPROFILE it first records 60 s of idle CPU, to find what wakes up.
func idleHeap(t *testing.T) idleFigures {
	t.Helper()
	if os.Getenv("GONZBD_IDLE_PROFILE") != "" {
		runtime.MemProfileRate = 1024 // fine-grained sampling, only while profiling
	}
	runtime.GC()
	logRuntimeState(t, "after package init, before serve")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	dir := t.TempDir()
	env := []string{
		"GONZBD_LISTEN=" + addr,
		"GONZBD_STATE_DIR=" + dir + "/state",
		"GONZBD_TEMP_DIR=" + dir + "/tmp",
		"GONZBD_INCOMPLETE_DIR=" + dir + "/incomplete",
		"GONZBD_COMPLETE_DIR=" + dir + "/complete",
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, "", env, os.Stderr) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("serve returned %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("serve did not stop after cancel")
		}
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(fmt.Sprintf("http://%s/healthz/ready", addr))
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("not ready in time")
		}
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(3 * time.Second) // warm-up: first ticks, lazy initialisation
	logRuntimeState(t, "before forced GC")
	allocs := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
	metrics.Read(allocs)
	runtime.GC()
	runtime.GC()
	runtime.GC() // a heap profile lags the collector by a cycle
	debug.FreeOSMemory()
	logRuntimeState(t, "after FreeOSMemory")
	if p := os.Getenv("GONZBD_IDLE_CPUPROFILE"); p != "" {
		cpuProfile(t, p, time.Minute)
	}

	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/heap/stacks:bytes"},
		{Name: "/sched/goroutines:goroutines"},
	}
	metrics.Read(samples)
	if p := os.Getenv("GONZBD_IDLE_PROFILE"); p != "" {
		writeProfile(t, "heap", p)
		// The allocation profile shows what start-up allocated and dropped: garbage that
		// inflates the resident set until the next collection.
		writeProfile(t, "allocs", p+".allocs")
	}
	return idleFigures{
		liveHeap:   samples[0].Value.Uint64(),
		allocated:  allocs[0].Value.Uint64(),
		stacks:     samples[1].Value.Uint64(),
		goroutines: samples[2].Value.Uint64(),
	}
}

func writeProfile(t *testing.T, name, path string) {
	t.Helper()
	f, err := os.Create(path) //nolint:gosec // developer-supplied profile path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := pprof.Lookup(name).WriteTo(f, 0); err != nil {
		t.Fatal(err)
	}
}

func cpuProfile(t *testing.T, path string, d time.Duration) {
	t.Helper()
	f, err := os.Create(path) //nolint:gosec // developer-supplied profile path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	runtime.SetCPUProfileRate(2000) // the default 100 Hz sees nothing in an idle minute
	if err := pprof.StartCPUProfile(f); err != nil {
		t.Fatal(err)
	}
	time.Sleep(d)
	pprof.StopCPUProfile()
}

// logRuntimeState logs the runtime's memory classes and, on Linux, the kernel's anonymous RSS,
// which is what a cgroup charges.
func logRuntimeState(t *testing.T, label string) {
	t.Helper()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	const mib = 1 << 20
	t.Logf("%s: heapAlloc %.1f heapInuse %.1f heapIdle %.1f released %.1f stackInuse %.1f sys %.1f MiB, NumGC %d",
		label, float64(m.HeapAlloc)/mib, float64(m.HeapInuse)/mib, float64(m.HeapIdle)/mib,
		float64(m.HeapReleased)/mib, float64(m.StackInuse)/mib, float64(m.Sys)/mib, m.NumGC)
	t.Logf("%s: mspan %.1f mcache %.1f gcSys %.1f otherSys %.1f MiB", label,
		float64(m.MSpanSys)/mib, float64(m.MCacheSys)/mib, float64(m.GCSys)/mib, float64(m.OtherSys)/mib)
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "RssAnon") || strings.HasPrefix(l, "Threads") {
				t.Logf("%s: %s", label, l)
			}
		}
	}
}

// idleChildEnv marks the child process TestIdleHeapBudget starts. The figures only mean
// something in a process that has run nothing else: after the other tests of this package the
// heap holds their garbage and over a gigabyte has been allocated.
const idleChildEnv = "GONZBD_IDLE_CHILD"

// TestIdleHeapChild is the measurement TestIdleHeapBudget runs in a fresh process; on its own
// it does nothing. With GONZBD_IDLE_PROFILE set it is also the way to profile start-up:
// GONZBD_IDLE_CHILD=1 GONZBD_IDLE_PROFILE=heap.pb go test ./cmd/gonzbd -run TestIdleHeapChild.
func TestIdleHeapChild(t *testing.T) {
	if os.Getenv(idleChildEnv) == "" {
		t.Skip("run by TestIdleHeapBudget")
	}
	f := idleHeap(t)
	fmt.Printf("IDLEFIGURES live=%d allocated=%d stacks=%d goroutines=%d\n", f.liveHeap, f.allocated, f.stacks, f.goroutines)
}

// TestIdleHeapBudget fails if a fresh idle server holds more live heap, or allocated more while
// starting, than the budgets above: a package-level table, an eagerly parsed document or a
// decompressed asset added to the start-up path shows up here, not months later on the
// benchmark node. Profile a breach with the command on TestIdleHeapChild, then
// `go tool pprof -sample_index=inuse_space heap.pb` (or alloc_space on heap.pb.allocs).
func TestIdleHeapBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("starts the whole server")
	}
	if raceEnabled {
		t.Skip("the race detector changes what a process allocates; the budgets are for a normal build")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestIdleHeapChild$", "-test.v") //nolint:gosec // the test binary itself
	cmd.Env = append(os.Environ(), idleChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("measurement process failed: %v\n%s", err, out)
	}
	var f idleFigures
	found := false
	for _, line := range strings.Split(string(out), "\n") {
		if _, err := fmt.Sscanf(line, "IDLEFIGURES live=%d allocated=%d stacks=%d goroutines=%d",
			&f.liveHeap, &f.allocated, &f.stacks, &f.goroutines); err == nil {
			found = true
		}
	}
	if !found {
		t.Fatalf("the measurement process printed no figures:\n%s", out)
	}
	const mib = 1 << 20
	t.Logf("idle live heap %.2f MiB (budget %.1f), allocated since start %.2f MiB (budget %.1f), stacks %.2f MiB, %d goroutines",
		float64(f.liveHeap)/mib, float64(idleHeapBudget)/mib, float64(f.allocated)/mib, float64(idleAllocBudget)/mib,
		float64(f.stacks)/mib, f.goroutines)
	if f.liveHeap > idleHeapBudget {
		t.Errorf("idle live heap %d bytes exceeds the %d byte budget", f.liveHeap, idleHeapBudget)
	}
	if f.allocated > idleAllocBudget {
		t.Errorf("start-up allocated %d bytes, over the %d byte budget", f.allocated, idleAllocBudget)
	}
}
