package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// The per-job and per-file benchmarks run the whole app in this process (the same wiring as
// `gonzbd serve`) against an in-memory NNTP server and drive it over HTTP like a client does:
//
//	BenchmarkPerJob      60 small jobs of one file each, until all are in the history. This is
//	                     the "queue-restarts" scenario of test/compare without the restarts and
//	                     at a size where the cost per job, not the bytes, dominates.
//	BenchmarkManySmall   one job of 2000 small files, the "many-small" scenario.
//
// The jobs are added and followed through the SABnzbd API, as Sonarr and test/compare do: addfile,
// then the queue and the history every 100 ms until every job is in the history. Metrics (per op =
// one run):
//
//	cpu-ms/unit  process CPU (user+system, this process: gonzbd, the fake provider and the
//	             poller) divided by the jobs, or by the files for BenchmarkManySmall
//	api-p95-ms   95th percentile of those queue and history requests
//	wall-ms      first submit to last job finished
//
// Run: go test ./cmd/gonzbd -run '^$' -bench 'PerJob|ManySmall' -benchtime=1x -count=5
// The provider shares the process, so the figures are for comparing two builds, not absolute.
const perfKey = "perf-main-key-0000000000000001"

type perfRun struct {
	wall, cpu time.Duration
	p95       time.Duration
}

func rusageCPU() time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// perfRun starts an instance with the provider serving arts, submits the NZBs and waits until the
// history holds that many jobs.
func runPerf(b *testing.B, arts map[string][]byte, nzbs [][]byte) perfRun {
	b.Helper()
	news := nntptest.NewServer(b, nntptest.Options{Articles: arts, Username: "u", Password: "p"})
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	dir := b.TempDir()
	env := []string{
		"GONZBD_LISTEN=" + addr, "GONZBD_STATE_DIR=" + dir + "/state", "GONZBD_TEMP_DIR=" + dir + "/tmp",
		"GONZBD_INCOMPLETE_DIR=" + dir + "/incomplete", "GONZBD_COMPLETE_DIR=" + dir + "/complete",
		"GONZBD_API_KEY=" + perfKey, "GONZBD_LOG_LEVEL=warn", "GONZBD_API_RATE=100000", "GONZBD_API_BURST=100000",
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, "", env, io.Discard) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				b.Errorf("serve returned %v", err)
			}
		case <-time.After(30 * time.Second):
			b.Error("serve did not stop")
		}
	}()
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Timeout: 30 * time.Second, Jar: jar}
	csrf := ""
	call := func(method, path, ct string, body io.Reader, out any) (int, time.Duration) {
		req, err := http.NewRequest(method, "http://"+addr+path, body)
		if err != nil {
			b.Fatal(err)
		}
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Origin", "http://"+addr)
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		t0 := time.Now()
		resp, err := hc.Do(req)
		if err != nil {
			return 0, 0
		}
		defer func() { _ = resp.Body.Close() }()
		data, _ := io.ReadAll(resp.Body)
		took := time.Since(t0)
		if out != nil {
			_ = json.Unmarshal(data, out)
		}
		return resp.StatusCode, took
	}
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		resp, err := hc.Get("http://" + addr + "/healthz/ready")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			b.Fatal("instance not ready")
		}
	}
	srv, _ := json.Marshal(map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 20, "pipeline_depth": 2, "enabled": true, "role": "primary"})
	setup, _ := json.Marshal(map[string]string{"username": "admin", "password": "correct horse"})
	if code, _ := call("POST", "/api/v1/auth/setup", "application/json", bytes.NewReader(setup), nil); code >= 300 {
		b.Fatalf("setup = %d", code)
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	_, _ = call("GET", "/api/v1/auth/session", "", nil, &sess)
	csrf = sess.CSRFToken

	if code, _ := call("POST", "/api/v1/servers", "application/json", bytes.NewReader(srv), nil); code != http.StatusCreated && code != http.StatusOK {
		b.Fatalf("create server = %d", code)
	}

	// From here on the benchmark speaks the SABnzbd API like Sonarr and test/compare do:
	// addfile, then the queue and the history (limit 100000) every 100 ms until every job
	// is in the history. The latency of those polls is the api-p95-ms.
	sabGet := func(mode string, out any) time.Duration {
		_, took := call("GET", "/api?mode="+mode+"&output=json&apikey="+perfKey+"&limit=100000", "", nil, out)
		return took
	}
	var lat []time.Duration
	cpu0, t0 := rusageCPU(), time.Now()
	for i, nzb := range nzbs {
		var mp bytes.Buffer
		w := multipart.NewWriter(&mp)
		fw, _ := w.CreateFormFile("name", fmt.Sprintf("perf%03d.nzb", i))
		_, _ = fw.Write(nzb)
		_ = w.Close()
		if code, _ := call("POST", "/api?mode=addfile&output=json&apikey="+perfKey, w.FormDataContentType(), &mp, nil); code != http.StatusOK {
			b.Fatalf("addfile %d = %d", i, code)
		}
	}
	for deadline := time.Now().Add(5 * time.Minute); ; time.Sleep(100 * time.Millisecond) {
		var q struct {
			Queue struct {
				Slots []struct{} `json:"slots"`
			} `json:"queue"`
		}
		var h struct {
			History struct {
				Slots []struct {
					Status string `json:"status"`
				} `json:"slots"`
			} `json:"history"`
		}
		lat = append(lat, sabGet("queue", &q), sabGet("history", &h))
		done := 0
		for _, sl := range h.History.Slots {
			if sl.Status == "Completed" || sl.Status == "Failed" {
				done++
			}
		}
		if done >= len(nzbs) {
			break
		}
		if time.Now().After(deadline) {
			b.Fatalf("history has %d of %d jobs", done, len(nzbs))
		}
	}
	out := perfRun{wall: time.Since(t0), cpu: rusageCPU() - cpu0}
	slices.Sort(lat)
	out.p95 = lat[len(lat)*95/100]
	return out
}

