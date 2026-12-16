// Package results is the schema of the comparative benchmark (GONZBD-97): the
// scenario catalogue, the raw per-run JSON, its validation and the statistics
// the report is built from. The harness writes it, the report generator and
// TestBenchmarkReportComplete read it.
package results

// Clients lists the downloaders compared, in report order.
var Clients = []string{"gonzbd", "sabnzbd", "nzbget"}

// Section17 lists the benchmark bullets of spec section 17 ("Benchmark against
// SABnzbd and NZBGet ... Include:") in the order the spec gives them.
var Section17 = []string{
	"Healthy downloads with no repair",
	"Downloads with missing articles and alternate-server fallback",
	"Repair-heavy and extraction-heavy jobs",
	"Multiple providers and high-latency connections",
	"Slow storage, fast local storage, and constrained container resources",
	"Concurrent downloading and post-processing",
	"Large queues and repeated restarts",
}

// Scenario is one benchmark scenario. Sizes are the defaults of the fixtures
// server (test/compare/corpus); the exact figures of a run are in its JSON.
type Scenario struct {
	ID      string
	Title   string
	Section int    // index into Section17
	Corpus  string // what is posted
	Setup   string // what differs from the baseline setup
	// CPUs and MemoryMiB are the client container limits (0 = the defaults).
	CPUs      float64
	MemoryMiB int
	// SlowStorage limits the write bandwidth of the client's download volume
	// (docker run --device-write-bps, see the method section).
	SlowStorage bool
	// Since is the schema version that introduced the scenario (0 = always
	// there). Results written under an older schema have no run of it, which
	// is not a gap: Applicable leaves it out for them.
	Since int
	// PostProcessing marks the scenarios whose point is a post-processing step;
	// the report's Post-processing section lists these.
	PostProcessing bool
	// Unsupported names the clients that cannot do what the scenario asks, with
	// the reason. The harness still runs them (the output is then reported as
	// incorrect, which is what a user would get) and notes the reason on the
	// run; nothing is installed or configured for them to make up for it.
	Unsupported map[string]string
}

// Default container limits of every scenario that does not constrain them.
const (
	DefaultCPUs      = 4
	DefaultMemoryMiB = 2048
)

