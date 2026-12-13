package stats

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

// Block-use advice thresholds: the advice needs this many lookups on the
// fallback servers in the range, and a primary whose failures account for at
// least this share of them.
const (
	adviceMinLookups = 100
	adviceMinShare   = 0.25
	// jobCostChunk bounds the ids of one JobCosts query.
	jobCostChunk = 400
)

// BlockCost is bytes' share of a block: the amount over the quota the block
// buys. It is nil for a server without a block price (a monthly price is not
// attributable to a job) or without a quota.
func BlockCost(c *Cost, quotaBytes, bytes int64) *float64 {
	if c == nil || c.Per != "block" || quotaBytes <= 0 {
		return nil
	}
	v := float64(bytes) * c.Amount / float64(quotaBytes)
	return &v
}

// JobCost is what one job's bytes cost on the servers with a block price.
type JobCost struct {
	// Cost is null when no server the job used has a block price, or the
	// priced servers use different currencies.
	Cost     *float64 `json:"cost"`
	Currency string   `json:"currency,omitempty"`
}

// jobCoster adds up one job's cost over its servers.
type jobCoster struct {
	total *float64
	cur   string
	mixed bool
}

func (c *jobCoster) add(v *float64, currency string) {
	if v == nil {
		return
	}
	if c.cur != "" && c.cur != currency {
		c.mixed = true
	}
	c.cur = currency
	c.total = addCost(c.total, v)
}

func (c *jobCoster) result() JobCost {
	if c.total == nil || c.mixed {
		return JobCost{}
	}
	return JobCost{Cost: c.total, Currency: c.cur}
}

func (s *Service) serverInfos() map[string]ServerInfo {
	m := map[string]ServerInfo{}
	if s.o.Servers != nil {
		for _, in := range s.o.Servers() {
			m[in.ID] = in
		}
	}
	return m
}

// JobCosts returns the cost of each job in ids from the bytes each server
// delivered for it (saved with the engine's checkpoints) and the servers'
// prices now. A job without a priced server is in the result with a null
// cost.
func (s *Service) JobCosts(ctx context.Context, ids []string) (map[string]JobCost, error) {
	out := make(map[string]JobCost, len(ids))
	info := s.serverInfos()
	for start := 0; start < len(ids); start += jobCostChunk {
		chunk := ids[start:min(start+jobCostChunk, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.o.Store.Read().QueryContext(ctx,
			`SELECT job_id, server_id, bytes FROM job_servers WHERE job_id IN (?`+strings.Repeat(",?", len(chunk)-1)+`)`, args...)
		if err != nil {
			return nil, fmt.Errorf("stats: job costs: %w", err)
		}
		by := map[string]*jobCoster{}
		for rows.Next() {
			var id, server string
			var bytes int64
			if err := rows.Scan(&id, &server, &bytes); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("stats: job costs: %w", err)
			}
			c := by[id]
			if c == nil {
				c = &jobCoster{}
				by[id] = c
			}
			if in, ok := info[server]; ok && in.Cost != nil {
				c.add(BlockCost(in.Cost, in.QuotaBytes, bytes), in.Cost.Currency)
			}
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, fmt.Errorf("stats: job costs: %w", err)
		}
		for _, id := range chunk {
			if c := by[id]; c != nil {
				out[id] = c.result()
			} else {
				out[id] = JobCost{}
			}
		}
	}
	return out, nil
}

// TopJob is the most expensive job of the range.
type TopJob struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Cost     float64 `json:"cost"`
	Currency string  `json:"currency"`
	Bytes    int64   `json:"bytes"`
}

// Advice kinds.
const (
	AdviceRaiseConnections = "raise_connections"
	AdviceCheckServer      = "check_server"
)

// BlockAdvice says how to lower block use: a primary that failed to deliver
// articles the block then had to supply.
type BlockAdvice struct {
	Kind     string `json:"kind"`
	ServerID string `json:"server_id"`
	Name     string `json:"name"`
	// Share is the fraction (0..1) of the lookups on fallback servers that
	// were for articles this server failed to deliver (timeouts and errors,
	// not articles it answered missing).
	Share float64 `json:"share"`
	// Lookups is how many articles fallback servers were asked for in the
	// range, and Pushed how many of those this server had failed.
	Lookups     int64 `json:"lookups"`
	Pushed      int64 `json:"pushed"`
	Connections int   `json:"connections"`
	// SuggestedConnections is the raised setting, within the account's
	// allowance; for AdviceCheckServer it equals Connections.
	SuggestedConnections int    `json:"suggested_connections"`
	Message              string `json:"message"`
}

// suggestConnections raises cur by half, rounded up to a multiple of five,
// within the account's allowance (0 = none).
func suggestConnections(cur, allowance int) int {
	n := (cur*3/2 + 4) / 5 * 5
	if n <= cur {
		n = cur + 5
	}
	if allowance > 0 && n > allowance {
		n = allowance
	}
	return n
}

