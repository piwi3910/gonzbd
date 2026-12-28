package results

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SchemaVersion is the version of the raw run JSON. Version 2 adds the
// per-job completion times (Metrics.Jobs) and the disk counters of the client
// cgroup (Metrics.DiskWriteBytes, Sample.WBytes and friends); version 1 files
// stay readable and render as before. Version 3 adds Limits.DataTmpfs (the
// data directories were on a tmpfs of that size) and Metrics.PeakShmemMiB.
// Version 4 adds Metrics.DurableSeconds and Metrics.SyncSeconds (time until the
// output is on disk); older files have neither and render as an em dash.
//
// Version 5 splits the window at the end of the download (Metrics.DownloadSeconds,
// PostprocessSeconds, CPUAfterDownloadSeconds, measured by the harness from the
// client container's network counter) and records what each client reports
// itself about its stages (Metrics.Client, secondary). Older files have none of
// these and render as an em dash. It also adds the scenarios par2-verify,
// par2-repair-heavy, zip-extract and 7z-extract.
const SchemaVersion = 5

// MinSchemaVersion is the oldest raw run JSON that is still accepted.
const MinSchemaVersion = 1

// Run statuses.
const (
	StatusOK        = "ok"        // finished, output byte-identical to the corpus
	StatusIncorrect = "incorrect" // finished, output differs from the corpus
	StatusFailed    = "failed"    // the client reported failure, or did not finish
)

