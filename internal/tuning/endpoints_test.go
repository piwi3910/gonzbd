package tuning

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeEndpoints is a server with endpoints whose counters the test drives.
type fakeEndpoints struct {
	mu     sync.Mutex
	order  []EndpointRef
	locked bool
	figs   map[string]EndpointFigures
}

func newFakeEndpoints() *fakeEndpoints {
	return &fakeEndpoints{
		order: []EndpointRef{{ID: "us", Label: "US", Host: "us.example", Port: 563}, {ID: "eu", Label: "EU", Host: "eu.example", Port: 563}},
		figs:  map[string]EndpointFigures{"us": {ID: "us"}, "eu": {ID: "eu"}},
	}
}

func (f *fakeEndpoints) EndpointServers() []EndpointServer {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []EndpointServer{{ID: "s1", Name: "Giganews", Order: slices.Clone(f.order), Locked: f.locked}}
}

func (f *fakeEndpoints) EndpointFigures(string) []EndpointFigures {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []EndpointFigures
	for _, e := range f.order {
		out = append(out, f.figs[e.ID])
	}
	return out
}

func (f *fakeEndpoints) ReorderEndpoints(_ context.Context, _ string, ids []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	by := map[string]EndpointRef{}
	for _, e := range f.order {
		by[e.ID] = e
	}
	f.order = f.order[:0]
	for _, id := range ids {
		f.order = append(f.order, by[id])
	}
	return nil
}

func (f *fakeEndpoints) LockEndpoints(context.Context, string) error {
	f.mu.Lock()
	f.locked = true
	f.mu.Unlock()
	return nil
}

func (f *fakeEndpoints) ids() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, e := range f.order {
		out = append(out, e.ID)
	}
	return out
}

// add records what the endpoints did in one sample interval.
func (f *fakeEndpoints) add(id string, ok, failed int64, bytes int64, xfer time.Duration, downs int64, downFor time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	g := f.figs[id]
	g.OK += ok
	g.Failed += failed
	g.Bytes += bytes
	g.Xfer += xfer
	g.Downs += downs
	g.DownFor += downFor
	f.figs[id] = g
}

type memEndpointStore struct {
	mu   sync.Mutex
	next int64
	ds   []EndpointDecision
}

func (m *memEndpointStore) SaveEndpointDecision(_ context.Context, d EndpointDecision) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	d.ID = m.next
	m.ds = append(m.ds, d)
	return d.ID, nil
}

func (m *memEndpointStore) EndpointDecisions(context.Context) (map[string][]EndpointDecision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string][]EndpointDecision{}
	for _, d := range m.ds {
		out[d.ServerID] = append(out[d.ServerID], d)
	}
	return out, nil
}

func (m *memEndpointStore) MarkEndpointDecisionUndone(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.ds {
		if m.ds[i].ID == id {
			m.ds[i].Undone = true
		}
	}
	return nil
}

var epT0 = time.Unix(1_700_000_000, 0)

// run takes the baseline sample and then n samples five minutes apart, each
// preceded by step(i), and returns the time of the last.
func runSamples(tn *EndpointTuner, n int, step func(i int)) time.Time {
	now := epT0
	tn.Sample(now)
	for i := range n {
		step(i)
		now = now.Add(5 * time.Minute)
		tn.Sample(now)
	}
	return now
}

