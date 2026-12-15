package servers

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

// Endpoint modes of a server with more than one endpoint.
const (
	// EndpointFailover sends every connection to the most preferred healthy
	// endpoint (nntp.ModeFailover).
	EndpointFailover = nntp.ModeFailover
	// EndpointBalance spreads the connections over the healthy endpoints
	// (nntp.ModeBalance).
	EndpointBalance = nntp.ModeBalance
)

// Endpoint limits.
const (
	MaxEndpoints     = 8
	maxEndpointLabel = 32
)

// Endpoint is one address of a server: the same account reached another way,
// such as a regional front end or an alternative port. The first endpoint of
// a server is its primary; the server's host, port and TLS mirror it.
type Endpoint struct {
	ID    string
	Host  string
	Port  int
	TLS   bool
	Label string
}

// Name is how the endpoint is shown: its label, else host and port.
func (e Endpoint) Name() string {
	if e.Label != "" {
		return e.Label
	}
	return fmt.Sprintf("%s:%d", e.Host, e.Port)
}

// TuneEndpoints reports whether the adaptive tuner may reorder the endpoints
// (the default).
func (s Server) TuneEndpoints() bool { return s.EndpointTuning == nil || *s.EndpointTuning }

// DistinctSpools reports whether the endpoints hold different articles.
func (s Server) DistinctSpools() bool {
	return s.EndpointDistinctSpools != nil && *s.EndpointDistinctSpools
}

// Mode is the endpoint mode, failover when unset.
func (s Server) Mode() string {
	if s.EndpointMode == EndpointBalance {
		return EndpointBalance
	}
	return EndpointFailover
}

// normalizeEndpoints validates the endpoint list of s and makes the server's
// host, port and TLS the first endpoint's. A server without a list has just
// the endpoint its host and port describe. It runs before the rest of
// normalize, which needs the host.
func (s *Server) normalizeEndpoints() error {
	if s.EndpointMode != "" && s.EndpointMode != EndpointFailover && s.EndpointMode != EndpointBalance {
		return bad("endpoint_mode", "the endpoint mode must be %q or %q", EndpointFailover, EndpointBalance)
	}
	if len(s.Endpoints) == 0 {
		return nil // Create and Update fill in the single endpoint from host and port
	}
	if len(s.Endpoints) > MaxEndpoints {
		return bad("endpoints", "a server has at most %d endpoints", MaxEndpoints)
	}
	seen := map[string]bool{}
	out := make([]Endpoint, 0, len(s.Endpoints))
	for i, e := range s.Endpoints {
		e.Host = strings.TrimSpace(e.Host)
		e.Label = strings.TrimSpace(e.Label)
		field := fmt.Sprintf("endpoints[%d]", i)
		switch {
		case e.Host == "":
			return bad(field+".host", "the host name is required")
		case e.Port < 1 || e.Port > 65535:
			return bad(field+".port", "the port must be between 1 and 65535")
		case len([]rune(e.Label)) > maxEndpointLabel:
			return bad(field+".label", "the label is at most %d characters", maxEndpointLabel)
		}
		key := fmt.Sprintf("%s:%d", strings.ToLower(e.Host), e.Port)
		if seen[key] {
			return bad(field+".host", "%s:%d is listed twice", e.Host, e.Port)
		}
		seen[key] = true
		out = append(out, e)
	}
	s.Endpoints = out
	s.Host, s.Port, s.TLS = out[0].Host, out[0].Port, out[0].TLS
	return nil
}

// endpointKey identifies an endpoint by what it connects to.
func endpointKey(e Endpoint) string {
	return fmt.Sprintf("%s|%d|%t", strings.ToLower(e.Host), e.Port, e.TLS)
}

// resolveEndpoints settles the endpoint list to store for s given the list
// currently stored (cur, nil on Create). A list the request carried keeps the
// ids of endpoints it names; one without an id that matches a stored endpoint
// by address takes its id; the rest are new. Without a list the stored one
// stays, its primary taking the host, port and TLS of s.
func resolveEndpoints(s *Server, cur []Endpoint) {
	if len(s.Endpoints) == 0 {
		if len(cur) == 0 {
			s.Endpoints = []Endpoint{{ID: newID(), Host: s.Host, Port: s.Port, TLS: s.TLS}}
			return
		}
		s.Endpoints = slices.Clone(cur)
		// A request that names an address the server already has changes
		// nothing (the tuner may have reordered since the client read it);
		// any other address replaces the primary's.
		named := Endpoint{Host: s.Host, Port: s.Port, TLS: s.TLS}
		for _, e := range cur {
			if endpointKey(e) == endpointKey(named) {
				s.Host, s.Port, s.TLS = cur[0].Host, cur[0].Port, cur[0].TLS
				return
			}
		}
		s.Endpoints[0].Host, s.Endpoints[0].Port, s.Endpoints[0].TLS = s.Host, s.Port, s.TLS
		return
	}
	byID := map[string]Endpoint{}
	byAddr := map[string]Endpoint{}
	for _, e := range cur {
		byID[e.ID] = e
		byAddr[endpointKey(e)] = e
	}
	used := map[string]bool{}
	for i := range s.Endpoints {
		e := &s.Endpoints[i]
		if _, ok := byID[e.ID]; ok && e.ID != "" && !used[e.ID] {
			used[e.ID] = true
			continue
		}
		if old, ok := byAddr[endpointKey(*e)]; ok && !used[old.ID] {
			e.ID = old.ID
			used[e.ID] = true
			continue
		}
		e.ID = ""
	}
	for i := range s.Endpoints {
		if s.Endpoints[i].ID == "" {
			s.Endpoints[i].ID = newID()
		}
	}
}

