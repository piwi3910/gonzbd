package diagnose

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestBenchmarkRoutes fails if an unknown mode is accepted, if the mode of a
// run is not reported, or if the stage counts route ignores its window.
func TestBenchmarkRoutes(t *testing.T) {
	r := newRig(t, rigSpec{artSize: 30_000, conns: 2})
	rn := New(r.o)
	mux := http.NewServeMux()
	rn.Routes(mux)
	(&Service{Stages: func(_ context.Context, days int) (any, error) { return []int{days}, nil }}).Routes(mux)
	do := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	if w := do("POST", "/api/v1/diagnostics/benchmark?mode=turbo"); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown mode: %d", w.Code)
	}
	if w := do("POST", "/api/v1/diagnostics/benchmark?mode=disk"); w.Code != http.StatusAccepted || !strings.Contains(w.Body.String(), `"mode":"disk"`) {
		t.Fatalf("disk start: %d %s", w.Code, w.Body)
	}
	rn.Wait()
	if w := do("GET", "/api/v1/diagnostics/benchmark"); !strings.Contains(w.Body.String(), `"write_sync"`) || strings.Contains(w.Body.String(), `"network"`) {
		t.Fatalf("disk result: %s", w.Body)
	}
	if w := do("GET", "/api/v1/diagnostics/stages?days=7"); w.Code != 200 || !strings.Contains(w.Body.String(), `"days":7`) || !strings.Contains(w.Body.String(), "[7]") {
		t.Fatalf("stages: %d %s", w.Code, w.Body)
	}
	if w := do("GET", "/api/v1/diagnostics/stages?days=31"); w.Code != http.StatusBadRequest {
		t.Fatalf("31 days: %d", w.Code)
	}
}

// TestBenchmarkModes fails if a mode measures what another mode owns (the
// provider run touching the disk, the disk run fetching articles), if a
// partial mode names a bottleneck, if the repair case does not repair, or if
// it leaves its files behind.
func TestBenchmarkModes(t *testing.T) {
	r := newRig(t, rigSpec{artSize: 30_000, conns: 4})
	r.o.RepairBytes = 8 << 20
	run := func(mode string) Result {
		t.Helper()
		res, err := New(r.o).RunMode(context.Background(), mode, r.ids, "test")
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		return res
	}

	t.Run("provider", func(t *testing.T) {
		m := run(ModeProvider).Measurements
		if m.Network == nil || m.Network.RawBytesPerSec.Mean <= 0 {
			t.Fatalf("no provider figure: %+v", m.Network)
		}
		if m.Decode != nil || m.Storage != nil || m.Repair != nil {
			t.Fatalf("provider mode measured more than the provider: %+v", m)
		}
	})
	t.Run("disk", func(t *testing.T) {
		m := run(ModeDisk).Measurements
		if m.Storage == nil || m.Storage.BytesPerSec.Mean <= 0 {
			t.Fatalf("no disk figure: %+v", m.Storage)
		}
		if m.Network != nil || m.Decode != nil || m.Repair != nil {
			t.Fatalf("disk mode measured more than the disk: %+v", m)
		}
	})
	t.Run("repair", func(t *testing.T) {
		m := run(ModeRepair).Measurements
		rm := m.Repair
		if rm == nil || rm.BytesPerSec <= 0 || rm.RepairSec <= 0 || rm.BadSlices < 1 || rm.DataBytes != 8<<20 {
			t.Fatalf("repair figure: %+v", rm)
		}
		if m.Network != nil || m.Storage != nil {
			t.Fatalf("repair mode measured more than the repair: %+v", m)
		}
		ents, _ := os.ReadDir(r.o.Dir)
		for _, e := range ents {
			t.Errorf("left behind in the incomplete dir: %s", e.Name())
		}
	})
	t.Run("full has all three and a verdict, partial modes none", func(t *testing.T) {
		rn := New(r.o)
		for mode, want := range map[string]bool{ModeFull: true, ModeDisk: false} {
			if err := rn.StartMode(mode, r.ids, "test"); err != nil {
				t.Fatal(err)
			}
			rn.Wait()
			rep := rn.Snapshot()
			if rep.Mode != mode || rep.State != StateDone {
				t.Fatalf("%s: %+v", mode, rep)
			}
			if (rep.Verdict != nil) != want {
				t.Errorf("%s: verdict present = %v, want %v", mode, rep.Verdict != nil, want)
			}
			if mode == ModeFull && (rep.Measurements.Network == nil || rep.Measurements.Decode == nil || rep.Measurements.Storage == nil) {
				t.Errorf("full run lacks a part: %+v", rep.Measurements)
			}
		}
	})
	t.Run("a reason, not a figure, when it cannot measure", func(t *testing.T) {
		o := r.o
		o.Dir = ""
		rn := New(o)
		if err := rn.StartMode(ModeRepair, nil, ""); err != nil {
			t.Fatal(err)
		}
		rn.Wait()
		if rep := rn.Snapshot(); rep.State != StateFailed || !strings.Contains(rep.Error, "incomplete directory") {
			t.Fatalf("%+v", rep)
		}
	})
	t.Run("unknown mode", func(t *testing.T) {
		if err := New(r.o).StartMode("turbo", nil, ""); !errors.Is(err, ErrBadMode) {
			t.Fatalf("err = %v", err)
		}
	})
}
