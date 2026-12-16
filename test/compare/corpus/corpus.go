// Package corpus builds the releases of the comparative benchmark
// (GONZBD-97) and describes how the fixtures server posts them: which
// providers exist, which articles each lacks, and what the output of a correct
// download looks like. Everything is deterministic in the seed, so a run is
// identified by its NZB fingerprint.
package corpus

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/test/compare/results"
)

// Seed is the corpus seed of the published runs.
const Seed int64 = 1

const (
	mib = 1 << 20
	// Connections is the connection allowance of one provider; every client is
	// configured with exactly this many connections per provider entry.
	Connections = 20
	// ArticleSize is the payload of one article (the nntptest default).
	ArticleSize = nntptest.DefaultArticleSize
)

// FileExpect is one file a correct download publishes.
type FileExpect struct {
	Path   string `json:"path"` // relative to the job directory
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Job is one NZB of a scenario.
type Job struct {
	Name        string       `json:"name"`
	NZB         []byte       `json:"nzb"`
	Files       []FileExpect `json:"files"`
	PostedBytes int64        `json:"posted_bytes"` // decoded size of every posted file
	OutputBytes int64        `json:"output_bytes"` // size of Files
}

// Loaded is what the fixtures server returns for a scenario.
type Loaded struct {
	Scenario    string             `json:"scenario"`
	Seed        int64              `json:"seed"`
	Scale       float64            `json:"scale"`
	Fingerprint string             `json:"fingerprint"`
	Providers   []results.Provider `json:"providers"`
	Jobs        []Job              `json:"jobs"`
}

// Built is a scenario ready to serve.
type Built struct {
	Loaded
	// Articles holds pre-generated articles; Funcs compose the rest on request.
	Articles map[string][]byte
	Funcs    []func(id string) ([]byte, bool)
	// Missing is the set of ids each provider (by index) answers 430 for.
	Missing []map[string]bool
	Latency []time.Duration
}

// Article looks an article up across the sources.
func (b *Built) Article(id string) ([]byte, bool) {
	if a, ok := b.Articles[id]; ok {
		return a, true
	}
	for _, f := range b.Funcs {
		if a, ok := f(id); ok {
			return a, true
		}
	}
	return nil, false
}

// Build generates the scenario's corpus. scale shrinks or grows every size
// (1 = the published sizes); a smaller scale is for smoke tests.
func Build(id string, seed int64, scale float64) (*Built, error) {
	if scale <= 0 {
		scale = 1
	}
	b := &Built{Loaded: Loaded{Scenario: id, Seed: seed, Scale: scale}, Articles: map[string][]byte{}}
	one := func(name string, lat time.Duration, conns int) {
		b.Providers = append(b.Providers, results.Provider{Name: name, Port: 1119 + len(b.Providers), MaxConns: conns, LatencyMs: int(lat / time.Millisecond)})
		b.Missing = append(b.Missing, nil)
		b.Latency = append(b.Latency, lat)
	}
	sz := func(mb int) int { return max(int(float64(mb)*scale*mib), 1<<20) }

	switch id {
	case "healthy":
		one("fixtures", 0, Connections)
		b.streamed("bench.healthy", seed, 10, sz(2048))
	case "large-file":
		one("fixtures", 0, Connections)
		b.streamed("bench.large", seed, 1, sz(4096))
	case "many-small":
		one("fixtures", 0, Connections)
		n := max(int(2000*scale), 10)
		b.streamedFiles("bench.small", seed, n, 128<<10)
	case "missing-fallback":
		one("primary", 0, Connections)
		one("fallback", 0, Connections)
		b.Providers[1].Level = 1
		b.Providers[0].MissingFraction = 0.05
		r := b.streamed("bench.fallback", seed, 10, sz(1024))
		b.Missing[0] = dropStreamed(r, seed, 0.05)
	case "par2-repair":
		one("fixtures", 0, Connections)
		if err := b.par2Release("bench.repair", seed, 8, sz(512), 0.04); err != nil {
			return nil, err
		}
	case "par2-verify":
		// The par2-repair release without damage: every article is there, so
		// only verification runs.
		one("fixtures", 0, Connections)
		if err := b.par2Release("bench.verify", seed, 8, sz(1024), 0); err != nil {
			return nil, err
		}
	case "par2-repair-heavy":
		one("fixtures", 0, Connections)
		if err := b.par2Release("bench.heavy", seed, 8, sz(1024), 0.06); err != nil {
			return nil, err
		}
	case "zip-extract", "7z-extract":
		one("fixtures", 0, Connections)
		if err := b.archiveRelease("bench."+id, seed, sz(1024), id); err != nil {
			return nil, err
		}
	case "rar-extract", "obfuscated-rar":
		one("fixtures", 0, Connections)
		if err := b.rarRelease("bench.rar", seed, sz(512), 8, id == "obfuscated-rar"); err != nil {
			return nil, err
		}
	case "multi-provider":
		one("provider-a", 0, Connections/2)
		one("provider-b", 20*time.Millisecond, Connections/2)
		b.streamed("bench.multi", seed, 10, sz(2048))
	case "high-latency":
		one("fixtures", 80*time.Millisecond, Connections)
		b.streamed("bench.latency", seed, 10, sz(512))
	case "slow-storage", "constrained":
		one("fixtures", 0, Connections)
		b.streamed("bench."+id, seed, 10, sz(1024))
	case "concurrent":
		one("fixtures", 0, Connections)
		if err := b.rarRelease("bench.concurrent.a", seed, sz(256), 6, false); err != nil {
			return nil, err
		}
		b.streamed("bench.concurrent.b", seed+1, 10, sz(1024))
	case "queue-restarts":
		one("fixtures", 0, Connections)
		n := max(int(60*scale), 6)
		for i := 1; i <= n; i++ {
			b.streamedNamed(fmt.Sprintf("bench.q%03d", i), seed+int64(i), []string{fmt.Sprintf("q%03d.bin", i)}, []int{4 * mib}, 2)
		}
	default:
		return nil, fmt.Errorf("corpus: unknown scenario %q", id)
	}
	b.fingerprint()
	return b, nil
}

func (b *Built) fingerprint() {
	h := sha256.New()
	names := make([]string, len(b.Jobs))
	byName := map[string]Job{}
	for i, j := range b.Jobs {
		names[i] = j.Name
		byName[j.Name] = j
	}
	sort.Strings(names)
	for _, n := range names {
		_, _ = h.Write([]byte(n))
		_, _ = h.Write(byName[n].NZB)
	}
	b.Fingerprint = hex.EncodeToString(h.Sum(nil))
}

// streamed posts files of equal size (total split over n files) as a
// StreamedRelease (the payload of every article is one of 16 seeded blocks).
func (b *Built) streamed(name string, seed int64, n, total int) *nntptest.StreamedRelease {
	names := make([]string, n)
	sizes := make([]int, n)
	for i := range n {
		names[i] = fmt.Sprintf("%s.%02d.bin", name, i+1)
		sizes[i] = total / n
	}
	return b.streamedNamed(name, seed, names, sizes, 0)
}

func (b *Built) streamedFiles(name string, seed int64, n, size int) {
	names := make([]string, n)
	sizes := make([]int, n)
	for i := range n {
		names[i] = fmt.Sprintf("f%04d.bin", i+1)
		sizes[i] = size
	}
	b.streamedNamed(name, seed, names, sizes, 0)
}

func (b *Built) streamedNamed(name string, seed int64, names []string, sizes []int, templates int) *nntptest.StreamedRelease {
	spec := nntptest.ReleaseSpec{Name: name, ArticleSize: ArticleSize}
	for i, n := range names {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: n, Size: sizes[i]})
	}
	r := nntptest.NewStreamedRelease(seed, spec, templates)
	job := Job{Name: name, NZB: r.NZB}
	for i, f := range spec.Files {
		sum := r.SHA256(i)
		job.Files = append(job.Files, FileExpect{Path: f.Name, Size: int64(f.Size), SHA256: hex.EncodeToString(sum[:])})
		job.OutputBytes += int64(f.Size)
	}
	job.PostedBytes = job.OutputBytes
	b.Jobs = append(b.Jobs, job)
	b.Funcs = append(b.Funcs, r.Article)
	return r
}

