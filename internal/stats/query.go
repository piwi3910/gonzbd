package stats

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

// Bucket sizes of Volume.
const (
	BucketDay   = "day"
	BucketWeek  = "week"
	BucketMonth = "month"
)

// By values of Volume.
const (
	ByServer   = "server"
	ByCategory = "category"
	// ByProtocol splits the bytes by protocol, the source kind of the jobs (GONZBD-223).
	ByProtocol = "protocol"
)

// ErrBadRange is returned for a range that is empty or longer than the
// retention.
var ErrBadRange = errors.New("stats: invalid range")

// maxBuckets bounds the answer of Volume.
const maxBuckets = 500

// Range is a span of local days, both ends included, as YYYY-MM-DD.
type Range struct{ From, To string }

func parseDay(d string) (time.Time, error) { return time.ParseInLocation(DayFmt, d, time.UTC) }

func (r Range) check() (from, to time.Time, err error) {
	if from, err = parseDay(r.From); err != nil {
		return from, to, fmt.Errorf("%w: from", ErrBadRange)
	}
	if to, err = parseDay(r.To); err != nil {
		return from, to, fmt.Errorf("%w: to", ErrBadRange)
	}
	if to.Before(from) {
		return from, to, fmt.Errorf("%w: to is before from", ErrBadRange)
	}
	return from, to, nil
}

// DefaultRange is the last n days up to and including today.
func (s *Service) DefaultRange(n int) Range {
	now := s.o.Now()
	return Range{From: now.AddDate(0, 0, -(n - 1)).Format(DayFmt), To: now.Format(DayFmt)}
}

// Today returns today's day.
func (s *Service) Today() string { return s.o.Now().Format(DayFmt) }

// ---- volume ----

// Series is one stacked series of Volume: a server or a category.
type Series struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Fallback bool    `json:"fallback,omitempty"`
	Values   []int64 `json:"values"`
	// MissingRate is, per bucket, the share of this server's answered article
	// requests it reported missing; null where it answered none. By server
	// only.
	MissingRate []*float64 `json:"missing_rate,omitempty"`
	// MissingRateTotal is the same over the whole range; null without
	// answers.
	MissingRateTotal *float64 `json:"missing_rate_total,omitempty"`
	Total            int64    `json:"total"`
}

// VolumeResult is bytes per bucket split by server or category.
type VolumeResult struct {
	From    string   `json:"from"`
	To      string   `json:"to"`
	Bucket  string   `json:"bucket"`
	By      string   `json:"by"`
	Buckets []string `json:"buckets"` // first day of each bucket
	Series  []Series `json:"series"`
	Totals  []int64  `json:"totals"`
}

func bucketStart(t time.Time, bucket string) time.Time {
	switch bucket {
	case BucketWeek:
		return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7)) // Monday
	case BucketMonth:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	return t
}

func bucketNext(t time.Time, bucket string) time.Time {
	switch bucket {
	case BucketWeek:
		return t.AddDate(0, 0, 7)
	case BucketMonth:
		return t.AddDate(0, 1, 0)
	}
	return t.AddDate(0, 0, 1)
}

