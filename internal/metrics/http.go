package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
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
	mux.Handle("GET /api/v1/metrics/series", http.HandlerFunc(s.serveSeries))
	mux.Handle("GET /api/v1/metrics/series/servers", http.HandlerFunc(s.serveSeriesServers))
	mux.Handle("GET /api/v1/metrics/series/protocols", http.HandlerFunc(s.serveSeriesProtocols))
}

// serveSeries answers GET /api/v1/metrics/series?window=1h&step=60s&server=.
func (s *Sampler) serveSeries(w http.ResponseWriter, r *http.Request) { s.series(w, r, viewSeries) }

// serveSeriesServers answers GET /api/v1/metrics/series/servers?window=&step=:
// the bytes of every server per bucket.
func (s *Sampler) serveSeriesServers(w http.ResponseWriter, r *http.Request) {
	s.series(w, r, viewServers)
}

// serveSeriesProtocols answers GET /api/v1/metrics/series/protocols?window=&step=: the speed and volume of
// every protocol per bucket (GONZBD-223).
func (s *Sampler) serveSeriesProtocols(w http.ResponseWriter, r *http.Request) {
	s.series(w, r, viewProtocols)
}

// The views of the series routes.
const (
	viewSeries = iota
	viewServers
	viewProtocols
)

func (s *Sampler) series(w http.ResponseWriter, r *http.Request, view int) {
	if s.Series == nil {
		seriesError(w, http.StatusServiceUnavailable, "the metrics series is not enabled")
		return
	}
	q := r.URL.Query()
	window, step := time.Hour, time.Duration(0)
	var err error
	if v := q.Get("window"); v != "" {
		if window, err = time.ParseDuration(v); err != nil {
			seriesError(w, http.StatusBadRequest, "window is not a duration like 1h or 30m")
			return
		}
	}
	if v := q.Get("step"); v != "" {
		if step, err = time.ParseDuration(v); err != nil {
			seriesError(w, http.StatusBadRequest, "step is not a duration like 60s")
			return
		}
	} else {
		step = max(SeriesInterval, window/120) // about 120 points
	}
	var res any
	switch view {
	case viewProtocols:
		res, err = s.Series.QueryProtocols(window, step)
	case viewServers:
		res, err = s.Series.QueryServers(window, step)
	default:
		res, err = s.Series.Query(window, step, q.Get("server"))
	}
	switch {
	case errors.Is(err, ErrUnknownServer):
		seriesError(w, http.StatusNotFound, err.Error())
		return
	case err != nil:
		seriesError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(res)
}

func seriesError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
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
