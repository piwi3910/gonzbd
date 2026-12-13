package stats

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// CostNote explains why cost is null.
const CostNote = "No server has a price yet; set one on the Servers page. Bytes per server are recorded, so cost is computed for the whole range once a price is set."

// CostServer is one server's bytes and spend in the range.
type CostServer struct {
	ServerID string   `json:"server_id"`
	Name     string   `json:"name"`
	Fallback bool     `json:"fallback"`
	Bytes    int64    `json:"bytes"`
	Cost     *float64 `json:"cost"` // null without a price
	Currency string   `json:"currency,omitempty"`
	Per      string   `json:"per,omitempty"` // "block" or "month"
}

// CostMonth is the spend in one calendar month.
type CostMonth struct {
	Month string   `json:"month"` // YYYY-MM
	Bytes int64    `json:"bytes"`
	Cost  *float64 `json:"cost"`
}

// QuotaRow is a server's quota and the run-out forecast at its recent rate.
type QuotaRow struct {
	ServerID   string `json:"server_id"`
	Name       string `json:"name"`
	Fallback   bool   `json:"fallback"`
	QuotaBytes int64  `json:"quota_bytes"`
	UsedBytes  int64  `json:"used_bytes"`
	// DailyRateBytes is what the server delivered per day over the last seven
	// days.
	DailyRateBytes int64 `json:"daily_rate_bytes"`
	// DaysLeft is the remaining quota over DailyRateBytes, null when the rate
	// is zero; RunsOut is the date it lasts until.
	DaysLeft  *float64   `json:"days_left"`
	RunsOut   *string    `json:"runs_out"`
	NextReset *time.Time `json:"next_reset,omitempty"`
}

// CostResult is the fallback and block spend of the range.
type CostResult struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Available is true when at least one server has a price. Without one,
	// every cost is null and Note says why.
	Available bool         `json:"available"`
	Note      string       `json:"note,omitempty"`
	Currency  *string      `json:"currency"` // when every priced server uses the same
	Total     *float64     `json:"total_cost"`
	Servers   []CostServer `json:"servers"`
	Months    []CostMonth  `json:"months"`
	Quota     []QuotaRow   `json:"quota"`
	// TopJob is the most expensive job of the range, from the bytes each
	// server delivered for it; null when no job used a priced block server.
	TopJob *TopJob `json:"top_job"`
	// BlockAdvice says how to lower block use, from the measured lookups on
	// fallback servers; null when there is nothing to advise.
	BlockAdvice *BlockAdvice `json:"block_advice"`
}

// costFor is the spend of c over the days from..to (both included) in which
// the server delivered bytes: per block the bytes' share of a block, per
// month the monthly price prorated by day.
func costFor(c *Cost, quotaBytes, bytes int64, from, to time.Time) *float64 {
	if c == nil {
		return nil
	}
	var v float64
	switch c.Per {
	case "block":
		if quotaBytes <= 0 {
			return nil
		}
		v = float64(bytes) * c.Amount / float64(quotaBytes)
	case "month":
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			v += c.Amount / float64(daysIn(d))
		}
	default:
		return nil
	}
	return &v
}

