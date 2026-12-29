package job

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/piwi3910/gonzo/internal/owner"
)

// Turning a protocol off (GONZBD-308). A protocol that is off takes no new job: every way a job is
// recorded asks the gate first. The jobs it already has are paused with the hold HoldProtocolDisabled
// (nothing is deleted, the files stay) and switching the protocol on resumes exactly those.

// ReasonProtocolDisabled is not a failure: it is the reason_code of a job the switch of its protocol
// paused, with the param protocol. It is outside Reasons and goes with HoldProtocolDisabled.
const ReasonProtocolDisabled ReasonCode = "protocol_disabled"

// ErrProtocolDisabled is what a submission of a protocol that is switched off fails with. Use
// errors.Is; errors.As to *ProtocolDisabledError gives the protocol.
var ErrProtocolDisabled = errors.New("job: the protocol is switched off")

// ProtocolDisabledError names the protocol a refused submission belongs to. Its text carries the
// reason code, so a log line of a client API that shows only the error says why.
type ProtocolDisabledError struct{ Protocol Kind }

func (e *ProtocolDisabledError) Error() string {
	return fmt.Sprintf("%s: protocol %s is switched off", ReasonProtocolDisabled, e.Protocol)
}

// Is makes errors.Is(err, ErrProtocolDisabled) true.
func (e *ProtocolDisabledError) Is(target error) bool { return target == ErrProtocolDisabled }

// SetGate installs the check every new job passes: it reports whether jobs of the kind may be added.
// A nil gate allows everything. It is called outside any transaction.
func (r *Repo) SetGate(f func(ctx context.Context, k Kind) bool) { r.gate = f }

// admitKinds returns ErrProtocolDisabled for the first kind the gate refuses.
func (r *Repo) admitKinds(ctx context.Context, kinds ...Kind) error {
	if r.gate == nil {
		return nil
	}
	for _, k := range kinds {
		k = k.OrNZB()
		if !r.gate(ctx, k) {
			return &ProtocolDisabledError{Protocol: k}
		}
	}
	return nil
}

func protocolPausable(s State) bool { return s == Queued || s == Downloading }

// kindIn renders `kind IN (?,...)` for kinds; an empty list matches nothing.
func kindIn(kinds []Kind) (string, []any) {
	if len(kinds) == 0 {
		return "0", nil
	}
	args := make([]any, len(kinds))
	for i, k := range kinds {
		args[i] = string(k)
	}
	return "kind IN (?" + strings.Repeat(",?", len(kinds)-1) + ")", args
}

// idsWhere lists the ids of jobs matching cond, whoever owns them: the switch is the system's.
func (r *Repo) idsWhere(ctx context.Context, cond string, args ...any) ([]string, error) {
	rows, err := r.s.Read().QueryContext(ctx, `SELECT id FROM jobs WHERE `+cond+` ORDER BY position, created_at, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("job: list jobs of a protocol: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, errors.Join(rows.Err(), rows.Close())
}

// PauseProtocols pauses the queued and downloading jobs of the kinds with the hold
// HoldProtocolDisabled and the reason code protocol_disabled (param protocol), and returns how many
// it paused. A job the user paused already is left as it is, so it is not resumed with the rest.
// Jobs in post-processing run on to their publish.
func (r *Repo) PauseProtocols(ctx context.Context, kinds []Kind) (int, error) {
	ctx = owner.Unscoped(ctx)
	cond, args := kindIn(kinds)
	ids, err := r.idsWhere(ctx, cond+` AND state IN (?, ?)`, append(args, string(Queued), string(Downloading))...)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		var k string
		if err := r.s.Read().QueryRowContext(ctx, `SELECT kind FROM jobs WHERE id = ?`, id).Scan(&k); err != nil {
			continue
		}
		reason := NewReason(ReasonProtocolDisabled, "protocol", k)
		err := r.hold(ctx, id, HoldProtocolDisabled, "The protocol is switched off", reason, protocolPausable)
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

// ResumeProtocols queues again the jobs of the kinds that PauseProtocols paused, and no others, and
// returns how many it resumed.
func (r *Repo) ResumeProtocols(ctx context.Context, kinds []Kind) (int, error) {
	ctx = owner.Unscoped(ctx)
	cond, args := kindIn(kinds)
	ids, err := r.idsWhere(ctx, cond+` AND state = ? AND hold = ?`, append(args, string(Paused), HoldProtocolDisabled)...)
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
