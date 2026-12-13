package metrics

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Access is the runtime switch of the Prometheus endpoint (GONZBD-150): whether
// /metrics answers, whether the trusted network may read it without a key and
// the Grafana address Diagnostics links to. The values are stored settings,
// read once at start and changed from Settings without a restart. The default
// is off; GONZBD_METRICS only supplies the starting value until a setting is
// stored.
type Access struct {
	kv KV

	mu      sync.RWMutex
	enabled bool
	network bool
	grafana string
}

// KV is the part of the settings store Access needs.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// Setting keys.
const (
	KeyEnabled = "metrics.enabled"
	KeyNetwork = "metrics.trusted_network"
	KeyGrafana = "metrics.grafana_url"
)

// AccessSettings is the stored state, as the API shows it.
type AccessSettings struct {
	Enabled bool `json:"enabled"`
	// TrustedNetwork lets requests from the local network read /metrics
	// without a key.
	TrustedNetwork bool   `json:"trusted_network"`
	GrafanaURL     string `json:"grafana_url"`
}

// ErrGrafanaURL is returned for an address that is not an http(s) URL.
var ErrGrafanaURL = errors.New("the Grafana address must be an http or https URL such as https://grafana.lan/d/gonzbd")

// NewAccess loads the stored settings; fallbackEnabled (the GONZBD_METRICS
// value) applies while no setting is stored.
func NewAccess(ctx context.Context, kv KV, fallbackEnabled bool) (*Access, error) {
	a := &Access{kv: kv, enabled: fallbackEnabled}
	if v, ok, err := kv.Get(ctx, KeyEnabled); err != nil {
		return nil, err
	} else if ok {
		a.enabled = v == "true"
	}
	if v, _, err := kv.Get(ctx, KeyNetwork); err != nil {
		return nil, err
	} else {
		a.network = v == "true"
	}
	if v, _, err := kv.Get(ctx, KeyGrafana); err != nil {
		return nil, err
	} else {
		a.grafana = v
	}
	return a, nil
}

// Settings returns the current state.
func (a *Access) Settings() AccessSettings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return AccessSettings{Enabled: a.enabled, TrustedNetwork: a.network, GrafanaURL: a.grafana}
}

// Update stores s and applies it at once. The Grafana address is normalised:
// trimmed, and refused unless it is an http(s) URL with a host and no
// credentials in it (they would be shown to every user).
func (a *Access) Update(ctx context.Context, s AccessSettings) (AccessSettings, error) {
	s.GrafanaURL = strings.TrimSpace(s.GrafanaURL)
	if s.GrafanaURL != "" {
		u, err := url.Parse(s.GrafanaURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || len(s.GrafanaURL) > 2048 {
			return AccessSettings{}, ErrGrafanaURL
		}
	}
	for k, v := range map[string]string{KeyEnabled: strconv.FormatBool(s.Enabled), KeyNetwork: strconv.FormatBool(s.TrustedNetwork), KeyGrafana: s.GrafanaURL} {
		if err := a.kv.Set(ctx, k, v); err != nil {
			return AccessSettings{}, err
		}
	}
	a.mu.Lock()
	a.enabled, a.network, a.grafana = s.Enabled, s.TrustedNetwork, s.GrafanaURL
	a.mu.Unlock()
	return s, nil
}

// Handler serves reg at /metrics under the current settings: 404 while it is
// off (so the UI's catch-all route does not answer with the app shell), a
// request from the trusted network when that is allowed, otherwise a key that
// valid accepts. clientIP resolves the request's client address (the
// server's proxy rule); see TrustedClient for what the trusted network is.
func (a *Access) Handler(reg *Registry, clientIP func(*http.Request) string, valid func(*http.Request) bool) http.Handler {
	prom := PromHandler(reg, nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.RLock()
		enabled, network := a.enabled, a.network
		a.mu.RUnlock()
		if !enabled {
			DisabledHandler().ServeHTTP(w, r)
			return
		}
		if (network && TrustedClient(r, clientIP(r))) || valid(r) {
			prom.ServeHTTP(w, r)
			return
		}
		w.Header().Set("WWW-Authenticate", `Bearer realm="gonzbd metrics"`)
		http.Error(w, "a metrics key is required", http.StatusUnauthorized)
	})
}

// TrustedClient reports whether a request comes from the trusted network: a
// loopback, private (RFC 1918, unique local) or link-local address, as
// resolved by the server's proxy rule (X-Forwarded-For is believed only from a
// configured trusted proxy). A request that carries forwarding headers while
// its address is still the peer's means a proxy that is not configured as
// trusted stands in front of gonzbd: every client would look local, so it is
// not trusted.
func TrustedClient(r *http.Request, ip string) bool {
	if r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != "" || r.Header.Get("X-Real-Ip") != "" {
		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		// Only an address taken from the header, which a trusted proxy vouched for, counts.
		return peer != ip && isLocal(ip)
	}
	return isLocal(ip)
}

func isLocal(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast()
}
