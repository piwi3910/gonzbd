package compare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/corpus"
	"github.com/piwi3910/gonzbd/test/compare/results"
)

// defaultSlowDevice throttles writes of the slow-storage scenario to 50 MB/s on
// the block device behind the Docker volumes of Docker Desktop's VM. On other
// hosts set GONZBD_COMPARE_SLOW_DEVICE=/dev/<disk>:50mb (a whole disk, not a
// partition: cgroup v2 io.max applies to disks).
const defaultSlowDevice = "/dev/vda:50mb"

const (
	pollEvery   = 100 * time.Millisecond
	runTimeout  = 20 * time.Minute
	stallLimit  = 3 * time.Minute
	settleDelay = 3 * time.Second
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func splitEnv(k string, all []string) []string {
	v := os.Getenv(k)
	if v == "" {
		return all
	}
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// harness is the state shared by all runs of one TestCompare execution.
type harness struct {
	t     *testing.T
	root  string
	sha   string
	id    string
	net   string
	out   string
	logs  string
	scale float64

	fxImage, gonzbdImage string
	fxName, fxURL        string
	hw                   results.Hardware
	sw                   results.Software
	digest               map[string]string
	image                map[string]string
	slowDevice           string
	tmpfs                string // GONZBD_COMPARE_DATA_TMPFS: size of the data tmpfs, empty for Docker volumes
}

func TestCompare(t *testing.T) {
	if os.Getenv("GONZBD_COMPARE") != "1" {
		t.Skip("set GONZBD_COMPARE=1 to run the comparative benchmark (needs Docker; takes about an hour)")
	}
	ctx := context.Background()
	h := newHarness(t)
	h.start(ctx)

	var scenarios []string
	for _, s := range results.Scenarios {
		scenarios = append(scenarios, s.ID)
	}
	scenarios = splitEnv("GONZBD_COMPARE_SCENARIOS", scenarios)
	clients := splitEnv("GONZBD_COMPARE_CLIENTS", results.Clients)
	runs, _ := strconv.Atoi(envOr("GONZBD_COMPARE_RUNS", "3"))
	runs = max(runs, 1)

	for _, id := range scenarios {
		sc, ok := results.Find(id)
		if !ok {
			t.Fatalf("unknown scenario %q", id)
		}
		loaded := h.load(ctx, sc)
		for r := 1; r <= runs; r++ {
			// Alternate the order: repetition r starts with the next client.
			for pos := range clients {
				cl := clients[(pos+r-1)%len(clients)]
				h.runOne(ctx, sc, loaded, cl, r, pos)
			}
		}
	}
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	root := repoRoot(t)
	sha := gitSHA(t, root)
	date := time.Now().UTC().Format("2006-01-02")
	h := &harness{t: t, root: root, sha: sha, id: fmt.Sprintf("cmp%d", time.Now().Unix()),
		out:    envOr("GONZBD_COMPARE_OUT", filepath.Join(root, "docs", "benchmarks", "results", date)),
		digest: map[string]string{}, image: map[string]string{}, slowDevice: os.Getenv("GONZBD_COMPARE_SLOW_DEVICE")}
	h.tmpfs = strings.TrimSpace(os.Getenv("GONZBD_COMPARE_DATA_TMPFS"))
	if h.tmpfs != "" {
		if _, err := tmpfsMiB(h.tmpfs); err != nil {
			t.Fatalf("GONZBD_COMPARE_DATA_TMPFS: %v", err)
		}
	}
	if h.slowDevice == "" {
		h.slowDevice = defaultSlowDevice
	}
	h.net = h.id + "-net"
	h.logs = filepath.Join(os.TempDir(), "gonzbd-compare-logs", h.id)
	_ = os.MkdirAll(h.logs, 0o755) //nolint:gosec // local diagnostics
	h.scale, _ = strconv.ParseFloat(envOr("GONZBD_COMPARE_SCALE", "1"), 64)
	if h.scale <= 0 {
		h.scale = 1
	}
	t.Logf("results go to %s, container logs to %s", h.out, h.logs)
	return h
}

// start builds or pulls the images, creates the network and starts the
// fixtures container.
func (h *harness) start(ctx context.Context) {
	t := h.t
	t.Helper()
	h.gonzbdImage = os.Getenv("GONZBD_COMPARE_GONZBD_IMAGE")
	if h.gonzbdImage == "" {
		h.gonzbdImage = "gonzbd-compare:" + h.sha
		if _, err := dk(ctx, "image", "inspect", h.gonzbdImage); err != nil {
			t.Logf("building %s from the repository Dockerfile", h.gonzbdImage)
			if out, err := dk(ctx, "build", "--build-arg", "VERSION=compare-"+h.sha, "-t", h.gonzbdImage, h.root); err != nil {
				t.Fatalf("build gonzbd: %v\n%s", err, out)
			}
		}
	}
	h.fxImage = os.Getenv("GONZBD_COMPARE_FIXTURES_IMAGE")
	if h.fxImage == "" {
		h.fxImage = "gonzbd-compare-fixtures:" + h.sha
		// Always build: the fixtures and the verifier are part of the harness,
		// and Docker's layer cache makes an unchanged build instant.
		t.Logf("building %s", h.fxImage)
		if out, err := dk(ctx, "build", "-f", filepath.Join(h.root, "test", "compare", "Dockerfile.fixtures"), "-t", h.fxImage, h.root); err != nil {
			t.Fatalf("build fixtures: %v\n%s", err, out)
		}
	}
	h.image["gonzbd"] = h.gonzbdImage
	h.image["sabnzbd"] = envOr("GONZBD_COMPARE_SABNZBD_IMAGE", sabImageDefault)
	h.image["nzbget"] = envOr("GONZBD_COMPARE_NZBGET_IMAGE", nzbImageDefault)
	for _, c := range []string{"sabnzbd", "nzbget"} {
		if _, err := dk(ctx, "image", "inspect", h.image[c]); err != nil {
			if out, err := dk(ctx, "pull", h.image[c]); err != nil {
				t.Fatalf("pull %s: %v\n%s", h.image[c], err, out)
			}
		}
	}
	if _, err := dk(ctx, "image", "inspect", meterImage); err != nil {
		if out, err := dk(ctx, "pull", meterImage); err != nil {
			t.Fatalf("pull %s: %v\n%s", meterImage, err, out)
		}
	}
	for c, img := range h.image {
		if c == "gonzbd" {
			id, _ := dkOut(ctx, "image", "inspect", "-f", "{{.Id}}", img)
			h.digest[c] = id
			continue
		}
		if _, d, ok := strings.Cut(img, "@"); ok {
			h.digest[c] = d
		}
	}

	h.hw = hostHardware()
	h.fillDocker(ctx)

	mustDk(t, ctx, "network", "create", h.net)
	t.Cleanup(func() {
		if os.Getenv("GONZBD_COMPARE_KEEP") == "1" {
			return
		}
		bg := context.Background()
		_, _ = dk(bg, "rm", "-f", h.fxName)
		_, _ = dk(bg, "network", "rm", h.net)
	})
	h.fxName = h.id + "-fixtures"
	mustDk(t, ctx, "run", "-d", "--name", h.fxName, "--network", h.net, "--network-alias", "fixtures",
		"-p", "127.0.0.1::8081", h.fxImage, "serve")
	port, err := dkOut(ctx, "port", h.fxName, "8081/tcp")
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(port, "\n")
	h.fxURL = "http://127.0.0.1:" + first[strings.LastIndex(first, ":")+1:]
	c := &httpC{base: h.fxURL}
	if err := pollUntil(ctx, 30*time.Second, 200*time.Millisecond, "fixtures", func() (bool, error) {
		return c.do(ctx, http.MethodGet, "/healthz", nil, "", nil) == nil, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) fillDocker(ctx context.Context) {
	var v struct{ Server struct{ Version string } }
	if out, err := dkOut(ctx, "version", "-f", "{{json .}}"); err == nil {
		_ = json.Unmarshal([]byte(out), &v)
	}
	var info struct {
		NCPU            int
		MemTotal        int64
		KernelVersion   string
		OperatingSystem string
	}
	if out, err := dkOut(ctx, "info", "-f", "{{json .}}"); err == nil {
		_ = json.Unmarshal([]byte(out), &info)
	}
	h.hw.DockerCPUs, h.hw.DockerMemBytes, h.hw.DockerKernel = info.NCPU, info.MemTotal, info.KernelVersion
	h.hw.DockerVM = strings.Contains(info.OperatingSystem, "Docker Desktop")
	h.sw = results.Software{
		Docker: v.Server.Version + " (" + info.OperatingSystem + ")", Go: goVersion(),
		FixturesImage: h.fxImage, MeterImage: meterImage, GonzbdCommit: h.sha,
		ContainerNet: "user-defined bridge network, plain TCP (no TLS)",
	}
}

func goVersion() string { return strings.TrimPrefix(sh("go", "env", "GOVERSION"), "go") }

func mustDk(t *testing.T, ctx context.Context, args ...string) string {
	t.Helper()
	out, err := dk(ctx, args...)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return out
}

// load builds the scenario's corpus on the fixtures server.
func (h *harness) load(ctx context.Context, sc results.Scenario) *corpus.Loaded {
	h.t.Helper()
	c := &httpC{base: h.fxURL, hc: &http.Client{Timeout: 15 * time.Minute}}
	var l corpus.Loaded
	path := fmt.Sprintf("/load?scenario=%s&scale=%g&seed=%d", sc.ID, h.scale, corpus.Seed)
	if err := c.do(ctx, http.MethodPost, path, nil, "", &l); err != nil {
		h.t.Fatalf("load %s: %v", sc.ID, err)
	}
	h.t.Logf("scenario %s: %d job(s), fingerprint %.12s", sc.ID, len(l.Jobs), l.Fingerprint)
	return &l
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func (h *harness) newDriver(client string) driver {
	switch client {
	case "gonzbd":
		return newGonzbd(h.gonzbdImage)
	case "sabnzbd":
		return newSAB(h.image["sabnzbd"])
	case "nzbget":
		return newNZBGet(h.image["nzbget"])
	}
	h.t.Fatalf("unknown client %q", client)
	return nil
}

// tmpfsMiB converts a GONZBD_COMPARE_DATA_TMPFS size such as 12g, 512m or
// 1048576k to MiB. Only a plain integer and a k, m or g suffix are accepted.
func tmpfsMiB(size string) (int, error) {
	m := tmpfsSizeRE.FindStringSubmatch(strings.ToLower(size))
	if m == nil {
		return 0, fmt.Errorf("size %q: want an integer and k, m or g (e.g. 12g)", size)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("size %q is out of range", size)
	}
	switch m[2] {
	case "g":
		return n * 1024, nil
	case "k":
		return max(1, n/1024), nil
	}
	return n, nil
}

var tmpfsSizeRE = regexp.MustCompile(`^([0-9]+)([kmg])$`)

// dataOnTmpfs reports whether the scenario's data volume is a tmpfs: with the
// setting on, every scenario but slow-storage, which keeps its block-device
// throttle and so needs a real device.
func (h *harness) dataOnTmpfs(sc results.Scenario) bool { return h.tmpfs != "" && !sc.SlowStorage }

// prepVolumes creates the config volume (seeded with files) and the data
// volume. Both are Docker volumes on the Docker VM's disk, except that the
// data volume is a size-bounded tmpfs when tmpfs is set. The local driver
// unmounts a tmpfs volume (and loses its content) when its last container
// exits, so a holder container keeps it mounted until cleanup; that is also
// what lets the verifier read the output after the client container stopped.
func (h *harness) prepVolumes(ctx context.Context, run string, files map[string][]byte, tmpfs string) (cfg, data string, cleanup func(), err error) {
	cfg = run + "-cfg"
	data = run + "-data"
	hold := run + "-hold"
	cleanup = func() {
		bg := context.Background()
		_, _ = dk(bg, "rm", "-f", hold)
		_, _ = dk(bg, "volume", "rm", "-f", cfg)
		_, _ = dk(bg, "volume", "rm", "-f", data)
	}
	if _, err = dk(ctx, "volume", "create", cfg); err != nil {
		return
	}
	if tmpfs == "" {
		_, err = dk(ctx, "volume", "create", data)
	} else {
		// Mode 1777 so the clients' uid 1000 can write; the size is a hard cap.
		_, err = dk(ctx, "volume", "create", "--driver", "local", "--opt", "type=tmpfs", "--opt", "device=tmpfs",
			"--opt", "o=size="+tmpfs+",mode=1777", data)
	}
	if err != nil {
		return
	}
	if tmpfs != "" {
		if _, err = dk(ctx, "run", "-d", "--name", hold, "-v", data+":/data", meterImage, "sleep", "86400"); err != nil {
			return
		}
	}
	mounts := []string{"-v", cfg + ":/config", "-v", data + ":/data"}
	// One container makes the directories and writes the configuration file
	// (every client has at most one). The .keep file stops Docker from copying
	// the image's /config over the volume, which would reset its permissions.
	script := "umask 0; mkdir -p /data/incomplete /data/complete /data/tmp; touch /config/.keep"
	var stdin []byte
	for name, b := range files {
		script += "; cat > /config/" + name
		stdin = b
	}
	script += "; chmod -R 777 /config /data"
	args := append([]string{"run", "--rm", "-i"}, mounts...)
	args = append(args, meterImage, "sh", "-c", script)
	if stdin == nil {
		stdin = []byte{}
	}
	if _, err = dkIn(ctx, stdin, args...); err != nil {
		return
	}
	return cfg, data, cleanup, nil
}

// runOne measures one client on the loaded scenario.
func (h *harness) runOne(ctx context.Context, sc results.Scenario, l *corpus.Loaded, client string, runNo, pos int) {
	t := h.t
	t.Helper()
	cpus, memMiB := sc.Limits()
	d := h.newDriver(client)
	rec := results.Run{
		Schema: results.SchemaVersion, Scenario: sc.ID, Client: client, Run: runNo, Position: pos,
		Method: results.Method{Name: "test/compare", Version: h.sha, Document: "docs/benchmarks/README.md#method",
			PollMs: int(pollEvery / time.Millisecond), SampleMs: int(sampleEvery / time.Millisecond)},
		Hardware: h.hw, Software: h.sw,
		Limits:    results.Limits{CPUs: cpus, MemoryMiB: memMiB, Storage: "Docker volume on the Docker VM disk"},
		Params:    results.Params{Seed: l.Seed, Scale: l.Scale, Fingerprint: l.Fingerprint, Jobs: len(l.Jobs), Providers: l.Providers},
		StartedAt: time.Now().UTC(),
	}
	if sc.SlowStorage {
		rec.Limits.Storage = "Docker volume on the Docker VM disk, writes throttled to " + h.slowDevice + " (docker run --device-write-bps)"
	}
	for _, j := range l.Jobs {
		rec.Params.Files += len(j.Files)
		rec.Params.OutputBytes += j.OutputBytes
		rec.Params.PostedBytes += j.PostedBytes
	}
	if h.dataOnTmpfs(sc) {
		rec.Limits.Storage = "tmpfs of " + h.tmpfs + " for the data directories (download, incomplete, complete, temp), Docker volume on the Docker VM disk for the configuration"
		rec.Limits.DataTmpfs = h.tmpfs
		rec.Notes = append(rec.Notes, "data directories on tmpfs: block-device counters see only the configuration volume")
	}
	if why, ok := sc.Unsupported[client]; ok {
		rec.Notes = append(rec.Notes, client+" cannot do this scenario: "+why)
	}
	rec.Load.Start = loadAvg()
	rec.Load.Max1 = rec.Load.Start[0]

	err := h.measure(ctx, sc, l, d, &rec, cpus, memMiB)
	rec.FinishedAt = time.Now().UTC()
	rec.Load.End = loadAvg()
	rec.Load.Max1 = max(rec.Load.Max1, rec.Load.End[0])
	if err != nil {
		rec.Status = results.StatusFailed
		rec.Error = err.Error()
	}
	if rec.ClientInfo.Version == "" {
		rec.ClientInfo.Version = "unknown"
	}
	if verr := rec.Validate(); verr != nil {
		t.Errorf("%s/%s run %d: invalid record: %v", sc.ID, client, runNo, verr)
	}
	if serr := rec.Save(h.out); serr != nil {
		t.Fatalf("save: %v", serr)
	}
	t.Logf("%-16s %-8s run %d: %s wall=%.1fs (download %.2fs, post %.2fs, cpu after %.2fs) durable=%.1fs out=%.0fMB/s cpu=%.1fs mem=%.0fMiB api.p95=%.0fms load=%.1f->%.1f %s",
		sc.ID, client, runNo, rec.Status, rec.Metrics.WallSeconds, rec.Metrics.DownloadSeconds, rec.Metrics.PostprocessSeconds, rec.Metrics.CPUAfterDownloadSeconds, rec.Metrics.DurableSeconds, rec.Metrics.OutputMBps, rec.Metrics.CPUSeconds,
		rec.Metrics.PeakMemMiB, rec.Metrics.APIP95Ms, rec.Load.Start[0], rec.Load.End[0], rec.Error)
}

// syncPath is the directory whose file system the durable-completion sync
// flushes (syncfs): the complete directory of the data volume every client
// publishes into.
const syncPath = "/data/complete"

// measure runs the client container through the scenario and fills rec.
// A non-nil error means the run failed; whatever was measured is kept.
func (h *harness) measure(ctx context.Context, sc results.Scenario, l *corpus.Loaded, d driver, rec *results.Run, cpus float64, memMiB int) (err error) {
	t := h.t
	run := fmt.Sprintf("%s-%s-%s-%d", h.id, sc.ID, d.name(), rec.Run)
	files, env, extra, settings := d.configure(l.Providers)
	rec.ClientInfo = results.ClientInfo{Image: d.image(), Digest: h.digest[d.name()], Settings: settings}
	if d.name() == "gonzbd" {
		rec.ClientInfo.Version = "compare-" + h.sha
	}
	tmpfs := ""
	dockerMem := memMiB
	if h.dataOnTmpfs(sc) {
		tmpfs = h.tmpfs
		// tmpfs pages are charged to the container's cgroup as shmem and count
		// against its memory limit, so the limit grows by the size of the tmpfs;
		// the nominal limit stays in the record.
		mib, _ := tmpfsMiB(tmpfs)
		dockerMem += mib
	}
	cfg, data, cleanup, err := h.prepVolumes(ctx, run, files, tmpfs)
	if cleanup != nil && os.Getenv("GONZBD_COMPARE_KEEP") != "1" {
		defer cleanup()
	}
	if err != nil {
		return fmt.Errorf("prepare volumes: %w", err)
	}

	port, err := freePort()
	if err != nil {
		return err
	}
	args := []string{"run", "-d", "--name", run, "--network", h.net,
		"--cpus", strconv.FormatFloat(cpus, 'f', -1, 64), "--memory", fmt.Sprintf("%dm", dockerMem), "--memory-swap", fmt.Sprintf("%dm", dockerMem),
		"-p", fmt.Sprintf("127.0.0.1:%d:%s", port, d.port()), "-v", cfg + ":/config", "-v", data + ":/data"}
	if sc.SlowStorage {
		args = append(args, "--device-write-bps", h.slowDevice)
	}
	for _, e := range env {
		args = append(args, "-e", e)
	}
	args = append(args, extra...)
	args = append(args, d.image())
	if _, err := dk(ctx, args...); err != nil {
		return fmt.Errorf("start client: %w", err)
	}
	if os.Getenv("GONZBD_COMPARE_KEEP") != "1" {
		defer func() {
			logs, _ := dkOut(context.Background(), "logs", run)
			_ = os.WriteFile(filepath.Join(h.logs, run+".log"), []byte(logs), 0o644) //nolint:gosec // local diagnostics
			if oom, _ := dkOut(context.Background(), "inspect", "-f", "{{.State.OOMKilled}}", run); oom == "true" {
				rec.Notes = append(rec.Notes, "container was OOM-killed at its memory limit")
			}
			_, _ = dk(context.Background(), "rm", "-f", run)
		}()
	}
	cid, err := dkOut(ctx, "inspect", "-f", "{{.Id}}", run)
	if err != nil {
		return err
	}

	lat := &latencies{}
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	d.attach(base, lat)
	if err := pollUntil(ctx, 3*time.Minute, 500*time.Millisecond, d.name()+" API", func() (bool, error) {
		return d.ready(ctx) == nil, nil
	}); err != nil {
		return err
	}
	if err := d.setup(ctx, l.Providers); err != nil {
		return err
	}
	if v := d.version(ctx); v != "" && d.name() != "gonzbd" {
		rec.ClientInfo.Version = v
	}
	if rec.ClientInfo.Version == "" {
		rec.ClientInfo.Version = "unknown"
	}
	time.Sleep(settleDelay) // let start-up work finish so it is not charged to the run

	m, err := startMeter(ctx, run+"-meter", cid)
	if err != nil {
		return err
	}
	defer func() { _, _ = dk(context.Background(), "rm", "-f", run+"-meter") }()
	fast := run + "-fast"
	if err := startFastMeter(ctx, fast, cid); err != nil {
		return err
	}
	defer func() { _, _ = dk(context.Background(), "rm", "-f", fast) }()
	// The syncer is started before the window so its start-up is not charged
	// to the durable time. It mounts the same data volume as the client.
	syncer := run + "-sync"
	if _, err := dk(ctx, "run", "-d", "--name", syncer, "-v", data+":/data", meterImage, "sleep", "86400"); err != nil {
		return fmt.Errorf("start syncer: %w", err)
	}
	defer func() { _, _ = dk(context.Background(), "rm", "-f", syncer) }()
	time.Sleep(1500 * time.Millisecond)
	off, err := vmClockOffset(ctx, run+"-meter")
	if err != nil {
		return err
	}

	// ---- the measured window ----
	lat.ms = nil
	ids := make([]string, len(l.Jobs))
	names := make([]string, len(l.Jobs))
	for i, j := range l.Jobs {
		names[i] = j.Name
	}
	t0 := time.Now()
	for i, j := range l.Jobs {
		id, err := d.submit(ctx, j.Name, j.NZB)
		if err != nil {
			return fmt.Errorf("submit %s: %w", j.Name, err)
		}
		ids[i] = id
	}
	tracker := newJobTracker(t0, names, ids)
	if dir := os.Getenv("GONZBD_COMPARE_PPROF"); dir != "" && d.name() == "gonzbd" {
		secs := os.Getenv("GONZBD_COMPARE_PPROF_SECONDS")
		if secs == "" {
			secs = "2"
		}
		go captureProfile(ctx, base, secs, filepath.Join(dir, run+".pb.gz"))
	}
	restartAt := restartPlan(sc, len(l.Jobs))
	rec.Params.Restarts = len(restartAt)
	var tEnd time.Time
	lastDone, lastProgress, polls := 0, time.Now(), 0
	deadline := t0.Add(runTimeout)
	for {
		polls++
		st, serr := d.states(ctx, polls%10 == 1)
		now := time.Now()
		if serr == nil {
			doneN := tracker.observe(st, now)
			if doneN > lastDone {
				lastDone, lastProgress = doneN, now
			}
			if doneN == len(ids) {
				tEnd = now
				break
			}
			if len(restartAt) > 0 && doneN >= restartAt[0] {
				restartAt = restartAt[1:]
				rs := time.Now()
				if _, err := dk(ctx, "restart", "-t", "60", run); err != nil {
					return err
				}
				if err := pollUntil(ctx, 5*time.Minute, 500*time.Millisecond, d.name()+" API after restart", func() (bool, error) {
					return d.ready(ctx) == nil, nil
				}); err != nil {
					return err
				}
				rec.Metrics.Restarts++
				rec.Metrics.RestartSeconds += time.Since(rs).Seconds()
				lastProgress = time.Now()
			}
		}
		rec.Load.Max1 = max(rec.Load.Max1, loadAvg()[0])
		if now.After(deadline) {
			err = fmt.Errorf("run did not finish within %s (%d of %d jobs done)", runTimeout, lastDone, len(ids))
			break
		}
		if now.Sub(lastProgress) > stallLimit {
			err = fmt.Errorf("no progress for %s (%d of %d jobs done)", stallLimit, lastDone, len(ids))
			break
		}
		time.Sleep(pollEvery)
	}
	if tEnd.IsZero() {
		tEnd = time.Now()
	}
	// Durable completion: after the client reported the last job complete,
	// flush the data volume's file system and note when that returns. Same
	// command, container image and mount for every client; outside the
	// sampled window and after the wall time was fixed.
	var durable, syncDur float64
	if err == nil {
		ss := time.Now()
		if out, derr := dk(ctx, "exec", syncer, "sync", "-f", syncPath); derr != nil {
			rec.Notes = append(rec.Notes, "durable sync failed: "+derr.Error()+" "+out)
		} else {
			syncDur = time.Since(ss).Seconds()
			durable = time.Since(t0).Seconds()
		}
	}
	time.Sleep(2 * sampleEvery)
	samples, merr := m.stop(ctx)
	if merr != nil {
		return fmt.Errorf("meter: %w", merr)
	}
	tail, terr := stopFastMeter(ctx, fast)
	if terr != nil {
		return fmt.Errorf("meter: %w", terr)
	}
	wall := tEnd.Sub(t0).Seconds()
	restarts, restartSec := rec.Metrics.Restarts, rec.Metrics.RestartSeconds
	rec.Metrics, rec.Samples = reduce(samples, t0.UnixNano()+int64(off), tEnd.UnixNano()+int64(off), wall)
	rec.Metrics.Restarts, rec.Metrics.RestartSeconds = restarts, restartSec
	if dl, cpuAfter, ok := phases(tail, t0.UnixNano()+int64(off), tEnd.UnixNano()+int64(off)); ok {
		rec.Metrics.DownloadSeconds = math.Min(dl, wall)
		rec.Metrics.PostprocessSeconds = wall - rec.Metrics.DownloadSeconds
		rec.Metrics.CPUAfterDownloadSeconds = cpuAfter
	} else {
		rec.Notes = append(rec.Notes, "no download traffic seen by the tail meter: no phase split")
	}
	rec.Metrics.DurableSeconds, rec.Metrics.SyncSeconds = durable, syncDur
	rec.Metrics.OutputMBps = float64(rec.Params.OutputBytes) / wall / 1e6
	ms := lat.snapshot()
	rec.Metrics.APIRequests = len(ms)
	rec.Metrics.APIP50Ms, rec.Metrics.APIP95Ms = percentile(append([]float64(nil), ms...), 0.5), percentile(append([]float64(nil), ms...), 0.95)
	rec.Metrics.APIMaxMs = percentile(append([]float64(nil), ms...), 1)
	rec.Metrics.Jobs = tracker.times()
	if len(l.Jobs) > 1 && sc.ID == "concurrent" {
		rec.Metrics.JobSeconds = tracker.seconds()
	}
	failed := tracker.failures()
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return fmt.Errorf("client reported failure: %s", strings.Join(failed, "; "))
	}
	// What the client itself says about its stages, read after the window.
	if rp, ok := d.(reporter); ok {
		if ct, rerr := rp.report(ctx, ids); rerr != nil {
			rec.Notes = append(rec.Notes, "client stage times not read: "+rerr.Error())
		} else {
			rec.Metrics.Client = &ct
		}
	}

	// ---- verification, outside the window ----
	if _, err := dk(ctx, "stop", "-t", "60", run); err != nil {
		t.Logf("stop %s: %v", run, err)
	}
	var want []corpus.FileExpect
	for _, j := range l.Jobs {
		want = append(want, j.Files...)
	}
	wb, _ := json.Marshal(want)
	out, verr := dkOutIn(ctx, wb, "run", "--rm", "-i", "-v", data+":/data", h.fxImage, "verify", "-dir", "/data/complete")
	if verr != nil {
		return fmt.Errorf("verify: %w", verr)
	}
	if err := json.NewDecoder(bytes.NewReader([]byte(out))).Decode(&rec.Correctness); err != nil {
		return fmt.Errorf("verify output: %w (%s)", err, out)
	}
	if rec.Correctness.Identical {
		rec.Status = results.StatusOK
	} else {
		rec.Status = results.StatusIncorrect
		rec.Error = fmt.Sprintf("output differs from the corpus: %d matched, %d missing, %d different (%s)",
			rec.Correctness.Matched, rec.Correctness.Missing, rec.Correctness.Mismatch, rec.Correctness.Detail)
	}
	return nil
}

func dkOutIn(ctx context.Context, stdin []byte, args ...string) (string, error) {
	return dkIn(ctx, stdin, args...)
}

// restartPlan returns the completed-job counts at which the client container
// is restarted: 1/5, 2/5, 3/5 and 4/5 of the queue (12, 24, 36, 48 of 60).
func restartPlan(sc results.Scenario, jobs int) []int {
	if sc.ID != "queue-restarts" {
		return nil
	}
	var out []int
	for k := 1; k <= 4; k++ {
		out = append(out, max(1, jobs*k/5))
	}
	return out
}

// captureProfile saves a CPU profile of the gonzbd client at base, taken
// while a job runs (GONZBD_COMPARE_PPROF). A failure only costs the profile.
func captureProfile(ctx context.Context, base, seconds, path string) {
	time.Sleep(400 * time.Millisecond)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/debug/pprof/profile?seconds="+seconds, nil) //nolint:gosec // the benchmark client container on loopback
	if err != nil {
		return
	}
	req.Header.Set("X-Api-Key", benchAPIKey)
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // see above
	if err != nil {
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if b, err := io.ReadAll(resp.Body); err == nil && resp.StatusCode == http.StatusOK {
		_ = os.WriteFile(path, b, 0o644) //nolint:gosec // local diagnostics
	}
}
