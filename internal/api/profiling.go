package api

import (
	"net/http"
	"net/http/pprof"
	"runtime"
	"strconv"
)

// Profiling endpoint: GET /api/v1/debug/pprof/{name}. It is for the benchmark harness and for
// finding a cost in a running instance, so it is off unless GONZBD_PROFILING (profiling_enabled)
// is set. The route is always registered and answers 404 while profiling is off. It sits under
// /api/v1, so the auth layer decides who may call it: the user role and viewers are refused
// there (it is on no user list), the NZB-only key never reaches it, and it is never mounted on
// the SABnzbd API path. The profiles carry stack frames and counters, no request data, headers
// or settings, so the redaction of logs and diagnostics is not involved; the command line and
// symbol endpoints of net/http/pprof are left out on purpose.

// profileNames are the profiles the endpoint serves besides "profile" (CPU) and "trace".
var profileNames = map[string]bool{
	"heap": true, "allocs": true, "goroutine": true, "mutex": true, "block": true, "threadcreate": true,
}

// mutexFraction and blockRate sample the contention profiles; they are set only when profiling is
// on, so an instance without it pays nothing.
const (
	mutexFraction     = 100
	blockRate         = 10_000 // nanoseconds of blocking per sample
	maxProfileSeconds = 120
)

func (a *API) profilingRoutes(h func(string, http.HandlerFunc)) {
	if a.profiling {
		runtime.SetMutexProfileFraction(mutexFraction)
		runtime.SetBlockProfileRate(blockRate)
	}
	h("GET /api/v1/debug/pprof/{name}", a.pprof)
}

func (a *API) pprof(w http.ResponseWriter, r *http.Request) {
	if !a.profiling {
		writeErr(w, http.StatusNotFound, "profiling is off", "start gonzbd with GONZBD_PROFILING=true")
		return
	}
	if v := r.URL.Query().Get("seconds"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > maxProfileSeconds {
			writeErr(w, http.StatusBadRequest, "invalid seconds", "seconds must be 1 to 120")
			return
		}
	}
	switch name := r.PathValue("name"); {
	case name == "profile":
		pprof.Profile(w, r)
	case name == "trace":
		pprof.Trace(w, r)
	case profileNames[name]:
		pprof.Handler(name).ServeHTTP(w, r)
	default:
		writeErr(w, http.StatusNotFound, "no such profile", "profile, trace, heap, allocs, goroutine, mutex, block or threadcreate")
	}
}