// dropStreamed chooses a fraction of the articles of r by a hash of the id
// (the same articles on every run).
func dropStreamed(r *nntptest.StreamedRelease, seed int64, fraction float64) map[string]bool {
	out := map[string]bool{}
	for i := range r.Files() {
		for p := 1; p <= r.Parts(i); p++ {
			id := r.ID(i, p)
			h := fnv.New64a()
			_ = binary.Write(h, binary.LittleEndian, seed)
			_, _ = h.Write([]byte(id))
			if float64(h.Sum64()%1_000_000)/1_000_000 < fraction {
				out[id] = true
			}
		}
	}
	return out
}

// randomFile returns n seeded random bytes.
func randomFile(seed int64, label string, n int) []byte {
	var sb [8]byte
	binary.LittleEndian.PutUint64(sb[:], uint64(seed)) //nolint:gosec // bit pattern reuse is intended
	rng := rand.NewChaCha8(sha256.Sum256(append([]byte(label), sb[:]...)))
	b := make([]byte, n)
	_, _ = rng.Read(b)
	return b
}

func (b *Built) addRelease(rel nntptest.Release, name string, expect []FileExpect, posted int64) {
	var out int64
	for _, e := range expect {
		out += e.Size
	}
	b.Jobs = append(b.Jobs, Job{Name: name, NZB: rel.NZB, Files: expect, PostedBytes: posted, OutputBytes: out})
	for id, a := range rel.Articles {
		b.Articles[id] = a
	}
}

