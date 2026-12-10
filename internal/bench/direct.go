package bench

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/archive"
	"github.com/piwi3910/gonzbd/internal/gf16"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// The par2-repair and rar scenarios download without the engine: the
// engine's post-processing hand-off is not wired yet (and the engine fails a
// job with missing articles), so the harness fetches the release itself over
// the real NNTP pool and yEnc decoder, writes the files and then runs the
// post-processing step in-process (PAR2 verify+repair, archive extraction).
// The download figures are therefore those of a plain pool+decode+write loop,
// not of the engine, and are reported as such.

func isDirect(s string) bool { return s == "par2-repair" || s == "rar" }

const defaultSliceSize = 256 << 10

// directCorpus builds the release a direct scenario serves, and the set of
// articles the server must answer 430 for.
func directCorpus(cfg Config) (nntptest.Release, map[string]bool, error) {
	switch cfg.Scenario {
	case "par2-repair":
		files := spec(cfg)
		recovery := cfg.RecoveryPercent
		if recovery <= 0 {
			// A lost article damages 1.5-2.5 slices at the default sizes; leave
			// headroom so the set stays repairable.
			recovery = int(cfg.MissingRatio*100*3) + 2
		}
		ss := cfg.SliceSize
		if ss <= 0 {
			ss = defaultSliceSize
		}
		rel, err := nntptest.ReleaseWithPar2(cfg.Seed, files, nntptest.Par2Options{RecoveryPercent: recovery, SliceSize: ss, Volumes: 4})
		if err != nil {
			return rel, nil, err
		}
		var data []string
		for _, f := range files.Files {
			data = append(data, f.Name)
		}
		return rel, nntptest.DropFraction(rel, cfg.Seed, cfg.MissingRatio, data...), nil
	case "rar":
		dir := cfg.FixtureDir
		if dir == "" {
			dir = "testdata/archives"
		}
		set := map[string][]byte{}
		for i := range max(cfg.Files, 1) {
			for part := 1; part <= 3; part++ {
				b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("rar5-multivolume.part%d.rar", part))) //nolint:gosec // fixture path chosen by the operator
				if err != nil {
					return nntptest.Release{}, nil, fmt.Errorf("bench: rar fixtures: %w (run from the repository root or pass -fixtures)", err)
				}
				set[fmt.Sprintf("set%03d.part%d.rar", i, part)] = b
			}
		}
		return nntptest.ReleaseFromFiles("gonzbd.bench.rar", set), nil, nil
	}
	return nntptest.Release{}, nil, fmt.Errorf("bench: %q is not a direct scenario", cfg.Scenario)
}

// startDirect brings up the server(s) of a direct scenario: in this process,
// or in the child, which writes the NZB to WorkDir before it reports ready.
func (h *Harness) startDirect(ctx context.Context) error {
	cfg := h.cfg
	if cfg.InProcess {
		rel, missing, err := directCorpus(cfg)
		if err != nil {
			return err
		}
		s, err := nntptest.Listen(nntptest.Options{Articles: rel.Articles, Missing: missing})
		if err != nil {
			return err
		}
		h.inproc = append(h.inproc, s)
		h.addrs, h.nzb = []string{s.Addr()}, rel.NZB
		return nil
	}
	c, addrs, err := startChild(ctx, h.cfg)
	if err != nil {
		return err
	}
	h.child, h.addrs = c, addrs
	h.nzb, err = os.ReadFile(filepath.Join(h.dir, "release.nzb")) //nolint:gosec // written by the child into the harness directory
	return err
}

// serveDirectChild is ServeChild's body for a direct scenario.
func serveDirectChild(cfg Config) ([]*nntptest.Server, error) {
	rel, missing, err := directCorpus(cfg)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(cfg.WorkDir, "release.nzb"), rel.NZB, 0o600); err != nil {
		return nil, err
	}
	s, err := nntptest.Listen(nntptest.Options{Articles: rel.Articles, Missing: missing})
	if err != nil {
		return nil, err
	}
	return []*nntptest.Server{s}, nil
}

