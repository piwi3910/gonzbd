package intake

import (
	"context"
	"net/url"
	"strings"
	"sync/atomic"
)

// Trusted hosts (GONZBD-201): an admin who saves an indexer or a Prowlarr
// trusts its host:port, so a request to exactly that host:port may reach a
// private address without the global url_fetch_allow_private switch. The trust
// is carried by the request's context, covers only the hosts named and is
// re-evaluated on every redirect: a redirect to any other host loses it, so
// the address policy refuses a private target there.
type trust struct {
	hosts  map[string]bool
	active atomic.Bool // whether the request being dialled is to a trusted host:port
}

type trustKey struct{}

// HostPort returns "host:port" of u in lower case, with the default port of
// the scheme when the address names none.
func HostPort(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if strings.EqualFold(u.Scheme, "https") {
			port = "443"
		}
	}
	return strings.ToLower(u.Hostname()) + ":" + port
}

// WithTrustedHosts returns ctx that lets fetches on it reach the private
// addresses of the given host:port values (see HostPort) and nothing else.
func WithTrustedHosts(ctx context.Context, hostPorts ...string) context.Context {
	if len(hostPorts) == 0 {
		return ctx
	}
	t := &trust{hosts: map[string]bool{}}
	for _, h := range hostPorts {
		t.hosts[strings.ToLower(h)] = true
	}
	return context.WithValue(ctx, trustKey{}, t)
}

func trustFrom(ctx context.Context) *trust {
	t, _ := ctx.Value(trustKey{}).(*trust)
	return t
}

// enter records whether u, the next address to be dialled on ctx, is trusted.
func (t *trust) enter(u *url.URL) {
	if t == nil {
		return
	}
	t.active.Store(t.hosts[HostPort(u)])
}

// trustedDial reports whether the connection being made on ctx is to a trusted host:port.
func trustedDial(ctx context.Context) bool {
	t := trustFrom(ctx)
	return t != nil && t.active.Load()
}
