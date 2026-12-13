package servers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/piwi3910/gonzbd/internal/tuning"
)

// SetTuner attaches the adaptive connection tuner. Call it before Start and
// before the first Reload; the tuner reads and drives this manager through
// TuningSource. Without a tuner servers use their configured connections.
func (m *Manager) SetTuner(t *tuning.Tuner) { m.tuner = t }

// Tuner returns the attached tuner, or nil.
func (m *Manager) Tuner() *tuning.Tuner { return m.tuner }

// TuningSource returns the tuning.Source backed by this manager.
func (m *Manager) TuningSource() tuning.Source { return tuningSource{m} }

// info describes e to the tuner. The ceiling is the configured connection
// count, lowered by a provider cap the pool learned from refused connections.
func (e *entry) info() tuning.ServerInfo {
	ceiling := e.srv.MaxConns
	if ps, ok := e.fetcher.(poolStatser); ok {
		if c := ps.Stats().Ceiling; c > 0 {
			ceiling = min(ceiling, c)
		}
	}
	return tuning.ServerInfo{
		ID: e.srv.ID, Name: e.srv.Name, Fallback: e.srv.Role == RoleFallback,
		Ceiling: max(ceiling, 1), Depth: e.depth, Account: e.srv.AccountID, AccountMax: e.srv.AccountMaxConns,
	}
}

// initTuning gives a new entry the connection limit the tuner starts it with.
func (m *Manager) initTuning(e *entry) {
	if m.tuner == nil {
		return
	}
	n := m.tuner.Initial(e.info())
	e.tuned.Store(int32(n)) //nolint:gosec // bounded by the configured connections
	if l, ok := e.fetcher.(limiter); ok {
		l.SetLimit(n)
	}
}

type tuningSource struct{ m *Manager }

// Servers lists the enabled servers that are under quota.
func (s tuningSource) Servers() []tuning.ServerInfo {
	m := s.m
	now := m.o.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []tuning.ServerInfo
	for _, e := range m.entries {
		if !e.srv.Enabled {
			continue
		}
		e.roll(now)
		if q := e.srv.QuotaBytes; q > 0 && e.usage.Load() >= q {
			continue
		}
		out = append(out, e.info())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// timer is implemented by fetchers that time their replies (nntp.Pool).
type timer interface {
	Timing() (replies int64, wait, xfer time.Duration)
}

// Counters returns the cumulative useful bytes and article results of a server.
func (s tuningSource) Counters(id string) (tuning.Counters, bool) {
	s.m.mu.RLock()
	e := s.m.entries[id]
	s.m.mu.RUnlock()
	if e == nil {
		return tuning.Counters{}, false
	}
	c := tuning.Counters{Bytes: e.bytes.Load(), OK: e.ok.Load(), Failed: e.failed.Load(), Missing: e.missing.Load()}
	if t, ok := e.fetcher.(timer); ok {
		c.Replies, c.Wait, c.Xfer = t.Timing()
	}
	return c, true
}

// Apply sets the connections a server may use: the engine's slots for it and
// the pool's connection limit.
func (s tuningSource) Apply(id string, limit int) {
	s.m.mu.RLock()
	e := s.m.entries[id]
	s.m.mu.RUnlock()
	if e == nil || limit < 1 {
		return
	}
	e.tuned.Store(int32(limit)) //nolint:gosec // bounded by the configured connections
	if l, ok := e.fetcher.(limiter); ok {
		l.SetLimit(limit)
	}
}

// tuningRequest sets the tuning mode. "auto" lets the tuner decide again;
// "pin" holds the connection count at Connections, or at the count in use now
// when Connections is omitted. Without a mode, Override keeps working as it
// did: a number pins, null releases.
type tuningRequest struct {
	Mode        string `json:"mode"`
	Connections *int   `json:"connections"`
	Override    *int   `json:"override"`
}

func (m *Manager) handleTuning(w http.ResponseWriter, r *http.Request) {
	if m.tuner == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "adaptive tuning is not enabled"})
		return
	}
	st, ok := m.tuner.Status(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "this server is not being tuned (it may be disabled)"})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleUndoTuning restores the connection count the tuner lowered and pins
// it (GONZBD-159). 409 means there is nothing to undo any more.
func (m *Manager) handleUndoTuning(w http.ResponseWriter, r *http.Request) {
	if m.tuner == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "adaptive tuning is not enabled"})
		return
	}
	st, err := m.tuner.Undo(context.WithoutCancel(r.Context()), r.PathValue("id"))
	switch {
	case errors.Is(err, tuning.ErrUnknown):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "this server is not being tuned (it may be disabled)"})
	case errors.Is(err, tuning.ErrNothingToUndo):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the tuner has not lowered this server's connections, or has changed them since, so there is nothing to undo"})
	case err != nil:
		writeErr(w, err)
	default:
		writeJSON(w, http.StatusOK, st)
	}
}

func (m *Manager) handleSetTuning(w http.ResponseWriter, r *http.Request) {
	if m.tuner == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "adaptive tuning is not enabled"})
		return
	}
	var req tuningRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the request body is not valid JSON", "field": "body"})
		return
	}
	id := r.PathValue("id")
	override := req.Override
	switch req.Mode {
	case "":
	case "auto":
		override = nil
	case "pin":
		override = req.Connections
		if override == nil {
			override = req.Override
		}
		if override == nil {
			cur, ok := m.tuner.Status(id)
			if !ok {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "this server is not being tuned (it may be disabled)"})
				return
			}
			n := cur.Tuned
			override = &n
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the mode must be auto or pin", "field": "mode"})
		return
	}
	st, err := m.tuner.SetOverride(context.WithoutCancel(r.Context()), id, override)
	switch {
	case errors.Is(err, tuning.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "field": "override"})
	case errors.Is(err, tuning.ErrUnknown):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "this server is not being tuned (it may be disabled)"})
	case err != nil:
		writeErr(w, err)
	default:
		writeJSON(w, http.StatusOK, st)
	}
}
