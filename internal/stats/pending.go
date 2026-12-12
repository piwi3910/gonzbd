package stats

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

type outcome int

const (
	outOK outcome = iota
	outFailed
	outCancelled
)

// DurationEdges are the upper bounds, in minutes, of the duration histogram's
// buckets; the last bucket is open. Nine buckets: <2, 2-5, 5-10, 10-20, 20-40,
// 40-60, 1-2 h, 2-6 h, >6 h.
var DurationEdges = []int{2, 5, 10, 20, 40, 60, 120, 360}

// durationBucket returns the histogram bucket of a duration.
func durationBucket(d time.Duration) int {
	m := d.Minutes()
	for i, e := range DurationEdges {
		if m < float64(e) {
			return i
		}
	}
	return len(DurationEdges)
}

type (
	catKey struct{ day, category string }
	catAcc struct{ bytes, ok, failed, cancelled, repaired int64 }
	durKey struct {
		day    string
		bucket int
	}
	failKey struct{ day, reason string }
	heatKey struct {
		day  string
		hour int
	}
	heatAcc struct {
		sum float64
		n   int64
	}
	srvKey struct{ day, id string }
	srvAcc struct {
		name                     string
		fallback                 bool
		bytes, articles, missing int64
	}
	// done is a completed job whose repair history is looked up at flush
	// time.
	done struct {
		id  string
		key catKey
	}
)

// pending holds the counts not yet written. It is small: it grows with the
// number of distinct days, categories, reasons, hours and servers touched in
// one flush interval, not with traffic.
type pending struct {
	cat   map[catKey]*catAcc
	dur   map[durKey]int64
	fail  map[failKey]int64
	heat  map[heatKey]*heatAcc
	srv   map[srvKey]*srvAcc
	dones []done
}

func newPending() pending {
	return pending{
		cat: map[catKey]*catAcc{}, dur: map[durKey]int64{}, fail: map[failKey]int64{},
		heat: map[heatKey]*heatAcc{}, srv: map[srvKey]*srvAcc{},
	}
}

func (p *pending) empty() bool {
	return len(p.cat) == 0 && len(p.dur) == 0 && len(p.fail) == 0 && len(p.heat) == 0 && len(p.srv) == 0
}

func (p *pending) catAcc(day, category string) *catAcc {
	k := catKey{day, category}
	a := p.cat[k]
	if a == nil {
		a = &catAcc{}
		p.cat[k] = a
	}
	return a
}

// job counts a finished job. day is its terminal day.
func (p *pending) job(day string, j job.Job, out outcome) {
	a := p.catAcc(day, j.Category)
	switch out {
	case outOK:
		a.ok++
		a.bytes += j.Bytes
		p.dur[durKey{day, durationBucket(j.UpdatedAt.Sub(j.CreatedAt))}]++
		p.dones = append(p.dones, done{j.ID, catKey{day, j.Category}})
	case outFailed:
		a.failed++
		p.fail[failKey{day, Classify(j.State, j.Explanation)}]++
	case outCancelled:
		a.cancelled++
		p.fail[failKey{day, ReasonCancelled}]++
	}
}

func (p *pending) speed(day string, hour int, bps float64) {
	k := heatKey{day, hour}
	a := p.heat[k]
	if a == nil {
		a = &heatAcc{}
		p.heat[k] = a
	}
	a.sum += bps
	a.n++
}

func (p *pending) server(day string, in ServerInfo, bytes, ok, missing int64) {
	if bytes == 0 && ok == 0 && missing == 0 {
		return
	}
	k := srvKey{day, in.ID}
	a := p.srv[k]
	if a == nil {
		a = &srvAcc{}
		p.srv[k] = a
	}
	a.name, a.fallback = in.Name, in.Fallback
	a.bytes += bytes
	a.articles += ok
	a.missing += missing
}

