package httpserver

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// redactQuery replaces the values of sensitive keys in a raw query string,
// preserving order and every other pair.
func redactQuery(raw string) string { return redact.Query(raw) }

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

// Flush makes the wrapper an http.Flusher: handlers that stream (the SSE
// event feed) check for it on the writer they are given.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach Flush, Hijack and friends.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		if o := s.observe.Load(); o != nil {
			(*o)(r, sw.status, time.Since(start))
		}
		level := requestLevel(r, sw.status, time.Since(start))
		if !s.log.Enabled(r.Context(), level) {
			return
		}
		s.log.LogAttrs(r.Context(), level, "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", redactQuery(r.URL.RawQuery)),
			slog.String("client", ClientIP(r)),
			slog.Int("status", sw.status),
			slog.Duration("duration", time.Since(start)),
			slog.Int64("bytes", sw.bytes),
		)
	})
}

// slowRequest is the duration above which a routine poll is still logged at
// info.
const slowRequest = time.Second

// pollModes are the read-only SABnzbd API modes that Sonarr, Radarr and
// dashboards poll every few seconds.
var pollModes = map[string]bool{
	"queue": true, "history": true, "version": true, "fullstatus": true, "status": true,
	"get_config": true, "get_cats": true, "get_scripts": true, "warnings": true, "server_stats": true,
}

// requestLevel is the log level of a finished request. Successful routine
// polls (health probes, read-only SABnzbd API calls without a name action,
// GETs of the JSON API and of the qBittorrent-compatible API) go to debug: at one line per poll they would drown
// the log, and writing them costs a measurable share of a poll's time behind
// a container's log pipe (docs/spikes/api-latency.md). Changes, errors,
// slow requests and page loads stay at info.
func requestLevel(r *http.Request, status int, took time.Duration) slog.Level {
	if r.Method != http.MethodGet || status >= http.StatusBadRequest || took >= slowRequest {
		return slog.LevelInfo
	}
	p := r.URL.Path
	switch {
	case strings.Contains(p, "/healthz/"):
		return slog.LevelDebug
	case strings.HasSuffix(p, "/api") || strings.HasSuffix(p, "/api/"):
		q := r.URL.Query()
		if pollModes[q.Get("mode")] && q.Get("name") == "" {
			return slog.LevelDebug
		}
	case strings.Contains(p, "/api/v1/") && !strings.HasSuffix(p, "/events"):
		return slog.LevelDebug
	case strings.Contains(p, "/api/v2/"): // the qBittorrent-compatible API (GONZBD-231): Sonarr and Radarr poll it
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler { //nolint:errorlint // sentinel panic value, not an error chain
				panic(rec)
			}
			s.log.LogAttrs(r.Context(), slog.LevelError, "panic in handler",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Any("panic", rec),
				slog.String("stack", string(debug.Stack())),
			)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}()
		next.ServeHTTP(w, r)
	})
}