// Scenarios is the catalogue. "Fast local storage" of section 17 is the
// healthy scenario (Docker volume on the VM disk); "slow-storage" repeats a
// healthy download on a write-throttled Docker volume.
var Scenarios = []Scenario{
	{ID: "healthy", Title: "Healthy download, no repair", Section: 0,
		Corpus: "10 files, 2 GiB, no PAR2", Setup: "1 provider, 20 connections"},
	{ID: "large-file", Title: "One large file", Section: 0,
		Corpus: "1 file, 4 GiB, no PAR2", Setup: "1 provider, 20 connections"},
	{ID: "many-small", Title: "Many small files", Section: 0,
		Corpus: "2000 files of 128 KiB (one article each), 256 MiB, no PAR2", Setup: "1 provider, 20 connections"},
	{ID: "missing-fallback", Title: "Missing articles, fallback server", Section: 1,
		Corpus: "10 files, 1 GiB, no PAR2; the primary lacks 5% of the articles", Setup: "primary 20 connections, fallback 20 connections (complete)"},
	{ID: "par2-repair", Title: "PAR2 repair", Section: 2,
		Corpus: "8 files, 512 MiB, 10% PAR2 recovery in 4 volumes; 4% of the data articles missing on every server", Setup: "1 provider, 20 connections", PostProcessing: true},
	{ID: "rar-extract", Title: "RAR extraction", Section: 2,
		Corpus: "RAR5 set of 3 files (512 MiB) in 8 stored volumes, intact PAR2 (5%)", Setup: "1 provider, 20 connections", PostProcessing: true},
	{ID: "obfuscated-rar", Title: "Obfuscated RAR extraction", Section: 2,
		Corpus: "the rar-extract set posted under random 32-hex names; the PAR2 files carry the real names", Setup: "1 provider, 20 connections", PostProcessing: true},
	{ID: "par2-verify", Title: "PAR2 verify, intact release", Section: 2, Since: 5, PostProcessing: true,
		Corpus: "8 files, 1 GiB, 10% PAR2 recovery in 4 volumes; nothing missing, so only verification runs", Setup: "1 provider, 20 connections"},
	{ID: "par2-repair-heavy", Title: "PAR2 repair, heavy damage", Section: 2, Since: 5, PostProcessing: true,
		Corpus: "8 files, 1 GiB, 10% PAR2 recovery in 4 volumes; 6% of the data articles missing on every server", Setup: "1 provider, 20 connections"},
	{ID: "zip-extract", Title: "ZIP extraction", Section: 2, Since: 5, PostProcessing: true,
		Corpus: "one zip of 3 files (1 GiB; two random files stored, one text file deflated), intact PAR2 (5%)", Setup: "1 provider, 20 connections",
		Unsupported: map[string]string{"nzbget": "NZBGet 26.3 unpacks RAR and 7z archives only; its log says \"Nothing to unpack\" and the .zip is published unextracted"}},
	{ID: "7z-extract", Title: "7z extraction", Section: 2, Since: 5, PostProcessing: true,
		Corpus: "one 7z of 3 files (1 GiB, copy method, no compression), intact PAR2 (5%)", Setup: "1 provider, 20 connections"},
	{ID: "multi-provider", Title: "Two providers", Section: 3,
		Corpus: "10 files, 2 GiB, no PAR2, complete on both providers", Setup: "provider A 10 connections, provider B 10 connections and 20 ms latency, same priority"},
	{ID: "high-latency", Title: "High latency", Section: 3,
		Corpus: "10 files, 512 MiB, no PAR2", Setup: "1 provider, 20 connections, 80 ms per response"},
	{ID: "slow-storage", Title: "Slow storage", Section: 4,
		Corpus: "10 files, 1 GiB, no PAR2", Setup: "1 provider, 20 connections; writes to the download volume limited to 50 MB/s", SlowStorage: true},
	{ID: "constrained", Title: "Constrained container", Section: 4,
		Corpus: "10 files, 1 GiB, no PAR2", Setup: "1 provider, 20 connections; 1 CPU and 512 MiB memory", CPUs: 1, MemoryMiB: 512},
	{ID: "concurrent", Title: "Download while post-processing", Section: 5,
		Corpus: "job A: RAR5 set 256 MiB with PAR2; job B: 10 files, 1 GiB; A is submitted first", Setup: "1 provider, 20 connections"},
	{ID: "queue-restarts", Title: "Large queue with restarts", Section: 6,
		Corpus: "60 jobs of one 4 MiB file each, submitted at once", Setup: "1 provider, 20 connections; the client container is restarted (docker restart, SIGTERM) after 12, 24, 36 and 48 jobs completed"},
}

// Find returns the scenario with the given id.
func Find(id string) (Scenario, bool) {
	for _, s := range Scenarios {
		if s.ID == id {
			return s, true
		}
	}
	return Scenario{}, false
}

// Limits returns the CPU and memory limits of the scenario's client container.
func (s Scenario) Limits() (cpus float64, memMiB int) {
	cpus, memMiB = s.CPUs, s.MemoryMiB
	if cpus == 0 {
		cpus = DefaultCPUs
	}
	if memMiB == 0 {
		memMiB = DefaultMemoryMiB
	}
	return cpus, memMiB
}

// Applicable returns the scenarios the runs can be expected to cover: all of
// them, except those introduced after the newest schema of any run (a result
// directory written before a scenario existed does not lack it), and except
// the omitted ones (a set that could not run a scenario on its storage says so
// in its SET file).
func Applicable(runs []Run, omit ...string) []Scenario {
	newest := 0
	for _, r := range runs {
		newest = max(newest, r.Schema)
	}
	var out []Scenario
	for _, s := range Scenarios {
		if s.Since <= newest && !contains(omit, s.ID) {
			out = append(out, s)
		}
	}
	return out
}
