package jobview

import (
	"context"
	"fmt"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Limits an explanation can name.
const (
	LimitProviders       = "providers"
	LimitBandwidth       = "bandwidth_limit"
	LimitDisk            = "disk"
	LimitGlobalPause     = "global_pause"
	LimitPaused          = "paused"
	LimitWaitingForSpace = "waiting_for_space"
	LimitQueued          = "queued"
	LimitNoServer        = "no_server"
	LimitPostProcessing  = "post_processing"
	LimitFinished        = "finished"
	LimitUnknown         = "unknown"
)

// Env is what the explanation needs to know about the rest of the system at
// the moment of the request.
type Env struct {
	// Speed is the job's decoded bytes per second; zero unless it downloads.
	Speed      int64
	BytesDone  int64
	BytesTotal int64
	// TotalSpeed and ActiveDownloads cover every running download.
	TotalSpeed      int64
	ActiveDownloads int
	DownloadsPaused bool
	// BandwidthLimit is the global limit in bytes per second, 0 for none.
	BandwidthLimit int64
	// JobsAhead is how many jobs come before this one in the queue.
	JobsAhead int
	// Waiting is set while the engine has no eligible server.
	Waiting bool
	// MemoryInUse and MemoryBudget are the engine's buffer budget, holding
	// decoded data between the connections and the disk; a nearly full budget
	// means the disk is the slow part.
	MemoryInUse, MemoryBudget int64
}

// Evidence is one number behind an explanation.
type Evidence struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	// Unit is "bytes_per_second", "percent", "milliseconds", "connections",
	// "jobs" or "bytes".
	Unit string `json:"unit"`
}

// Explanation says why a job runs at its speed or waits.
type Explanation struct {
	JobID string    `json:"job_id"`
	State job.State `json:"state"`
	Speed int64     `json:"speed"`
	// ShareOfBandwidth is the job's part of the running downloads' speed, 0..1;
	// null when nothing downloads.
	ShareOfBandwidth *float64 `json:"share_of_bandwidth"`
	// Limit is the stage or resource that limits the job (see the Limit*
	// constants).
	Limit    string     `json:"limit"`
	Title    string     `json:"title"`
	Summary  string     `json:"summary"`
	Evidence []Evidence `json:"evidence"`
}

// at-ceiling and busy thresholds.
const (
	limitNearRatio = 0.9
	budgetFullPct  = 80
)

func rate(bps int64) string {
	const mb = 1 << 20
	switch {
	case bps >= 100*mb:
		return fmt.Sprintf("%.0f MiB/s", float64(bps)/mb)
	case bps >= mb:
		return fmt.Sprintf("%.1f MiB/s", float64(bps)/mb)
	}
	return fmt.Sprintf("%.0f KiB/s", float64(bps)/1024)
}