// TestTunerReordersEndpoints: GONZBD-247. In both modes the tuner moves an
// alternative to the front when it was consistently more stable, had fewer
// errors or transferred faster than the preferred endpoint, records the
// decision with the numbers, and does not move it on thin or inconsistent
// evidence.
// Fails if: an endpoint is moved on one sample, on too few requests, with the
// gap not holding in every sample, or a move is recorded without its numbers.
func TestTunerReordersEndpoints(t *testing.T) {
	const mb = 1 << 20
	healthy := func(f *fakeEndpoints, id string) {
		f.add(id, 400, 2, 400*mb/100, 40*time.Second, 0, 0) // fast, almost no errors
	}
	cases := []struct {
		name string
		step func(f *fakeEndpoints, i int)
		want []string
		part string // part of the reason
	}{
		{"errors", func(f *fakeEndpoints, _ int) {
			f.add("us", 300, 40, 300*mb/100, 40*time.Second, 0, 0) // 11.8% errors
			healthy(f, "eu")
		}, []string{"eu", "us"}, "errors in"},
		{"stability", func(f *fakeEndpoints, _ int) {
			f.add("us", 0, 4, 0, 0, 1, 200*time.Second) // went down, carried nothing
			healthy(f, "eu")
		}, []string{"eu", "us"}, "went down"},
		{"speed", func(f *fakeEndpoints, _ int) {
			f.add("us", 400, 2, 400*mb/100, 160*time.Second, 0, 0) // a quarter of the speed
			healthy(f, "eu")
		}, []string{"eu", "us"}, "transferred at"},
		{"one bad sample", func(f *fakeEndpoints, i int) {
			if i == 1 {
				f.add("us", 300, 40, 300*mb/100, 40*time.Second, 0, 0)
			} else {
				healthy(f, "us")
			}
			healthy(f, "eu")
		}, []string{"us", "eu"}, ""},
		{"too few requests", func(f *fakeEndpoints, _ int) {
			f.add("us", 20, 8, 20*mb/100, 4*time.Second, 0, 0)
			f.add("eu", 20, 0, 20*mb/100, 4*time.Second, 0, 0)
		}, []string{"us", "eu"}, ""},
		{"equal", func(f *fakeEndpoints, _ int) {
			healthy(f, "us")
			healthy(f, "eu")
		}, []string{"us", "eu"}, ""},
		{"candidate down too", func(f *fakeEndpoints, _ int) {
			f.add("us", 0, 4, 0, 0, 1, 200*time.Second)
			f.add("eu", 0, 4, 0, 0, 1, 200*time.Second)
		}, []string{"us", "eu"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFakeEndpoints()
			st := &memEndpointStore{}
			tn := NewEndpointTuner(f, st, EndpointConfig{Now: func() time.Time { return epT0 }})
			runSamples(tn, 3, func(i int) { c.step(f, i) })
			if got := f.ids(); !slices.Equal(got, c.want) {
				t.Fatalf("order = %v, want %v", got, c.want)
			}
			ds := tn.Decisions("s1")
			if len(c.part) == 0 {
				if len(ds) != 0 {
					t.Fatalf("decisions = %+v, want none", ds)
				}
				return
			}
			if len(ds) != 1 || ds[0].Kind != KindEndpointOrder {
				t.Fatalf("decisions = %+v, want one endpoint_order", ds)
			}
			d := ds[0]
			if !strings.Contains(d.Reason, c.part) || !strings.Contains(d.Reason, "EU") || !strings.Contains(d.Reason, "US") {
				t.Fatalf("reason %q lacks %q or the endpoint names", d.Reason, c.part)
			}
			if len(d.Figures) != 2 || d.Figures[0].ID != "us" || d.Figures[1].ID != "eu" || d.Figures[1].Requests == 0 {
				t.Fatalf("figures = %+v, want the numbers of both endpoints", d.Figures)
			}
			if !slices.Equal(d.Before, []string{"us", "eu"}) || !slices.Equal(d.After, []string{"eu", "us"}) {
				t.Fatalf("order before %v after %v", d.Before, d.After)
			}
		})
	}

	t.Run("observation window", func(t *testing.T) {
		// Three samples a minute apart span three minutes: not enough time.
		f := newFakeEndpoints()
		tn := NewEndpointTuner(f, nil, EndpointConfig{})
		now := epT0
		tn.Sample(now)
		for range 3 {
			f.add("us", 300, 40, 300*mb/100, 40*time.Second, 0, 0)
			healthy(f, "eu")
			now = now.Add(time.Minute)
			tn.Sample(now)
		}
		if got := f.ids(); !slices.Equal(got, []string{"us", "eu"}) {
			t.Fatalf("order = %v: moved before the observation window had passed", got)
		}
	})

	t.Run("cooldown", func(t *testing.T) {
		f := newFakeEndpoints()
		tn := NewEndpointTuner(f, nil, EndpointConfig{})
		now := runSamples(tn, 3, func(int) {
			f.add("us", 300, 40, 300*mb/100, 40*time.Second, 0, 0)
			healthy(f, "eu")
		})
		if !slices.Equal(f.ids(), []string{"eu", "us"}) {
			t.Fatal("setup: no move")
		}
		// Now the new preferred endpoint is the bad one; within the cooldown nothing moves.
		for range 4 {
			f.add("eu", 300, 40, 300*mb/100, 40*time.Second, 0, 0)
			healthy(f, "us")
			now = now.Add(5 * time.Minute)
			tn.Sample(now)
		}
		if !slices.Equal(f.ids(), []string{"eu", "us"}) {
			t.Fatalf("order = %v: moved again inside the cooldown", f.ids())
		}
	})
}

