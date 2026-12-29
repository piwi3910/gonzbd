package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
)

// Every source in one list (GONZBD-304): the Usenet servers, the debrid accounts, the remote sources, the
// sites with credentials and the torrent network, each with one id, one state and the same few figures.
// It reads what the engine, the stores and the remembered tests already hold and connects to nothing.
// What a human reads ("why is it down") is a code with parameters; the web app words it in the
// language of the user. The ids are the key GONZBD-305 changes a source by.

func (a *API) sourcesRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/sources", a.getSources)
	h("PATCH /api/v1/sources/{id}", a.patchSource) // GONZBD-305
}

// The id of a source is its type and the key the type already has, joined by a colon: server:<id>,
// debrid:<id>, remote:<id>, site:<host> (the host as the site credentials are keyed, which may hold a
// port) and torrent:network. The type before the first colon is what keeps the ids of two types apart;
// the key after it does not change while the source exists, so an id outlives a restart.
const (
	sourceServer  = "server"
	sourceDebrid  = "debrid"
	sourceRemote  = "remote"
	sourceSite    = "site"
	sourceTorrent = "torrent"

	// torrentNetworkID is the one torrent source: the client and the route its traffic takes.
	torrentNetworkID = sourceTorrent + ":network"
)

// SourceID joins a source type and its key into the id of the sources list.
func SourceID(typ, key string) string { return typ + ":" + key }

// SplitSourceID is the inverse of SourceID; ok is false for an id that has no type or no key.
func SplitSourceID(id string) (typ, key string, ok bool) {
	typ, key, ok = strings.Cut(id, ":")
	return typ, key, ok && typ != "" && key != ""
}

// The states of a source: a closed set.
const (
	SourceHealthy  = "healthy"  // working and in use
	SourceSlow     = "slow"     // working with a problem: errors, latency, a limit
	SourceDown     = "down"     // not working: the cause is in state_reason
	SourceIdle     = "idle"     // working (as far as known) and not in use now
	SourceDisabled = "disabled" // switched off, or the protocol is not available
)

// SourceStates lists the states of a source.
var SourceStates = []string{SourceHealthy, SourceSlow, SourceDown, SourceIdle, SourceDisabled}

// Codes of state_reason and last_error. A client words each in its own language; params hold figures
// and names, never sentences.
const (
	reasonSwitchedOff    = "switched_off"
	reasonUnavailable    = "unavailable"
	reasonServerDown     = "server_down"
	reasonErroring       = "erroring"
	reasonHighLatency    = "high_latency"
	reasonTokenRefused   = "token_refused"
	reasonPremiumExpired = "premium_expired"
	reasonServiceDown    = "service_down"
	reasonRateLimited    = "rate_limited"
	reasonSlotsFull      = "slots_full"
	reasonUnreachable    = "unreachable"
	reasonPathDown       = "path_down"

	// highLatencyMs is the 95th percentile of a server's answer time above which it counts as slow.
	highLatencyMs = 2000
)

// sourceReason says why a source is in a state, as a code and its parameters.
type sourceReason struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// sourceError is the last failure of a source: a code (see errorCode), when it happened where known, and
// parameters. The text a server or service sent is not passed on.
type sourceError struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
	At     *time.Time     `json:"at,omitempty"`
}

// sourceQuota is what a source allows and how much of it is used: bytes for a Usenet block or monthly
// quota, slots for the jobs that may run at a debrid account at once.
type sourceQuota struct {
	Unit     string     `json:"unit"`
	Used     int64      `json:"used"`
	Limit    int64      `json:"limit"`
	ResetsAt *time.Time `json:"resets_at,omitempty"`
}

// sourceDTO is one source.
type sourceDTO struct {
	// ID is unique across the kinds and stable: see SourceID.
	ID string `json:"id"`
	// Kind is the protocol the way jobs name it: nzb (Usenet), debrid, remote, http or torrent.
	Kind string `json:"kind"`
	// Name is what the user called it; a site is its host. The torrent network has no name of its own: the
	// client words it.
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	// State is one of SourceStates; StateReason is set for every state but healthy and idle.
	State       string        `json:"state"`
	StateReason *sourceReason `json:"state_reason"`
	// Role is primary or fallback, for a Usenet server only.
	Role string `json:"role,omitempty"`
	// SpeedBps is the download speed from the source now, in bytes per second.
	SpeedBps int64 `json:"speed_bps"`
	// Connections is the open connections of a Usenet server and the peers of the torrent network; null
	// for a source whose connections Gonzo does not count.
	Connections *int         `json:"connections"`
	Quota       *sourceQuota `json:"quota"`
	// ExpiresAt is the end of the premium of a debrid account, when the service said.
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
	LastError *sourceError `json:"last_error"`
}

