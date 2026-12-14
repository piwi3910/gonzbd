package sabapi

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Status strings are the names of Sonarr's and Radarr's SabnzbdDownloadStatus
// enum; the clients parse them by name, so any other value breaks the poll.
const (
	statusGrabbing    = "Grabbing"
	statusQueued      = "Queued"
	statusPropagating = "Propagating"
	statusPaused      = "Paused"
	statusDownloading = "Downloading"
	statusVerifying   = "Verifying"
	statusRepairing   = "Repairing"
	statusExtracting  = "Extracting"
	statusMoving      = "Moving"
	statusCompleted   = "Completed"
	statusFailed      = "Failed"
	statusDeleted     = "Deleted"
)

// QueueStatus maps a gonzbd job state to the status of a SABnzbd queue slot.
// Jobs in states that SABnzbd keeps in its history while post-processing
// (verify, repair, extract, move) never appear in the queue; their status is
// HistoryStatus.
func QueueStatus(s job.State) string {
	switch s {
	case job.Submitted, job.Queued:
		return statusQueued
	case job.FetchingNZB:
		return statusGrabbing
	case job.Downloading:
		return statusDownloading
	case job.Paused, job.WaitingForSpace:
		// Blocked work does not progress; Paused is the status the arrs
		// show as such and it carries no remaining time.
		return statusPaused
	default:
		return HistoryStatus(s)
	}
}

// HistoryStatus maps a gonzbd job state to the status of a SABnzbd history
// slot. Sonarr and Radarr treat Completed as importable, Failed as failed,
// and everything else (Verifying, Repairing, Extracting, Moving) as still
// downloading.
func HistoryStatus(s job.State) string {
	switch s {
	case job.Verifying:
		return statusVerifying
	case job.Repairing:
		return statusRepairing
	case job.Extracting:
		return statusExtracting
	case job.Finalizing:
		return statusMoving
	case job.Completed:
		return statusCompleted
	case job.Failed:
		return statusFailed
	case job.Cancelled:
		return statusDeleted
	case job.Submitted, job.Queued:
		return statusQueued
	case job.FetchingNZB:
		return statusGrabbing
	case job.Downloading:
		return statusDownloading
	case job.Paused, job.WaitingForSpace:
		return statusPaused
	}
	return statusDownloading
}

// inQueue reports whether SABnzbd shows a job in this state in its queue.
func inQueue(s job.State) bool {
	switch s {
	case job.Submitted, job.FetchingNZB, job.Queued, job.Downloading, job.Paused, job.WaitingForSpace:
		return true
	}
	return false
}

func terminal(s job.State) bool {
	return s == job.Completed || s == job.Failed || s == job.Cancelled
}

var (
	queueStates   = []job.State{job.Submitted, job.FetchingNZB, job.Queued, job.Downloading, job.Paused, job.WaitingForSpace}
	historyStates = []job.State{job.Verifying, job.Repairing, job.Extracting, job.Finalizing, job.Completed, job.Failed}
)

// SABnzbd priority numbers with a meaning beyond the job priority itself.
const (
	prioDefault = -100
	prioPaused  = -2
)

func priorityName(p int) string {
	switch {
	case p <= -2:
		return "Paused"
	case p == -1:
		return "Low"
	case p == 1:
		return "High"
	case p >= 2:
		return "Force"
	}
	return "Normal"
}

const nzoPrefix = "SABnzbd_"

// nzoID is the id SABnzbd clients see for a job.
func nzoID(id string) string { return nzoPrefix + id }

// jobID is the inverse of nzoID; it also accepts a bare job id.
func jobID(nzo string) string { return strings.TrimPrefix(strings.TrimSpace(nzo), nzoPrefix) }

func categoryName(c string) string {
	if c == "" {
		return "*"
	}
	return c
}

func mb(n int64) string { return fmt.Sprintf("%.2f", float64(max(n, 0))/(1<<20)) }

// humanSize renders bytes the way SABnzbd does ("1.2 GB").
func humanSize(n int64) string {
	f := float64(max(n, 0))
	for _, u := range []string{"B", "KB", "MB", "GB", "TB"} {
		if f < 1024 || u == "TB" {
			if u == "B" {
				return fmt.Sprintf("%d B", int64(f))
			}
			return fmt.Sprintf("%.1f %s", f, u)
		}
		f /= 1024
	}
	return ""
}

// timeLeft renders a duration as SABnzbd's H:MM:SS, or D:HH:MM:SS from a day
// up; Sonarr's converter accepts exactly these two shapes.
func timeLeft(d time.Duration) string {
	s := int64(max(d, 0) / time.Second)
	if s >= 86400 {
		return fmt.Sprintf("%d:%02d:%02d:%02d", s/86400, s%86400/3600, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
}

// speedStr renders a rate like SABnzbd's queue "speed" ("1.2 M").
func speedStr(bps int64) string {
	s := humanSize(bps)
	if strings.HasSuffix(s, "B") && len(s) > 3 { // "1.2 MB" -> "1.2 M"
		return s[:len(s)-1]
	}
	return s
}

func atoi(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}
