package jobview

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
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
	// Series is the server's speed over the job's run, at most 240 points;
	// the sampling step doubles as a run gets long (see engine.seriesRec).
	Series []RatePoint `json:"series"`
}

// ServerStats is the response of the servers view.
type ServerStats struct {
	JobID      string        `json:"job_id"`
	Live       bool          `json:"live"`
	TotalBytes int64         `json:"total_bytes"`
	Servers    []ServerShare `json:"servers"`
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
	names := s.serverNames()
	for i := range out.Servers {
		sv := &out.Servers[i]
		if sv.Name = names[sv.ID]; sv.Name == "" {
			sv.Name = sv.ID
		}
		out.TotalBytes += sv.Bytes
	}
	for i := range out.Servers {
		if out.TotalBytes > 0 {
			out.Servers[i].Share = float64(out.Servers[i].Bytes) / float64(out.TotalBytes)
		}
	}
	sort.SliceStable(out.Servers, func(a, b int) bool { return out.Servers[a].Bytes > out.Servers[b].Bytes })
	return out, nil
}

func (s *Service) serverNames() map[string]string {
	m := map[string]string{}
	if s.o.Servers != nil {
		for _, sn := range s.o.Servers.Snapshots() {
			m[sn.ID] = sn.Name
		}
	}
	return m
}
