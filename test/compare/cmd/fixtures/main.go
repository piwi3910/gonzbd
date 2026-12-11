// Command fixtures is the provider side of the comparative benchmark
// (GONZBD-97). "fixtures serve" runs in a container next to the downloader
// under test: it builds a scenario's corpus on request (POST /load), serves it
// from synthetic NNTP providers (internal/nntptest) on ports 1119, 1120 with a
// per-provider connection allowance, latency and missing articles, and returns
// the NZBs and the expected output. "fixtures verify" runs in a short-lived
// container that mounts the downloader's volume and compares what it published
// with the expected output, byte for byte (SHA-256).
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/test/compare/corpus"
	"github.com/piwi3910/gonzbd/test/compare/results"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fixtures serve [-http addr] | fixtures verify -dir DIR < expected.json")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "verify":
		os.Exit(verify(os.Args[2:], os.Stdin, os.Stdout))
	default:
		fmt.Fprintf(os.Stderr, "fixtures: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

type fixtures struct {
	mu      sync.Mutex
	servers []*nntptest.Server
	closers []func()
	loaded  *corpus.Built
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	httpAddr := fs.String("http", ":8081", "control API listen address")
	_ = fs.Parse(args)

	f := &fixtures{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok\n") })
	mux.HandleFunc("POST /load", f.load)
	mux.HandleFunc("GET /stats", f.stats)
	srv := &http.Server{Addr: *httpAddr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("fixtures: %v", err)
		}
	}()
	log.Printf("fixtures: control API on %s", *httpAddr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	<-ctx.Done()
	f.stop()
	_ = srv.Shutdown(context.Background())
}

func (f *fixtures) stop() {
	for _, c := range f.closers {
		c()
	}
	for _, s := range f.servers {
		s.Close()
	}
	f.servers, f.closers, f.loaded = nil, nil, nil
}

// load builds scenario ?scenario= (sizes times ?scale=, seed ?seed=) and
// starts its providers, replacing the previous scenario.
func (f *fixtures) load(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("scenario")
	scale := 1.0
	if v := r.URL.Query().Get("scale"); v != "" {
		if _, err := fmt.Sscanf(v, "%g", &scale); err != nil {
			http.Error(w, "bad scale", http.StatusBadRequest)
			return
		}
	}
	seed := corpus.Seed
	if v := r.URL.Query().Get("seed"); v != "" {
		if _, err := fmt.Sscanf(v, "%d", &seed); err != nil {
			http.Error(w, "bad seed", http.StatusBadRequest)
			return
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stop()
	runtime.GC()
	debug.FreeOSMemory()

	start := time.Now()
	b, err := corpus.Build(id, seed, scale)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("fixtures: built %s (scale %g) in %s: %d jobs, fingerprint %.12s", id, scale, time.Since(start).Round(time.Millisecond), len(b.Jobs), b.Fingerprint) //nolint:gosec // the scenario id was validated by corpus.Build
	for i, p := range b.Providers {
		s, err := nntptest.Listen(nntptest.Options{
			ArticleFunc: b.Article, Missing: b.Missing[i], Latency: b.Latency[i], MaxConns: p.MaxConns,
		})
		if err != nil {
			f.stop()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		f.servers = append(f.servers, s)
		// nntptest binds loopback only; forward the container's interface to it.
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", p.Port))
		if err != nil {
			f.stop()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		f.closers = append(f.closers, func() { _ = ln.Close() })
		go forward(ln, s.Addr())
	}
	f.loaded = b
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(b.Loaded)
}

func (f *fixtures) stats(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	type st struct {
		Connections    int   `json:"connections"`
		MaxConcurrent  int   `json:"max_concurrent"`
		BytesSent      int64 `json:"bytes_sent"`
		MaxOutstanding int   `json:"max_outstanding"`
	}
	var out []st
	for _, s := range f.servers {
		x := s.Stats()
		out = append(out, st{x.Connections, x.MaxConcurrentConns, x.BytesSent, x.MaxOutstanding})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func forward(ln net.Listener, target string) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = c.Close() }()
			up, err := net.Dial("tcp", target)
			if err != nil {
				return
			}
			defer func() { _ = up.Close() }()
			done := make(chan struct{}, 2)
			go func() { _, _ = io.Copy(up, c); done <- struct{}{} }()
			go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
			<-done
		}()
	}
}

// verify compares the files under -dir with the expected files read from r (a
// JSON array of corpus.FileExpect) and writes a results.Correctness to w. It
// matches by base name, size and SHA-256 wherever the file sits below dir,
// because the downloaders differ in how they nest a job's output.
func verify(args []string, r io.Reader, w io.Writer) int {
	fl := flag.NewFlagSet("verify", flag.ExitOnError)
	dir := fl.String("dir", "", "directory the downloader published into")
	_ = fl.Parse(args)
	var want []corpus.FileExpect
	if err := json.NewDecoder(r).Decode(&want); err != nil {
		fmt.Fprintln(os.Stderr, "fixtures: expected files:", err)
		return 2
	}
	byBase := map[string][]string{}
	total := 0
	err := filepath.WalkDir(*dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			byBase[d.Name()] = append(byBase[d.Name()], p)
			total++
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "fixtures: walk:", err)
		return 2
	}
	c := results.Correctness{Checked: len(want)}
	claimed := map[string]bool{}
	var detail []string
	var unmatched []corpus.FileExpect
	for _, e := range want {
		matched := false
		for _, p := range byBase[filepath.Base(e.Path)] {
			if !claimed[p] && sameFile(p, e) {
				claimed[p] = true
				matched = true
				break
			}
		}
		if matched {
			c.Matched++
		} else {
			unmatched = append(unmatched, e)
		}
	}
	// A downloader may rename a file (SABnzbd's deobfuscation names a single
	// file after the job). The bytes are what matter: accept an unclaimed file
	// of the same size and hash under another name, and count it.
	var all []string
	for _, ps := range byBase {
		all = append(all, ps...)
	}
	sort.Strings(all)
	for _, e := range unmatched {
		found := false
		for _, p := range all {
			if !claimed[p] && sameFile(p, e) {
				claimed[p] = true
				found = true
				c.Matched++
				c.Renamed++
				if len(detail) < 5 {
					detail = append(detail, "renamed: "+e.Path+" -> "+filepath.Base(p))
				}
				break
			}
		}
		if found {
			continue
		}
		if len(byBase[filepath.Base(e.Path)]) > 0 {
			c.Mismatch++
			if len(detail) < 5 {
				detail = append(detail, "differs: "+e.Path)
			}
		} else {
			c.Missing++
			if len(detail) < 5 {
				detail = append(detail, "missing: "+e.Path)
			}
		}
	}
	c.Extra = total - len(claimed)
	c.Identical = c.Matched == c.Checked && c.Checked > 0
	for i, d := range detail {
		if i > 0 {
			c.Detail += "; "
		}
		c.Detail += d
	}
	_ = json.NewEncoder(w).Encode(c)
	return 0
}

// sameFile reports whether the file at p has the size and SHA-256 of e.
func sameFile(p string, e corpus.FileExpect) bool {
	st, err := os.Stat(p)
	if err != nil || st.Size() != e.Size {
		return false
	}
	sum, err := hashFile(p)
	return err == nil && sum == e.SHA256
}

func hashFile(p string) (string, error) {
	f, err := os.Open(p) //nolint:gosec // walking the volume under test
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
