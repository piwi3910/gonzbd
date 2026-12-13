package diagnose

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// maxNZBUpload bounds an NZB sent with the start request.
const maxNZBUpload = 32 << 20

// maxSampleIDs bounds the message-ids a run draws from an NZB.
const maxSampleIDs = 2000

// SegmentIDs picks up to limit message-ids from the NZBs, spread evenly over
// all their segments so every file contributes.
func SegmentIDs(nzbs []*nzb.NZB, limit int) []string {
	var all []string
	for _, n := range nzbs {
		for _, f := range n.Files {
			for _, s := range f.Segments {
				all = append(all, s.MessageID)
			}
		}
	}
	if limit <= 0 || len(all) <= limit {
		return all
	}
	out := make([]string, 0, limit)
	for i := range limit {
		out = append(out, all[i*len(all)/limit])
	}
	return out
}

// Routes registers the diagnostics endpoints.
func (r *Runner) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("POST /api/v1/diagnostics/benchmark", http.HandlerFunc(r.handleStart))
	mux.Handle("GET /api/v1/diagnostics/benchmark", http.HandlerFunc(r.handleGet))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (r *Runner) handleGet(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, r.Snapshot())
}

// handleStart starts a run. An optional request body is an NZB (plain, gzip
// or zip) whose articles are fetched instead of those of a recent job.
func (r *Runner) handleStart(w http.ResponseWriter, req *http.Request) {
	mode := req.URL.Query().Get("mode")
	if mode == "" {
		mode = ModeFull
	}
	if !ValidMode(mode) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "mode is one of full, provider, disk, repair"})
		return
	}
	var ids []string
	from := ""
	body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, maxNZBUpload))
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "the NZB is too large"})
		return
	}
	if len(bytes.TrimSpace(body)) > 0 {
		nzbs, err := nzb.Open("upload.nzb", bytes.NewReader(body))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid NZB: " + err.Error()})
			return
		}
		if ids = SegmentIDs(nzbs, maxSampleIDs); len(ids) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the NZB has no articles"})
			return
		}
		from = "uploaded NZB"
	}
	if err := r.StartMode(mode, ids, from); err != nil {
		if errors.Is(err, ErrRunning) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, r.Snapshot())
}

// Observer turns the engine's per-job progress events into the combined
// end-to-end rate of all active downloads. Install it with Tee.
type Observer struct {
	mu  sync.Mutex
	m   map[string]seen
	now func() time.Time
}

type seen struct {
	speed  float64
	paused bool
	at     time.Time
}

// observerStale is how long a job's last progress stays valid.
const observerStale = 5 * time.Second

// NewObserver returns an empty Observer.
func NewObserver() *Observer { return &Observer{m: map[string]seen{}, now: time.Now} }

// Publisher is the engine's event sink.
type Publisher interface {
	Publish(topic, key string, data any)
}

// Tee returns a publisher that records job progress and forwards everything
// to next.
func (o *Observer) Tee(next Publisher) Publisher { return tee{o, next} }

type tee struct {
	o    *Observer
	next Publisher
}

func (t tee) Publish(topic, key string, data any) {
	if p, ok := data.(engine.Progress); ok && topic == "job" {
		t.o.mu.Lock()
		t.o.m[p.JobID] = seen{speed: float64(p.Speed), paused: p.Paused || p.Waiting, at: t.o.now()}
		t.o.mu.Unlock()
	}
	if t.next != nil {
		t.next.Publish(topic, key, data)
	}
}

// Rate returns the summed decoded bytes per second of the downloads that
// reported recently and are neither paused nor waiting.
func (o *Observer) Rate() (float64, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var sum float64
	active := false
	now := o.now()
	for id, s := range o.m {
		if now.Sub(s.at) > observerStale {
			delete(o.m, id)
			continue
		}
		if !s.paused {
			sum += s.speed
			active = true
		}
	}
	return sum, active
}
