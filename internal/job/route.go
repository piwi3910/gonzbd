package job

import (
	"context"
	"database/sql"
	"errors"
)

// Routes a job can have taken (GONZBD-293).
const (
	RouteDebrid  = "debrid"
	RouteTorrent = "torrent"
)

const (
	routeMaxLen   = 500
	routeCodeMax  = 40
	routeCacheMax = 20
)

// Route is where a torrent that could go to a debrid service went, and why: the record of the cache
// check and the category's policy. It is written with the job.
type Route struct {
	// Route is RouteDebrid or RouteTorrent.
	Route string `json:"route"`
	// Cache is what the check said: "cached", "not_cached" or "unknown"; "" when none was made.
	Cache string `json:"cache,omitempty"`
	// Code is a stable code for why (debrid.Reason*), which the interface translates.
	Code string `json:"reason_code,omitempty"`
	// Reason is the same in English.
	Reason string `json:"reason,omitempty"`
	// Service is the debrid service's name as its site writes it.
	Service string `json:"service,omitempty"`
	// RuleID and RuleName are the routing rule (GONZBD-294) that picked the route; empty when none did.
	RuleID   string `json:"rule_id,omitempty"`
	RuleName string `json:"rule_name,omitempty"`
}

func insertRouteTx(ctx context.Context, tx *sql.Tx, id string, r Route) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO job_route(job_id, route, cache, reason_code, reason, service, rule_id, rule_name) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, r.Route, clipText(r.Cache, routeCacheMax), clipText(r.Code, routeCodeMax), clipText(r.Reason, routeMaxLen), clipText(r.Service, 100),
		clipText(r.RuleID, 40), clipText(r.RuleName, 200))
	return err
}

func clipText(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// Route returns the route job id took; ok is false for a job that went through no route decision.
func (r *Repo) Route(ctx context.Context, id string) (Route, bool, error) {
	if err := r.visible(ctx, id); err != nil {
		return Route{}, false, err
	}
	var out Route
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT route, cache, reason_code, reason, service, rule_id, rule_name FROM job_route WHERE job_id = ?`, id).
		Scan(&out.Route, &out.Cache, &out.Code, &out.Reason, &out.Service, &out.RuleID, &out.RuleName)
	if errors.Is(err, sql.ErrNoRows) {
		return Route{}, false, nil
	}
	return out, err == nil, err
}