func pct(f float64) int { return int(math.Round(f * 100)) }

// jobTimeBounds converts the days of r to the instants job_servers rows are
// compared with (RFC 3339, UTC): from the start of From to the start of the
// day after To, in the clock's location.
func (s *Service) jobTimeBounds(r Range) (lo, hi string, err error) {
	loc := s.o.Now().Location()
	f, err := time.ParseInLocation(DayFmt, r.From, loc)
	if err != nil {
		return "", "", fmt.Errorf("%w: from", ErrBadRange)
	}
	t, err := time.ParseInLocation(DayFmt, r.To, loc)
	if err != nil {
		return "", "", fmt.Errorf("%w: to", ErrBadRange)
	}
	return f.UTC().Format(time.RFC3339), t.AddDate(0, 0, 1).UTC().Format(time.RFC3339), nil
}

// jobInsights finds the most expensive job of the range and the block-use
// advice from the per-job, per-server totals the engine saved: both are
// read from job_servers rows last written within the range.
func (s *Service) jobInsights(ctx context.Context, r Range, sameCurrency bool) (*TopJob, *BlockAdvice, error) {
	lo, hi, err := s.jobTimeBounds(r)
	if err != nil {
		return nil, nil, err
	}
	info := s.serverInfos()
	rows, err := s.o.Store.Read().QueryContext(ctx,
		`SELECT js.job_id, COALESCE(j.name, ''), js.server_id, js.bytes, js.articles, js.missing, js.pushed_failed
		 FROM job_servers js LEFT JOIN jobs j ON j.id = js.job_id
		 WHERE js.updated_at >= ? AND js.updated_at < ?`, lo, hi)
	if err != nil {
		return nil, nil, fmt.Errorf("stats: job insights: %w", err)
	}
	defer func() { _ = rows.Close() }()
	type jobAcc struct {
		name  string
		bytes int64
		c     jobCoster
	}
	jobs := map[string]*jobAcc{}
	var lookups int64
	failedBy := map[string]int64{} // server -> articles it failed that a fallback delivered
	for rows.Next() {
		var id, name, server string
		var bytes, articles, missing, pf int64
		if err := rows.Scan(&id, &name, &server, &bytes, &articles, &missing, &pf); err != nil {
			return nil, nil, fmt.Errorf("stats: job insights: %w", err)
		}
		in, known := info[server]
		a := jobs[id]
		if a == nil {
			a = &jobAcc{name: name}
			jobs[id] = a
		}
		a.bytes += bytes
		if known && in.Cost != nil {
			a.c.add(BlockCost(in.Cost, in.QuotaBytes, bytes), in.Cost.Currency)
		}
		if known && in.Fallback {
			lookups += articles + missing
		}
		if pf > 0 {
			failedBy[server] += pf
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("stats: job insights: %w", err)
	}

	var top *TopJob
	if sameCurrency {
		for id, a := range jobs {
			res := a.c.result()
			if res.Cost == nil || *res.Cost <= 0 {
				continue
			}
			if top == nil || *res.Cost > top.Cost || (*res.Cost == top.Cost && id < top.ID) {
				top = &TopJob{ID: id, Name: a.name, Cost: *res.Cost, Currency: res.Currency, Bytes: a.bytes}
			}
		}
	}

	var advice *BlockAdvice
	if lookups >= adviceMinLookups {
		var worst string
		var worstN int64
		for id, n := range failedBy {
			if in, ok := info[id]; !ok || in.Fallback {
				continue
			}
			if n > worstN || (n == worstN && id < worst) {
				worst, worstN = id, n
			}
		}
		if share := float64(worstN) / float64(lookups); worstN > 0 && share >= adviceMinShare {
			in := info[worst]
			advice = &BlockAdvice{
				ServerID: worst, Name: in.Name, Share: share, Lookups: lookups, Pushed: worstN,
				Connections: in.MaxConns, SuggestedConnections: in.MaxConns,
			}
			if in.MaxConns > 0 {
				if n := suggestConnections(in.MaxConns, in.AccountMaxConns); n > in.MaxConns {
					advice.Kind, advice.SuggestedConnections = AdviceRaiseConnections, n
					advice.Message = fmt.Sprintf("Raise %s to %d connections: %d%% of block lookups were for articles %s had but timed out on.",
						in.Name, n, pct(share), in.Name)
				}
			}
			if advice.Kind == "" {
				advice.Kind = AdviceCheckServer
				advice.Message = fmt.Sprintf("Check %s: %d%% of block lookups were for articles it had but timed out on, and it cannot take more connections.",
					in.Name, pct(share))
			}
		}
	}
	return top, advice, nil
}