type sourcesSummary struct {
	Total    int `json:"total"`
	Healthy  int `json:"healthy"`
	Slow     int `json:"slow"`
	Down     int `json:"down"`
	Idle     int `json:"idle"`
	Disabled int `json:"disabled"`
}

type sourcesResponse struct {
	Sources []sourceDTO `json:"sources"`
	// Summary counts the sources by state: "9 of 10 sources healthy" is healthy + idle of total.
	Summary sourcesSummary `json:"summary"`
}

// errorCode names what a failure text says, without passing the text on.
func errorCode(msg string) string {
	m := strings.ToLower(msg)
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(m, s) {
				return true
			}
		}
		return false
	}
	switch {
	case has("auth", "credential", "password", "481", "482", "401", "403", "unauthor", "forbidden"):
		return "auth_failed"
	case has("timeout", "timed out", "deadline"):
		return "timeout"
	case has("no such host", "lookup "):
		return "dns_failed"
	case has("refused"):
		return "connection_refused"
	case has("tls", "certificate", "x509"):
		return "tls_failed"
	case has("reset", "eof", "broken pipe", "closed"):
		return "connection_lost"
	case has("429", "rate limit", "too many"):
		return "rate_limited"
	}
	return "failed"
}

// working turns "a source that works" into healthy (it moves data now) or idle (it does not).
func working(speed int64, conns *int) string {
	if speed > 0 || (conns != nil && *conns > 0) {
		return SourceHealthy
	}
	return SourceIdle
}

func ptr[T any](v T) *T { return &v }

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	t = t.UTC()
	return &t
}

// liveSpeeds is the download speed of the running jobs, by the source each one downloads from. A Usenet
// job is not in it: a server's speed is its own counter.
type liveSpeeds struct {
	debrid, remote, site map[string]int64
	torrent              int64
}

func (a *API) liveSpeeds(ctx context.Context) liveSpeeds {
	s := liveSpeeds{debrid: map[string]int64{}, remote: map[string]int64{}, site: map[string]int64{}}
	if a.jobs == nil {
		return s
	}
	ctx = context.WithoutCancel(ctx)
	running, err := a.jobs.List(ctx, job.ListFilter{
		States: []job.State{job.Downloading},
		Kinds:  []job.Kind{job.KindDebrid, job.KindRemote, job.KindHTTP, job.KindTorrent},
	})
	if err != nil {
		return s
	}
	for _, j := range running {
		speed := a.qs.View(j).Progress.Speed
		if speed <= 0 {
			continue
		}
		switch j.Kind {
		case job.KindTorrent:
			s.torrent += speed
		case job.KindDebrid:
			if src, err := a.jobs.DebridSource(ctx, j.ID); err == nil {
				s.debrid[src.AccountID] += speed
			}
		case job.KindRemote:
			if src, err := a.jobs.RemoteSource(ctx, j.ID); err == nil {
				s.remote[src.SourceID] += speed
			}
		case job.KindHTTP:
			if src, err := a.jobs.HTTPSource(ctx, j.ID); err == nil {
				s.site[src.Host()] += speed
			}
		}
	}
	return s
}

// sourceList builds the list; it never fails as a whole, a store that cannot be read leaves its sources out.
func (a *API) sourceList(ctx context.Context) []sourceDTO {
	out := []sourceDTO{}
	live := a.liveSpeeds(ctx)
	out = append(out, a.serverSources()...)
	out = append(out, a.debridSources(ctx, live)...)
	out = append(out, a.remoteSourceList(ctx, live)...)
	out = append(out, a.siteSources(ctx, live)...)
	out = append(out, a.torrentSource(ctx, live))
	return a.markDisabledProtocols(ctx, out)
}

// markDisabledProtocols lists every source of a protocol the user switched off as disabled with the
// reason protocol_disabled (GONZBD-308). A source that is off by its own switch keeps its own reason.
func (a *API) markDisabledProtocols(ctx context.Context, list []sourceDTO) []sourceDTO {
	if a.settings == nil {
		return list
	}
	off, err := a.settings.ProtocolsDisabled(ctx)
	if err != nil || len(off) == 0 {
		return list
	}
	for i := range list {
		d := &list[i]
		if k, ok := job.ParseKind(d.Kind); ok && off[k] && d.State != SourceDisabled {
			d.Enabled, d.State = false, SourceDisabled
			d.StateReason = &sourceReason{Code: reasonProtocolDisabled, Params: map[string]any{"protocol": d.Kind}}
		}
	}
	return list
}

