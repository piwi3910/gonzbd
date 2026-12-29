package api

import (
	"context"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
)

// The state of every protocol in use in one answer (GONZBD-280): what the sidebar and the phone's
// dashboard show. Nothing here connects to a server, a debrid service or a remote source: it reads
// the lists, the live state of the servers and of the torrent network, and the last known result of
// the tests the user ran.

func (a *API) protocolHealthRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/protocols/health", a.getProtocolHealth)
}

// protocolsInUseTTL is how long "this protocol has jobs" is remembered; a protocol that is configured
// needs no job to show, so only a first job of an unconfigured protocol waits for it.
const protocolsInUseTTL = time.Minute

type usenetHealth struct {
	// Total is the configured servers, Enabled those switched on and Up the enabled ones the engine
	// is not routing around.
	Total   int `json:"total"`
	Enabled int `json:"enabled"`
	Up      int `json:"up"`
}

type bittorrentHealth struct {
	// Mode is the configured route: direct, interface (a VPN) or socks5.
	Mode string `json:"mode"`
	// State is direct (the address is exposed), up, or down (the kill switch holds the torrents back).
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
	// Indexers is the Torznab indexers that are switched on.
	Indexers int `json:"indexers"`
}

// accountsHealth counts debrid accounts by what is known of them: valid, refused, and not tested yet
// since Gonzo started. Unavailable counts the accounts that are skipped for now (no premium, the
// service failing or rate-limiting), Expiring those whose premium ends within seven days
// (GONZBD-295).
type accountsHealth struct {
	Total       int `json:"total"`
	Valid       int `json:"valid"`
	Invalid     int `json:"invalid"`
	Untested    int `json:"untested"`
	Unavailable int `json:"unavailable"`
	Expiring    int `json:"expiring"`
}

// remoteHealth counts remote sources by their last known test (or watched-folder check).
type remoteHealth struct {
	Total       int `json:"total"`
	Reachable   int `json:"reachable"`
	Unreachable int `json:"unreachable"`
	Untested    int `json:"untested"`
}

type webHealth struct {
	// Sites is the sites that have headers or a cookie of their own.
	Sites int `json:"sites"`
}

// protocolHealth is the answer: a protocol that is neither configured nor used by a job is absent.
type protocolHealth struct {
	Usenet        *usenetHealth     `json:"usenet,omitempty"`
	BitTorrent    *bittorrentHealth `json:"bittorrent,omitempty"`
	Debrid        *accountsHealth   `json:"debrid,omitempty"`
	RemoteSources *remoteHealth     `json:"remote_sources,omitempty"`
	WebSites      *webHealth        `json:"web_sites,omitempty"`
}

// probeResult is the outcome of one test.
type probeResult struct {
	ok bool
	at time.Time
}

// probes remembers the last test of each debrid account and remote source, in memory: a restart
// forgets them, which reads as "not tested" and never as a failure.
type probes struct {
	mu sync.Mutex
	m  map[string]probeResult
}

func (p *probes) record(key string, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m == nil {
		p.m = map[string]probeResult{}
	}
	p.m[key] = probeResult{ok: ok, at: time.Now()}
}

func (p *probes) forget(key string) {
	p.mu.Lock()
	delete(p.m, key)
	p.mu.Unlock()
}

func (p *probes) get(key string) (probeResult, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	r, ok := p.m[key]
	return r, ok
}

// kindsInUse caches which protocols have jobs.
type kindsInUse struct {
	mu   sync.Mutex
	at   time.Time
	kind map[job.Kind]bool
}

func (a *API) hasJobsOf(ctx context.Context, k job.Kind) bool {
	if a.jobs == nil {
		return false
	}
	c := &a.inUse
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.kind == nil || time.Since(c.at) > protocolsInUseTTL {
		c.kind = map[job.Kind]bool{}
		c.at = time.Now()
		for _, kind := range job.AllKinds {
			l, err := a.jobs.List(context.WithoutCancel(ctx), job.ListFilter{Kinds: []job.Kind{kind}, Limit: 1})
			c.kind[kind] = err == nil && len(l) > 0
		}
	}
	return c.kind[k]
}

// serverStats is what the server manager offers beyond jobview.Servers.
type serverStats interface {
	Stats(id string) (servers.Stats, bool)
}

func (a *API) usenetHealth(ctx context.Context) *usenetHealth {
	if a.srvSource == nil {
		return nil
	}
	snaps := a.srvSource.Snapshots()
	if len(snaps) == 0 && !a.hasJobsOf(ctx, job.KindNZB) {
		return nil
	}
	st, _ := a.srvSource.(serverStats)
	u := &usenetHealth{Total: len(snaps)}
	for _, s := range snaps {
		if !s.Enabled {
			continue
		}
		u.Enabled++
		down := false
		if st != nil {
			if x, ok := st.Stats(s.ID); ok && x.Down != nil {
				down = true
			}
		}
		if !down {
			u.Up++
		}
	}
	return u
}

