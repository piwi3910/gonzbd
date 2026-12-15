package engine

import (
	"github.com/piwi3910/gonzbd/internal/dl"
)

// article tells the optional article sink (GONZBD-204) what server id did
// with s: found, missing or failed, the article's post date, and whether
// another server had already failed to supply it. It allocates nothing.
func (r *jobRun) article(serverID string, s *segState, o dl.Outcome) {
	if sink := r.e.o.Articles; sink != nil {
		sink.Article(serverID, s.file.date, o, len(s.tried) > 0)
	}
}

// popFor takes the next segment accept allows for server srv: first the
// segments automatic ranking sent to this server alone, then the queue its
// priority rank shares (r.mu held).
func (r *jobRun) popFor(srv dl.Server, accept func(*segState) bool) *segState {
	if q := r.pq[srv.ID]; q != nil {
		if s := q.pop(accept); s != nil {
			return s
		}
	}
	if q := r.queues[rankOf(srv)]; q != nil {
		return q.pop(accept)
	}
	return nil
}

// preferred picks, for segment s whose first routable server is snap[i], the
// server automatic ranking prefers (GONZBD-204). ranked is true when the
// choice is a ranking, so the segment waits for that server alone.
//
// Only servers of the same priority tier (primary or fallback, and priority)
// and the same role (required, optional, normal) as snap[i] are compared, so a
// server never moves across tiers or roles. The ranking applies only when every
// one of them has enough measured evidence for the segment's age; otherwise the
// configured order stands. Equal rates keep the configured order.
func (r *jobRun) preferred(s *segState, i, pass int) (j int, ranked bool) {
	rk := r.e.o.Ranking
	if rk == nil || s.file.date <= 0 || !rk.Enabled() {
		return i, false
	}
	first := r.snap[i]
	rank, role := rankOf(first), roleOf(first)
	best, bestRate, n := i, -1.0, 0
	for k := range r.snap {
		o := r.snap[k]
		if rankOf(o) != rank || roleOf(o) != role || !r.routable(s, k, pass) {
			continue
		}
		rate, ok := rk.Score(o.ID, s.file.date)
		if !ok {
			return i, false // too little evidence: keep the configured order
		}
		n++
		if rate > bestRate {
			best, bestRate = k, rate
		}
	}
	if n < 2 {
		return i, false
	}
	return best, true
}