func expectOf(files []nntptest.ReleaseFile, names ...string) []FileExpect {
	var out []FileExpect
	for _, f := range files {
		keep := len(names) == 0
		for _, n := range names {
			keep = keep || n == f.Name
		}
		if !keep {
			continue
		}
		sum := sha256.Sum256(f.Data)
		out = append(out, FileExpect{Path: f.Name, Size: int64(len(f.Data)), SHA256: hex.EncodeToString(sum[:])})
	}
	return out
}

func postedSize(files []nntptest.ReleaseFile) int64 {
	var n int64
	for _, f := range files {
		n += int64(len(f.Data))
	}
	return n
}

// par2Release posts n data files of about total bytes with a 10% PAR2 set and
// withholds missing (a fraction) of the data articles from every provider, so
// the set must be repaired. The slice size equals the article size, so one
// lost article damages one slice.
func (b *Built) par2Release(name string, seed int64, n, total int, missing float64) error {
	spec := nntptest.ReleaseSpec{Name: name, ArticleSize: ArticleSize}
	var data []string
	for i := range n {
		fn := fmt.Sprintf("%s.%02d.bin", name, i+1)
		data = append(data, fn)
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: fn, Size: total / n})
	}
	rel, err := nntptest.ReleaseWithPar2(seed, spec, nntptest.Par2Options{RecoveryPercent: 10, SliceSize: ArticleSize, Volumes: 4})
	if err != nil {
		return err
	}
	b.addRelease(rel, name, expectOf(rel.Files, data...), postedSize(rel.Files))
	drop := nntptest.DropFraction(rel, seed, missing, data...)
	for i := range b.Missing {
		b.Missing[i] = drop
	}
	return nil
}

// rarRelease packs three files of about total bytes into volumes stored RAR5
// volumes and posts them with a 5% PAR2 set; obfuscate posts the volumes under
// random names.
func (b *Built) rarRelease(name string, seed int64, total, volumes int, obfuscate bool) error {
	files := []RARFile{
		{Name: "Show.S01E01.1080p.mkv", Data: randomFile(seed, name+"1", total/2)},
		{Name: "Show.S01E02.1080p.mkv", Data: randomFile(seed, name+"2", total/3)},
		{Name: "Show.S01E03.1080p.mkv", Data: randomFile(seed, name+"3", total-total/2-total/3)},
	}
	vol := (total + volumes - 1) / volumes
	set := BuildRAR5(name, files, vol+vol/50)
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	spec := nntptest.ReleaseSpec{Name: name, ArticleSize: ArticleSize}
	for _, n := range names {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: n, Data: set[n]})
	}
	rel, err := nntptest.ReleaseWithPar2(seed, spec, nntptest.Par2Options{RecoveryPercent: 5, SliceSize: ArticleSize, Volumes: 2, Obfuscate: obfuscate})
	if err != nil {
		return err
	}
	var expect []FileExpect
	for _, f := range files {
		sum := sha256.Sum256(f.Data)
		expect = append(expect, FileExpect{Path: f.Name, Size: int64(len(f.Data)), SHA256: hex.EncodeToString(sum[:])})
	}
	b.addRelease(rel, name, expect, postedSize(rel.Files))
	return nil
}