// serverSourceState is the state of one Usenet server and why.
func serverSourceState(s servers.Snapshot, st servers.Stats, haveStats bool) (string, *sourceReason, *sourceError) {
	var lastErr *sourceError
	if haveStats && st.Down != nil {
		lastErr = &sourceError{Code: errorCode(st.Down.LastError), At: timePtr(st.Down.Since)}
	}
	switch {
	case !s.Enabled:
		return SourceDisabled, &sourceReason{Code: reasonSwitchedOff}, lastErr
	case !haveStats:
		return SourceIdle, nil, lastErr
	case st.Down != nil:
		p := map[string]any{"failures": st.Down.ConsecutiveFailures}
		if !st.Down.NextRetry.IsZero() {
			p["retry_at"] = st.Down.NextRetry.UTC().Format(time.RFC3339)
		}
		return SourceDown, &sourceReason{Code: reasonServerDown, Params: p}, lastErr
	case st.Erroring:
		return SourceSlow, &sourceReason{Code: reasonErroring, Params: map[string]any{"errors_hour": st.ErrorsHour}}, lastErr
	case st.LatencyP95Ms > highLatencyMs:
		return SourceSlow, &sourceReason{Code: reasonHighLatency, Params: map[string]any{"p95_ms": int64(st.LatencyP95Ms)}}, lastErr
	}
	return working(int64(st.Throughput), ptr(st.ActiveConns)), nil, lastErr
}

func (a *API) serverSources() []sourceDTO {
	if a.srvSource == nil {
		return nil
	}
	stats, _ := a.srvSource.(serverStats)
	var out []sourceDTO
	for _, s := range a.srvSource.Snapshots() {
		d := sourceDTO{ID: SourceID(sourceServer, s.ID), Kind: string(job.KindNZB), Name: s.Name, Enabled: s.Enabled, Role: "primary"}
		if s.Fallback {
			d.Role = "fallback"
		}
		var st servers.Stats
		have := false
		if stats != nil {
			st, have = stats.Stats(s.ID)
		}
		if have {
			d.SpeedBps, d.Connections = int64(st.Throughput), ptr(st.ActiveConns)
			if st.QuotaBytes > 0 {
				d.Quota = &sourceQuota{Unit: "bytes", Used: st.QuotaUsed, Limit: st.QuotaBytes, ResetsAt: timePtr(st.NextReset)}
			}
		}
		d.State, d.StateReason, d.LastError = serverSourceState(s, st, have)
		out = append(out, d)
	}
	return out
}

// debridSourceState maps what GONZBD-295 knows of an account to a state.
func debridSourceState(st debrid.AccountStatus, speed int64) (string, *sourceReason) {
	switch st.State {
	case debrid.StateRefused:
		return SourceDown, &sourceReason{Code: reasonTokenRefused}
	case debrid.StateExpired:
		return SourceDown, &sourceReason{Code: reasonPremiumExpired}
	case debrid.StateDown:
		return SourceDown, &sourceReason{Code: reasonServiceDown, Params: retryParam(st.BackoffUntil)}
	case debrid.StateRateLimited:
		return SourceSlow, &sourceReason{Code: reasonRateLimited, Params: retryParam(st.BackoffUntil)}
	case debrid.StateFull:
		return SourceSlow, &sourceReason{Code: reasonSlotsFull, Params: map[string]any{"used": st.SlotsUsed, "limit": st.Slots}}
	}
	if st.Token == "refused" {
		return SourceDown, &sourceReason{Code: reasonTokenRefused}
	}
	if speed > 0 || st.SlotsUsed > 0 {
		return SourceHealthy, nil
	}
	return SourceIdle, nil
}

func retryParam(t time.Time) map[string]any {
	if t.IsZero() {
		return nil
	}
	return map[string]any{"retry_at": t.UTC().Format(time.RFC3339)}
}

