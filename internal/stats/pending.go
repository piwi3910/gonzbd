package stats

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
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
	catAcc struct{ bytes, ok, failed, cancelled, repaired, recovered int64 }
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
	hourKey struct{ hour, id string }
	hourAcc struct {
		bytes, activeMs, ok, missing, failed int64
	}
	protoKey struct{ day, protocol string }
	protoAcc struct {
		bytes, ok, failed, cancelled, uploaded, ratioN int64
		goalMet, seedSeconds, seedN                    int64
		ratioSum                                       float64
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
		id    string
		key   catKey
		bytes int64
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
	hours map[hourKey]*hourAcc
	proto map[protoKey]*protoAcc
	dones []done
}

func newPending() pending {
	return pending{
		cat: map[catKey]*catAcc{}, dur: map[durKey]int64{}, fail: map[failKey]int64{},
		heat: map[heatKey]*heatAcc{}, srv: map[srvKey]*srvAcc{}, hours: map[hourKey]*hourAcc{},
		proto: map[protoKey]*protoAcc{},
	}
}

func (p *pending) empty() bool {
	return len(p.cat) == 0 && len(p.dur) == 0 && len(p.fail) == 0 && len(p.heat) == 0 && len(p.srv) == 0 && len(p.hours) == 0 && len(p.proto) == 0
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

func (p *pending) protoAcc(day string, kind job.Kind) *protoAcc {
	k := protoKey{day, string(kind.OrNZB())}
	a := p.proto[k]
	if a == nil {
		a = &protoAcc{}
		p.proto[k] = a
	}
	return a
}

// transferred counts the bytes a protocol moved.
func (p *pending) transferred(day string, kind job.Kind, bytes int64) {
	if bytes > 0 {
		p.protoAcc(day, kind).bytes += bytes
	}
}

// uploaded counts the bytes a protocol uploaded.
func (p *pending) uploaded(day string, kind job.Kind, bytes int64) {
	if bytes > 0 {
		p.protoAcc(day, kind).uploaded += bytes
	}
}

// seedEnded counts the ratio of a seed that ended; a seed without one (its size was not known) is
// not counted, so it does not pull the average down.
func (p *pending) seedEnded(day string, ratio *float64) {
	if ratio == nil {
		return
	}
	a := p.protoAcc(day, job.KindTorrent)
	a.ratioSum += *ratio
	a.ratioN++
}

// seedTime counts a seed that ended: its seeding seconds, and whether it met a goal (GONZBD-324).
func (p *pending) seedTime(day string, seconds int64, goalMet bool) {
	a := p.protoAcc(day, job.KindTorrent)
	a.seedSeconds += max(seconds, 0)
	a.seedN++
	if goalMet {
		a.goalMet++
	}
}

// job counts a finished job. day is its terminal day.
func (p *pending) job(day string, j job.Job, out outcome) {
	pa := p.protoAcc(day, j.Kind)
	switch out {
	case outOK:
		pa.ok++
	case outFailed:
		pa.failed++
	case outCancelled:
		pa.cancelled++
	}
	a := p.catAcc(day, j.Category)
	switch out {
	case outOK:
		a.ok++
		a.bytes += j.Bytes
		p.dur[durKey{day, durationBucket(j.UpdatedAt.Sub(j.CreatedAt))}]++
		p.dones = append(p.dones, done{j.ID, catKey{day, j.Category}, j.Bytes})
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

// hour counts what a server delivered in one UTC hour, and for how long it was
// moving bytes (GONZBD-243).
func (p *pending) hour(hour, id string, bytes int64, active time.Duration, ok, missing, failed int64) {
	if bytes == 0 && ok == 0 && missing == 0 && failed == 0 {
		return
	}
	k := hourKey{hour, id}
	a := p.hours[k]
	if a == nil {
		a = &hourAcc{}
		p.hours[k] = a
	}
	a.bytes += bytes
	if bytes > 0 {
		a.activeMs += active.Milliseconds()
	}
	a.ok += ok
	a.missing += missing
	a.failed += failed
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
		a.recovered += v.recovered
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
	for k, v := range o.hours {
		a := p.hours[k]
		if a == nil {
			a = &hourAcc{}
			p.hours[k] = a
		}
		a.bytes += v.bytes
		a.activeMs += v.activeMs
		a.ok += v.ok
		a.missing += v.missing
		a.failed += v.failed
	}
	for k, v := range o.proto {
		a := p.protoAcc(k.day, job.Kind(k.protocol))
		a.bytes += v.bytes
		a.ok += v.ok
		a.failed += v.failed
		a.cancelled += v.cancelled
		a.uploaded += v.uploaded
		a.ratioSum += v.ratioSum
		a.ratioN += v.ratioN
		a.goalMet += v.goalMet
		a.seedSeconds += v.seedSeconds
		a.seedN += v.seedN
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

// recoveredJobs returns the completed jobs of p that were added by the cross-protocol retry to replace
// a failed job (GONZBD-320): the statistics count such a chain once, as failed then recovered.
func (s *Service) recoveredJobs(ctx context.Context, p pending) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < len(p.dones); i += 400 {
		chunk := p.dones[i:min(i+400, len(p.dones))]
		args := make([]any, len(chunk))
		for j, d := range chunk {
			args[j] = d.id
		}
		rows, err := s.o.Store.Read().QueryContext(ctx,
			`SELECT new_job_id FROM cross_retry WHERE state = 'added' AND new_job_id IN (`+
				strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")+`)`, args...)
		if err != nil {
			s.o.Logger.Warn("stats: retry chain lookup failed", "err", err)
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
func (p *pending) write(ctx context.Context, tx *sql.Tx, repaired, recovered map[string]bool) error {
	for _, d := range p.dones {
		if repaired[d.id] {
			p.catAcc(d.key.day, d.key.category).repaired++
			// One row per job: a job that finishes again after a re-run is not counted twice (GONZBD-326).
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO stats_repair_save (job_id, day, bytes) VALUES (?,?,?)`,
				d.id, d.key.day, d.bytes); err != nil {
				return err
			}
		}
		if recovered[d.id] {
			p.catAcc(d.key.day, d.key.category).recovered++
		}
	}
	for k, a := range p.cat {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_category (day, category, bytes, jobs_ok, jobs_failed, jobs_cancelled, repaired, jobs_recovered)
			VALUES (?,?,?,?,?,?,?,?) ON CONFLICT(day, category) DO UPDATE SET
			bytes = bytes + excluded.bytes, jobs_ok = jobs_ok + excluded.jobs_ok, jobs_failed = jobs_failed + excluded.jobs_failed,
			jobs_cancelled = jobs_cancelled + excluded.jobs_cancelled, repaired = repaired + excluded.repaired,
			jobs_recovered = jobs_recovered + excluded.jobs_recovered`,
			k.day, k.category, a.bytes, a.ok, a.failed, a.cancelled, a.repaired, a.recovered); err != nil {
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
	for k, a := range p.proto {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_protocol (day, protocol, bytes, jobs_ok, jobs_failed, jobs_cancelled, uploaded_bytes, ratio_sum, ratio_n, seed_goal_met, seed_seconds_sum, seed_n)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(day, protocol) DO UPDATE SET bytes = bytes + excluded.bytes,
			jobs_ok = jobs_ok + excluded.jobs_ok, jobs_failed = jobs_failed + excluded.jobs_failed,
			jobs_cancelled = jobs_cancelled + excluded.jobs_cancelled, uploaded_bytes = uploaded_bytes + excluded.uploaded_bytes,
			ratio_sum = ratio_sum + excluded.ratio_sum, ratio_n = ratio_n + excluded.ratio_n,
			seed_goal_met = seed_goal_met + excluded.seed_goal_met, seed_seconds_sum = seed_seconds_sum + excluded.seed_seconds_sum,
			seed_n = seed_n + excluded.seed_n`,
			k.day, k.protocol, a.bytes, a.ok, a.failed, a.cancelled, a.uploaded, a.ratioSum, a.ratioN, a.goalMet, a.seedSeconds, a.seedN); err != nil {
			return err
		}
	}
	for k, a := range p.hours {
		if _, err := tx.ExecContext(ctx, `INSERT INTO stats_hour_server (hour_start, server_id, bytes, active_ms, ok, missing, failed)
			VALUES (?,?,?,?,?,?,?) ON CONFLICT(hour_start, server_id) DO UPDATE SET bytes = bytes + excluded.bytes,
			active_ms = active_ms + excluded.active_ms, ok = ok + excluded.ok, missing = missing + excluded.missing, failed = failed + excluded.failed`,
			k.hour, k.id, a.bytes, a.activeMs, a.ok, a.missing, a.failed); err != nil {
			return err
		}
	}
	return nil
}
