package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// BenchmarkRequestLogging is the per-request cost of the access log for a
// SABnzbd poll, with the production handler (redacting, text format) writing
// to a discarded stream, against the same request with INFO disabled. The
// difference is what logging adds to every API call.
func BenchmarkRequestLogging(b *testing.B) {
	const target = "/api?mode=queue&apikey=0123456789abcdef&output=json"
	body := []byte(`{"queue":{}}`)
	for _, c := range []struct {
		name   string
		format string
		level  slog.Level
	}{
		{"text-info", "text", slog.LevelInfo},
		{"json-info", "json", slog.LevelInfo},
		{"disabled", "text", slog.LevelWarn},
	} {
		b.Run(c.name, func(b *testing.B) {
			log := slog.New(redact.NewHandler(io.Discard, c.format, c.level))
			s := New(Options{Logger: log})
			s.mux.HandleFunc("GET /api", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) })
			h := s.Handler()
			req := httptest.NewRequest(http.MethodGet, target, http.NoBody)
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(httptest.NewRecorder(), req)
			}
		})
	}
}
