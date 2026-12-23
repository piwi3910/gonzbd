package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

func (a *API) downloadSettingsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/downloads", a.getDownloadSettings)
	h("PUT /api/v1/settings/downloads", a.putDownloadSettings)
}

type downloadSettingsDTO struct {
	// CancelPolicy is what cancelling a job does to its downloaded data when
	// the request does not say: "retain" keeps it, "delete" removes it.
	CancelPolicy string `json:"cancel_policy"`
	// PropagationDelayMinutes holds a queued job whose newest article was
	// posted less than this many minutes ago, so every server has it before
	// the download starts (GONZBD-178). 0 holds nothing.
	PropagationDelayMinutes int `json:"propagation_delay_minutes"`
	// FailHopelessJobs stops a job early, with download.cannot_complete, when
	// the articles missing on every server exceed what its recovery data can
	// repair (SABnzbd's fail_hopeless_jobs). On by default.
	FailHopelessJobs bool `json:"fail_hopeless_jobs"`
	// MaxActiveJobs is how many jobs download at once (1 to 8, default 1).
	// Whatever the number, a job behind a slow or stalled one still starts
	// when server connections sit idle.
	MaxActiveJobs int `json:"max_active_jobs"`
	// HTTPConnectionsPerHost is how many connections the web file downloads open to one host at once,
	// across every job (GONZBD-224; 1 to 16, default 4).
	HTTPConnectionsPerHost int `json:"http_connections_per_host"`
	// HTTPBandwidthLimit caps the web file downloads in bytes per second, besides the global limit
	// (the stored bandwidth_limit.http); 0 is no limit.
	HTTPBandwidthLimit int64 `json:"http_bandwidth_limit"`
	// RemoteBandwidthLimit caps the remote file downloads (FTP, FTPS, SFTP, WebDAV, S3) in bytes per
	// second, besides the global limit (the stored bandwidth_limit.remote); 0 is no limit.
	RemoteBandwidthLimit int64 `json:"remote_bandwidth_limit"`
	// TorrentBandwidthLimit caps the torrent downloads and their uploads in bytes per second each,
	// besides the global limit on the download side (the stored bandwidth_limit.torrent); 0 is no limit
	// (GONZBD-228).
	TorrentBandwidthLimit int64 `json:"torrent_bandwidth_limit"`
	// TorrentListenPort is the TCP and UDP port the torrent client listens on while a torrent job runs
	// (1024 to 65535, default 51413).
	TorrentListenPort int `json:"torrent_listen_port"`
	// SeedingEnabled keeps finished torrents uploading from their own folder (GONZBD-229); off, a
	// finished torrent is published and stopped. SeedRatioLimit and SeedMinutesLimit are when seeding
	// ends: the ratio (uploaded / size) and the minutes after the publish, 0 for no limit of that kind. A
	// category can set its own.
	SeedingEnabled   bool    `json:"seeding_enabled"`
	SeedRatioLimit   float64 `json:"seed_ratio_limit"`
	SeedMinutesLimit int     `json:"seed_minutes_limit"`
}

