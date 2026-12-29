package torrentdl

import (
	"context"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// codedPath is a path a test switches down with a reason code.
type codedPath struct {
	mu   sync.Mutex
	down *torrentnet.DownError
}

func (p *codedPath) set(d *torrentnet.DownError) { p.mu.Lock(); p.down = d; p.mu.Unlock() }

func (p *codedPath) Resolve(context.Context) (torrentnet.Route, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down != nil {
		return torrentnet.Route{}, p.down
	}
	return torrentnet.Route{Mode: torrentnet.Interface, Iface: "wg0"}, nil
}

// TestKillSwitchEventOnStateChangeOnly fails if OnPath is told at every look at the path instead of
// at a change: a path that stays down for many looks is one event, up again is a second one, and
// going down again a third; each says the state, the reason code and its params.
func TestKillSwitchEventOnStateChangeOnly(t *testing.T) {
	var mu sync.Mutex
	var got []PathChange
	path := &codedPath{}
	d := New(Options{Path: path, OnPath: func(c PathChange) { mu.Lock(); got = append(got, c); mu.Unlock() }})
	ctx := t.Context()
	look := func(n int) {
		for range n {
			d.Refresh(ctx)
		}
	}
	events := func() []PathChange { mu.Lock(); defer mu.Unlock(); return append([]PathChange(nil), got...) }

	look(5) // up from the start: nothing to tell
	if n := len(events()); n != 0 {
		t.Fatalf("%d events while the path stays up", n)
	}
	path.set(&torrentnet.DownError{Code: torrentnet.CodeInterfaceDown, Reason: "interface wg0 is down", Params: map[string]any{"interface": "wg0"}})
	look(10)
	if ev := events(); len(ev) != 1 || !ev[0].Down || ev[0].Code != "interface_down" || ev[0].Params["interface"] != "wg0" || ev[0].Reason == "" {
		t.Fatalf("after ten looks at a path that stays down: %+v", ev)
	}
	path.set(&torrentnet.DownError{Code: torrentnet.CodeInterfaceMissing, Reason: "interface wg0 does not exist"})
	look(3) // the reason changed, the state did not
	if n := len(events()); n != 1 {
		t.Fatalf("a changed reason made %d events", n)
	}
	path.set(nil)
	look(5)
	if ev := events(); len(ev) != 2 || ev[1].Down {
		t.Fatalf("up again: %+v", ev)
	}
	path.set(&torrentnet.DownError{Code: torrentnet.CodeNoProxy, Reason: "no SOCKS5 proxy is set"})
	look(2)
	if ev := events(); len(ev) != 3 || !ev[2].Down || ev[2].Code != "no_proxy" {
		t.Fatalf("down again: %+v", ev)
	}
}
