package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/piwi3910/gonzo/internal/job"
)

// KeyProtocolsDisabled is the setting that holds the protocols the user switched off (GONZBD-308): a
// JSON list of job kinds. All protocols are on until one is named here; it is one setting, kept in
// backups with the rest.
const KeyProtocolsDisabled = "protocols_disabled"

// ProtocolsDisabled returns the set of protocols that are switched off. A damaged value and an
// unknown name leave the protocol on.
func (st *Store) ProtocolsDisabled(ctx context.Context) (map[job.Kind]bool, error) {
	out := map[job.Kind]bool{}
	v, ok, err := st.Get(ctx, KeyProtocolsDisabled)
	if err != nil || !ok {
		return out, err
	}
	var raw []string
	if json.Unmarshal([]byte(v), &raw) != nil {
		return out, nil
	}
	for _, s := range raw {
		if k, ok := job.ParseKind(s); ok {
			out[k] = true
		}
	}
	return out, nil
}

// ProtocolEnabled reports whether jobs of kind k may be added and run.
func (st *Store) ProtocolEnabled(ctx context.Context, k job.Kind) (bool, error) {
	off, err := st.ProtocolsDisabled(ctx)
	return !off[k.OrNZB()], err
}

// SetProtocolEnabled switches one protocol on or off.
func (st *Store) SetProtocolEnabled(ctx context.Context, k job.Kind, on bool) error {
	if !k.Valid() {
		return fmt.Errorf("settings: unknown protocol %q", string(k))
	}
	off, err := st.ProtocolsDisabled(ctx)
	if err != nil {
		return err
	}
	if on {
		delete(off, k)
	} else {
		off[k] = true
	}
	names := make([]string, 0, len(off))
	for k := range off {
		names = append(names, string(k))
	}
	sort.Strings(names) // the stored text is stable
	b, err := json.Marshal(names)
	if err != nil {
		return err
	}
	return st.Set(ctx, KeyProtocolsDisabled, string(b))
}

// ProtocolGate is the job repo's gate (job.Repo.SetGate): it reports whether jobs of kind k may be
// added. It reads the setting every time, so a job added right after a switch is judged by the new
// value, and it lets a job in when the read fails: a broken read does not stop every download.
func (st *Store) ProtocolGate(ctx context.Context, k job.Kind) bool {
	on, err := st.ProtocolEnabled(ctx, k)
	return err != nil || on
}