// storeEndpoints replaces the stored endpoints of a server. Statistics of
// endpoints that are gone are deleted with them.
func storeEndpoints(ctx context.Context, tx *sql.Tx, serverID string, eps []Endpoint) error {
	keep := make([]any, 0, len(eps)+1)
	keep = append(keep, serverID)
	ph := make([]string, 0, len(eps))
	for _, e := range eps {
		keep = append(keep, e.ID)
		ph = append(ph, "?")
	}
	in := strings.Join(ph, ",")                                                                                                        // question marks only
	if _, err := tx.ExecContext(ctx, `DELETE FROM server_endpoints WHERE server_id = ? AND id NOT IN (`+in+`)`, keep...); err != nil { //nolint:gosec // placeholders only
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM server_endpoint_stats WHERE server_id = ? AND endpoint_id NOT IN (`+in+`)`, keep...); err != nil { //nolint:gosec // placeholders only
		return err
	}
	for i, e := range eps {
		if _, err := tx.ExecContext(ctx, `INSERT INTO server_endpoints (id, server_id, position, host, port, tls, label) VALUES (?,?,?,?,?,?,?)
			ON CONFLICT(server_id, id) DO UPDATE SET position=excluded.position, host=excluded.host, port=excluded.port, tls=excluded.tls, label=excluded.label`,
			e.ID, serverID, i, e.Host, e.Port, e.TLS, e.Label); err != nil {
			return err
		}
	}
	return nil
}

// SyncPrimaryEndpoint makes the first endpoint of a server the address the
// server row holds, creating it when the server has none. Code that writes
// the servers table directly (the SABnzbd import) calls it, so every server
// keeps exactly the endpoint its host and port describe.
func SyncPrimaryEndpoint(ctx context.Context, tx *sql.Tx, serverID, host string, port int, tls bool) error {
	res, err := tx.ExecContext(ctx, `UPDATE server_endpoints SET host = ?, port = ?, tls = ?
		WHERE server_id = ? AND id = (SELECT id FROM server_endpoints WHERE server_id = ? ORDER BY position LIMIT 1)`,
		host, port, tls, serverID, serverID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO server_endpoints (id, server_id, position, host, port, tls, label) VALUES (?,?,?,?,?,?, '')`,
		newID(), serverID, 0, host, port, tls)
	return err
}

// attachEndpoints reads the endpoints of the given servers into them. A server
// without stored endpoints (one written by code that does not know them) gets
// the one its host and port describe.
func attachEndpoints(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, list []Server) error {
	if len(list) == 0 {
		return nil
	}
	rows, err := q.QueryContext(ctx, `SELECT server_id, id, host, port, tls, label FROM server_endpoints ORDER BY server_id, position`)
	if err != nil {
		return fmt.Errorf("servers: endpoints: %w", err)
	}
	defer func() { _ = rows.Close() }()
	by := map[string][]Endpoint{}
	for rows.Next() {
		var sid string
		var e Endpoint
		if err := rows.Scan(&sid, &e.ID, &e.Host, &e.Port, &e.TLS, &e.Label); err != nil {
			return err
		}
		by[sid] = append(by[sid], e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range list {
		eps := by[list[i].ID]
		if len(eps) == 0 {
			eps = []Endpoint{{ID: "primary", Host: list[i].Host, Port: list[i].Port, TLS: list[i].TLS}}
		}
		list[i].Endpoints = eps
	}
	return nil
}

// SetEndpointOrder stores a new order of the endpoints of a server; ids must
// name exactly its endpoints. The server's host, port and TLS follow the new
// primary.
func (r *Repo) SetEndpointOrder(ctx context.Context, serverID string, ids []string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, host, port, tls, label FROM server_endpoints WHERE server_id = ?`, serverID)
		if err != nil {
			return err
		}
		have := map[string]Endpoint{}
		for rows.Next() {
			var e Endpoint
			if err := rows.Scan(&e.ID, &e.Host, &e.Port, &e.TLS, &e.Label); err != nil {
				_ = rows.Close()
				return err
			}
			have[e.ID] = e
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if len(have) == 0 {
			return ErrNotFound
		}
		if len(ids) != len(have) {
			return bad("endpoints", "the order must name every endpoint once")
		}
		eps := make([]Endpoint, 0, len(ids))
		seen := map[string]bool{}
		for _, id := range ids {
			e, ok := have[id]
			if !ok || seen[id] {
				return bad("endpoints", "the order must name every endpoint once")
			}
			seen[id] = true
			eps = append(eps, e)
		}
		for i, e := range eps {
			if _, err := tx.ExecContext(ctx, `UPDATE server_endpoints SET position = ? WHERE server_id = ? AND id = ?`, i, serverID, e.ID); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE servers SET host = ?, port = ?, tls = ? WHERE id = ?`, eps[0].Host, eps[0].Port, eps[0].TLS, serverID)
		return err
	})
}

// SetEndpointTuning stores whether the tuner may reorder the endpoints.
func (r *Repo) SetEndpointTuning(ctx context.Context, serverID string, on bool) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE servers SET endpoint_tuning = ? WHERE id = ?`, on, serverID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// Endpoint counters persist per endpoint id.
type endpointCounters struct{ bytes, ok, missing, failed int64 }

func loadEndpointCounters(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, serverID string) (map[string]endpointCounters, error) {
	rows, err := db.QueryContext(ctx, `SELECT endpoint_id, bytes, ok, missing, failed FROM server_endpoint_stats WHERE server_id = ?`, serverID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]endpointCounters{}
	for rows.Next() {
		var id string
		var c endpointCounters
		if err := rows.Scan(&id, &c.bytes, &c.ok, &c.missing, &c.failed); err != nil {
			return nil, err
		}
		out[id] = c
	}
	return out, rows.Err()
}
