package httpserver

import (
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRoutinePollsLogAtDebug: successful read-only polls go to debug, so a
// busy arr does not write a log line per poll; changes, failures and slow
// requests stay at info. Breaks if a mutating SABnzbd call (name=delete,
// addurl) or an error is hidden at debug.
func TestRoutinePollsLogAtDebug(t *testing.T) {
	cases := []struct {
		method, url string
		status      int
		took        time.Duration
		want        slog.Level
	}{
		{"GET", "/healthz/ready", 200, 0, slog.LevelDebug},
		{"GET", "/sabnzbd/api?mode=queue&output=json&apikey=x", 200, 0, slog.LevelDebug},
		{"GET", "/api?mode=history&limit=100", 200, 0, slog.LevelDebug},
		{"GET", "/api?mode=version", 200, 0, slog.LevelDebug},
		{"GET", "/api/v1/jobs", 200, 0, slog.LevelDebug},
		{"GET", "/api?mode=queue&name=delete&value=x", 200, 0, slog.LevelInfo},
		{"GET", "/api?mode=history&name=delete&value=x", 200, 0, slog.LevelInfo},
		{"GET", "/api?mode=addurl&name=http://x", 200, 0, slog.LevelInfo},
		{"POST", "/api?mode=addfile", 200, 0, slog.LevelInfo},
		{"GET", "/api?mode=queue", 401, 0, slog.LevelInfo},
		{"GET", "/api?mode=queue", 200, 2 * time.Second, slog.LevelInfo},
		{"GET", "/api/v1/events", 200, 0, slog.LevelInfo},
		{"GET", "/", 200, 0, slog.LevelInfo},
		{"POST", "/api/v1/jobs", 201, 0, slog.LevelInfo},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.url, nil)
		if got := requestLevel(r, c.status, c.took); got != c.want {
			t.Errorf("%s %s %d %v: level %v, want %v", c.method, c.url, c.status, c.took, got, c.want)
		}
	}
}
