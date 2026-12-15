package api

// The widget view (GONZBD-208): one small, flat object with what a dashboard
// tile or a home automation shows about the downloader. GET /api/v1/widget
// serves it to a key with the widget scope (or any read key), and the MQTT
// integration publishes the same figures, so the two never disagree.

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Widget states.
const (
	WidgetDownloading = "downloading"
	WidgetPaused      = "paused"
	WidgetIdle        = "idle"
)

// WidgetData is the answer of GET /api/v1/widget. Every field is a plain
// number, string or boolean (no nesting), so a widget can address it by name.
// It holds no job id, path, address or key.
type WidgetData struct {
	// State is "downloading", "paused" (the downloads switch is off) or "idle".
	State  string `json:"state"`
	Paused bool   `json:"paused"`
	// SpeedBytesPerSecond is the decoded speed of the running downloads.
	SpeedBytesPerSecond int64 `json:"speed_bytes_per_second"`
	// QueueJobs counts the jobs in the queue (every queue state, paused ones too).
	QueueJobs int   `json:"queue_jobs"`
	BytesLeft int64 `json:"bytes_left"`
	// TimeLeftSeconds is 0 while it is unknown; TimeLeft is the same as H:MM:SS.
	TimeLeftSeconds int64  `json:"time_left_seconds"`
	TimeLeft        string `json:"time_left"`
	// CurrentJob names the job downloading now, empty when none.
	CurrentJob string `json:"current_job"`
	// CurrentJobTimeLeftSeconds is that job's own estimate, 0 when unknown.
	CurrentJobTimeLeftSeconds int64 `json:"current_job_time_left_seconds"`
	// DiskFree*Bytes are the free space of the incomplete and the complete
	// folder, -1 when it cannot be read.
	DiskFreeIncompleteBytes int64 `json:"disk_free_incomplete_bytes"`
	DiskFreeCompleteBytes   int64 `json:"disk_free_complete_bytes"`
	// CompletedToday and FailedToday count the jobs that finished since local midnight.
	CompletedToday int `json:"completed_today"`
	FailedToday    int `json:"failed_today"`
	// BandwidthLimitBytes is the speed limit in force in bytes per second, 0 for none;
	// BandwidthPercent is the limit as a share of the line speed when it was given as one.
	BandwidthLimitBytes int64     `json:"bandwidth_limit_bytes_per_second"`
	BandwidthPercent    int       `json:"bandwidth_percent"`
	At                  time.Time `json:"at"`
}

// FormatTimeLeft writes seconds as H:MM:SS, the way the SABnzbd API's timeleft is.
func FormatTimeLeft(sec int64) string {
	sec = max(sec, 0)
	return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec/60%60, sec%60)
}

// Widget reads the figures of the widget view. It does a few small reads and
// no I/O beyond the free space of two folders; callers poll it every few
// seconds at most.
func (a *API) Widget(ctx context.Context) (WidgetData, error) {
	now := time.Now()
	w := WidgetData{At: now.UTC(), DiskFreeIncompleteBytes: -1, DiskFreeCompleteBytes: -1}
	sum, err := a.qs.Summary(ctx)
	if err != nil {
		return w, err
	}
	w.QueueJobs, w.BytesLeft, w.SpeedBytesPerSecond = sum.Total, sum.BytesRemaining+sum.BytesBlocked, sum.Speed
	if sum.ETASeconds != nil {
		w.TimeLeftSeconds = *sum.ETASeconds
	}
	w.TimeLeft = FormatTimeLeft(w.TimeLeftSeconds)
	w.Paused = sum.DownloadsPaused
	w.State = widgetState(w.Paused, sum.ActiveDownloads)
	if cur, err := a.jobs.List(ctx, job.ListFilter{States: []job.State{job.Downloading}, Limit: 1}); err == nil && len(cur) > 0 {
		w.CurrentJob = cur[0].Name
		if v := a.qs.View(cur[0]); v.ETASeconds != nil {
			w.CurrentJobTimeLeftSeconds = *v.ETASeconds
		}
	}
	if a.stor != nil {
		for _, d := range a.dirs() {
			if d.Path == "" || (d.Role != "incomplete" && d.Role != "complete") {
				continue
			}
			free, err := a.stor.free(d.Path)
			if err != nil {
				continue
			}
			n := int64(min(free, 1<<62)) //nolint:gosec // clamped
			if d.Role == "incomplete" {
				w.DiskFreeIncompleteBytes = n
			} else {
				w.DiskFreeCompleteBytes = n
			}
		}
	}
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if w.CompletedToday, err = a.jobs.CountFinished(ctx, job.Completed, midnight); err != nil {
		return w, err
	}
	if w.FailedToday, err = a.jobs.CountFinished(ctx, job.Failed, midnight); err != nil {
		return w, err
	}
	st, err := a.readStatus(ctx)
	if err != nil {
		return w, err
	}
	w.BandwidthLimitBytes, w.BandwidthPercent = st.BandwidthLimit, st.BandwidthPercent
	return w, nil
}

func (a *API) getWidget(w http.ResponseWriter, r *http.Request) {
	d, err := a.Widget(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, d)
}

// Snapshot is Widget under the name the MQTT integration's Source asks for.
func (a *API) Snapshot(ctx context.Context) (WidgetData, error) { return a.Widget(ctx) }

// State is the one word of the widget view that changes a state message: from
// the summary the queue keeps, without the other reads.
func (a *API) State(ctx context.Context) (string, error) {
	sum, err := a.qs.Summary(ctx)
	if err != nil {
		return "", err
	}
	return widgetState(sum.DownloadsPaused, sum.ActiveDownloads), nil
}

func widgetState(paused bool, active int) string {
	switch {
	case paused:
		return WidgetPaused
	case active > 0:
		return WidgetDownloading
	}
	return WidgetIdle
}
