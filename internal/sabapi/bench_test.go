package sabapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// benchSetup builds the state a lab run polls: history finished jobs, three
// downloading jobs with live progress, and a writer that commits
// checkpoint-sized transactions the way the engine does.
func benchSetup(b *testing.B, history int) *harness {
	b.Helper()
	h := newHarness(b)
	for i := range history {
		n := "done-" + strconv.Itoa(i)
		j := h.mkJob(n, "tv", job.Completed)
		h.setOutput(j.ID, "/data/complete/tv/"+n)
	}
	for i := range 3 {
		j := h.mkJob("dl-"+strconv.Itoa(i), "tv", job.Downloading)
		h.prog[j.ID] = ProgressInfo{BytesDone: 40 << 20, BytesTotal: 100 << 20, Speed: 30 << 20, ETA: 2 * time.Second}
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		bitmap := make([]byte, 4096)
		for n := 0; ctx.Err() == nil; n++ {
			_ = h.st.Tx(ctx, func(tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, `INSERT INTO download_files(job_id, idx, name, size, total_segments, bitmap, updated_at)
SELECT id, ?, 'f', 1, 1, ?, 'x' FROM jobs WHERE state = 'downloading' LIMIT 1
ON CONFLICT(job_id, idx) DO UPDATE SET bitmap = excluded.bitmap, updated_at = excluded.updated_at`, n%200, bitmap)
				return err
			})
			time.Sleep(2 * time.Millisecond)
		}
	}()
	b.Cleanup(func() { cancel(); wg.Wait() })
	return h
}

// benchCall drives the handler in-process (no TCP) and reports latency
// percentiles next to the usual ns/op.
func benchCall(b *testing.B, h *harness, q url.Values) {
	b.Helper()
	q.Set("apikey", h.main)
	q.Set("output", "json")
	b.ReportAllocs()
	var lat []time.Duration
	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/api?"+q.Encode(), http.NoBody)
		w := httptest.NewRecorder()
		t0 := time.Now()
		h.handler.ServeHTTP(w, req)
		lat = append(lat, time.Since(t0))
		if w.Code != http.StatusOK {
			b.Fatalf("status %d", w.Code)
		}
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	b.ReportMetric(float64(lat[len(lat)/2].Microseconds()), "p50-us")
	b.ReportMetric(float64(lat[len(lat)*95/100].Microseconds()), "p95-us")
}

// BenchmarkSABQueueDuringDownload is mode=queue as the harness and Sonarr
// poll it, with downloading jobs and checkpoint writes in flight.
func BenchmarkSABQueueDuringDownload(b *testing.B) {
	benchCall(b, benchSetup(b, 50), url.Values{"mode": {"queue"}})
}

// BenchmarkSABHistoryDuringDownload is mode=history&limit=100000 with 50 and
// 500 finished jobs, with checkpoint writes in flight.
func BenchmarkSABHistoryDuringDownload(b *testing.B) {
	for _, n := range []int{50, 500} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			benchCall(b, benchSetup(b, n), url.Values{"mode": {"history"}, "limit": {"100000"}})
		})
	}
}
