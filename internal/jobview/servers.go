package jobview

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/replies"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
)

// RatePoint is the speed a server delivered at time T (unix seconds), the
// average over the sampling step that ended there.
type RatePoint struct {
	T   int64 `json:"t"`
	BPS int64 `json:"bps"`
}

// ServerShare is what one server delivered for the job.
type ServerShare struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Bytes    int64   `json:"bytes"`
	Articles int64   `json:"articles"`
	Missing  int64   `json:"missing"`
	Share    float64 `json:"share"`
	// Cost is what the bytes cost on this server's block price; null without
	// one (a monthly price is not attributable to a job).
	Cost     *float64 `json:"cost"`
	Currency string   `json:"currency,omitempty"`
	// Series is the server's speed over the job's run, at most 240 points;
	// the sampling step doubles as a run gets long (see engine.seriesRec).
	Series []RatePoint `json:"series"`
	// Replies are the replies this server gave while working for the job that
	// were not a success; kept in memory for the last jobs, so empty for old
	// ones.
	Replies []replies.Reply `json:"replies"`
	// Endpoints names the endpoints of a server with several addresses, so a
	// reply's endpoint id can be shown by its label (GONZBD-247); absent for a
	// server with one address.
	Endpoints []EndpointRef `json:"endpoints,omitempty"`
}

// EndpointRef names one endpoint of a server.
type EndpointRef struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ServerStats is the response of the servers view.
type ServerStats struct {
	JobID      string `json:"job_id"`
	Live       bool   `json:"live"`
	TotalBytes int64  `json:"total_bytes"`
	// Cost is the job's cost over the servers with a block price; null when
	// none the job used has one, or their currencies differ.
	Cost     *float64      `json:"cost"`
	Currency string        `json:"currency,omitempty"`
	Servers  []ServerShare `json:"servers"`
}

// maxSeriesJSON bounds a stored series that is parsed.
const maxSeriesJSON = 64 << 10

func rates(pts []engine.SeriesPoint) []RatePoint {
	out := []RatePoint{}
	for i := 1; i < len(pts); i++ {
		dt := pts[i].T - pts[i-1].T
		if dt <= 0 {
			continue
		}
		out = append(out, RatePoint{T: pts[i].T, BPS: max(pts[i].Bytes-pts[i-1].Bytes, 0) / dt})
	}
	return out
}

// Servers returns what each server delivered for the job: from the run while
// it downloads, from the totals saved at checkpoints otherwise.
func (s *Service) Servers(ctx context.Context, j job.Job) (ServerStats, error) {
	out := ServerStats{JobID: j.ID, Servers: []ServerShare{}}
	if s.o.Live != nil {
		if in, ok := s.o.Live.Inspect(j.ID); ok {
			out.Live = true
			for _, sv := range in.Servers {
				out.Servers = append(out.Servers, ServerShare{
					ID: sv.ID, Bytes: sv.Bytes, Articles: sv.Articles, Missing: sv.Missing, Series: rates(sv.Series),
				})
			}
		}
	}
	if !out.Live {
		rows, err := s.o.Store.Read().QueryContext(ctx,
			`SELECT server_id, bytes, articles, missing, series FROM job_servers WHERE job_id = ?`, j.ID)
		if err != nil {
			return out, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var sv ServerShare
			var series string
			if err := rows.Scan(&sv.ID, &sv.Bytes, &sv.Articles, &sv.Missing, &series); err != nil {
				return out, err
			}
			sv.Series = []RatePoint{}
			if series != "" && len(series) <= maxSeriesJSON {
				var pts []engine.SeriesPoint
				if json.Unmarshal([]byte(series), &pts) == nil {
					sv.Series = rates(pts)
				}
			}
			out.Servers = append(out.Servers, sv)
		}
		if err := rows.Err(); err != nil {
			return out, err
		}
	}
	var byServer map[string][]replies.Reply
	if rs, ok := s.o.Servers.(interface {
		JobReplies(string) map[string][]replies.Reply
	}); ok {
		byServer = rs.JobReplies(j.ID)
	}
	snaps := s.serverSnaps()
	var total jobCost
	for i := range out.Servers {
		sv := &out.Servers[i]
		if sv.Replies = byServer[sv.ID]; sv.Replies == nil {
			sv.Replies = []replies.Reply{}
		}
		sn, known := snaps[sv.ID]
		if sv.Name = sn.Name; sv.Name == "" {
			sv.Name = sv.ID
		}
		for _, e := range sn.Endpoints {
			sv.Endpoints = append(sv.Endpoints, EndpointRef{ID: e.ID, Label: e.Label})
		}
		out.TotalBytes += sv.Bytes
		if known && sn.Cost != nil {
			c := &stats.Cost{Amount: sn.Cost.Amount, Currency: sn.Cost.Currency, Per: sn.Cost.Per}
			if v := stats.BlockCost(c, sn.QuotaBytes, sv.Bytes); v != nil {
				sv.Cost, sv.Currency = v, c.Currency
				total.add(*v, c.Currency)
			}
		}
	}
	if !total.mixed {
		out.Cost, out.Currency = total.sum, total.cur
	}
	for i := range out.Servers {
		if out.TotalBytes > 0 {
			out.Servers[i].Share = float64(out.Servers[i].Bytes) / float64(out.TotalBytes)
		}
	}
	sort.SliceStable(out.Servers, func(a, b int) bool { return out.Servers[a].Bytes > out.Servers[b].Bytes })
	return out, nil
}

// jobCost adds up costs that share one currency.
type jobCost struct {
	sum   *float64
	cur   string
	mixed bool
}

func (c *jobCost) add(v float64, currency string) {
	if c.cur != "" && c.cur != currency {
		c.mixed = true
	}
	c.cur = currency
	if c.sum == nil {
		c.sum = new(float64)
	}
	*c.sum += v
}

func (s *Service) serverSnaps() map[string]servers.Snapshot {
	m := map[string]servers.Snapshot{}
	if s.o.Servers != nil {
		for _, sn := range s.o.Servers.Snapshots() {
			m[sn.ID] = sn
		}
	}
	return m
}

func (s *Service) serverNames() map[string]string {
	m := map[string]string{}
	for id, sn := range s.serverSnaps() {
		m[id] = sn.Name
	}
	return m
}