func report(b *testing.B, r perfRun, per int) {
	b.ReportMetric(float64(r.cpu.Milliseconds())/float64(per), "cpu-ms/unit")
	b.ReportMetric(float64(r.cpu.Milliseconds()), "cpu-ms")
	b.ReportMetric(float64(r.wall.Milliseconds()), "wall-ms")
	b.ReportMetric(float64(r.p95.Microseconds())/1000, "api-p95-ms")
}

// BenchmarkPerJob: 60 jobs of one 256 KiB file each.
func BenchmarkPerJob(b *testing.B) {
	const jobs = 60
	arts := map[string][]byte{}
	var nzbs [][]byte
	for i := range jobs {
		name := fmt.Sprintf("perf.q%03d", i)
		rel := nntptest.GenerateRelease(int64(100+i), nntptest.ReleaseSpec{Name: name, ArticleSize: 128 << 10,
			Files: []nntptest.FileSpec{{Name: name + ".bin", Size: 256 << 10}}})
		for k, v := range rel.Articles {
			arts[k] = v
		}
		nzbs = append(nzbs, rel.NZB)
	}
	for range b.N {
		report(b, runPerf(b, arts, nzbs), jobs)
	}
}

// BenchmarkManySmall: one job of 2000 files of 16 KiB.
func BenchmarkManySmall(b *testing.B) {
	const files = 2000
	spec := nntptest.ReleaseSpec{Name: "perf.small", ArticleSize: 64 << 10}
	for i := range files {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: fmt.Sprintf("s%04d.bin", i), Size: 16 << 10})
	}
	rel := nntptest.GenerateRelease(7, spec)
	for range b.N {
		report(b, runPerf(b, rel.Articles, [][]byte{rel.NZB}), files)
	}
}