// Volume returns the bytes per bucket, by server (what each server
// delivered) or by category (the bytes of completed jobs).
func (s *Service) Volume(ctx context.Context, r Range, bucket, by string) (VolumeResult, error) {
	from, to, err := r.check()
	if err != nil {
		return VolumeResult{}, err
	}
	if bucket != BucketDay && bucket != BucketWeek && bucket != BucketMonth {
		return VolumeResult{}, fmt.Errorf("%w: bucket", ErrBadRange)
	}
	if by != ByServer && by != ByCategory && by != ByProtocol {
		return VolumeResult{}, fmt.Errorf("%w: by", ErrBadRange)
	}
	res := VolumeResult{From: r.From, To: r.To, Bucket: bucket, By: by, Buckets: []string{}, Series: []Series{}}
	idx := map[string]int{}
	for b := bucketStart(from, bucket); !b.After(to); b = bucketNext(b, bucket) {
		if len(res.Buckets) >= maxBuckets {
			return VolumeResult{}, fmt.Errorf("%w: too many buckets", ErrBadRange)
		}
		idx[b.Format(DayFmt)] = len(res.Buckets)
		res.Buckets = append(res.Buckets, b.Format(DayFmt))
	}
	n := len(res.Buckets)
	res.Totals = make([]int64, n)
	at := func(day string) int {
		t, err := parseDay(day)
		if err != nil {
			return -1
		}
		i, ok := idx[bucketStart(t, bucket).Format(DayFmt)]
		if !ok {
			return -1
		}
		return i
	}

	byKey := map[string]*Series{}
	var order []string
	get := func(key, label string, fb bool) *Series {
		sr := byKey[key]
		if sr == nil {
			sr = &Series{Key: key, Label: label, Fallback: fb, Values: make([]int64, n)}
			byKey[key] = sr
			order = append(order, key)
		}
		sr.Label, sr.Fallback = label, fb
		return sr
	}
	add := func(sr *Series, i int, v int64) {
		sr.Values[i] += v
		sr.Total += v
		res.Totals[i] += v
	}

	if by == ByServer {
		rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT day, server_id, name, fallback, bytes, articles, missing
			FROM stats_day_server WHERE day BETWEEN ? AND ? ORDER BY day`, r.From, r.To)
		if err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		defer func() { _ = rows.Close() }()
		type am struct{ ok, miss int64 }
		answers := map[string][]am{}
		for rows.Next() {
			var day, id, name string
			var fb bool
			var bytes, ok, miss int64
			if err := rows.Scan(&day, &id, &name, &fb, &bytes, &ok, &miss); err != nil {
				return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
			}
			i := at(day)
			if i < 0 {
				continue
			}
			sr := get(id, name, fb)
			add(sr, i, bytes)
			if answers[id] == nil {
				answers[id] = make([]am, n)
			}
			answers[id][i].ok += ok
			answers[id][i].miss += miss
		}
		if err := rows.Err(); err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		for id, a := range answers {
			mr := make([]*float64, n)
			var ok, miss int64
			for i, x := range a {
				ok, miss = ok+x.ok, miss+x.miss
				if t := x.ok + x.miss; t > 0 {
					v := float64(x.miss) / float64(t)
					mr[i] = &v
				}
			}
			byKey[id].MissingRate = mr
			if t := ok + miss; t > 0 {
				v := float64(miss) / float64(t)
				byKey[id].MissingRateTotal = &v
			}
		}
		sort.Slice(order, func(i, j int) bool {
			a, b := byKey[order[i]], byKey[order[j]]
			if a.Fallback != b.Fallback {
				return !a.Fallback
			}
			if a.Label != b.Label {
				return a.Label < b.Label
			}
			return a.Key < b.Key
		})
	} else if by == ByProtocol {
		rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT day, protocol, bytes FROM stats_day_protocol
			WHERE day BETWEEN ? AND ? AND bytes > 0 ORDER BY day`, r.From, r.To)
		if err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var day, proto string
			var bytes int64
			if err := rows.Scan(&day, &proto, &bytes); err != nil {
				return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
			}
			if i := at(day); i >= 0 {
				add(get(proto, proto, false), i, bytes)
			}
		}
		if err := rows.Err(); err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	} else {
		rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT day, category, bytes FROM stats_day_category
			WHERE day BETWEEN ? AND ? AND bytes > 0 ORDER BY day`, r.From, r.To)
		if err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var day, cat string
			var bytes int64
			if err := rows.Scan(&day, &cat, &bytes); err != nil {
				return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
			}
			if i := at(day); i >= 0 {
				add(get(cat, categoryLabel(cat), false), i, bytes)
			}
		}
		if err := rows.Err(); err != nil {
			return VolumeResult{}, fmt.Errorf("stats: volume: %w", err)
		}
		sort.Slice(order, func(i, j int) bool {
			a, b := byKey[order[i]], byKey[order[j]]
			if a.Total != b.Total {
				return a.Total > b.Total
			}
			return a.Key < b.Key
		})
	}
	for _, k := range order {
		res.Series = append(res.Series, *byKey[k])
	}
	return res, nil
}

// categoryLabel is what a job without a category is called.
func categoryLabel(c string) string {
	if c == "" {
		return "uncategorized"
	}
	return c
}

// ---- heatmap ----

// HeatmapResult is the mean download speed by weekday (Monday first) and
// hour. A cell is null where nothing was downloading.
type HeatmapResult struct {
	From    string          `json:"from"`
	To      string          `json:"to"`
	Cells   [7][24]*float64 `json:"cells"` // MB/s (10^6 bytes)
	Max     float64         `json:"max_mbps"`
	Mean    *float64        `json:"mean_mbps"`
	Samples int64           `json:"samples"`
}

func (s *Service) heat(ctx context.Context, r Range) (sum [7][24]float64, n [7][24]int64, err error) {
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT day, hour, sum_bps, samples FROM stats_day_heat WHERE day BETWEEN ? AND ?`, r.From, r.To)
	if err != nil {
		return sum, n, fmt.Errorf("stats: heatmap: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var day string
		var hour int
		var bps float64
		var c int64
		if err := rows.Scan(&day, &hour, &bps, &c); err != nil {
			return sum, n, fmt.Errorf("stats: heatmap: %w", err)
		}
		t, err := parseDay(day)
		if err != nil || hour < 0 || hour > 23 {
			continue
		}
		wd := (int(t.Weekday()) + 6) % 7
		sum[wd][hour] += bps
		n[wd][hour] += c
	}
	return sum, n, rows.Err()
}

