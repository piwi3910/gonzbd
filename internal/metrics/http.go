package metrics

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// Snapshot is the body of GET /api/v1/metrics: the digest the Diagnostics
// view draws and every family /metrics would expose.
type Snapshot struct {
	Summary  Summary  `json:"summary"`
	Families []Family `json:"families"`
}

// Snapshot returns the latest sample (sampling now when the sampler has not
// ticked yet).
func (s *Sampler) Snapshot() Snapshot {
	s.Latest()
	s.mu.Lock()
	defer s.mu.Unlock()
	return Snapshot{Summary: s.last, Families: s.prev}
}

// Routes registers GET /api/v1/metrics, the JSON snapshot. The caller's
// middleware authenticates it like the rest of the native API.
func (s *Sampler) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	mux.Handle("GET /api/v1/metrics", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(s.Snapshot())
	}))
}

// PromHandler serves the registry in the Prometheus text format. authorize
// decides whether the request may read it; nil allows everyone.
func PromHandler(reg *Registry, authorize func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if authorize != nil && !authorize(r) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="gonzbd metrics"`)
			http.Error(w, "an API key is required", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", ContentType)
		w.Header().Set("Cache-Control", "no-store")
		_ = WriteText(w, reg.Gather())
	})
}

// DisabledHandler answers /metrics with 404 when the endpoint is switched
// off, so the UI's catch-all route does not answer it with the app shell.
func DisabledHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "metrics are disabled (set metrics_enabled or GONZBD_METRICS)", http.StatusNotFound)
	})
}

// APIKeyAuth returns an authorize function for PromHandler: the request must
// present a key for which valid returns true, as "Authorization: Bearer
// <key>", "X-Api-Key: <key>" or the "apikey" query parameter (the one the
// SABnzbd API uses, handy for scrapers that cannot set headers; the request
// log masks it).
func APIKeyAuth(valid func(ctx context.Context, key string) bool) func(*http.Request) bool {
	return func(r *http.Request) bool {
		key := r.URL.Query().Get("apikey")
		if h := r.Header.Get("Authorization"); h != "" {
			if t, ok := strings.CutPrefix(h, "Bearer "); ok {
				key = strings.TrimSpace(t)
			}
		}
		if k := r.Header.Get("X-Api-Key"); k != "" {
			key = k
		}
		return key != "" && valid(r.Context(), key)
	}
}
