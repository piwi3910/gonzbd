package diagnose

import (
	"net/http"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/metrics"
)

// Service serves the live verdict and the support bundle.
type Service struct {
	Series  *metrics.Series
	Summary func() metrics.Summary
	// Engine reads the engine's buffer counters; nil leaves them to the digest.
	Engine func() engine.Stats
	Bundle BundleSources
	Now    func() time.Time
}

// DefaultVerdictWindow is the window of the verdict when none is asked for.
const DefaultVerdictWindow = 5 * time.Minute

// Routes registers GET /api/v1/diagnostics/verdict and /bundle.
func (s *Service) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/diagnostics/verdict", http.HandlerFunc(s.handleVerdict))
	mux.Handle("GET /api/v1/diagnostics/bundle", http.HandlerFunc(s.handleBundle))
}

// Verdict computes the verdict over the window.
func (s *Service) Verdict(window time.Duration) (Bottleneck, error) {
	window = ClampWindow(window)
	var ser metrics.SeriesResult
	if s.Series != nil {
		var err error
		if ser, err = s.Series.Query(window, metrics.SeriesInterval, ""); err != nil {
			return Bottleneck{}, err
		}
	}
	var sum metrics.Summary
	if s.Summary != nil {
		sum = s.Summary()
	}
	var eng *engine.Stats
	if s.Engine != nil {
		st := s.Engine()
		eng = &st
	}
	return VerdictFromEvidence(SignalsFrom(ser, sum, eng)), nil
}

func (s *Service) handleVerdict(w http.ResponseWriter, r *http.Request) {
	window := DefaultVerdictWindow
	if v := r.URL.Query().Get("window"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "window is not a duration like 5m or 1h"})
			return
		}
		window = d
	}
	b, err := s.Verdict(window)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, b)
}

func (s *Service) handleBundle(w http.ResponseWriter, r *http.Request) {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	src := s.Bundle
	src.Series, src.Summary = s.Series, s.Summary
	src.Verdict = func() (Bottleneck, bool) {
		b, err := s.Verdict(DefaultVerdictWindow)
		return b, err == nil
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="gonzbd-support-`+now().UTC().Format("20060102-150405")+`.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	// The response is streamed; a failure after the first byte can only cut it short.
	_ = WriteBundle(r.Context(), w, src)
}
