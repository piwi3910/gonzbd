package servers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/replies"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// endpointer is implemented by fetchers that serve a server with several
// endpoints (nntp.EndpointSet).
type endpointer interface {
	Endpoints() []nntp.EndpointStatus
	Counters() []nntp.EndpointCounters
	RestoreCounters(id string, bytes, ok, missing, failed int64)
	SetOrder(ids []string)
	SetMode(mode string)
	SetDistinctSpools(v bool)
}

// EndpointDown describes the spell an endpoint is in while it is down.
type EndpointDown struct {
	Since               time.Time `json:"since"`
	NextProbe           time.Time `json:"next_probe"`
	LastError           string    `json:"last_error"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	// ProbesOK counts the probes in a row that succeeded since; the endpoint
	// returns after enough of them over the probe period.
	ProbesOK int `json:"probes_ok"`
	// Flaps counts how often it went down again soon after returning; the
	// more, the longer it must prove itself.
	Flaps int `json:"flaps"`
}

// PipelineStatus is the pipelining of a server or one endpoint: the depth set
// (the ceiling), the depth in use, and why it is lower.
type PipelineStatus struct {
	Configured int `json:"configured"`
	Effective  int `json:"effective"`
	// Supported is false after the server reset or closed pipelined
	// connections and gonzbd lowered the depth to 1 (the evidence is in
	// Reason); the configured depth is tried again after 24 hours.
	Supported bool      `json:"supported"`
	Reason    string    `json:"reason,omitempty"`
	Since     time.Time `json:"since,omitzero"`
}

func pipelineStatus(configured, effective int, reason string, since time.Time) *PipelineStatus {
	return &PipelineStatus{Configured: configured, Effective: effective, Supported: reason == "", Reason: reason, Since: since}
}

// EndpointStats are the counters and health of one endpoint of a server.
type EndpointStats struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	TLS      bool   `json:"tls"`
	Position int    `json:"position"`
	// Using is set while the endpoint takes new requests: in failover mode the
	// first healthy endpoint, in load-balance mode every healthy one.
	Using   bool          `json:"using"`
	Healthy bool          `json:"healthy"`
	Down    *EndpointDown `json:"down,omitempty"`
	// Connections are the endpoint's open connections.
	Connections     int   `json:"connections"`
	Bytes           int64 `json:"bytes"`
	ArticlesOK      int64 `json:"articles_ok"`
	ArticlesMissing int64 `json:"articles_missing"`
	ArticlesFailed  int64 `json:"articles_failed"`
	// LatencyP95Ms is the 95th percentile of the endpoint's request latency.
	LatencyP95Ms float64 `json:"latency_p95_ms"`
	// ProbeMs is how long the last successful probe of the endpoint took.
	ProbeMs int64 `json:"probe_ms"`
	// Weight is the share of the load load-balance mode gives the endpoint,
	// 0..1 relative to the best; 1 until it was measured.
	Weight float64 `json:"weight"`
	// Pipeline is the endpoint's pipelining: hosts of one server can differ.
	Pipeline *PipelineStatus `json:"pipeline,omitempty"`
	// Replies are the replies the endpoint gave that were not a success.
	Replies    []replies.Reply `json:"replies"`
	ErrorsHour int64           `json:"errors_hour"`
}

// EndpointSnapshot is the telemetry of one endpoint for the metrics.
type EndpointSnapshot struct {
	ID, Label, Host string
	Port            int
	Position        int
	Using, Healthy  bool
	Conns           int
	Bytes           int64
	OK, Missing     int64
	Failed          int64
	Downs           int64
	NetBytes        int64
	PipelineDepth   int // effective depth of the endpoint
}

// endpointStats is the per-endpoint part of Stats; nil for a server with one
// address.
func (m *Manager) endpointStats(e *entry, serverID string) []EndpointStats {
	ep, ok := e.fetcher.(endpointer)
	if !ok {
		return nil
	}
	all := m.replies.Server(serverID)
	st := ep.Endpoints()
	out := make([]EndpointStats, 0, len(st))
	for _, s := range st {
		x := EndpointStats{
			ID: s.ID, Label: s.Label, Host: s.Host, Port: s.Port, TLS: s.TLS, Position: s.Position, Using: s.Using, Healthy: s.Healthy,
			Connections: s.Conns, Bytes: s.Bytes, ArticlesOK: s.OK, ArticlesMissing: s.Missing, ArticlesFailed: s.Failed,
			LatencyP95Ms: s.LatencyP95, ProbeMs: s.ProbeMs, Weight: s.Weight,
			Pipeline: pipelineStatus(s.PipelineConfigured, s.PipelineDepth, s.PipelineReason, s.PipelineSince), Replies: []replies.Reply{},
		}
		if !s.Healthy {
			x.Down = &EndpointDown{Since: s.DownSince, NextProbe: s.NextProbe, LastError: s.LastError, ConsecutiveFailures: s.Failures, ProbesOK: s.ProbesOK, Flaps: s.Flaps}
		}
		for _, r := range all {
			if r.Endpoint != s.ID {
				continue
			}
			x.Replies = append(x.Replies, r)
			if r.Kind == replies.KindError || r.Kind == replies.KindConnection {
				x.ErrorsHour += r.CountHour
			}
		}
		out = append(out, x)
	}
	return out
}

// endpointSnapshots is the per-endpoint telemetry of a server.
func endpointSnapshots(f any) []EndpointSnapshot {
	ep, ok := f.(endpointer)
	if !ok {
		return nil
	}
	st, cs := ep.Endpoints(), ep.Counters()
	downs := map[string]int64{}
	for _, c := range cs {
		downs[c.ID] = c.Downs
	}
	out := make([]EndpointSnapshot, 0, len(st))
	for _, s := range st {
		out = append(out, EndpointSnapshot{ID: s.ID, Label: s.Name(), Host: s.Host, Port: s.Port, Position: s.Position, Using: s.Using, Healthy: s.Healthy,
			Conns: s.Conns, Bytes: s.Bytes, OK: s.OK, Missing: s.Missing, Failed: s.Failed, Downs: downs[s.ID], NetBytes: s.Bytes, PipelineDepth: s.PipelineDepth})
	}
	return out
}

// applyEndpointSettings brings a live fetcher in line with the server's
// endpoint order, mode and spool flag, without dropping connections.
func applyEndpointSettings(e *entry) {
	ep, ok := e.fetcher.(endpointer)
	if !ok {
		return
	}
	ids := make([]string, len(e.srv.Endpoints))
	for i, x := range e.srv.Endpoints {
		ids[i] = x.ID
	}
	ep.SetOrder(ids)
	ep.SetMode(e.srv.Mode())
	ep.SetDistinctSpools(e.srv.DistinctSpools())
}

// restoreEndpointCounters loads the persisted counters of the endpoints of a
// new entry into its fetcher.
func (m *Manager) restoreEndpointCounters(ctx context.Context, e *entry) error {
	ep, ok := e.fetcher.(endpointer)
	if !ok {
		return nil
	}
	cs, err := loadEndpointCounters(ctx, m.st.Read(), e.srv.ID)
	if err != nil {
		return err
	}
	for id, c := range cs {
		ep.RestoreCounters(id, c.bytes, c.ok, c.missing, c.failed)
	}
	return nil
}

// carryEndpointCounters copies the counters of a replaced fetcher's endpoints
// into its successor, matching them by id.
func carryEndpointCounters(from, to *entry) {
	a, ok := from.fetcher.(endpointer)
	b, ok2 := to.fetcher.(endpointer)
	if !ok || !ok2 {
		return
	}
	for _, c := range a.Counters() {
		b.RestoreCounters(c.ID, c.Bytes, c.OK, c.Missing, c.Failed)
	}
}

// endpointRow is one endpoint's counters as the flush persists them.
type endpointRow struct {
	server, endpoint           string
	bytes, ok, missing, failed int64
}

func (m *Manager) endpointRows() []endpointRow {
	var rows []endpointRow
	for _, e := range m.entries {
		ep, ok := e.fetcher.(endpointer)
		if !ok {
			continue
		}
		for _, c := range ep.Counters() {
			rows = append(rows, endpointRow{server: e.srv.ID, endpoint: c.ID, bytes: c.Bytes, ok: c.OK, missing: c.Missing, failed: c.Failed})
		}
	}
	return rows
}

func writeEndpointRows(ctx context.Context, tx *sql.Tx, rows []endpointRow) error {
	for _, r := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO server_endpoint_stats (server_id, endpoint_id, bytes, ok, missing, failed)
			SELECT ?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM server_endpoints WHERE server_id = ? AND id = ?)
			ON CONFLICT(server_id, endpoint_id) DO UPDATE SET bytes=excluded.bytes, ok=excluded.ok, missing=excluded.missing, failed=excluded.failed`,
			r.server, r.endpoint, r.bytes, r.ok, r.missing, r.failed, r.server, r.endpoint); err != nil {
			return err
		}
	}
	return nil
}

