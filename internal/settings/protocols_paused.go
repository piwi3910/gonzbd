package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// KeyProtocolsPaused is the setting that holds the protocols the user paused at runtime
// (GONZBD-311): a JSON object of job kind to the end of the pause as RFC 3339, or "" for a pause
// without an end. It is not the switch of GONZBD-308 (KeyProtocolsDisabled): a paused protocol
// still takes new jobs, they wait. It is one setting, kept in backups with the rest, and it
// survives a restart. The global flag (KeyDownloadsPaused) is separate and wins over it.
const KeyProtocolsPaused = "protocols_paused"

// PausedProtocols maps each paused protocol to the end of its pause; the zero time is a pause
// without an end.
type PausedProtocols map[job.Kind]time.Time

// pausedCacheTTL is how long the engine's reads of the paused set may be stale. A write through
// this store drops the cache at once.
const pausedCacheTTL = time.Second

// pausedCache is shared by the copies of a Store (the engine asks several times a second).
type pausedCache struct {
	mu  sync.Mutex
	at  time.Time
	val PausedProtocols
	ok  bool
}

// ProtocolsPaused returns the protocols that are paused. A damaged value, an unknown name and a
// damaged time leave a protocol running or paused without an end respectively: a read that cannot
// be understood never pauses a protocol it does not name.
func (st *Store) ProtocolsPaused(ctx context.Context) (PausedProtocols, error) {
	out := PausedProtocols{}
	v, ok, err := st.Get(ctx, KeyProtocolsPaused)
	if err != nil || !ok {
		return out, err
	}
	var raw map[string]string
	if json.Unmarshal([]byte(v), &raw) != nil {
		return out, nil
	}
	for name, until := range raw {
		k, ok := job.ParseKind(name)
		if !ok {
			continue
		}
		var t time.Time
		if until != "" {
			if t, err = time.Parse(time.RFC3339Nano, until); err != nil {
				t = time.Time{}
			}
		}
		out[k] = t
	}
	return out, nil
}

// ProtocolsPausedCached is ProtocolsPaused for hot paths: it reads the database at most once a
// second, and a write through SetProtocolsPaused is seen at once. The map must not be changed.
func (st *Store) ProtocolsPausedCached() map[job.Kind]bool {
	c := st.pp
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.ok || time.Since(c.at) > pausedCacheTTL {
		p, err := st.ProtocolsPaused(context.Background())
		if err != nil && c.ok {
			return pausedSet(c.val) // keep the last answer
		}
		c.val, c.at, c.ok = p, time.Now(), err == nil
	}
	return pausedSet(c.val)
}

func pausedSet(p PausedProtocols) map[job.Kind]bool {
	out := make(map[job.Kind]bool, len(p))
	for k := range p {
		out[k] = true
	}
	return out
}

// SetProtocolsPaused stores the paused protocols in one write.
func (st *Store) SetProtocolsPaused(ctx context.Context, p PausedProtocols) error {
	raw := make(map[string]string, len(p))
	for k, t := range p {
		if !k.Valid() {
			return fmt.Errorf("settings: unknown protocol %q", string(k))
		}
		if t.IsZero() {
			raw[string(k)] = ""
		} else {
			raw[string(k)] = t.UTC().Format(time.RFC3339Nano)
		}
	}
	b, err := json.Marshal(raw) // map keys are sorted: the stored text is stable
	if err != nil {
		return err
	}
	err = st.Set(ctx, KeyProtocolsPaused, string(b))
	if st.pp != nil {
		st.pp.mu.Lock()
		st.pp.ok = false
		st.pp.mu.Unlock()
	}
	return err
}