// Run is the raw record of one scenario, one client, one repetition. One file
// per run is committed under docs/benchmarks/results/<date>/.
type Run struct {
	Schema   int    `json:"schema"`
	Scenario string `json:"scenario"`
	Client   string `json:"client"`
	// Run is the 1-based repetition; Position is where the client ran within
	// the round (0 = first). Order alternates between repetitions.
	Run      int `json:"run"`
	Position int `json:"position"`

	Status string   `json:"status"`
	Error  string   `json:"error,omitempty"`
	Notes  []string `json:"notes,omitempty"`

	Method     Method     `json:"method"`
	Hardware   Hardware   `json:"hardware"`
	Software   Software   `json:"software"`
	ClientInfo ClientInfo `json:"client_info"`
	Limits     Limits     `json:"limits"`
	Params     Params     `json:"params"`
	Load       Load       `json:"load"`

	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`

	Metrics     Metrics     `json:"metrics"`
	Correctness Correctness `json:"correctness"`
	Samples     []Sample    `json:"samples,omitempty"`
}

// Method names the measurement procedure the run followed.
type Method struct {
	Name     string `json:"name"`      // "test/compare"
	Version  string `json:"version"`   // harness revision (git SHA of the repository)
	Document string `json:"document"`  // where the method is written down
	PollMs   int    `json:"poll_ms"`   // completion polling interval
	SampleMs int    `json:"sample_ms"` // resource sampling interval
}

// Hardware describes the machine and the Docker engine the run executed on.
type Hardware struct {
	Host           string `json:"host"` // model identifier
	CPUModel       string `json:"cpu_model"`
	Cores          int    `json:"cores"`
	RAMBytes       int64  `json:"ram_bytes"`
	Disk           string `json:"disk"`
	OS             string `json:"os"`
	Arch           string `json:"arch"`
	DockerVM       bool   `json:"docker_vm"` // containers run in a VM (Docker Desktop)
	DockerCPUs     int    `json:"docker_cpus"`
	DockerMemBytes int64  `json:"docker_mem_bytes"`
	DockerKernel   string `json:"docker_kernel"`
}

// Software is the Docker version and the images of the fixtures and the meter.
type Software struct {
	Docker          string `json:"docker"`
	Go              string `json:"go"`
	FixturesImage   string `json:"fixtures_image"`
	MeterImage      string `json:"meter_image"`
	GonzoCommit     string `json:"gonzo_commit"`
	ContainerNet    string `json:"container_net"`
	HarnessSettings string `json:"harness_settings,omitempty"`
}

// ClientInfo identifies the client under test and how it was configured.
type ClientInfo struct {
	Version  string            `json:"version"`
	Image    string            `json:"image"`
	Digest   string            `json:"digest"`
	Settings map[string]string `json:"settings"`
}

// Limits are the resources of the client container.
type Limits struct {
	CPUs      float64 `json:"cpus"`
	MemoryMiB int     `json:"memory_mib"`
	Storage   string  `json:"storage"`
	// DataTmpfs is the size (as given to GONZO_COMPARE_DATA_TMPFS, e.g.
	// "12g") of the tmpfs the client's data directories were on, or empty when
	// they were on a Docker volume (schema 3). The container's memory limit
	// was raised by this size, because tmpfs pages are charged to its cgroup.
	DataTmpfs string `json:"data_tmpfs,omitempty"`
}

// OnTmpfs reports whether the run's data directories were on a tmpfs.
func (r Run) OnTmpfs() bool { return r.Limits.DataTmpfs != "" }

// Params are the scenario parameters the fixtures server reported.
type Params struct {
	Seed        int64      `json:"seed"`
	Scale       float64    `json:"scale"`
	Fingerprint string     `json:"fingerprint"` // SHA-256 over the NZBs
	Jobs        int        `json:"jobs"`
	Files       int        `json:"files"`
	OutputBytes int64      `json:"output_bytes"` // size of the expected output
	PostedBytes int64      `json:"posted_bytes"` // decoded size of every posted file
	Providers   []Provider `json:"providers"`
	Restarts    int        `json:"restarts,omitempty"`
}

// Provider is one NNTP server of the fixtures.
type Provider struct {
	Name            string  `json:"name"`
	Port            int     `json:"port"`
	MaxConns        int     `json:"max_conns"`
	LatencyMs       int     `json:"latency_ms"`
	Level           int     `json:"level"` // 0 = primary, 1 = fallback
	MissingFraction float64 `json:"missing_fraction,omitempty"`
}

// Load is the host load average (1, 5 and 15 minutes) at the start and at
// the end of the run, and the highest 1-minute figure seen in between.
type Load struct {
	Start [3]float64 `json:"start"`
	End   [3]float64 `json:"end"`
	Max1  float64    `json:"max_1m"`
}

// Metrics are the measurements of one run. The window runs from the moment the
// first job is submitted to the moment the last one is reported completed
// (and published) by the client's own API.
type Metrics struct {
	WallSeconds float64 `json:"wall_seconds"`
	// DurableSeconds (schema 4) is the time from the first submit until the
	// data was on disk: after the last job was reported completed, the
	// harness ran `sync -f` on the data volume (the same command, in the same
	// kind of container, for every client) and this is when it returned.
	// SyncSeconds is how long that sync took. Both are 0 when not measured.
	// WallSeconds is unchanged and stays the reported completion.
	DurableSeconds float64 `json:"durable_seconds,omitempty"`
	SyncSeconds    float64 `json:"sync_seconds,omitempty"`
	// DownloadSeconds (schema 5) is the time from the first submit until the
	// client container's network counter last showed download traffic (the
	// last interval of the tail meter, every 50 ms, that received 16 KiB or
	// more); PostprocessSeconds is WallSeconds minus that: everything after
	// the last received byte until the client reported the last job
	// completed (verify, repair, unpack, publish, and the polling interval).
	// CPUAfterDownloadSeconds is the cgroup cpu time used in that part. All
	// three are measured by the harness the same way for every client; the
	// split is the same for every scenario, including those with several
	// jobs, where it is for the run as a whole.
	DownloadSeconds         float64 `json:"download_seconds,omitempty"`
	PostprocessSeconds      float64 `json:"postprocess_seconds,omitempty"`
	CPUAfterDownloadSeconds float64 `json:"cpu_after_download_seconds,omitempty"`
	// Client is what the client's own API reports about its stages, summed
	// over the jobs of the run (schema 5); nil when it could not be read. It
	// is secondary: the clients measure in whole seconds (SABnzbd, NZBGet) and
	// each starts and stops its stage clocks at its own points.
	Client *ClientTimes `json:"client_reported,omitempty"`
	// OutputMBps is the size of the expected output over the wall time (10^6
	// bytes per second).
	OutputMBps  float64 `json:"output_mbps"`
	AvgNetMBps  float64 `json:"avg_net_mbps"`  // bytes the client container received, over the wall time
	PeakNetMBps float64 `json:"peak_net_mbps"` // highest rate over a sampling interval of about a second
	NetRxBytes  int64   `json:"net_rx_bytes"`
	CPUSeconds  float64 `json:"cpu_seconds"` // cgroup cpu usage (user + system) of the container
	// PeakMemMiB is the highest anonymous memory (heap, stacks; no page cache)
	// of the container cgroup between samples. PeakWorkingSetMiB is current
	// usage minus inactive file cache, as `docker stats` shows it.
	PeakMemMiB        float64 `json:"peak_mem_mib"`
	PeakWorkingSetMiB float64 `json:"peak_working_set_mib"`
	// PeakShmemMiB is the highest shmem (tmpfs pages) charged to the cgroup
	// (schema 3). PeakWorkingSetMiB includes it; PeakMemMiB does not.
	PeakShmemMiB     float64 `json:"peak_shmem_mib,omitempty"`
	ThrottledSeconds float64 `json:"throttled_seconds"`
	APIP50Ms         float64 `json:"api_p50_ms"`
	APIP95Ms         float64 `json:"api_p95_ms"`
	APIMaxMs         float64 `json:"api_max_ms"`
	APIRequests      int     `json:"api_requests"`
	// JobSeconds is when each job was reported completed, from the submit of
	// the first job, in submit order (concurrent scenario).
	JobSeconds []float64 `json:"job_seconds,omitempty"`
	// Jobs is the completion time of every job of the run (schema 2), in
	// submit order, each with the corpus name of the job.
	Jobs []JobTime `json:"jobs,omitempty"`
	// DiskReadBytes, DiskWriteBytes and DiskWriteIOs are the io.stat
	// counters (rbytes, wbytes, wios) of the client container's cgroup over
	// the window, summed over devices (schema 2). They count bytes and
	// operations the cgroup issued to block devices; they are not a count of
	// fsync or sync calls and exclude writes still sitting in the page cache.
	DiskReadBytes  int64 `json:"disk_read_bytes,omitempty"`
	DiskWriteBytes int64 `json:"disk_write_bytes,omitempty"`
	DiskWriteIOs   int64 `json:"disk_write_ios,omitempty"`
	// Restarts and RestartSeconds: number of container restarts and the time
	// they took from `docker restart` until the API answered again.
	Restarts       int     `json:"restarts,omitempty"`
	RestartSeconds float64 `json:"restart_seconds,omitempty"`
}

// ClientTimes are the stage durations a client reports in its own history, in
// seconds, summed over the jobs of a run. A nil field is one the client does
// not report (or reports in a form that could not be read).
type ClientTimes struct {
	Source             string   `json:"source"` // where the figures come from
	DownloadSeconds    *float64 `json:"download_seconds,omitempty"`
	PostprocessSeconds *float64 `json:"postprocess_seconds,omitempty"`
	VerifySeconds      *float64 `json:"verify_seconds,omitempty"`
	RepairSeconds      *float64 `json:"repair_seconds,omitempty"`
	UnpackSeconds      *float64 `json:"unpack_seconds,omitempty"`
}

// HasPhases reports whether the run carries the harness-measured split
// (schema 5 and a download time).
func (r Run) HasPhases() bool { return r.Schema >= 5 && r.Metrics.DownloadSeconds > 0 }

// JobTime is when one job was reported completed by the client's own API,
// in seconds from the submit of the first job of the run.
type JobTime struct {
	Name    string  `json:"name"` // corpus name of the job
	Seconds float64 `json:"seconds"`
	Failed  bool    `json:"failed,omitempty"` // the client reported the job as failed
}

// Correctness is the comparison of the published output with the corpus.
type Correctness struct {
	Checked   int    `json:"checked"`           // files expected
	Matched   int    `json:"matched"`           // present with the right size and SHA-256
	Renamed   int    `json:"renamed,omitempty"` // matched under another name (counted in Matched)
	Missing   int    `json:"missing"`
	Mismatch  int    `json:"mismatch"`
	Extra     int    `json:"extra"` // files in the output that are not in the corpus (archives, PAR2, ...)
	Identical bool   `json:"identical"`
	Detail    string `json:"detail,omitempty"`
}

// Sample is one resource reading, seconds from the start of the window.
type Sample struct {
	T       float64 `json:"t"`
	RxBytes int64   `json:"rx"`
	CPUSec  float64 `json:"cpu"`
	MemMiB  float64 `json:"mem"`
	// Cumulative cgroup io.stat counters since the start of the window,
	// summed over devices (schema 2): bytes written, write operations and
	// bytes read. Block-device writes, not fsync bytes.
	WBytes int64 `json:"wbytes,omitempty"`
	WIOs   int64 `json:"wios,omitempty"`
	RBytes int64 `json:"rbytes,omitempty"`
}

// File returns the file name of the run's JSON.
func (r Run) File() string {
	return fmt.Sprintf("%s__%s__run%d.json", r.Scenario, r.Client, r.Run)
}

// Save writes the run into dir.
func (r Run) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // published benchmark data
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, r.File()), append(b, '\n'), 0o644) //nolint:gosec // published benchmark data
}

// Validate reports every missing piece of metadata, so a result can be traced
// to the method, hardware, version and parameters it came from.
func (r Run) Validate() error {
	var errs []error
	add := func(cond bool, format string, a ...any) {
		if cond {
			errs = append(errs, fmt.Errorf(format, a...))
		}
	}
	add(r.Schema < MinSchemaVersion || r.Schema > SchemaVersion, "schema %d, want %d to %d", r.Schema, MinSchemaVersion, SchemaVersion)
	_, known := Find(r.Scenario)
	add(!known, "unknown scenario %q", r.Scenario)
	add(!contains(Clients, r.Client), "unknown client %q", r.Client)
	add(r.Run < 1, "run number %d", r.Run)
	add(r.Status != StatusOK && r.Status != StatusIncorrect && r.Status != StatusFailed, "status %q", r.Status)
	add(r.Method.Name == "" || r.Method.Version == "" || r.Method.Document == "", "method metadata incomplete")
	add(r.Hardware.CPUModel == "" || r.Hardware.Cores < 1 || r.Hardware.RAMBytes < 1 || r.Hardware.Disk == "" || r.Hardware.OS == "" || r.Hardware.Host == "", "hardware metadata incomplete")
	add(r.Software.Docker == "" || r.Software.FixturesImage == "", "software metadata incomplete")
	add(r.ClientInfo.Version == "" || r.ClientInfo.Image == "" || r.ClientInfo.Digest == "", "client version, image or digest missing")
	add(len(r.ClientInfo.Settings) == 0, "client settings missing")
	add(r.Limits.CPUs <= 0 || r.Limits.MemoryMiB <= 0 || r.Limits.Storage == "", "container limits missing")
	add(r.Params.Seed == 0 || r.Params.Fingerprint == "" || r.Params.Jobs < 1 || len(r.Params.Providers) == 0, "scenario parameters missing")
	add(r.StartedAt.IsZero() || r.FinishedAt.IsZero(), "timestamps missing")
	add(r.Load.Start[0] == 0 && r.Load.Start[1] == 0 && r.Load.End[0] == 0 && r.Load.End[1] == 0, "load average missing")
	if r.Status != StatusFailed {
		add(r.Metrics.WallSeconds <= 0, "wall time missing")
		add(r.Schema >= 4 && r.Metrics.DurableSeconds < r.Metrics.WallSeconds, "durable time missing or below the wall time")
		add(r.Schema >= 5 && (r.Metrics.DownloadSeconds <= 0 || r.Metrics.DownloadSeconds > r.Metrics.WallSeconds), "download time missing or beyond the wall time")
		add(r.Correctness.Checked < 1, "correctness check missing")
	}
	return errors.Join(errs...)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// LatestDir returns the newest dated directory under root (names sort as
// dates), or "" when there is none. A directory with a SET file is a secondary
// set with its own page and is not the main one.
func LatestDir(root string) (string, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range ents {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			if s, ok := ReadSet(filepath.Join(root, e.Name())); ok && !s.Main {
				continue
			}
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return "", nil
	}
	sort.Strings(names)
	return filepath.Join(root, names[len(names)-1]), nil
}

// SetInfo describes a secondary result set: a directory of raw runs that is
// reported on its own page next to the main report, and does not replace it.
// The directory holds a SET file of "key: value" lines: page (file name under
// the benchmark directory, required), title, notes (hand-written observations,
// default <page>-notes.md), intro (one paragraph shown first), omit (scenario
// ids this set did not run, comma-separated), main ("yes" makes the set the
// main report, README.md, instead of a secondary page: it then needs no page,
// and its notes default to notes.md). A main set must sort newest among the
// directories that are not secondary sets.
type SetInfo struct {
	Page, Title, Notes, Intro string
	Omit                      []string
	Main                      bool
}

// ReadSet reads the SET file of dir. ok is false when dir has none (it is a
// main set) or the file names no page.
func ReadSet(dir string) (SetInfo, bool) {
	b, err := os.ReadFile(filepath.Join(dir, "SET")) //nolint:gosec // documentation path
	if err != nil {
		return SetInfo{}, false
	}
	var s SetInfo
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "page":
			s.Page = v
		case "title":
			s.Title = v
		case "notes":
			s.Notes = v
		case "intro":
			s.Intro = v
		case "main":
			s.Main = v == "yes" || v == "true"
		case "omit":
			for _, o := range strings.Split(v, ",") {
				if o = strings.TrimSpace(o); o != "" {
					s.Omit = append(s.Omit, o)
				}
			}
		}
	}
	if s.Main {
		s.Page = "README.md"
		if s.Notes == "" {
			s.Notes = "notes.md"
		}
		return s, true
	}
	if s.Page == "" {
		return SetInfo{}, false
	}
	if s.Notes == "" {
		s.Notes = strings.TrimSuffix(s.Page, ".md") + "-notes.md"
	}
	return s, true
}

// MainSet reads the SET file of the main directory (see LatestDir). ok is
// false when the main directory has none, which is the plain case.
func MainSet(root string) (SetInfo, bool) {
	dir, err := LatestDir(root)
	if err != nil || dir == "" {
		return SetInfo{}, false
	}
	s, ok := ReadSet(dir)
	return s, ok && s.Main
}

// SecondarySets returns the directories under root that hold a SET file, with
// their descriptions, in name order.
func SecondarySets(root string) (dirs []string, sets []SetInfo, err error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if s, ok := ReadSet(filepath.Join(root, e.Name())); ok && !s.Main {
			dirs = append(dirs, filepath.Join(root, e.Name()))
			sets = append(sets, s)
		}
	}
	return dirs, sets, nil
}

// LoadDir reads every *.json run in dir, sorted by scenario, client and run.
func LoadDir(dir string) ([]Run, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var runs []Run
	for _, f := range files {
		b, err := os.ReadFile(f) //nolint:gosec // path from Glob over the results directory
		if err != nil {
			return nil, err
		}
		b, legacy := normalizeLegacy(b)
		var r Run
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		want := r.File()
		if legacy {
			want = legacyFileName(want)
		}
		if filepath.Base(f) != want {
			return nil, fmt.Errorf("%s: file name does not match its content (%s)", f, want)
		}
		runs = append(runs, r)
	}
	sort.Slice(runs, func(i, j int) bool {
		a, b := runs[i], runs[j]
		if a.Scenario != b.Scenario {
			return a.Scenario < b.Scenario
		}
		if a.Client != b.Client {
			return a.Client < b.Client
		}
		return a.Run < b.Run
	})
	return runs, nil
}

// Missing returns "scenario/client" for every combination of the catalogue
// that has no run in runs.
func Missing(runs []Run, omit ...string) []string {
	have := map[string]bool{}
	for _, r := range runs {
		have[r.Scenario+"/"+r.Client] = true
	}
	var out []string
	for _, s := range Applicable(runs, omit...) {
		for _, c := range Clients {
			if !have[s.ID+"/"+c] {
				out = append(out, s.ID+"/"+c)
			}
		}
	}
	return out
}