// SetEndpointTuner attaches the endpoint tuner behind the tuning API. Call it
// before serving requests.
func (m *Manager) SetEndpointTuner(t *tuning.EndpointTuner) { m.etuner = t }

// EndpointTuner returns the attached endpoint tuner, or nil.
func (m *Manager) EndpointTuner() *tuning.EndpointTuner { return m.etuner }

// EndpointSource returns the tuning.EndpointSource backed by this manager.
func (m *Manager) EndpointSource() tuning.EndpointSource { return endpointSource{m} }

type endpointSource struct{ m *Manager }

func (s endpointSource) EndpointServers() []tuning.EndpointServer {
	m := s.m
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []tuning.EndpointServer
	for _, e := range m.entries {
		if !e.srv.Enabled || len(e.srv.Endpoints) < 2 {
			continue
		}
		if _, ok := e.fetcher.(endpointer); !ok {
			continue
		}
		sv := tuning.EndpointServer{ID: e.srv.ID, Name: e.srv.Name, Locked: !e.srv.TuneEndpoints()}
		for _, x := range e.srv.Endpoints {
			sv.Order = append(sv.Order, tuning.EndpointRef{ID: x.ID, Label: x.Label, Host: x.Host, Port: x.Port})
		}
		out = append(out, sv)
	}
	return out
}