func (a *API) getDownloadSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: settings.CancelRetain, FailHopelessJobs: true, MaxActiveJobs: settings.DefaultActiveJobs, HTTPConnectionsPerHost: settings.DefaultHTTPConnsPerHost, TorrentListenPort: settings.DefaultTorrentListenPort, SeedingEnabled: true, SeedRatioLimit: settings.DefaultSeedRatioLimit})
		return
	}
	p, err := a.settings.CancelPolicy(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	n, err := a.settings.PropagationDelay(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	fh, err := a.settings.FailHopelessJobs(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	aj, err := a.settings.ActiveJobs(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	hc, err := a.settings.HTTPConnsPerHost(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	hl, err := a.settings.ProtocolBandwidthLimit(r.Context(), job.KindHTTP)
	if err != nil {
		a.fail(w, err)
		return
	}
	rl, err := a.settings.ProtocolBandwidthLimit(r.Context(), job.KindRemote)
	if err != nil {
		a.fail(w, err)
		return
	}
	tl, err := a.settings.ProtocolBandwidthLimit(r.Context(), job.KindTorrent)
	if err != nil {
		a.fail(w, err)
		return
	}
	tp, err := a.settings.TorrentListenPort(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	sd, err := a.settings.Seeding(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: p, PropagationDelayMinutes: n, FailHopelessJobs: fh, MaxActiveJobs: aj, HTTPConnectionsPerHost: hc, HTTPBandwidthLimit: hl, RemoteBandwidthLimit: rl, TorrentBandwidthLimit: tl, TorrentListenPort: tp,
		SeedingEnabled: sd.Enabled, SeedRatioLimit: sd.Ratio, SeedMinutesLimit: sd.Minutes})
}

// putDownloadSettings changes the fields the body names; the others keep
// their stored value.
func (a *API) putDownloadSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CancelPolicy            *string  `json:"cancel_policy"`
		PropagationDelayMinutes *int     `json:"propagation_delay_minutes"`
		FailHopelessJobs        *bool    `json:"fail_hopeless_jobs"`
		MaxActiveJobs           *int     `json:"max_active_jobs"`
		HTTPConnectionsPerHost  *int     `json:"http_connections_per_host"`
		HTTPBandwidthLimit      *int64   `json:"http_bandwidth_limit"`
		RemoteBandwidthLimit    *int64   `json:"remote_bandwidth_limit"`
		TorrentBandwidthLimit   *int64   `json:"torrent_bandwidth_limit"`
		TorrentListenPort       *int     `json:"torrent_listen_port"`
		SeedingEnabled          *bool    `json:"seeding_enabled"`
		SeedRatioLimit          *float64 `json:"seed_ratio_limit"`
		SeedMinutesLimit        *int     `json:"seed_minutes_limit"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.CancelPolicy == nil && body.PropagationDelayMinutes == nil && body.FailHopelessJobs == nil && body.MaxActiveJobs == nil &&
		body.HTTPConnectionsPerHost == nil && body.HTTPBandwidthLimit == nil && body.RemoteBandwidthLimit == nil &&
		body.TorrentBandwidthLimit == nil && body.TorrentListenPort == nil &&
		body.SeedingEnabled == nil && body.SeedRatioLimit == nil && body.SeedMinutesLimit == nil {
		writeFieldErr(w, "invalid cancel policy", `use "retain" to keep the downloaded files or "delete" to remove them`, "cancel_policy")
		return
	}
	if body.CancelPolicy != nil && *body.CancelPolicy != settings.CancelRetain && *body.CancelPolicy != settings.CancelDelete {
		writeFieldErr(w, "invalid cancel policy", `use "retain" to keep the downloaded files or "delete" to remove them`, "cancel_policy")
		return
	}
	if n := body.PropagationDelayMinutes; n != nil && (*n < 0 || *n > settings.MaxPropagationDelay) {
		writeFieldErr(w, "invalid propagation delay", "use 0 to "+strconv.Itoa(settings.MaxPropagationDelay)+" minutes; 0 holds nothing", "propagation_delay_minutes")
		return
	}
	if n := body.MaxActiveJobs; n != nil && (*n < settings.MinActiveJobs || *n > settings.MaxActiveJobs) {
		writeFieldErr(w, "invalid number of jobs", "use "+strconv.Itoa(settings.MinActiveJobs)+" to "+strconv.Itoa(settings.MaxActiveJobs)+" jobs at once", "max_active_jobs")
		return
	}
	if n := body.HTTPConnectionsPerHost; n != nil && (*n < settings.MinHTTPConnsPerHost || *n > settings.MaxHTTPConnsPerHost) {
		writeFieldErr(w, "invalid number of connections", "use "+strconv.Itoa(settings.MinHTTPConnsPerHost)+" to "+strconv.Itoa(settings.MaxHTTPConnsPerHost)+" connections per host", "http_connections_per_host")
		return
	}
	if n := body.HTTPBandwidthLimit; n != nil && *n < 0 {
		writeFieldErr(w, "invalid bandwidth limit", "must be 0 (unlimited) or more bytes per second", "http_bandwidth_limit")
		return
	}
	if n := body.RemoteBandwidthLimit; n != nil && *n < 0 {
		writeFieldErr(w, "invalid bandwidth limit", "must be 0 (unlimited) or more bytes per second", "remote_bandwidth_limit")
		return
	}
	if n := body.TorrentBandwidthLimit; n != nil && *n < 0 {
		writeFieldErr(w, "invalid bandwidth limit", "must be 0 (unlimited) or more bytes per second", "torrent_bandwidth_limit")
		return
	}
	if n := body.TorrentListenPort; n != nil && (*n < settings.MinTorrentListenPort || *n > settings.MaxTorrentListenPort) {
		writeFieldErr(w, "invalid port", "use "+strconv.Itoa(settings.MinTorrentListenPort)+" to "+strconv.Itoa(settings.MaxTorrentListenPort), "torrent_listen_port")
		return
	}
	if n := body.SeedRatioLimit; n != nil && settings.ValidSeedLimits(*n, 0) != nil {
		writeFieldErr(w, "invalid ratio limit", "use 0 (no limit) to "+strconv.FormatFloat(settings.MaxSeedRatioLimit, 'f', -1, 64), "seed_ratio_limit")
		return
	}
	if n := body.SeedMinutesLimit; n != nil && settings.ValidSeedLimits(0, *n) != nil {
		writeFieldErr(w, "invalid seed time", "use 0 (no limit) to "+strconv.Itoa(settings.MaxSeedMinutesLimit)+" minutes", "seed_minutes_limit")
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	detail := ""
	if body.CancelPolicy != nil {
		if err := a.settings.SetCancelPolicy(r.Context(), *body.CancelPolicy); err != nil {
			a.fail(w, err)
			return
		}
		detail = "Cancelling a job: " + *body.CancelPolicy + " its files"
	}
	if body.PropagationDelayMinutes != nil {
		if err := a.settings.SetPropagationDelay(r.Context(), *body.PropagationDelayMinutes); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Propagation delay: " + strconv.Itoa(*body.PropagationDelayMinutes) + " minutes"
		a.qs.Invalidate()
	}
	if body.FailHopelessJobs != nil {
		if err := a.settings.SetFailHopelessJobs(r.Context(), *body.FailHopelessJobs); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Fail jobs that cannot complete: " + strconv.FormatBool(*body.FailHopelessJobs)
	}
	if body.MaxActiveJobs != nil {
		if err := a.settings.SetActiveJobs(r.Context(), *body.MaxActiveJobs); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Jobs downloaded at once: " + strconv.Itoa(*body.MaxActiveJobs)
	}
	if body.HTTPConnectionsPerHost != nil {
		if err := a.settings.SetHTTPConnsPerHost(r.Context(), *body.HTTPConnectionsPerHost); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Web file connections per host: " + strconv.Itoa(*body.HTTPConnectionsPerHost)
	}
	if body.HTTPBandwidthLimit != nil {
		if err := a.settings.SetProtocolBandwidthLimit(r.Context(), job.KindHTTP, *body.HTTPBandwidthLimit); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Web file speed limit: " + strconv.FormatInt(*body.HTTPBandwidthLimit, 10) + " bytes/s"
	}
	if body.RemoteBandwidthLimit != nil {
		if err := a.settings.SetProtocolBandwidthLimit(r.Context(), job.KindRemote, *body.RemoteBandwidthLimit); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Remote file speed limit: " + strconv.FormatInt(*body.RemoteBandwidthLimit, 10) + " bytes/s"
	}
	if body.TorrentBandwidthLimit != nil {
		if err := a.settings.SetProtocolBandwidthLimit(r.Context(), job.KindTorrent, *body.TorrentBandwidthLimit); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Torrent speed limit: " + strconv.FormatInt(*body.TorrentBandwidthLimit, 10) + " bytes/s"
	}
	if body.TorrentListenPort != nil {
		if err := a.settings.SetTorrentListenPort(r.Context(), *body.TorrentListenPort); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Torrent listening port: " + strconv.Itoa(*body.TorrentListenPort)
	}
	if body.SeedingEnabled != nil {
		if err := a.settings.SetSeedingEnabled(r.Context(), *body.SeedingEnabled); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Seeding finished torrents: " + strconv.FormatBool(*body.SeedingEnabled)
	}
	if body.SeedRatioLimit != nil {
		if err := a.settings.SetSeedRatioLimit(r.Context(), *body.SeedRatioLimit); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Seed ratio limit: " + strconv.FormatFloat(*body.SeedRatioLimit, 'f', -1, 64)
	}
	if body.SeedMinutesLimit != nil {
		if err := a.settings.SetSeedMinutesLimit(r.Context(), *body.SeedMinutesLimit); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Seed time limit: " + strconv.Itoa(*body.SeedMinutesLimit) + " minutes"
	}
	a.note(r, "settings.downloads", "settings", "info", "Download settings changed", detail)
	a.getDownloadSettings(w, r)
}