// Heatmap returns the mean speed by weekday and hour over the range.
func (s *Service) Heatmap(ctx context.Context, r Range) (HeatmapResult, error) {
	if _, _, err := r.check(); err != nil {
		return HeatmapResult{}, err
	}
	sum, n, err := s.heat(ctx, r)
	if err != nil {
		return HeatmapResult{}, err
	}
	res := HeatmapResult{From: r.From, To: r.To}
	var total float64
	for d := range sum {
		for h := range sum[d] {
			if n[d][h] == 0 {
				continue
			}
			v := sum[d][h] / float64(n[d][h]) / 1e6
			res.Cells[d][h] = &v
			res.Max = math.Max(res.Max, v)
			total += sum[d][h]
			res.Samples += n[d][h]
		}
	}
	if res.Samples > 0 {
		m := total / float64(res.Samples) / 1e6
		res.Mean = &m
	}
	return res, nil
}

// ---- durations ----

// DurationBucket is one bar of the duration histogram: jobs that took
// at least MinMinutes and less than MaxMinutes (null for the last, open one).
type DurationBucket struct {
	MinMinutes int   `json:"min_minutes"`
	MaxMinutes *int  `json:"max_minutes"`
	Jobs       int64 `json:"jobs"`
}

// DurationsResult is the histogram of queue-to-output times of completed jobs.
type DurationsResult struct {
	From    string           `json:"from"`
	To      string           `json:"to"`
	Buckets []DurationBucket `json:"buckets"`
	Total   int64            `json:"total"`
}

// Durations returns the duration histogram of the range.
func (s *Service) Durations(ctx context.Context, r Range) (DurationsResult, error) {
	if _, _, err := r.check(); err != nil {
		return DurationsResult{}, err
	}
	res := DurationsResult{From: r.From, To: r.To, Buckets: make([]DurationBucket, len(DurationEdges)+1)}
	for i := range res.Buckets {
		if i > 0 {
			res.Buckets[i].MinMinutes = DurationEdges[i-1]
		}
		if i < len(DurationEdges) {
			e := DurationEdges[i]
			res.Buckets[i].MaxMinutes = &e
		}
	}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT bucket, SUM(jobs) FROM stats_day_duration WHERE day BETWEEN ? AND ? GROUP BY bucket`, r.From, r.To)
	if err != nil {
		return res, fmt.Errorf("stats: durations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var b int
		var n int64
		if err := rows.Scan(&b, &n); err != nil {
			return res, fmt.Errorf("stats: durations: %w", err)
		}
		if b >= 0 && b < len(res.Buckets) {
			res.Buckets[b].Jobs = n
			res.Total += n
		}
	}
	return res, rows.Err()
}

// ---- failures ----

// FailureReason is a count of failed jobs with one reason code.
type FailureReason struct {
	Reason string `json:"reason"`
	Jobs   int64  `json:"jobs"`
}

// FailuresResult groups the failed and cancelled jobs of the range by reason.
type FailuresResult struct {
	From    string          `json:"from"`
	To      string          `json:"to"`
	Total   int64           `json:"total"`
	Reasons []FailureReason `json:"reasons"`
}

// Failures returns the failures of the range by reason code, most first.
func (s *Service) Failures(ctx context.Context, r Range) (FailuresResult, error) {
	if _, _, err := r.check(); err != nil {
		return FailuresResult{}, err
	}
	if uid, ok := owner.Scope(ctx); ok {
		return s.ownedFailures(ctx, r, uid)
	}
	res := FailuresResult{From: r.From, To: r.To, Reasons: []FailureReason{}}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT reason, SUM(jobs) AS n FROM stats_day_failure
		WHERE day BETWEEN ? AND ? GROUP BY reason ORDER BY n DESC, reason`, r.From, r.To)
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

