package httpserver

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type clientKey struct{}

// clientInfo is what the proxy resolution decided about a request.
type clientInfo struct {
	ip     string
	secure bool
}

// ClientIP returns the address of the client behind r: the TCP peer, or,
// when the peer is a trusted proxy, the address X-Forwarded-For names. It
// is what logs and the login rate limit use. Without the server's
// middleware it falls back to the TCP peer.
func ClientIP(r *http.Request) string {
	if ci, ok := r.Context().Value(clientKey{}).(clientInfo); ok {
		return ci.ip
	}
	return peerIP(r)
}

// Secure reports whether the client's connection was HTTPS: TLS to this
// server, or X-Forwarded-Proto: https from a trusted proxy. It decides
// whether cookies get the Secure attribute.
func Secure(r *http.Request) bool {
	if ci, ok := r.Context().Value(clientKey{}).(clientInfo); ok {
		return ci.secure
	}
	return r.TLS != nil
}

func peerIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func inPrefixes(ps []netip.Prefix, a netip.Addr) bool {
	a = a.Unmap()
	for _, p := range ps {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// resolveClient applies the trust rule. Forwarded headers are believed only
// when the TCP peer is in trusted. X-Forwarded-For is read from the right:
// the first address that is not itself a trusted proxy is the client, so a
// client cannot forge an address by prepending entries.
func resolveClient(r *http.Request, trusted []netip.Prefix) clientInfo {
	ci := clientInfo{ip: peerIP(r), secure: r.TLS != nil}
	peer, err := netip.ParseAddr(ci.ip)
	if err != nil || !inPrefixes(trusted, peer) {
		return ci
	}
	var hops []string
	for _, v := range r.Header.Values("X-Forwarded-For") {
		for _, h := range strings.Split(v, ",") {
			if h = strings.TrimSpace(h); h != "" {
				hops = append(hops, h)
			}
		}
	}
	for i := len(hops) - 1; i >= 0; i-- {
		a, err := netip.ParseAddr(hops[i])
		if err != nil {
			break // garbage from the proxy: keep what was resolved so far
		}
		ci.ip = a.Unmap().String()
		if !inPrefixes(trusted, a) {
			break
		}
	}
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))) {
	case "https":
		ci.secure = true
	case "http":
		ci.secure = false
	}
	return ci
}

func (s *Server) resolveClients(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ci := resolveClient(r, s.trusted)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, ci)))
	})
}
