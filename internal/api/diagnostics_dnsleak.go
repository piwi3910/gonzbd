package api

import (
	"context"
	"net/http"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// The DNS leak check of the torrent path (GONZBD-348): which resolvers the name lookups of the torrent
// client ask and whether the packets to each leave by the torrent interface or proxy. It is local only:
// no outside service is contacted, so there is no button to confirm and nothing to rate-limit. Every
// state, reason, use and parameter is a code; the web app words them.

func (a *API) dnsLeakRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/diagnostics/dns-leak", a.getDNSLeak)
}

// DNSLeakChecker is what the API needs of the torrent downloader to run the check.
type DNSLeakChecker interface {
	DNSLeakCheck(ctx context.Context) torrentnet.DNSLeakResult
}

type dnsResolverDTO struct {
	// Address is the resolver's IP address; left out where the proxy resolves.
	Address string `json:"address,omitempty"`
	// Use is "bound", "system", "proxy" or "proxy_name".
	Use string `json:"use"`
	// State is "ok", "leak" or "unknown".
	State string `json:"state"`
	// Reason is "on_interface", "other_interface", "loopback_stub", "no_route", "family_mismatch",
	// "lookup_failed", "unsupported", "proxy_resolves" or "system_resolver"; Params "via" names the
	// interface the packets leave by.
	Reason string            `json:"reason"`
	Params map[string]string `json:"params,omitempty"`
}

type dnsLeakDTO struct {
	// State is "ok", "leak", "unknown" or "not_applicable" (direct mode).
	State string `json:"state"`
	// Reason is "path_down" while the kill switch holds; Params holds the mode of the path then.
	Reason string            `json:"reason,omitempty"`
	Params map[string]string `json:"params,omitempty"`
	// Mode is "direct", "interface" or "socks5"; Interface the interface of the interface mode.
	Mode      string           `json:"mode,omitempty"`
	Interface string           `json:"interface,omitempty"`
	Resolvers []dnsResolverDTO `json:"resolvers"`
}

func dnsLeakBody(r torrentnet.DNSLeakResult) dnsLeakDTO {
	out := dnsLeakDTO{State: r.State, Reason: r.Reason, Params: r.Params, Mode: string(r.Mode), Interface: r.Interface, Resolvers: []dnsResolverDTO{}}
	for _, e := range r.Resolvers {
		out.Resolvers = append(out.Resolvers, dnsResolverDTO{Address: e.Address, Use: e.Use, State: e.State, Reason: e.Reason, Params: e.Params})
	}
	return out
}

func (a *API) getDNSLeak(w http.ResponseWriter, r *http.Request) {
	c, _ := a.torrent.(DNSLeakChecker)
	if c == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, dnsLeakBody(c.DNSLeakCheck(r.Context())))
}
