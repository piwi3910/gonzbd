package api

import (
	"context"
	"net/http"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// The check of all trackers of the active torrents (GONZBD-347): which tracker hosts answer, over the
// torrent network path and not at all while the kill switch holds. Hosts only: no announce path, no
// passkey. Every state, reason and result is a code; the web app words them.

func (a *API) trackerCheckRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/diagnostics/trackers", a.getTrackerCheck)
	h("POST /api/v1/diagnostics/trackers/check", a.runTrackerCheck)
}

// TrackerChecker is what the API needs of the torrent downloader to check trackers.
type TrackerChecker interface {
	CheckTrackers(ctx context.Context) (torrentdl.TrackerCheck, error)
	LastTrackerCheck() torrentdl.TrackerCheck
}

type trackerHostDTO struct {
	// Scheme is "http", "https" or "udp".
	Scheme string `json:"scheme"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	// Torrents is how many active torrents have a tracker on this host.
	Torrents int `json:"torrents"`
	// Result is "reachable", "timed_out", "refused", "unresolved", "failed" or "not_checkable".
	Result    string     `json:"result"`
	CheckedAt *time.Time `json:"checked_at,omitempty"`
}

type trackerSummaryDTO struct {
	Reachable    int `json:"reachable"`
	TimedOut     int `json:"timed_out"`
	Refused      int `json:"refused"`
	Unresolved   int `json:"unresolved"`
	Failed       int `json:"failed"`
	NotCheckable int `json:"not_checkable"`
}

type trackerCheckDTO struct {
	// State is "never", "checked" or "skipped".
	State string `json:"state"`
	// Reason is "path_down" when the check was skipped; Params holds the mode of the path.
	Reason      string            `json:"reason,omitempty"`
	Params      map[string]string `json:"params,omitempty"`
	CheckedAt   *time.Time        `json:"checked_at,omitempty"`
	NextCheckAt *time.Time        `json:"next_check_at,omitempty"`
	// Cached is true when a check within the minimum gap answered the kept result.
	Cached    bool              `json:"cached"`
	Torrents  int               `json:"torrents"`
	Unchecked int               `json:"unchecked"`
	Summary   trackerSummaryDTO `json:"summary"`
	Hosts     []trackerHostDTO  `json:"hosts"`
}

func trackerCheckBody(c torrentdl.TrackerCheck) trackerCheckDTO {
	out := trackerCheckDTO{State: c.State, Reason: c.Reason, Params: c.Params, Cached: c.Cached, Torrents: c.Torrents, Unchecked: c.Unchecked, Hosts: []trackerHostDTO{}}
	if !c.At.IsZero() {
		t := c.At.UTC()
		out.CheckedAt = &t
	}
	if !c.NextAt.IsZero() {
		t := c.NextAt.UTC()
		out.NextCheckAt = &t
	}
	out.Summary = trackerSummaryDTO{
		Reachable: c.Count(torrentdl.HostReachable), TimedOut: c.Count(torrentdl.HostTimedOut), Refused: c.Count(torrentdl.HostRefused),
		Unresolved: c.Count(torrentdl.HostUnresolved), Failed: c.Count(torrentdl.HostFailed), NotCheckable: c.Count(torrentdl.HostNotCheckable),
	}
	for _, h := range c.Hosts {
		d := trackerHostDTO{Scheme: h.Scheme, Host: h.Host, Port: h.Port, Torrents: h.Torrents, Result: h.Result}
		if !h.CheckedAt.IsZero() {
			t := h.CheckedAt.UTC()
			d.CheckedAt = &t
		}
		out.Hosts = append(out.Hosts, d)
	}
	return out
}

func (a *API) trackerChecker() TrackerChecker {
	t, _ := a.torrent.(TrackerChecker)
	return t
}

// getTrackerCheck serves the kept result of the last check. It sends nothing.
func (a *API) getTrackerCheck(w http.ResponseWriter, _ *http.Request) {
	tc := a.trackerChecker()
	if tc == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, trackerCheckBody(tc.LastTrackerCheck()))
}

// runTrackerCheck checks the trackers now, unless the last check was made a moment ago: then it answers
// that one with cached true.
func (a *API) runTrackerCheck(w http.ResponseWriter, r *http.Request) {
	tc := a.trackerChecker()
	if tc == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return
	}
	c, err := tc.CheckTrackers(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, trackerCheckBody(c))
}
