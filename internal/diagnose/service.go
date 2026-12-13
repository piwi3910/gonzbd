package diagnose

import (
	"context"
	"net/http"
	"strconv"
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
	// Stages returns the post-processing stage counts of the last days days
	// (GONZBD-159); nil answers with no stages.
	Stages func(ctx context.Context, days int) (any, error)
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
	mux.Handle("GET /api/v1/diagnostics/stages", http.HandlerFunc(s.handleStages))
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

// maxStageDays bounds the window of GET /api/v1/diagnostics/stages.
const maxStageDays = 30

func (s *Service) handleStages(w http.ResponseWriter, r *http.Request) {
	days := maxStageDays
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxStageDays {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "days is a whole number from 1 to 30"})
			return
		}
		days = n
	}
	var stages any = []struct{}{}
	var err error
	if s.Stages != nil {
		stages, err = s.Stages(r.Context(), days)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"days": days, "stages": stages})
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