func (a *API) debridSources(ctx context.Context, live liveSpeeds) []sourceDTO {
	if a.debrid == nil {
		return nil
	}
	list, err := a.debrid.Accounts().List(ctx)
	if err != nil {
		return nil
	}
	status, _ := a.debrid.Statuses(ctx)
	out := make([]sourceDTO, 0, len(list))
	for _, acc := range list {
		st := status[acc.ID]
		d := sourceDTO{ID: SourceID(sourceDebrid, acc.ID), Kind: string(job.KindDebrid), Name: acc.Name, Enabled: true, SpeedBps: live.debrid[acc.ID]}
		d.State, d.StateReason = debridSourceState(st, d.SpeedBps)
		if acc.Slots > 0 {
			d.Quota = &sourceQuota{Unit: "slots", Used: int64(st.SlotsUsed), Limit: int64(acc.Slots)}
		}
		if st.PremiumKnown && st.Premium {
			d.ExpiresAt = timePtr(st.Expires)
		}
		if n := len(st.Errors); n > 0 {
			e := st.Errors[n-1]
			d.LastError = &sourceError{Code: errorCode(e.Message), At: timePtr(e.At)}
		}
		out = append(out, d)
	}
	return out
}

func (a *API) remoteSourceList(ctx context.Context, live liveSpeeds) []sourceDTO {
	if a.remoteSources == nil {
		return nil
	}
	list, err := a.remoteSources.List(ctx)
	if err != nil {
		return nil
	}
	out := make([]sourceDTO, 0, len(list))
	for _, s := range list {
		out = append(out, a.remoteSourceItem(s, live.remote[s.ID]))
	}
	return out
}

// remoteSourceItem reads the last known test of a source, or the last check of its watched folder; one
// never tested is idle, not down.
func (a *API) remoteSourceItem(s remotedl.Source, speed int64) sourceDTO {
	d := sourceDTO{ID: SourceID(sourceRemote, s.ID), Kind: string(job.KindRemote), Name: s.Name, Enabled: true, SpeedBps: speed}
	res, tested := a.lastCheck(s)
	switch {
	case tested && !res.ok:
		d.State, d.StateReason = SourceDown, &sourceReason{Code: reasonUnreachable}
		code := "failed"
		if s.Watch.Error != "" {
			code = errorCode(s.Watch.Error)
		}
		d.LastError = &sourceError{Code: code, At: timePtr(res.at)}
	default:
		d.State = working(speed, nil)
	}
	return d
}

func (a *API) siteSources(ctx context.Context, live liveSpeeds) []sourceDTO {
	if a.httpSites == nil {
		return nil
	}
	list, err := a.httpSites.List(ctx)
	if err != nil {
		return nil
	}
	out := make([]sourceDTO, 0, len(list))
	for _, s := range list {
		d := sourceDTO{ID: SourceID(sourceSite, s.Host), Kind: string(job.KindHTTP), Name: s.Host, Enabled: true, SpeedBps: live.site[s.Host]}
		d.State = working(d.SpeedBps, nil)
		out = append(out, d)
	}
	return out
}

// torrentSource is the one source of BitTorrent. Without a torrent client in this build it is listed as
// disabled, so the protocol never goes missing from the list.
func (a *API) torrentSource(ctx context.Context, live liveSpeeds) sourceDTO {
	d := sourceDTO{ID: torrentNetworkID, Kind: string(job.KindTorrent), SpeedBps: live.torrent}
	tn := a.torrentNet()
	if tn == nil {
		d.State, d.StateReason = SourceDisabled, &sourceReason{Code: reasonUnavailable}
		return d
	}
	d.Enabled = true
	peers := 0
	if a.torrent != nil {
		for _, t := range a.torrent.Active() {
			peers += t.Peers
		}
	}
	d.Connections = &peers
	st := tn.Status(ctx)
	if st.State == "down" {
		p := map[string]any{"mode": st.Mode}
		if a.settings != nil {
			if n, err := a.settings.TorrentNet(ctx); err == nil && n.Mode == "interface" && n.Interface != "" {
				p["interface"] = n.Interface
			}
		}
		d.State, d.StateReason = SourceDown, &sourceReason{Code: reasonPathDown, Params: p}
		d.LastError = &sourceError{Code: reasonPathDown, Params: p}
		return d
	}
	d.State = working(d.SpeedBps, d.Connections)
	return d
}

func summarize(list []sourceDTO) sourcesSummary {
	s := sourcesSummary{Total: len(list)}
	for _, d := range list {
		switch d.State {
		case SourceHealthy:
			s.Healthy++
		case SourceSlow:
			s.Slow++
		case SourceDown:
			s.Down++
		case SourceIdle:
			s.Idle++
		case SourceDisabled:
			s.Disabled++
		}
	}
	return s
}

// getSources serves GET /api/v1/sources.
func (a *API) getSources(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	list := a.sourceList(r.Context())
	writeJSON(w, http.StatusOK, sourcesResponse{Sources: list, Summary: summarize(list)})
}
