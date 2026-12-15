package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// The MCP endpoint (GONZBD-209) lives outside /api/v1, so the middleware does not see it: it
// asks the service to authorize each request itself. It takes a Bearer credential only, from
// the Authorization header: never a cookie, never the query string, never X-Api-Key.

// mcpScopes are the per-app key scopes that may read through MCP. Every tool is read-only, so
// the scopes that read are enough; add_only, nzb, own_jobs_only and metrics are not.
var mcpScopes = map[apikeys.Scope]bool{
	apikeys.ScopeMCP: true, apikeys.ScopeReadOnly: true, apikeys.ScopeFull: true, apikeys.ScopeMain: true,
}

// AuthorizeMCP checks the Bearer credential of an MCP request and rate limits it. It writes the
// refusal (401, 403 or 429) and returns false when the request may not go on. A personal token
// of any scope passes (the tools only read); a per-app key passes with the mcp, read_only, full
// or main scope. A plugin's key never does.
func (s *Service) AuthorizeMCP(w http.ResponseWriter, r *http.Request) (Credential, bool) {
	p, ok := s.authorizeMCP(w, r)
	return p.cred, ok
}

// AuthorizeMCPContext is AuthorizeMCP for the endpoint that must know who the caller acts for: it
// returns the request's context with the actor in it (GONZBD-241), so that what the tools read is
// limited to the jobs a user owns.
func (s *Service) AuthorizeMCPContext(w http.ResponseWriter, r *http.Request) (context.Context, bool) {
	p, ok := s.authorizeMCP(w, r)
	if !ok {
		return nil, false
	}
	return owner.With(r.Context(), p.actor()), true
}

func (s *Service) authorizeMCP(w http.ResponseWriter, r *http.Request) (principal, bool) {
	ip := clientIP(r)
	secret := ""
	if h := r.Header.Get("Authorization"); len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		secret = strings.TrimSpace(h[7:])
	}
	deny := func(code int, msg string) (principal, bool) {
		if code == http.StatusUnauthorized {
			w.Header().Set("WWW-Authenticate", `Bearer realm="gonzbd"`)
		}
		writeError(w, code, msg)
		return principal{}, false
	}
	if secret == "" {
		return deny(http.StatusUnauthorized, "send the token or key as Authorization: Bearer")
	}
	p, err := s.identify(r, secret, true)
	if err == nil && p.byPlugin {
		err = errUnknownCredential
	}
	if err != nil {
		if !errors.Is(err, errUnknownCredential) && !errors.Is(err, errTokenExpired) {
			s.log.Error("auth: credential lookup", "err", err)
			return deny(http.StatusInternalServerError, "internal error")
		}
		if ok, wait := s.failures.take(ip); !ok {
			w.Header().Set("Retry-After", retryAfter(wait))
			return deny(http.StatusTooManyRequests, "too many requests with an invalid credential")
		}
		if errors.Is(err, errTokenExpired) {
			return deny(http.StatusUnauthorized, "the API token has expired")
		}
		return deny(http.StatusUnauthorized, "invalid API token or key")
	}
	limitKey := p.cred.Kind + ":" + p.cred.ID
	if p.cred.ID == "" {
		limitKey += p.cred.Scope
	}
	if ok, wait := s.limits.take(limitKey); !ok {
		w.Header().Set("Retry-After", retryAfter(wait))
		return deny(http.StatusTooManyRequests, "rate limit exceeded for this credential")
	}
	if !p.hasUser && !mcpScopes[apikeys.Scope(p.cred.Scope)] {
		return deny(http.StatusForbidden, "this API key may not use MCP: give it the mcp scope")
	}
	if p.hasUser && p.level < LevelRead {
		return deny(http.StatusForbidden, "this token may not read")
	}
	s.touchCredential(r, p, ip)
	return p, true
}

// OriginAllowed is the Origin check the MCP transport requires (DNS rebinding): a request
// without an Origin header (a script or an MCP client, not a page in a browser) passes, one
// with an Origin passes when it names this host or a trusted origin, and anything else,
// including "null", fails.
func (s *Service) OriginAllowed(r *http.Request) bool {
	raw := r.Header.Get("Origin")
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	return s.trusted[strings.ToLower(u.Scheme+"://"+u.Host)]
}
