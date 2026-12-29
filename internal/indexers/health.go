package indexers

import (
	"strconv"
	"sync"
	"time"
)

// ResultHealth is what a health check found about a release (POST /indexers/results/{id}/health). Searches
// show it for a release that was checked in the last 45 minutes.
type ResultHealth struct {
	// Verdict is healthy, repairable or likely_to_fail (never unknown: an unknown check is not kept).
	Verdict string `json:"verdict"`
	// Percent is the predicted share of the articles the servers have; absent when none could be predicted.
	Percent   *float64  `json:"percent,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
}

const healthMax = 2000

// healthStore remembers health checks by release, not by result id: a new search gives every result a new id,
// and the same release must still show what was found. A search only reads it, so a search never waits for a check.
type healthStore struct {
	mu sync.Mutex
	m  map[string]ResultHealth
	q  []string
}

func newHealthStore() *healthStore { return &healthStore{m: map[string]ResultHealth{}} }

func healthKey(title string, size int64, infoHash string) string {
	if infoHash != "" {
		return "h:" + infoHash
	}
	return "t:" + NormalizeTitle(title) + "|" + strconv.FormatInt(size, 10)
}

func (h *healthStore) put(title string, size int64, infoHash string, v ResultHealth) {
	k := healthKey(title, size, infoHash)
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.m[k]; !ok {
		for len(h.q) >= healthMax {
			delete(h.m, h.q[0])
			h.q = h.q[1:]
		}
		h.q = append(h.q, k)
	}
	h.m[k] = v
}

func (h *healthStore) get(title string, size int64, infoHash string, now time.Time) *ResultHealth {
	h.mu.Lock()
	defer h.mu.Unlock()
	v, ok := h.m[healthKey(title, size, infoHash)]
	if !ok || now.Sub(v.CheckedAt) > refTTL {
		return nil
	}
	return &v
}

// NoteHealth keeps the outcome of a health check of the release a result stands for, so the next searches show
// it. An unknown verdict says nothing and is not kept.
func (s *Service) NoteHealth(ref Ref, verdict string, percent *float64) {
	if verdict == "" || verdict == "unknown" {
		return
	}
	s.health.put(ref.Title, ref.Size, ref.InfoHash, ResultHealth{Verdict: verdict, Percent: percent, CheckedAt: s.o.Now().UTC()})
}