// textFile returns n seeded bytes of word-like text, which deflate compresses.
func textFile(seed int64, label string, n int) []byte {
	const vocab = 512
	raw := randomFile(seed, label+"-words", vocab*8)
	words := make([]string, vocab)
	for i := range words {
		w := make([]byte, 3+int(raw[i*8])%5)
		for j := range w {
			w[j] = 'a' + raw[i*8+1+j]%26
		}
		words[i] = string(w)
	}
	pick := randomFile(seed, label+"-pick", 1<<20)
	out := make([]byte, 0, n+16)
	for i := 0; len(out) < n; i++ {
		k := (int(pick[2*(i%(len(pick)/2))])<<8 | int(pick[2*(i%(len(pick)/2))+1])) % vocab
		out = append(out, words[k]...)
		if i%11 == 10 {
			out = append(out, '\n')
		} else {
			out = append(out, ' ')
		}
	}
	return out[:n]
}

// zipArchive writes files into one zip; compress lists the names that are
// deflated, every other file is stored. The modification time is fixed.
func zipArchive(files []RARFile, deflated map[string]bool) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		h := &zip.FileHeader{Name: f.Name, Method: zip.Store, Modified: time.Unix(1704193445, 0).UTC()}
		if deflated[f.Name] {
			h.Method = zip.Deflate
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// archiveRelease packs three files of about total bytes into one zip
// ("zip-extract": two random files stored and one text file deflated) or one
// stored 7z ("7z-extract") and posts it with a 5% PAR2 set, the layout of the
// rar-extract release, so the post-processing of the archive types compares.
func (b *Built) archiveRelease(name string, seed int64, total int, kind string) error {
	text := total / 6
	files := []RARFile{
		{Name: "Show.S01E01.1080p.mkv", Data: randomFile(seed, name+"1", total/2)},
		{Name: "Show.S01E02.1080p.nfo", Data: textFile(seed, name+"2", text)},
		{Name: "Show.S01E03.1080p.mkv", Data: randomFile(seed, name+"3", total-total/2-text)},
	}
	var arc []byte
	var fn string
	if kind == "zip-extract" {
		fn = name + ".zip"
		var err error
		if arc, err = zipArchive(files, map[string]bool{files[1].Name: true}); err != nil {
			return err
		}
	} else {
		fn = name + ".7z"
		arc = BuildSevenZip(files)
	}
	spec := nntptest.ReleaseSpec{Name: name, ArticleSize: ArticleSize, Files: []nntptest.FileSpec{{Name: fn, Data: arc}}}
	rel, err := nntptest.ReleaseWithPar2(seed, spec, nntptest.Par2Options{RecoveryPercent: 5, SliceSize: ArticleSize, Volumes: 2})
	if err != nil {
		return err
	}
	var expect []FileExpect
	for _, f := range files {
		sum := sha256.Sum256(f.Data)
		expect = append(expect, FileExpect{Path: f.Name, Size: int64(len(f.Data)), SHA256: hex.EncodeToString(sum[:])})
	}
	b.addRelease(rel, name, expect, postedSize(rel.Files))
	return nil
}

// Summary describes a scale as the report prints it.
func Summary(scale float64) string {
	if math.Abs(scale-1) < 1e-9 {
		return "published sizes"
	}
	return fmt.Sprintf("sizes scaled by %g (smoke run)", scale)
}
