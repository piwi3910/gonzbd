package acmetls

import (
	"context"
	"net/http"
	"strings"
	"sync"
)

// Challenge types a Solver answers.
const (
	ChallengeHTTP01 = "http-01"
	ChallengeDNS01  = "dns-01"
)

// ChallengePath is where the authority fetches an HTTP-01 answer.
const ChallengePath = "/.well-known/acme-challenge/"

// Challenge is one thing a Solver has to publish for the authority to find.
type Challenge struct {
	// Type is ChallengeHTTP01 or ChallengeDNS01.
	Type string
	// Domain is the name being proved (without a wildcard prefix).
	Domain string
	// Token is the challenge token from the authority.
	Token string
	// Value is what to publish: for HTTP-01 the body served at ChallengePath+Token, for DNS-01 the
	// text of the TXT record at _acme-challenge.<Domain>.
	Value string
}

// Solver proves control of a name for one challenge type. It is the seam between the manager and the
// way a challenge is answered: HTTP01 here, a DNS provider for DNS-01 later.
type Solver interface {
	// Type is the challenge type this solver answers.
	Type() string
	// Present publishes the answer. It returns once the answer can be fetched.
	Present(ctx context.Context, c Challenge) error
	// CleanUp removes the answer again; it is called after the authority answered, also on failure.
	CleanUp(ctx context.Context, c Challenge) error
}

// HTTP01 answers HTTP-01 challenges from memory. Mount it where the authority's request lands: the
// main listener of the web server, or the listener of its own (see Config.ChallengeListen).
type HTTP01 struct {
	mu     sync.RWMutex
	tokens map[string]string
}

// NewHTTP01 returns a solver with nothing to answer.
func NewHTTP01() *HTTP01 { return &HTTP01{tokens: map[string]string{}} }

// Type implements Solver.
func (*HTTP01) Type() string { return ChallengeHTTP01 }

// Present implements Solver.
func (h *HTTP01) Present(_ context.Context, c Challenge) error {
	h.mu.Lock()
	h.tokens[c.Token] = c.Value
	h.mu.Unlock()
	return nil
}

// CleanUp implements Solver.
func (h *HTTP01) CleanUp(_ context.Context, c Challenge) error {
	h.mu.Lock()
	delete(h.tokens, c.Token)
	h.mu.Unlock()
	return nil
}

// ServeHTTP answers GET ChallengePath+token with the key authorization, and 404 for any other token.
func (h *HTTP01) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tok, ok := strings.CutPrefix(r.URL.Path, ChallengePath)
	if !ok {
		http.NotFound(w, r)
		return
	}
	h.mu.RLock()
	v, found := h.tokens[tok]
	h.mu.RUnlock()
	if !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(v))
}