func (a *API) bittorrentHealth(ctx context.Context) *bittorrentHealth {
	b := &bittorrentHealth{Mode: "direct", State: "direct"}
	if a.settings != nil {
		if n, err := a.settings.TorrentNet(ctx); err == nil {
			b.Mode = n.Mode
		}
	}
	if tn := a.torrentNet(); tn != nil {
		st := tn.Status(ctx)
		b.Mode, b.State, b.Reason = st.Mode, st.State, st.Reason
	}
	if a.indexers != nil {
		if list, err := a.indexers.Repo().List(ctx); err == nil {
			for _, i := range list {
				if i.Type == indexers.TypeTorznab && i.Enabled {
					b.Indexers++
				}
			}
		}
	}
	if b.Mode == "direct" && b.Indexers == 0 && !a.hasJobsOf(ctx, job.KindTorrent) {
		return nil
	}
	return b
}

func (a *API) debridHealth(ctx context.Context) *accountsHealth {
	d := &accountsHealth{}
	if a.debrid != nil {
		list, err := a.debrid.Accounts().List(ctx)
		status, _ := a.debrid.Statuses(ctx)
		warn := time.Duration(a.debrid.Accounts().WarningDays(ctx)) * 24 * time.Hour
		if err == nil {
			for _, acc := range list {
				d.Total++
				st := status[acc.ID]
				// What the calls and the checks found counts first; a test of the account since Gonzo
				// started is the next best.
				switch r, ok := a.probes.get("debrid:" + acc.ID); {
				case st.Token == "valid":
					d.Valid++
				case st.Token == "refused":
					d.Invalid++
				case !ok:
					d.Untested++
				case r.ok:
					d.Valid++
				default:
					d.Invalid++
				}
				switch st.State {
				case debrid.StateExpired, debrid.StateDown, debrid.StateRateLimited:
					d.Unavailable++
				}
				if st.PremiumKnown && st.Premium && !st.Expires.IsZero() && time.Until(st.Expires) <= warn {
					d.Expiring++
				}
			}
		}
	}
	if d.Total == 0 && !a.hasJobsOf(ctx, job.KindDebrid) {
		return nil
	}
	return d
}

// lastCheck is the newer of the last test of a source and the last check of its watched folder.
func (a *API) lastCheck(s remotedl.Source) (probeResult, bool) {
	r, ok := a.probes.get("remote:" + s.ID)
	if s.Watch.Enabled && !s.Watch.CheckedAt.IsZero() && (!ok || s.Watch.CheckedAt.After(r.at)) {
		return probeResult{ok: s.Watch.Error == "", at: s.Watch.CheckedAt}, true
	}
	return r, ok
}

func (a *API) remoteHealth(ctx context.Context) *remoteHealth {
	r := &remoteHealth{}
	if a.remoteSources != nil {
		list, err := a.remoteSources.List(ctx)
		if err == nil {
			for _, s := range list {
				r.Total++
				switch res, ok := a.lastCheck(s); {
				case !ok:
					r.Untested++
				case res.ok:
					r.Reachable++
				default:
					r.Unreachable++
				}
			}
		}
	}
	if r.Total == 0 && !a.hasJobsOf(ctx, job.KindRemote) {
		return nil
	}
	return r
}

func (a *API) webHealth(ctx context.Context) *webHealth {
	w := &webHealth{}
	if a.httpSites != nil {
		if list, err := a.httpSites.List(ctx); err == nil {
			w.Sites = len(list)
		}
	}
	if w.Sites == 0 && !a.hasJobsOf(ctx, job.KindHTTP) {
		return nil
	}
	return w
}

// getProtocolHealth serves GET /api/v1/protocols/health.
func (a *API) getProtocolHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, protocolHealth{
		Usenet:        a.usenetHealth(ctx),
		BitTorrent:    a.bittorrentHealth(ctx),
		Debrid:        a.debridHealth(ctx),
		RemoteSources: a.remoteHealth(ctx),
		WebSites:      a.webHealth(ctx),
	})
}

// sameRemote reports whether a source built from a test request is the stored one, so the result of
// the test says something about the stored source and not about an edit that is not saved.
func sameRemote(built, stored remotedl.Source) bool {
	return built.Kind == stored.Kind && reflect.DeepEqual(built.Config, stored.Config) && reflect.DeepEqual(built.Secrets, stored.Secrets)
}