// RepairResult is what the verify and repair step of the par2-repair
// scenario measured, in a process of its own when RepairCmd is set so that
// the peak RSS belongs to repair alone.
type RepairResult struct {
	Kernel                            string
	InProcess                         bool // measured inside the harness process: PeakRSS then includes the download
	DataBytes                         int64
	Slices, BadSlices, RecoverySlices int
	ParseWall, VerifyWall, RepairWall time.Duration
	ReverifyWall                      time.Duration
	VerifyCPU, RepairCPU              time.Duration // user + system
	TotalCPU                          time.Duration
	PeakRSS                           int64 // process peak: verify and repair
	RepairMBps                        float64
	Repaired                          bool
	GOOS, GOARCH                      string
	MemoryLimit                       int64
}

// ExtractResult is the extraction step of the rar scenario.
type ExtractResult struct {
	Sets, Files int
	Bytes       int64
	Wall        time.Duration
	CPU         time.Duration
}

type fetchStats struct {
	articles, missing int
	decoded           int64
}

// fetchRelease downloads every article of the NZB from addr into dir with
// the real NNTP pool and yEnc decoder. Missing articles (430) leave holes;
// any other failure aborts.
func fetchRelease(ctx context.Context, cfg Config, addr string, nzbData []byte, dir string) (fetchStats, error) {
	var st fetchStats
	doc, err := nzb.Parse(bytes.NewReader(nzbData))
	if err != nil {
		return st, err
	}
	host, port, err := splitAddr(addr)
	if err != nil {
		return st, err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return st, err
	}
	pool := nntp.NewPool(nntp.Config{Host: host, Port: port, DialTimeout: 30 * time.Second, IOTimeout: 60 * time.Second},
		nntp.PoolOptions{MaxConns: cfg.Conns, PipelineDepth: cfg.Depth, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	defer func() { _ = pool.Close() }()

	type outFile struct {
		once sync.Once
		f    *os.File
		err  error
	}
	outs := make([]*outFile, len(doc.Files))
	type job struct{ file, seg int }
	var jobs []job
	for i, f := range doc.Files {
		outs[i] = &outFile{}
		for j := range f.Segments {
			jobs = append(jobs, job{i, j})
		}
	}
	st.articles = len(jobs)
	open := func(i int, size int64) (*os.File, error) {
		o := outs[i]
		o.once.Do(func() {
			o.f, o.err = os.OpenFile(filepath.Join(dir, filepath.Base(doc.Files[i].Filename)), os.O_CREATE|os.O_RDWR|os.O_EXCL, 0o600) //nolint:gosec // base name of a generated file
			if o.err == nil {
				o.err = o.f.Truncate(size)
			}
		})
		return o.f, o.err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var next, missing, decoded atomic.Int64
	var firstErr atomic.Pointer[error]
	fail := func(err error) {
		firstErr.CompareAndSwap(nil, &err)
		cancel()
	}
	var wg sync.WaitGroup
	for range max(cfg.Conns*cfg.Depth, 1) {
		wg.Go(func() {
			var body, dec []byte
			for ctx.Err() == nil {
				n := int(next.Add(1)) - 1
				if n >= len(jobs) {
					return
				}
				j := jobs[n]
				id := doc.Files[j.file].Segments[j.seg].MessageID
				var err error
				body, err = pool.Body(ctx, id, body[:0])
				if errors.Is(err, nntp.ErrArticleNotFound) {
					missing.Add(1)
					continue
				}
				if err != nil {
					fail(fmt.Errorf("bench: BODY %s: %w", id, err))
					return
				}
				var info yenc.PartInfo
				info, dec, err = yenc.DecodeArticle(body, dec[:0])
				if err != nil {
					fail(fmt.Errorf("bench: decoding %s: %w", id, err))
					return
				}
				f, err := open(j.file, info.FileSize)
				if err != nil {
					fail(err)
					return
				}
				if _, err := f.WriteAt(dec, info.Begin-1); err != nil {
					fail(err)
					return
				}
				decoded.Add(int64(len(dec)))
			}
		})
	}
	wg.Wait()
	for _, o := range outs {
		if o.f != nil {
			if err := o.f.Close(); err != nil && firstErr.Load() == nil {
				fail(err)
			}
		}
	}
	st.missing, st.decoded = int(missing.Load()), decoded.Load()
	if e := firstErr.Load(); e != nil {
		return st, *e
	}
	return st, ctx.Err()
}

// runDirect runs a direct scenario: download, then post-processing.
func (h *Harness) runDirect(ctx context.Context) (Result, error) {
	cfg := h.cfg
	res := Result{Cfg: cfg, Direct: true, Final: "direct"}
	if cfg.Servers > 1 {
		return res, errors.New("bench: the direct scenarios use one server")
	}
	dlDir := filepath.Join(h.dir, "dl")
	if cfg.KeepDir {
		res.Kept = h.dir
	}

	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	u0 := rusage()
	t0 := time.Now()
	st, err := fetchRelease(ctx, cfg, h.addrs[0], h.nzb, dlDir)
	res.Wall = time.Since(t0)
	u1 := rusage()
	runtime.ReadMemStats(&m1)
	if err != nil {
		return res, err
	}
	res.CPUUser, res.CPUSys = u1.user-u0.user, u1.sys-u0.sys
	res.PeakRSS = u1.maxRSS
	res.HeapInusePeak, res.HeapSysPeak = int64(m1.HeapInuse), int64(m1.Sys) //nolint:gosec // fits
	res.Mallocs, res.AllocBytes = m1.Mallocs-m0.Mallocs, m1.TotalAlloc-m0.TotalAlloc
	res.Articles, res.Missing = st.articles, st.missing
	res.DecodedBytes = st.decoded
	if sec := res.Wall.Seconds(); sec > 0 {
		res.DecodedMBps = float64(res.DecodedBytes) / 1e6 / sec
	}
	if err := h.collect(&res); err != nil {
		return res, err
	}
	if res.Wall.Seconds() > 0 {
		res.NetMBps = float64(res.NetBytes) / 1e6 / res.Wall.Seconds()
	}
	sum := nzbSum(h.nzb)
	res.Corpus = sum

	switch cfg.Scenario {
	case "par2-repair":
		if cfg.KeepDir {
			if err := copyDir(dlDir, filepath.Join(h.dir, "damaged")); err != nil {
				return res, err
			}
		}
		rr, err := h.repair(ctx, dlDir)
		res.Repair = rr
		if err != nil {
			return res, err
		}
		res.Verified = rr.Repaired
	case "rar":
		er, err := extractSets(ctx, dlDir, filepath.Join(h.dir, "out"))
		res.Extract = er
		if err != nil {
			return res, err
		}
		res.Verified = true
	}
	return res, nil
}

func nzbSum(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// repair runs verify+repair over dir in a fresh process when RepairCmd is
// set, so peak RSS and CPU are the repair's alone.
func (h *Harness) repair(ctx context.Context, dir string) (*RepairResult, error) {
	cfg := h.cfg
	if len(cfg.RepairCmd) == 0 {
		r, err := RepairDir(dir, cfg.Kernel)
		r.InProcess = true
		return &r, err
	}
	args := append(append([]string{}, cfg.RepairCmd[1:]...), "-child-repair", "-repair-dir", dir, "-kernel", cfg.Kernel)
	cmd := exec.CommandContext(ctx, cfg.RepairCmd[0], args...) //nolint:gosec // nosemgrep -- the harness re-executes its own binary, set by the caller, never user input
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, os.Stderr
	runErr := cmd.Run()
	var r RepairResult
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		return nil, errors.Join(fmt.Errorf("bench: repair process: no result: %w", err), runErr)
	}
	if runErr != nil {
		return &r, fmt.Errorf("bench: repair process: %w", runErr)
	}
	return &r, nil
}

// RepairChild is the repair process of the par2-repair scenario: it repairs
// the PAR2 set in dir and writes a RepairResult as JSON to out.
func RepairChild(dir, kernel string, out io.Writer) error {
	r, err := RepairDir(dir, kernel)
	if encErr := json.NewEncoder(out).Encode(r); encErr != nil {
		return encErr
	}
	return err
}

func kernelByName(name string) (par2.GF16, string, error) {
	switch name {
	case "", "best":
		k := gf16.Best()
		return k, k.Name(), nil
	case "reference":
		k := gf16.Reference()
		return k, k.Name(), nil
	case "par2ref":
		return par2.ReferenceGF16, "par2-reference-log", nil
	}
	return nil, "", fmt.Errorf("bench: unknown kernel %q (best, reference, par2ref)", name)
}

// RepairDir parses the PAR2 set in dir, verifies, repairs in place with the
// named kernel and verifies again, timing each phase.
func RepairDir(dir, kernel string) (RepairResult, error) {
	var r RepairResult
	r.GOOS, r.GOARCH = runtime.GOOS, runtime.GOARCH
	gf, name, err := kernelByName(kernel)
	if err != nil {
		return r, err
	}
	r.Kernel = name
	start := rusage()

	t := time.Now()
	set, err := par2.ParseDir(dir)
	r.ParseWall = time.Since(t)
	if err != nil {
		return r, err
	}
	r.Slices, r.RecoverySlices = set.BlockCount(), len(set.Exponents())
	for _, f := range set.Files {
		r.DataBytes += f.Length
	}

	t = time.Now()
	rep, err := par2.Verify(set, dir)
	r.VerifyWall = time.Since(t)
	if err != nil {
		return r, err
	}
	r.BadSlices = rep.BadBlocks()
	afterVerify := rusage()
	r.VerifyCPU = afterVerify.user + afterVerify.sys - start.user - start.sys

	t = time.Now()
	err = par2.Repair(set, dir, rep, gf, par2.RepairOptions{})
	r.RepairWall = time.Since(t)
	afterRepair := rusage()
	r.RepairCPU = afterRepair.user + afterRepair.sys - afterVerify.user - afterVerify.sys
	r.MemoryLimit = 128 << 20 // par2.RepairOptions default
	if err != nil {
		return r, fmt.Errorf("bench: repair: %w", err)
	}
	if r.RepairWall > 0 {
		r.RepairMBps = float64(r.DataBytes) / 1e6 / r.RepairWall.Seconds()
	}

	t = time.Now()
	rep, err = par2.Verify(set, dir)
	r.ReverifyWall = time.Since(t)
	if err != nil {
		return r, err
	}
	end := rusage()
	r.TotalCPU = end.user + end.sys - start.user - start.sys
	r.PeakRSS = end.maxRSS
	r.Repaired = rep.BadBlocks() == 0 && rep.Complete
	if !r.Repaired {
		return r, errors.New("bench: set is still damaged after repair")
	}
	return r, nil
}

// extractSets extracts every set*.part1.rar of dir into its own directory
// below out, in-process, timing the whole step.
func extractSets(ctx context.Context, dir, out string) (*ExtractResult, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var firsts []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".part1.rar") {
			firsts = append(firsts, e.Name())
		}
	}
	sort.Strings(firsts)
	if len(firsts) == 0 {
		return nil, errors.New("bench: no RAR sets were downloaded")
	}
	r := &ExtractResult{Sets: len(firsts)}
	u0 := rusage()
	t0 := time.Now()
	var want int64 = -1
	for _, f := range firsts {
		res, err := archive.Extract(ctx, filepath.Join(dir, f), archive.Options{Dest: filepath.Join(out, strings.TrimSuffix(f, ".part1.rar"))})
		if err != nil {
			return r, fmt.Errorf("bench: extracting %s: %w", f, err)
		}
		if want >= 0 && res.Bytes != want {
			return r, fmt.Errorf("bench: %s extracted %d bytes, the first set %d", f, res.Bytes, want)
		}
		want = res.Bytes
		r.Files += len(res.Files)
		r.Bytes += res.Bytes
	}
	r.Wall = time.Since(t0)
	u1 := rusage()
	r.CPU = u1.user + u1.sys - u0.user - u0.sys
	return r, nil
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o750); err != nil {
		return err
	}
	ents, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name())) //nolint:gosec // harness-owned directory
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o600); err != nil { //nolint:gosec // harness-owned directory
			return err
		}
	}
	return nil
}
