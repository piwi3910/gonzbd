package engine

import (
	"slices"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestProtocolAdmitterHoldsSwitchedOffKind: GONZBD-308. A queued job whose protocol is switched off is
// held with the kind protocol_disabled and never picked, so a job that comes back to the queue (resumed
// by hand, retried) does not start; jobs of other protocols start as before.
// Fails if: a job of the off protocol is picked, the hold has another kind, or another protocol is held.
func TestProtocolAdmitterHoldsSwitchedOffKind(t *testing.T) {
	off := map[job.Kind]bool{job.KindTorrent: true}
	e := New(Options{Admitters: []Admitter{ProtocolAdmitter(func() map[job.Kind]bool { return off })}})
	queue := []job.Job{
		{ID: "t", Kind: job.KindTorrent, State: job.Queued},
		{ID: "n", State: job.Queued}, // no kind: a Usenet job
	}
	p := e.pickNext(slices.Clone(queue), nil, 5, false)
	var got []string
	for {
		j, ok := p.next()
		if !ok {
			break
		}
		p.started(j)
		got = append(got, j.ID)
	}
	if !slices.Equal(got, []string{"n"}) {
		t.Errorf("started %v, want only the usenet job", got)
	}
	if h, held := e.HeldBy(queue[0]); !held || h.Kind != KindProtocolDisabled {
		t.Errorf("HeldBy = %+v %v, want protocol_disabled", h, held)
	}
	if _, held := e.HeldBy(queue[1]); held {
		t.Error("a usenet job is held while only torrents are off")
	}
	delete(off, job.KindTorrent)
	if _, held := e.HeldBy(queue[0]); held {
		t.Error("the torrent job is still held after the switch went on")
	}
}