// ---- categories ----

// CategoryRow is one category's totals over the range.
type CategoryRow struct {
	Category  string  `json:"category"` // "" for jobs without one
	Label     string  `json:"label"`
	Bytes     int64   `json:"bytes"`
	Share     float64 `json:"share"` // of all bytes in the range, 0..1
	Jobs      int64   `json:"jobs"`  // finished: completed, failed and cancelled; a retry chain counts once
	Succeeded int64   `json:"succeeded"`
	Failed    int64   `json:"failed"` // failed and cancelled
	// Recovered counts the chains that failed and were recovered by a cross-protocol retry (GONZBD-320):
	// each is one job here, not a failure plus a success. They count as successes in the rate.
	Recovered int64    `json:"recovered"`
	Success   *float64 `json:"success_rate"`
}

// CategoriesResult is the per-category table.
type CategoriesResult struct {
	From       string        `json:"from"`
	To         string        `json:"to"`
	Categories []CategoryRow `json:"categories"`
}

// Categories returns bytes, jobs and the success rate per category, largest
// first.
func (s *Service) Categories(ctx context.Context, r Range) (CategoriesResult, error) {
	if _, _, err := r.check(); err != nil {
		return CategoriesResult{}, err
	}
	if uid, ok := owner.Scope(ctx); ok {
		return s.ownedCategories(ctx, r, uid)
	}
	res := CategoriesResult{From: r.From, To: r.To, Categories: []CategoryRow{}}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT category, SUM(bytes), SUM(jobs_ok), SUM(jobs_failed), SUM(jobs_cancelled), SUM(jobs_recovered)
		FROM stats_day_category WHERE day BETWEEN ? AND ? GROUP BY category`, r.From, r.To)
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

// ---- protocols ----

// ProtocolRow is what one protocol did in the range.
type ProtocolRow struct {
	Protocol string `json:"protocol"`
	// Bytes is what the downloaders of the protocol transferred.
	Bytes     int64 `json:"bytes"`
	Jobs      int64 `json:"jobs"`
	Succeeded int64 `json:"succeeded"`
	Failed    int64 `json:"failed"` // failed and cancelled
	// SuccessRate is Succeeded / Jobs; null without jobs.
	SuccessRate *float64 `json:"success_rate"`
	// UploadedBytes is what the protocol uploaded (BitTorrent; 0 for the others). AvgRatio is the
	// mean ratio of the seeds that ended in the range; null without any (seeds that ended without
	// a recorded ratio are left out, not counted as 0).
	UploadedBytes int64    `json:"uploaded_bytes"`
	AvgRatio      *float64 `json:"avg_ratio"`
	// GoalMetCount is the seeds that ended in the range because the ratio or the time limit was
	// reached (0 for the other protocols). AvgSeedSeconds is the mean time those seeds, all that
	// ended in the range, actually seeded (without the time seeding was held); null without any
	// (GONZBD-324).
	GoalMetCount   int64    `json:"goal_met_count"`
	AvgSeedSeconds *float64 `json:"avg_seed_seconds"`
}

// ProtocolsResult is the bytes and the job outcomes of every protocol over the range, nzb first.
type ProtocolsResult struct {
	From      string        `json:"from"`
	To        string        `json:"to"`
	Protocols []ProtocolRow `json:"protocols"`
	// DebridCache is the share of the torrents sent to a debrid service that it already had (GONZBD-325).
	DebridCache
}

// Protocols returns the bytes and the job outcomes per protocol over the range. nzb is always listed.
func (s *Service) Protocols(ctx context.Context, r Range) (ProtocolsResult, error) {
	if _, _, err := r.check(); err != nil {
		return ProtocolsResult{}, err
	}
	res := ProtocolsResult{From: r.From, To: r.To, Protocols: []ProtocolRow{}}
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT protocol, SUM(bytes), SUM(jobs_ok), SUM(jobs_failed + jobs_cancelled), SUM(uploaded_bytes), SUM(ratio_sum), SUM(ratio_n), SUM(seed_goal_met), SUM(seed_seconds_sum), SUM(seed_n)
		FROM stats_day_protocol WHERE day BETWEEN ? AND ? GROUP BY protocol`, r.From, r.To)
	if err != nil {
		return res, fmt.Errorf("stats: protocols: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p ProtocolRow
		var ratioSum float64
		var ratioN, seedSecs, seedN int64
		if err := rows.Scan(&p.Protocol, &p.Bytes, &p.Succeeded, &p.Failed, &p.UploadedBytes, &ratioSum, &ratioN, &p.GoalMetCount, &seedSecs, &seedN); err != nil {
			return res, fmt.Errorf("stats: protocols: %w", err)
		}
		if ratioN > 0 {
			v := ratioSum / float64(ratioN)
			p.AvgRatio = &v
		}
		if seedN > 0 {
			v := float64(seedSecs) / float64(seedN)
			p.AvgSeedSeconds = &v
		}
		res.Protocols = append(res.Protocols, p)
	}
	if err := rows.Err(); err != nil {
		return res, fmt.Errorf("stats: protocols: %w", err)
	}
	if !slices.ContainsFunc(res.Protocols, func(p ProtocolRow) bool { return p.Protocol == string(job.KindNZB) }) {
		res.Protocols = append(res.Protocols, ProtocolRow{Protocol: string(job.KindNZB)})
	}
	var err2 error
	if res.DebridCache, err2 = s.DebridCache(ctx, r); err2 != nil {
		return res, err2
	}
	for i := range res.Protocols {
		p := &res.Protocols[i]
		if p.Jobs = p.Succeeded + p.Failed; p.Jobs > 0 {
			v := float64(p.Succeeded) / float64(p.Jobs)
			p.SuccessRate = &v
		}
	}
	// nzb first, then the rest by name.
	sort.Slice(res.Protocols, func(i, j int) bool {
		a, b := res.Protocols[i].Protocol, res.Protocols[j].Protocol
		if (a == string(job.KindNZB)) != (b == string(job.KindNZB)) {
			return a == string(job.KindNZB)
		}
		return a < b
	})
	return res, nil
}

