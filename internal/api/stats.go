package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/piwi3910/gonzbd/internal/stats"
)

type statsFunc func(a *API, r *http.Request, rg stats.Range) (any, error)

func (a *API) statsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/stats/summary", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Summary(r.Context(), rg)
	}))
	h("GET /api/v1/stats/volume", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		q := r.URL.Query()
		bucket, by := q.Get("bucket"), q.Get("by")
		if bucket == "" {
			bucket = stats.BucketDay
		}
		if by == "" {
			by = stats.ByServer
		}
		return a.stats.Volume(r.Context(), rg, bucket, by)
	}))
	h("GET /api/v1/stats/heatmap", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Heatmap(r.Context(), rg)
	}))
	h("GET /api/v1/stats/durations", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Durations(r.Context(), rg)
	}))
	h("GET /api/v1/stats/failures", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Failures(r.Context(), rg)
	}))
	h("GET /api/v1/stats/categories", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Categories(r.Context(), rg)
	}))
	h("GET /api/v1/stats/protocols", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Protocols(r.Context(), rg)
	}))
	h("GET /api/v1/stats/cost", a.statsHandler(func(a *API, r *http.Request, rg stats.Range) (any, error) {
		return a.stats.Cost(r.Context(), rg)
	}))
}

// statsDay reads a from/to query value: a YYYY-MM-DD date, or an RFC 3339
// time taken as the local date it falls on.
func statsDay(v string) (string, bool) {
	if _, err := time.Parse(time.DateOnly, v); err == nil {
		return v, true
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.In(time.Local).Format(time.DateOnly), true
	}
	return "", false
}

// statsHandler parses from and to (default: the last 30 days up to today,
// both days included) and answers with what f returns.
func (a *API) statsHandler(f statsFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.stats == nil {
			writeErr(w, http.StatusNotImplemented, "statistics are not available", "")
			return
		}
		rg := a.stats.DefaultRange(30)
		for _, p := range []struct {
			name string
			dst  *string
		}{{"from", &rg.From}, {"to", &rg.To}} {
			if v := r.URL.Query().Get(p.name); v != "" {
				d, ok := statsDay(v)
				if !ok {
					writeErr(w, http.StatusBadRequest, "invalid "+p.name, p.name+" must be a YYYY-MM-DD date or an RFC 3339 time")
					return
				}
				*p.dst = d
			}
		}
		v, err := f(a, r, rg)
		if errors.Is(err, stats.ErrBadRange) {
			writeErr(w, http.StatusBadRequest, "invalid range", err.Error())
			return
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}