// Explain builds the explanation of j's speed from env and the servers'
// live state.
func (s *Service) Explain(ctx context.Context, j job.Job, env Env) (Explanation, error) {
	ex := Explanation{JobID: j.ID, State: j.State, Speed: env.Speed, Evidence: []Evidence{}}
	add := func(key, label string, v float64, unit string) {
		ex.Evidence = append(ex.Evidence, Evidence{Key: key, Label: label, Value: v, Unit: unit})
	}
	switch j.State {
	case job.Completed, job.Failed, job.Cancelled:
		ex.Limit, ex.Title = LimitFinished, "Finished"
		ex.Summary = "This job is " + string(j.State) + "; nothing is downloading."
		if j.Explanation != "" {
			ex.Summary += " " + j.Explanation
		}
		return ex, nil
	case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
		ex.Limit, ex.Title = LimitPostProcessing, "Why "+string(j.State)
		ex.Summary = "The download finished; the job is " + string(j.State) + " now, which does not use the servers."
		return ex, nil
	case job.Paused:
		ex.Limit, ex.Title = LimitPaused, "Why it waits"
		ex.Summary = "This job is paused."
		if hold, _ := s.o.Jobs.HoldOf(ctx, j.ID); hold != "" && j.Explanation != "" {
			// Paused by gonzbd itself (an unwanted file, an encrypted
			// archive): the reason is the point, and resuming is the user's call.
			ex.Summary = "This job is paused: " + j.Explanation + "."
			return ex, nil
		}
		if t, ok, _ := s.o.Jobs.PausedUntil(ctx, j.ID); ok {
			ex.Summary = "This job is paused until " + t.Local().Format("15:04") + "."
		}
		return ex, nil
	case job.WaitingForSpace:
		ex.Limit, ex.Title = LimitWaitingForSpace, "Why it waits"
		ex.Summary = "There is not enough free space to continue. " + j.Explanation
		return ex, nil
	case job.Submitted, job.FetchingNZB, job.Queued:
		ex.Limit, ex.Title = LimitQueued, "Why it waits"
		add("jobs_ahead", "Jobs ahead in the queue", float64(env.JobsAhead), "jobs")
		switch {
		case env.DownloadsPaused:
			ex.Limit = LimitGlobalPause
			ex.Summary = "Downloads are paused for the whole queue, so nothing starts."
		case j.State != job.Queued:
			ex.Summary = "The NZB is still being fetched and checked."
		case env.JobsAhead > 0:
			ex.Summary = fmt.Sprintf("%d job(s) come first in the queue; this one starts when a download slot is free.", env.JobsAhead)
		default:
			ex.Summary = "It is next in the queue and starts as soon as a download slot is free."
		}
		return ex, nil
	}
	// Downloading.
	ex.Title = "Why " + rate(env.Speed)
	if env.TotalSpeed > 0 {
		sh := min(float64(env.Speed)/float64(env.TotalSpeed), 1)
		ex.ShareOfBandwidth = &sh
		add("share", "Share of bandwidth", sh*100, "percent")
	}
	add("speed", "Job speed", float64(env.Speed), "bytes_per_second")
	add("total_speed", "All downloads", float64(env.TotalSpeed), "bytes_per_second")
	add("active_downloads", "Running downloads", float64(env.ActiveDownloads), "jobs")
	share := ""
	if ex.ShareOfBandwidth != nil {
		share = fmt.Sprintf("This job gets %.0f%% of the bandwidth", *ex.ShareOfBandwidth*100)
		if env.ActiveDownloads > 1 {
			share += fmt.Sprintf("; %d others share the rest", env.ActiveDownloads-1)
		}
		share += ". "
	}
	var atCeiling, slow []string
	if s.o.Servers != nil {
		for _, sn := range s.o.Servers.Snapshots() {
			if sn.Pool == nil || !sn.Enabled {
				continue
			}
			p := sn.Pool
			ceil := p.Ceiling
			if p.Limit > 0 {
				ceil = min(ceil, p.Limit)
			}
			conns := p.Active
			if ceil > 0 && conns > 0 {
				add("conns_"+sn.ID, sn.Name+" connections", float64(conns), "connections")
			}
			if ceil > 0 && conns >= ceil {
				atCeiling = append(atCeiling, fmt.Sprintf("%s is at its %d connections", sn.Name, ceil))
			}
			if ms := p.Latency.Quantile(0.95) * 1000; ms > 0 {
				add("latency_"+sn.ID, sn.Name+" latency", ms, "milliseconds")
				if ms >= 100 {
					slow = append(slow, fmt.Sprintf("%s answers in %.0f ms", sn.Name, ms))
				}
			}
		}
	}
	var memPct float64
	if env.MemoryBudget > 0 {
		memPct = float64(env.MemoryInUse) / float64(env.MemoryBudget) * 100
		add("write_backlog", "Decoded data waiting for disk", memPct, "percent")
	}
	if env.BandwidthLimit > 0 {
		add("bandwidth_limit", "Bandwidth limit", float64(env.BandwidthLimit), "bytes_per_second")
	}
	switch {
	case env.DownloadsPaused:
		ex.Limit, ex.Title = LimitGlobalPause, "Why it waits"
		ex.Summary = "Downloads are paused for the whole queue."
	case env.Waiting:
		ex.Limit, ex.Title = LimitNoServer, "Why it waits"
		ex.Summary = "No server is available: every enabled server is down, over its quota or disabled."
	case env.BandwidthLimit > 0 && float64(env.TotalSpeed) >= limitNearRatio*float64(env.BandwidthLimit):
		ex.Limit = LimitBandwidth
		ex.Summary = share + fmt.Sprintf("The limit is the bandwidth cap of %s that applies to all downloads; the providers could deliver more.", rate(env.BandwidthLimit))
	case memPct >= budgetFullPct:
		ex.Limit = LimitDisk
		ex.Summary = share + fmt.Sprintf("The limit is writing to disk: %.0f%% of the decoded-data buffer is waiting to be written, so the connections hold back.", memPct)
	case len(atCeiling) > 0 || len(slow) > 0:
		ex.Limit = LimitProviders
		why := append(atCeiling, slow...)
		ex.Summary = share + "The limit is the providers: " + strings.Join(why, " and ") + ". Decode and disk keep up, so nothing local is holding it back."
	default:
		ex.Limit = LimitUnknown
		ex.Summary = share + "No single limit stands out: the servers have spare connections and the disk keeps up."
	}
	return ex, nil
}