// merge adds o's counts to p (used to keep counts after a failed write).
func (p *pending) merge(o pending) {
	for k, v := range o.cat {
		a := p.catAcc(k.day, k.category)
		a.bytes += v.bytes
		a.ok += v.ok
		a.failed += v.failed
		a.cancelled += v.cancelled
		a.repaired += v.repaired
	}
	for k, v := range o.dur {
		p.dur[k] += v
	}
	for k, v := range o.fail {
		p.fail[k] += v
	}
	for k, v := range o.heat {
		a := p.heat[k]
		if a == nil {
			a = &heatAcc{}
			p.heat[k] = a
		}
		a.sum += v.sum
		a.n += v.n
	}
	for k, v := range o.srv {
		a := p.srv[k]
		if a == nil {
			a = &srvAcc{}
			p.srv[k] = a
		}
		a.name, a.fallback = v.name, v.fallback
		a.bytes += v.bytes
		a.articles += v.articles
		a.missing += v.missing
	}
	p.dones = append(p.dones, o.dones...)
}

// repairedJobs returns the completed jobs of p that went through repair.
func (s *Service) repairedJobs(ctx context.Context, p pending) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < len(p.dones); i += 400 {
		chunk := p.dones[i:min(i+400, len(p.dones))]
		args := make([]any, len(chunk))
		for j, d := range chunk {
			args[j] = d.id
		}
		rows, err := s.o.Store.Read().QueryContext(ctx,
			`SELECT DISTINCT job_id FROM job_history WHERE to_state = 'repairing' AND job_id IN (`+
				strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")+`)`, args...)
		if err != nil {
			s.o.Logger.Warn("stats: repair lookup failed", "err", err)
			return out
		}
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				out[id] = true
			}
		}
		_ = rows.Close()
	}
	return out
}

// write adds p to the rollup tables.
func (p *pending) write(ctx context.Context, tx *sql.Tx, repaired map[string]bool) error {
	for _, d := range p.dones {
		if repaired[d.id] {
			p.catAcc(d.key.day, d.key.category).repaired++
		}
	}
	for k, a := range p.cat {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_category (day, category, bytes, jobs_ok, jobs_failed, jobs_cancelled, repaired)
			VALUES (?,?,?,?,?,?,?) ON CONFLICT(day, category) DO UPDATE SET
			bytes = bytes + excluded.bytes, jobs_ok = jobs_ok + excluded.jobs_ok, jobs_failed = jobs_failed + excluded.jobs_failed,
			jobs_cancelled = jobs_cancelled + excluded.jobs_cancelled, repaired = repaired + excluded.repaired`,
			k.day, k.category, a.bytes, a.ok, a.failed, a.cancelled, a.repaired); err != nil {
			return err
		}
	}
	for k, n := range p.dur {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_duration (day, bucket, jobs) VALUES (?,?,?)
			ON CONFLICT(day, bucket) DO UPDATE SET jobs = jobs + excluded.jobs`, k.day, k.bucket, n); err != nil {
			return err
		}
	}
	for k, n := range p.fail {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_failure (day, reason, jobs) VALUES (?,?,?)
			ON CONFLICT(day, reason) DO UPDATE SET jobs = jobs + excluded.jobs`, k.day, k.reason, n); err != nil {
			return err
		}
	}
	for k, a := range p.heat {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_heat (day, hour, sum_bps, samples) VALUES (?,?,?,?)
			ON CONFLICT(day, hour) DO UPDATE SET sum_bps = sum_bps + excluded.sum_bps, samples = samples + excluded.samples`,
			k.day, k.hour, a.sum, a.n); err != nil {
			return err
		}
	}
	for k, a := range p.srv {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_server (day, server_id, name, fallback, bytes, articles, missing)
			VALUES (?,?,?,?,?,?,?) ON CONFLICT(day, server_id) DO UPDATE SET name = excluded.name, fallback = excluded.fallback,
			bytes = bytes + excluded.bytes, articles = articles + excluded.articles, missing = missing + excluded.missing`,
			k.day, k.id, a.name, a.fallback, a.bytes, a.articles, a.missing); err != nil {
			return err
		}
	}
	return nil
}