func daysIn(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func addCost(a, b *float64) *float64 {
	if b == nil {
		return a
	}
	if a == nil {
		v := *b
		return &v
	}
	v := *a + *b
	return &v
}

// Cost returns the spend per server and month, and the quota forecast of the
// servers that have a quota. Cost is bytes times the server's price, computed
// now from the stored bytes.
func (s *Service) Cost(ctx context.Context, r Range) (CostResult, error) {
	from, to, err := r.check()
	if err != nil {
		return CostResult{}, err
	}
	res := CostResult{From: r.From, To: r.To, Servers: []CostServer{}, Months: []CostMonth{}, Quota: []QuotaRow{}}
	var infos []ServerInfo
	if s.o.Servers != nil {
		infos = s.o.Servers()
	}
	info := map[string]ServerInfo{}
	for _, in := range infos {
		info[in.ID] = in
		if in.Cost != nil {
			res.Available = true
		}
	}
	if !res.Available {
		res.Note = CostNote
	}

	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT day, server_id, name, fallback, bytes FROM stats_day_server
		WHERE day BETWEEN ? AND ? ORDER BY day`, r.From, r.To)
	if err != nil {
		return res, fmt.Errorf("stats: cost: %w", err)
	}
	defer func() { _ = rows.Close() }()
	servers := map[string]*CostServer{}
	months := map[string]*CostMonth{}
	monthBytes := map[string]map[string]int64{} // month -> server -> bytes
	for rows.Next() {
		var day, id, name string
		var fb bool
		var bytes int64
		if err := rows.Scan(&day, &id, &name, &fb, &bytes); err != nil {
			return res, fmt.Errorf("stats: cost: %w", err)
		}
		cs := servers[id]
		if cs == nil {
			cs = &CostServer{ServerID: id}
			servers[id] = cs
		}
		cs.Name, cs.Fallback = name, fb
		cs.Bytes += bytes
		m := day[:7]
		if months[m] == nil {
			months[m] = &CostMonth{Month: m}
			monthBytes[m] = map[string]int64{}
		}
		months[m].Bytes += bytes
		monthBytes[m][id] += bytes
	}
	if err := rows.Err(); err != nil {
		return res, fmt.Errorf("stats: cost: %w", err)
	}

	for id, cs := range servers {
		in, ok := info[id]
		if ok && in.Cost != nil {
			cs.Cost = costFor(in.Cost, in.QuotaBytes, cs.Bytes, from, to)
			cs.Currency, cs.Per = in.Cost.Currency, in.Cost.Per
			if cs.Cost != nil {
				res.Total = addCost(res.Total, cs.Cost)
			}
		}
		res.Servers = append(res.Servers, *cs)
	}
	sort.Slice(res.Servers, func(i, j int) bool {
		a, b := res.Servers[i], res.Servers[j]
		if a.Fallback != b.Fallback {
			return !a.Fallback
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ServerID < b.ServerID
	})

	cur := ""
	same := true
	for _, in := range infos {
		if in.Cost == nil {
			continue
		}
		if cur == "" {
			cur = in.Cost.Currency
		} else if cur != in.Cost.Currency {
			same = false
		}
	}
	if res.Available && same {
		res.Currency = &cur
	} else {
		res.Total = nil // sums over mixed currencies mean nothing
	}

	for m, cm := range months {
		first, _ := time.Parse("2006-01", m)
		last := first.AddDate(0, 1, -1)
		ms, me := maxTime(first, from), minTime(last, to)
		if same {
			for id, b := range monthBytes[m] {
				if in, ok := info[id]; ok {
					cm.Cost = addCost(cm.Cost, costFor(in.Cost, in.QuotaBytes, b, ms, me))
				}
			}
		}
		res.Months = append(res.Months, *cm)
	}
	sort.Slice(res.Months, func(i, j int) bool { return res.Months[i].Month < res.Months[j].Month })

	top, advice, err := s.jobInsights(ctx, r, same)
	if err != nil {
		return res, err
	}
	res.TopJob, res.BlockAdvice = top, advice

	// Quota forecast at the rate of the last seven days.
	rate := map[string]int64{}
	today := s.o.Now()
	rrows, err := s.o.Store.Read().QueryContext(ctx, `SELECT server_id, SUM(bytes) FROM stats_day_server WHERE day BETWEEN ? AND ? GROUP BY server_id`,
		today.AddDate(0, 0, -6).Format(DayFmt), today.Format(DayFmt))
	if err != nil {
		return res, fmt.Errorf("stats: cost: %w", err)
	}
	defer func() { _ = rrows.Close() }()
	for rrows.Next() {
		var id string
		var b int64
		if err := rrows.Scan(&id, &b); err != nil {
			return res, fmt.Errorf("stats: cost: %w", err)
		}
		rate[id] = b / 7
	}
	if err := rrows.Err(); err != nil {
		return res, fmt.Errorf("stats: cost: %w", err)
	}
	for _, in := range infos {
		if in.QuotaBytes <= 0 {
			continue
		}
		q := QuotaRow{ServerID: in.ID, Name: in.Name, Fallback: in.Fallback, QuotaBytes: in.QuotaBytes, UsedBytes: in.QuotaUsed, DailyRateBytes: rate[in.ID]}
		if !in.NextReset.IsZero() {
			nr := in.NextReset
			q.NextReset = &nr
		}
		if q.DailyRateBytes > 0 {
			left := float64(max(in.QuotaBytes-in.QuotaUsed, 0)) / float64(q.DailyRateBytes)
			q.DaysLeft = &left
			ro := today.AddDate(0, 0, int(left)).Format(DayFmt)
			q.RunsOut = &ro
		}
		res.Quota = append(res.Quota, q)
	}
	sort.Slice(res.Quota, func(i, j int) bool {
		a, b := res.Quota[i], res.Quota[j]
		if a.Fallback != b.Fallback {
			return a.Fallback
		}
		return a.Name < b.Name
	})
	return res, nil
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