// ---- summary ----

// SummaryResult holds the headline numbers of the range.
type SummaryResult struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Bytes is what the servers delivered in the range; PreviousBytes the same
	// over the equally long range before it.
	Bytes         int64    `json:"bytes"`
	PreviousBytes int64    `json:"previous_bytes"`
	Jobs          int64    `json:"jobs"`
	Succeeded     int64    `json:"succeeded"`
	Failed        int64    `json:"failed"` // failed and cancelled
	SuccessRate   *float64 `json:"success_rate"`
	// AvgMBps is the mean decoded speed over the samples taken while
	// downloading; null when there are none.
	AvgMBps *float64 `json:"avg_mbps"`
	// Repaired counts completed jobs that went through repair.
	Repaired int64 `json:"repaired"`
	// RepairsSaved counts the jobs a PAR2 repair saved: finished after a repair, each job once
	// even when it ran again. RepairedBytes is what those jobs downloaded (GONZBD-326).
	RepairsSaved  int64 `json:"repairs_saved"`
	RepairedBytes int64 `json:"repaired_bytes"`
	// Recovered counts the chains that failed and were recovered by a cross-protocol retry (GONZBD-320):
	// one job each, not counted again in Succeeded and Failed.
	Recovered int64 `json:"recovered"`
	// FallbackArticles and Articles count delivered articles; FallbackShare is
	// their ratio (null without articles) and FallbackBytes what fallback
	// servers delivered.
	Articles         int64    `json:"articles"`
	FallbackArticles int64    `json:"fallback_articles"`
	FallbackBytes    int64    `json:"fallback_bytes"`
	FallbackShare    *float64 `json:"fallback_share"`
	// UploadedBytes is what every protocol uploaded in the range (GONZBD-323).
	UploadedBytes int64 `json:"uploaded_bytes"`
}

