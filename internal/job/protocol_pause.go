package job

import (
	"context"
	"errors"

	"github.com/piwi3910/gonzo/internal/owner"
)

// Pausing a protocol at runtime (GONZBD-311). It is not switching the protocol off (GONZBD-308): a
// paused protocol still takes new jobs, they are recorded and wait in the queue. The jobs that are
// downloading when the protocol is paused are paused with the hold HoldProtocolPaused; the queued
// ones are held by the engine (engine.ProtocolPausedAdmitter) and need no state change. Resuming the
// protocol resumes exactly the jobs that carry the hold.

// ReasonProtocolPaused is not a failure: it is the reason_code of a job the pause of its protocol
// paused, with the param protocol. It is outside Reasons and goes with HoldProtocolPaused.
const ReasonProtocolPaused ReasonCode = "protocol_paused"

func protocolRunning(s State) bool { return s == Downloading }

// PauseProtocolRuns pauses the downloading jobs of the kinds with the hold HoldProtocolPaused and
// the reason code protocol_paused (param protocol), and returns how many it paused. A job the user
// paused already is left as it is. Jobs in post-processing run on to their publish, and a torrent
// that seeds keeps seeding.
func (r *Repo) PauseProtocolRuns(ctx context.Context, kinds []Kind) (int, error) {
	ctx = owner.Unscoped(ctx)
	cond, args := kindIn(kinds)
	ids, err := r.idsWhere(ctx, cond+` AND state = ?`, append(args, string(Downloading))...)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		var k string
		if err := r.s.Read().QueryRowContext(ctx, `SELECT kind FROM jobs WHERE id = ?`, id).Scan(&k); err != nil {
			continue
		}
		reason := NewReason(ReasonProtocolPaused, "protocol", string(Kind(k).OrNZB()))
		err := r.hold(ctx, id, HoldProtocolPaused, "The protocol is paused", reason, protocolRunning)
		switch {
		case err == nil:
			n++
		case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrNotFound):
			// It moved on between the list and the pause.
		default:
			return n, err
		}
	}
	return n, nil
}

// ResumeProtocolRuns queues again the jobs of the kinds that PauseProtocolRuns paused, and no
// others, and returns how many it resumed.
func (r *Repo) ResumeProtocolRuns(ctx context.Context, kinds []Kind) (int, error) {
	ctx = owner.Unscoped(ctx)
	cond, args := kindIn(kinds)
	ids, err := r.idsWhere(ctx, cond+` AND state = ? AND hold = ?`, append(args, string(Paused), HoldProtocolPaused)...)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		switch err := r.Transition(ctx, id, Queued, ""); {
		case err == nil:
			n++
		case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrNotFound):
		default:
			return n, err
		}
	}
	return n, nil
}
