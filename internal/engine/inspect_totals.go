package engine

import "context"

// loadServerTotals starts the run's per-server counters at what earlier runs
// of the job already delivered, so the job's totals keep growing across a
// restart or a retry. Persisting then only adds what this run did.
func (r *jobRun) loadServerTotals(ctx context.Context) {
	rows, err := r.e.o.Store.Read().QueryContext(ctx,
		`SELECT server_id, bytes, articles, missing, pushed_failed, pushed_missing FROM job_servers WHERE job_id = ?`, r.j.ID)
	if err != nil {
		r.e.log.Warn("engine: loading server totals failed", "job", r.j.ID, "err", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var b, a, m, pf, pm int64
		if err := rows.Scan(&id, &b, &a, &m, &pf, &pm); err != nil {
			return
		}
		c := r.counter(id)
		c.bytes.Store(b)
		c.articles.Store(a)
		c.missing.Store(m)
		c.pushedFailed.Store(pf)
		c.pushedMissing.Store(pm)
		c.savedBytes, c.savedArticles, c.savedMissing = b, a, m
		c.savedPushedFailed, c.savedPushedMissing = pf, pm
	}
}