// Summary returns the headline numbers of the range.
func (s *Service) Summary(ctx context.Context, r Range) (SummaryResult, error) {
	from, to, err := r.check()
	if err != nil {
		return SummaryResult{}, err
	}
	if uid, ok := owner.Scope(ctx); ok {
		return s.ownedSummary(ctx, r, uid) // a user's own jobs only (GONZBD-241)
	}
	res := SummaryResult{From: r.From, To: r.To}
	days := int(to.Sub(from).Hours()/24) + 1
	prevTo := from.AddDate(0, 0, -1)
	prevFrom := prevTo.AddDate(0, 0, -(days - 1))
	db := s.o.Store.Read()
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes),0), COALESCE(SUM(articles),0),
		COALESCE(SUM(CASE WHEN fallback THEN articles END),0), COALESCE(SUM(CASE WHEN fallback THEN bytes END),0)
		FROM stats_day_server WHERE day BETWEEN ? AND ?`, r.From, r.To).Scan(&res.Bytes, &res.Articles, &res.FallbackArticles, &res.FallbackBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes),0) FROM stats_day_server WHERE day BETWEEN ? AND ?`,
		prevFrom.Format(DayFmt), prevTo.Format(DayFmt)).Scan(&res.PreviousBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	var failed, cancelled, recovered int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(jobs_ok),0), COALESCE(SUM(jobs_failed),0), COALESCE(SUM(jobs_cancelled),0),
		COALESCE(SUM(repaired),0), COALESCE(SUM(jobs_recovered),0)
		FROM stats_day_category WHERE day BETWEEN ? AND ?`, r.From, r.To).Scan(&res.Succeeded, &failed, &cancelled, &res.Repaired, &recovered); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	res.fill(failed, cancelled, recovered)
	if res.Articles > 0 {
		v := float64(res.FallbackArticles) / float64(res.Articles)
		res.FallbackShare = &v
	}
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(uploaded_bytes),0) FROM stats_day_protocol WHERE day BETWEEN ? AND ?`,
		r.From, r.To).Scan(&res.UploadedBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(bytes),0) FROM stats_repair_save WHERE day BETWEEN ? AND ?`,
		r.From, r.To).Scan(&res.RepairsSaved, &res.RepairedBytes); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	var sum float64
	var n int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(sum_bps),0), COALESCE(SUM(samples),0) FROM stats_day_heat WHERE day BETWEEN ? AND ?`,
		r.From, r.To).Scan(&sum, &n); err != nil {
		return res, fmt.Errorf("stats: summary: %w", err)
	}
	if n > 0 {
		v := sum / float64(n) / 1e6
		res.AvgMBps = &v
	}
	return res, nil
}

// chainCounts turns what the rollups hold (completed, failed, cancelled and recovered jobs) into counts that
// show a retry chain once (GONZBD-320): a recovered chain was counted as a failed job and a completed
// one, so both are taken back and it is counted as one recovered job. More recovered than failed in
// the range (the failure was on an earlier day) is capped at the failures, so no count goes below zero.
func chainCounts(ok, failed, cancelled, recovered int64) (succeeded, failedTotal, rec int64) {
	rec = min(recovered, ok, failed)
	return ok - rec, failed - rec + cancelled, rec
}

func (c *CategoryRow) fill(failed, cancelled, recovered int64) {
	c.Succeeded, c.Failed, c.Recovered = chainCounts(c.Succeeded, failed, cancelled, recovered)
	c.Jobs = c.Succeeded + c.Failed + c.Recovered
	if c.Jobs > 0 {
		v := float64(c.Succeeded+c.Recovered) / float64(c.Jobs)
		c.Success = &v
	}
}

func (r *SummaryResult) fill(failed, cancelled, recovered int64) {
	r.Succeeded, r.Failed, r.Recovered = chainCounts(r.Succeeded, failed, cancelled, recovered)
	r.Jobs = r.Succeeded + r.Failed + r.Recovered
	if r.Jobs > 0 {
		v := float64(r.Succeeded+r.Recovered) / float64(r.Jobs)
		r.SuccessRate = &v
	}
}
