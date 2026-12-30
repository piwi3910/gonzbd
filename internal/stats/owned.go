package stats

import (
	"context"
	"fmt"
	"sort"
)

// Statistics for an actor that is scoped to its own jobs (the user role, GONZBD-241).
//
// The daily tables behind the other statistics (stats_day_*) add up every job and every server,
// so they cannot be cut by owner. A scoped actor gets the figures that follow from its own
// finished jobs instead, read from the jobs table: bytes and counts per day range and per
// category, and the failures by code. A day is a UTC day, as in the history summary. What only
// the servers know (articles, fallback share, speed, cost, the heat map, the durations) is
// absent for such an actor, and the API refuses those routes.

// dayBounds turns the range into the UTC timestamps a job's updated_at is compared with: from the
// start of the first day up to, not including, the day after the last.
func dayBounds(r Range, shift int) (lo, hi string, err error) {
	from, to, err := r.check()
	if err != nil {
		return "", "", err
	}
	days := int(to.Sub(from).Hours()/24) + 1
	lo = from.AddDate(0, 0, -shift*days).Format("2006-01-02T15:04:05.000000000Z")
	hi = to.AddDate(0, 0, 1-shift*days).Format("2006-01-02T15:04:05.000000000Z")
	return lo, hi, nil
}

func (s *Service) ownedSummary(ctx context.Context, r Range, uid int64) (SummaryResult, error) {
	res := SummaryResult{From: r.From, To: r.To}
	var failed, cancelled, recovered int64
	lo, hi, err := dayBounds(r, 0)
	if err != nil {
		return res, err
	}
	db := s.o.Store.Read()
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN state = 'completed' THEN bytes END), 0),
		COALESCE(SUM(state = 'completed'), 0), COALESCE(SUM(state = 'failed'), 0), COALESCE(SUM(state = 'cancelled'), 0),
		COALESCE(SUM(state = 'completed' AND id IN (SELECT job_id FROM job_history WHERE to_state = 'repairing')), 0),
		COALESCE(SUM(state = 'completed' AND id IN (SELECT new_job_id FROM cross_retry WHERE state = 'added' AND new_job_id IS NOT NULL)), 0)
		FROM jobs WHERE owner_id = ? AND state IN ('completed', 'failed', 'cancelled') AND updated_at >= ? AND updated_at < ?`,
		uid, lo, hi).Scan(&res.Bytes, &res.Succeeded, &failed, &cancelled, &res.Repaired, &recovered); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(bytes), 0) FROM jobs
		WHERE owner_id = ? AND state = 'completed' AND manual_completed_at = '' AND updated_at >= ? AND updated_at < ?
		AND id IN (SELECT job_id FROM job_history WHERE to_state = 'repairing')`, uid, lo, hi).Scan(&res.RepairsSaved, &res.RepairedBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	plo, phi, err := dayBounds(r, 1)
	if err != nil {
		return res, err
	}
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM jobs
		WHERE owner_id = ? AND state = 'completed' AND updated_at >= ? AND updated_at < ?`, uid, plo, phi).Scan(&res.PreviousBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(uploaded_bytes), 0) FROM jobs
		WHERE owner_id = ? AND uploaded_bytes IS NOT NULL AND updated_at >= ? AND updated_at < ?`, uid, lo, hi).Scan(&res.UploadedBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	res.fill(failed, cancelled, recovered)
	return res, nil
}

func (s *Service) ownedCategories(ctx context.Context, r Range, uid int64) (CategoriesResult, error) {
	res := CategoriesResult{From: r.From, To: r.To, Categories: []CategoryRow{}}
	lo, hi, err := dayBounds(r, 0)
	if err != nil {
		return res, err
	}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT category, COALESCE(SUM(CASE WHEN state = 'completed' THEN bytes END), 0),
		SUM(state = 'completed'), SUM(state = 'failed'), SUM(state = 'cancelled'),
		SUM(state = 'completed' AND id IN (SELECT new_job_id FROM cross_retry WHERE state = 'added' AND new_job_id IS NOT NULL))
		FROM jobs WHERE owner_id = ? AND state IN ('completed', 'failed', 'cancelled') AND updated_at >= ? AND updated_at < ? GROUP BY category`,
		uid, lo, hi)
	if err != nil {
		return res, fmt.Errorf("stats: categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var total int64
	for rows.Next() {
		var c CategoryRow
		var failed, cancelled, recovered int64
		if err := rows.Scan(&c.Category, &c.Bytes, &c.Succeeded, &failed, &cancelled, &recovered); err != nil {
			return res, fmt.Errorf("stats: categories: %w", err)
		}
		c.Label = categoryLabel(c.Category)
		c.fill(failed, cancelled, recovered)
		total += c.Bytes
		res.Categories = append(res.Categories, c)
	}
	if err := rows.Err(); err != nil {
		return res, fmt.Errorf("stats: categories: %w", err)
	}
	for i := range res.Categories {
		if total > 0 {
			res.Categories[i].Share = float64(res.Categories[i].Bytes) / float64(total)
		}
	}
	sort.Slice(res.Categories, func(i, j int) bool {
		a, b := res.Categories[i], res.Categories[j]
		if a.Bytes != b.Bytes {
			return a.Bytes > b.Bytes
		}
		return a.Category < b.Category
	})
	return res, nil
}

func (s *Service) ownedFailures(ctx context.Context, r Range, uid int64) (FailuresResult, error) {
	res := FailuresResult{From: r.From, To: r.To, Reasons: []FailureReason{}}
	lo, hi, err := dayBounds(r, 0)
	if err != nil {
		return res, err
	}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT CASE WHEN failure_code = '' THEN 'failed' ELSE failure_code END, COUNT(*) AS n FROM jobs
		WHERE owner_id = ? AND state = 'failed' AND updated_at >= ? AND updated_at < ? GROUP BY 1 ORDER BY n DESC, 1`, uid, lo, hi)
	if err != nil {
		return res, fmt.Errorf("stats: failures: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var f FailureReason
		if err := rows.Scan(&f.Reason, &f.Jobs); err != nil {
			return res, fmt.Errorf("stats: failures: %w", err)
		}
		res.Reasons = append(res.Reasons, f)
		res.Total += f.Jobs
	}
	return res, rows.Err()
}
