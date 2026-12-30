package api

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/notify"
)

// watchRig is a watcher over a list the test sets, and the events it raised.
type watchRig struct {
	list   []sourceDTO
	events []activity.Event
	w      *sourceWatcher
}

func newWatchRig() *watchRig {
	r := &watchRig{}
	r.w = newSourceWatcher(func(context.Context) []sourceDTO { return r.list }, func(e activity.Event) { r.events = append(r.events, e) })
	return r
}

func (r *watchRig) set(id, kind, state, reason string) {
	d := sourceDTO{ID: id, Kind: kind, Name: id, Enabled: state != SourceDisabled, State: state}
	if reason != "" {
		d.StateReason = &sourceReason{Code: reason}
	}
	for i := range r.list {
		if r.list[i].ID == id {
			r.list[i] = d
			return
		}
	}
	r.list = append(r.list, d)
}

func (r *watchRig) poll() []activity.Event {
	r.events = nil
	r.w.poll(context.Background())
	return r.events
}

// TestSourceDownEventAllKinds: a debrid account, a remote source and a site raise source.down with
// the kind, the id and the reason code when they go down, and source.up when they work again. Usenet
// servers and the torrent network are not raised here (server.down and torrent.killswitch exist for
// them). Fails if a kind is left out, if the params are not those of the source, or if a Usenet server
// is announced twice.
func TestSourceDownEventAllKinds(t *testing.T) {
	r := newWatchRig()
	r.set("server:1", "nzb", SourceHealthy, "")
	r.set("debrid:d1", "debrid", SourceHealthy, "")
	r.set("remote:r1", "remote", SourceIdle, "")
	r.set("site:files.example.org", "http", SourceIdle, "")
	r.set("torrent:network", "torrent", SourceHealthy, "")
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("the first look raised %+v", ev)
	}

	r.set("server:1", "nzb", SourceDown, "server_down")
	r.set("debrid:d1", "debrid", SourceDown, "token_refused")
	r.set("remote:r1", "remote", SourceDown, "unreachable")
	r.set("site:files.example.org", "http", SourceDown, "unreachable")
	r.set("torrent:network", "torrent", SourceDown, "path_down")
	ev := r.poll()
	if len(ev) != 3 {
		t.Fatalf("down: %d events %+v, want one each for debrid, remote and site", len(ev), ev)
	}
	want := map[string][2]string{"debrid:d1": {"debrid", "token_refused"}, "remote:r1": {"remote", "unreachable"}, "site:files.example.org": {"http", "unreachable"}}
	for _, e := range ev {
		p := e.Params
		w, ok := want[e.TargetID]
		if e.Type != notify.TypeSourceDown || !ok || p["kind"] != w[0] || p["id"] != e.TargetID || p["reason"] != w[1] || e.Title != "" || e.Detail != "" {
			t.Errorf("event = %+v", e)
		}
		delete(want, e.TargetID)
	}
	if len(want) != 0 {
		t.Errorf("no event for %v", want)
	}

	r.set("server:1", "nzb", SourceHealthy, "")
	r.set("debrid:d1", "debrid", SourceHealthy, "")
	r.set("remote:r1", "remote", SourceIdle, "")
	r.set("site:files.example.org", "http", SourceSlow, "x")
	r.set("torrent:network", "torrent", SourceHealthy, "")
	ev = r.poll()
	if len(ev) != 3 {
		t.Fatalf("up: %d events %+v", len(ev), ev)
	}
	for _, e := range ev {
		if e.Type != notify.TypeSourceUp || e.Params["name"] == "" || e.Params["reason"] != nil {
			t.Errorf("event = %+v", e)
		}
	}
}