// TestEndpointOrderLock: GONZBD-247. A server whose endpoints are locked is
// never reordered, however clear the evidence, and undoing a move restores
// the order and locks it.
// Fails if: a locked server is reordered, Undo does not restore the order, does
// not lock it, or the tuner repeats a move the user took back.
func TestEndpointOrderLock(t *testing.T) {
	const mb = 1 << 20
	bad := func(f *fakeEndpoints) {
		f.add("us", 300, 40, 300*mb/100, 40*time.Second, 0, 0)
		f.add("eu", 400, 2, 400*mb/100, 40*time.Second, 0, 0)
	}
	t.Run("locked", func(t *testing.T) {
		f := newFakeEndpoints()
		f.locked = true
		tn := NewEndpointTuner(f, &memEndpointStore{}, EndpointConfig{})
		runSamples(tn, 6, func(int) { bad(f) })
		if got := f.ids(); !slices.Equal(got, []string{"us", "eu"}) {
			t.Fatalf("a locked server was reordered: %v", got)
		}
		if n := len(tn.Decisions("s1")); n != 0 {
			t.Fatalf("%d decisions for a locked server", n)
		}
	})

	t.Run("undo", func(t *testing.T) {
		f := newFakeEndpoints()
		st := &memEndpointStore{}
		tn := NewEndpointTuner(f, st, EndpointConfig{})
		now := runSamples(tn, 3, func(int) { bad(f) })
		if !slices.Equal(f.ids(), []string{"eu", "us"}) {
			t.Fatal("setup: no move")
		}
		if s := tn.Status("s1", f.ids()); !s.CanUndo {
			t.Fatal("the move cannot be undone")
		}
		ctx := context.Background()
		s, err := tn.Undo(ctx, "s1")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.ids(), []string{"us", "eu"}) || !f.locked {
			t.Fatalf("after undo: order %v, locked %v, want the old order, locked", f.ids(), f.locked)
		}
		if len(s.Decisions) != 1 || !s.Decisions[0].Undone || s.CanUndo {
			t.Fatalf("status after undo = %+v", s)
		}
		if _, err := tn.Undo(ctx, "s1"); !errors.Is(err, ErrNothingToUndoEndpoints) {
			t.Fatalf("second undo err = %v, want ErrNothingToUndoEndpoints", err)
		}
		// The evidence stays bad, but the server is locked now.
		for range 8 {
			bad(f)
			now = now.Add(5 * time.Minute)
			tn.Sample(now)
		}
		if !slices.Equal(f.ids(), []string{"us", "eu"}) {
			t.Fatalf("the tuner repeated a move the user took back: %v", f.ids())
		}
	})

	t.Run("changed since", func(t *testing.T) {
		f := newFakeEndpoints()
		tn := NewEndpointTuner(f, &memEndpointStore{}, EndpointConfig{})
		runSamples(tn, 3, func(int) { bad(f) })
		_ = f.ReorderEndpoints(context.Background(), "s1", []string{"us", "eu"}) // the user reordered by hand
		if _, err := tn.Undo(context.Background(), "s1"); !errors.Is(err, ErrNothingToUndoEndpoints) {
			t.Fatalf("undo after a manual change: %v, want ErrNothingToUndoEndpoints", err)
		}
	})

	t.Run("restart", func(t *testing.T) {
		f := newFakeEndpoints()
		st := &memEndpointStore{}
		tn := NewEndpointTuner(f, st, EndpointConfig{})
		runSamples(tn, 3, func(int) { bad(f) })
		again := NewEndpointTuner(f, st, EndpointConfig{})
		if err := again.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		if ds := again.Decisions("s1"); len(ds) != 1 {
			t.Fatalf("decisions after a restart = %d, want 1", len(ds))
		}
		if _, err := again.Undo(context.Background(), "s1"); err != nil {
			t.Fatalf("undo after a restart: %v", err)
		}
	})
}