func (s endpointSource) EndpointFigures(id string) []tuning.EndpointFigures {
	s.m.mu.RLock()
	e := s.m.entries[id]
	s.m.mu.RUnlock()
	if e == nil {
		return nil
	}
	ep, ok := e.fetcher.(endpointer)
	if !ok {
		return nil
	}
	cs := ep.Counters()
	out := make([]tuning.EndpointFigures, 0, len(cs))
	for _, c := range cs {
		out = append(out, tuning.EndpointFigures{ID: c.ID, OK: c.OK, Missing: c.Missing, Failed: c.Failed, Bytes: c.Bytes, Xfer: c.Xfer, Downs: c.Downs, DownFor: c.DownFor})
	}
	return out
}

func (s endpointSource) ReorderEndpoints(ctx context.Context, id string, order []string) error {
	return s.m.ReorderEndpoints(ctx, id, order)
}

func (s endpointSource) LockEndpoints(ctx context.Context, id string) error {
	return s.m.SetEndpointTuning(ctx, id, false)
}

// ReorderEndpoints stores a new order of a server's endpoints and applies it
// to the live fetcher at once; connections already open stay until idle.
func (m *Manager) ReorderEndpoints(ctx context.Context, id string, order []string) error {
	if err := m.repo.SetEndpointOrder(ctx, id, order); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.entries[id]
	if e == nil {
		return nil
	}
	by := map[string]Endpoint{}
	for _, x := range e.srv.Endpoints {
		by[x.ID] = x
	}
	eps := make([]Endpoint, 0, len(order))
	for _, oid := range order {
		eps = append(eps, by[oid])
	}
	e.srv.Endpoints = eps
	e.srv.Host, e.srv.Port, e.srv.TLS = eps[0].Host, eps[0].Port, eps[0].TLS
	applyEndpointSettings(e)
	return nil
}

// SetEndpointTuning turns the tuner's right to reorder a server's endpoints
// on or off.
func (m *Manager) SetEndpointTuning(ctx context.Context, id string, on bool) error {
	if err := m.repo.SetEndpointTuning(ctx, id, on); err != nil {
		return err
	}
	m.mu.Lock()
	if e := m.entries[id]; e != nil {
		e.srv.EndpointTuning = &on
	}
	m.mu.Unlock()
	return nil
}

// endpointTuningJSON is the API form of a server's endpoint tuning.
type endpointTuningJSON struct {
	// Enabled is the server's "Let tuning reorder endpoints" switch.
	Enabled bool `json:"enabled"`
	// Order is the endpoint ids in order of preference.
	Order []string `json:"order"`
	tuning.EndpointStatus
}

func (m *Manager) endpointTuningStatus(id string) (endpointTuningJSON, bool) {
	m.mu.RLock()
	e := m.entries[id]
	m.mu.RUnlock()
	if e == nil {
		return endpointTuningJSON{}, false
	}
	m.mu.RLock()
	srv := e.srv
	m.mu.RUnlock()
	out := endpointTuningJSON{Enabled: srv.TuneEndpoints(), Order: []string{}}
	for _, x := range srv.Endpoints {
		out.Order = append(out.Order, x.ID)
	}
	out.EndpointStatus = tuning.EndpointStatus{Decisions: []tuning.EndpointDecision{}}
	if m.etuner != nil {
		out.EndpointStatus = m.etuner.Status(id, out.Order)
	}
	return out, true
}

func (m *Manager) handleEndpointTuning(w http.ResponseWriter, r *http.Request) {
	st, ok := m.endpointTuningStatus(r.PathValue("id"))
	if !ok {
		writeErr(w, ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleUndoEndpointTuning takes the tuner's newest reordering back and locks
// the order. 409 means there is nothing to undo any more.
func (m *Manager) handleUndoEndpointTuning(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if m.etuner == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "adaptive tuning is not enabled"})
		return
	}
	_, err := m.etuner.Undo(context.WithoutCancel(r.Context()), id)
	switch {
	case errors.Is(err, tuning.ErrUnknownEndpointServer):
		writeErr(w, ErrNotFound)
	case errors.Is(err, tuning.ErrNothingToUndoEndpoints):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the tuner has not reordered this server's endpoints, or they have been changed since, so there is nothing to undo"})
	case err != nil:
		writeErr(w, err)
	default:
		st, _ := m.endpointTuningStatus(id)
		writeJSON(w, http.StatusOK, st)
	}
}