// TestSourceDownEventStateChangeOnly: a source that stays down raises nothing at the next looks, one
// that is down when Gonzo starts is the baseline and not news, and a flap raises one event for each
// change. Fails if a source that stays down is announced again.
func TestSourceDownEventStateChangeOnly(t *testing.T) {
	r := newWatchRig()
	r.set("debrid:d1", "debrid", SourceDown, "token_refused")
	r.set("remote:r1", "remote", SourceHealthy, "")
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("a source already down at the start raised %+v", ev)
	}
	r.set("remote:r1", "remote", SourceDown, "unreachable")
	if ev := r.poll(); len(ev) != 1 || ev[0].TargetID != "remote:r1" {
		t.Fatalf("going down: %+v", ev)
	}
	for i := range 4 {
		if ev := r.poll(); len(ev) != 0 {
			t.Fatalf("look %d of sources that stay down raised %+v", i, ev)
		}
	}
	// Down for another reason is still down: no second event.
	r.set("remote:r1", "remote", SourceDown, "tls_failed")
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("a changed reason raised %+v", ev)
	}
	r.set("remote:r1", "remote", SourceIdle, "")
	if ev := r.poll(); len(ev) != 1 || ev[0].Type != notify.TypeSourceUp {
		t.Fatalf("recovery: %+v", ev)
	}
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("a source that works raised %+v", ev)
	}
	r.set("remote:r1", "remote", SourceDown, "unreachable")
	if ev := r.poll(); len(ev) != 1 || ev[0].Type != notify.TypeSourceDown {
		t.Fatalf("down again: %+v", ev)
	}
}

// TestSourceDownDisabledSilent: a source that is switched off raises nothing, neither for going down
// nor for coming back, and one that is switched off while down does not announce a recovery. Fails
// if a disabled source raises an event.
func TestSourceDownDisabledSilent(t *testing.T) {
	r := newWatchRig()
	r.set("site:a.example", "http", SourceDisabled, "switched_off")
	r.set("debrid:d1", "debrid", SourceDown, "service_down")
	r.poll()
	for _, state := range []string{SourceDisabled, SourceDisabled} {
		r.set("site:a.example", "http", state, "switched_off")
		if ev := r.poll(); len(ev) != 0 {
			t.Fatalf("a disabled source raised %+v", ev)
		}
	}
	// Switched off while down: nothing, and nothing when it is switched on and works.
	r.set("debrid:d1", "debrid", SourceDisabled, "switched_off")
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("switching off a down source raised %+v", ev)
	}
	r.set("debrid:d1", "debrid", SourceIdle, "")
	if ev := r.poll(); len(ev) != 0 {
		t.Fatalf("switching on raised %+v", ev)
	}
	// A source that is on and then goes down is announced as usual.
	r.set("debrid:d1", "debrid", SourceDown, "service_down")
	if ev := r.poll(); len(ev) != 1 {
		t.Fatalf("down after being on: %+v", ev)
	}
}

// TestSourceWatchReadsTheRealList: over the sources list of a real installation, a debrid account whose
// token is refused raises one source.down, and a remote source whose test failed raises one, each once.
// Fails if the watcher does not read the same states GET /api/v1/sources shows.
func TestSourceWatchReadsTheRealList(t *testing.T) {
	f := newSourcesFixture(t)
	ctx := context.Background()
	var got []activity.Event
	w := newSourceWatcher(f.e.api.sourceList, func(e activity.Event) { got = append(got, e) })
	w.poll(ctx)
	if len(got) != 0 {
		t.Fatalf("baseline raised %+v", got)
	}
	f.e.api.probes.record("remote:"+f.remote, false)
	if _, err := f.e.api.debrid.Check(ctx, f.debrid); err == nil {
		t.Fatal("the fake accepted a wrong token")
	}
	w.poll(ctx)
	w.poll(ctx)
	ids := map[string]string{}
	for _, e := range got {
		ids[e.TargetID] = e.Type + "/" + str(e.Params["reason"])
	}
	if len(got) != 2 || ids["debrid:"+f.debrid] != "source.down/token_refused" || ids["remote:"+f.remote] != "source.down/unreachable" {
		t.Fatalf("events = %v", ids)
	}
}

func str(v any) string { s, _ := v.(string); return s }
