package nntptest

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/piwi3910/gonzbd/internal/gf16"
	"github.com/piwi3910/gonzbd/internal/par2"
)

// Release kinds beyond GenerateRelease's random plain files: PAR2-protected
// releases, releases from existing file contents (RAR and ZIP fixtures) and
// the helpers that damage or disguise them. Everything is deterministic in
// its seed.

// Par2Options configures ReleaseWithPar2. Zero values select the defaults.
type Par2Options struct {
	// RecoveryPercent is the recovery data as a percentage of the input
	// slices, rounded up to at least one block (default 10).
	RecoveryPercent int
	// SliceSize is the PAR2 slice size in bytes, a multiple of 4 (default 64 KiB).
	SliceSize int
	// Volumes is the number of recovery volume files (default 2).
	Volumes int
	// Obfuscate posts the data files under random names in the NZB and the
	// yEnc headers; the PAR2 files keep their real names and describe the
	// real data names (Release.Posted maps real to posted names).
	Obfuscate bool
}

// ReleaseWithPar2 generates the data files of s and a PAR2 set protecting
// them (name.par2 plus name.volXX+YY.par2 volumes, named after s.Name), and
// posts everything as articles with one NZB. Release.Files lists the data
// files first, under their real names, then the PAR2 files.
func ReleaseWithPar2(seed int64, s ReleaseSpec, o Par2Options) (Release, error) {
	if o.RecoveryPercent <= 0 {
		o.RecoveryPercent = 10
	}
	if o.SliceSize == 0 {
		o.SliceSize = 64 << 10
	}
	if o.SliceSize < 0 || o.SliceSize%4 != 0 {
		return Release{}, errors.New("nntptest: PAR2 slice size must be a positive multiple of 4")
	}
	if o.Volumes <= 0 {
		o.Volumes = 2
	}
	base := sanitizeBase(s.Name)
	if base == "" {
		return Release{}, errors.New("nntptest: release name is empty")
	}
	data := materialize(seed, s.Files)

	dir, err := os.MkdirTemp("", "nntptest-par2-")
	if err != nil {
		return Release{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	var paths []string
	slices := 0
	for _, f := range data {
		if f.Name != filepath.Base(f.Name) || f.Name == "" || strings.HasSuffix(strings.ToLower(f.Name), ".par2") {
			return Release{}, fmt.Errorf("nntptest: unusable data file name %q", f.Name)
		}
		p := filepath.Join(dir, f.Name)
		if err := os.WriteFile(p, f.Data, 0o600); err != nil {
			return Release{}, err
		}
		paths = append(paths, p)
		slices += (len(f.Data) + o.SliceSize - 1) / o.SliceSize
	}
	blocks := max(1, (slices*o.RecoveryPercent+99)/100)
	outDir := filepath.Join(dir, "par2")
	err = par2.Create(par2.CreateOptions{
		Files: paths, SliceSize: o.SliceSize, RecoveryBlocks: blocks, Volumes: o.Volumes,
		OutDir: outDir, BaseName: base,
	}, gf16.Best())
	if err != nil {
		return Release{}, err
	}
	pars, err := par2.ListPar2Files(outDir)
	if err != nil {
		return Release{}, err
	}

	posted := ReleaseSpec{Name: s.Name, ArticleSize: s.ArticleSize}
	var real []ReleaseFile
	for _, f := range data {
		posted.Files = append(posted.Files, FileSpec{Name: f.Name, Data: f.Data})
		real = append(real, ReleaseFile{Name: f.Name, Data: f.Data})
	}
	var names map[string]string
	if o.Obfuscate {
		posted, names = ObfuscateSpec(seed, posted, nil)
	}
	for _, p := range pars {
		b, err := os.ReadFile(p) //nolint:gosec // inside the temp dir created above
		if err != nil {
			return Release{}, err
		}
		posted.Files = append(posted.Files, FileSpec{Name: filepath.Base(p), Data: b})
		real = append(real, ReleaseFile{Name: filepath.Base(p), Data: b})
	}
	rel := GenerateRelease(seed, posted)
	rel.Files, rel.Posted = real, names
	return rel, nil
}

// ReleaseFromFiles posts the given files (name -> content, such as the RAR
// and ZIP fixtures of testdata/archives) as a release, in name order. The
// result depends only on name and files.
func ReleaseFromFiles(name string, files map[string][]byte) Release {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	spec := ReleaseSpec{Name: name}
	for _, n := range names {
		d := files[n]
		if d == nil {
			d = []byte{}
		}
		spec.Files = append(spec.Files, FileSpec{Name: n, Data: d})
	}
	return GenerateRelease(int64(h.Sum64()>>1), spec) //nolint:gosec // seed only
}

// ObfuscateSpec returns s with every file for which keep returns false (all
// files when keep is nil) renamed to a random 32-digit hex name, as
// obfuscated releases are posted, and the real-to-posted name map. Contents
// are untouched.
func ObfuscateSpec(seed int64, s ReleaseSpec, keep func(name string) bool) (ReleaseSpec, map[string]string) {
	var sb [8]byte
	binary.LittleEndian.PutUint64(sb[:], uint64(seed)) //nolint:gosec // bit pattern reuse is intended
	rng := rand.NewChaCha8(sha256.Sum256(append([]byte("obfuscate"), sb[:]...)))
	out := s
	out.Files = make([]FileSpec, len(s.Files))
	names := map[string]string{}
	for i, f := range s.Files {
		out.Files[i] = f
		if keep != nil && keep(f.Name) {
			continue
		}
		var raw [16]byte
		_, _ = rng.Read(raw[:])
		out.Files[i].Name = hex.EncodeToString(raw[:])
		names[f.Name] = out.Files[i].Name
	}
	return out, names
}

// postedName resolves a real or posted file name to the posted one.
func (r Release) postedName(name string) string {
	if p, ok := r.Posted[name]; ok {
		return p
	}
	return name
}

func (r Release) articleID(fileName string, part int) string {
	ids, ok := r.IDs[r.postedName(fileName)]
	if !ok {
		panic(fmt.Sprintf("nntptest: release has no file %q", fileName))
	}
	if part < 1 || part > len(ids) {
		panic(fmt.Sprintf("nntptest: file %q has parts 1..%d, not %d", fileName, len(ids), part))
	}
	return ids[part-1]
}

// DropArticles returns the Missing set (for Options.Missing) that makes the
// given parts of fileName unavailable. Parts are 1-based like NZB segment
// numbers; with no parts, every part of the file is dropped. fileName may be
// the real or the posted name. It panics on an unknown file or part.
func DropArticles(rel Release, fileName string, parts ...int) map[string]bool {
	missing := map[string]bool{}
	if len(parts) == 0 {
		for _, id := range rel.IDs[rel.postedName(fileName)] {
			missing[id] = true
		}
		if len(missing) == 0 {
			panic(fmt.Sprintf("nntptest: release has no file %q", fileName))
		}
		return missing
	}
	for _, p := range parts {
		missing[rel.articleID(fileName, p)] = true
	}
	return missing
}

// DropFraction returns a Missing set holding round(fraction * parts) articles
// chosen pseudo-randomly from seed out of all parts of the named files.
func DropFraction(rel Release, seed int64, fraction float64, files ...string) map[string]bool {
	var ids []string
	for _, f := range files {
		got, ok := rel.IDs[rel.postedName(f)]
		if !ok {
			panic(fmt.Sprintf("nntptest: release has no file %q", f))
		}
		ids = append(ids, got...)
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0x6d697373)) //nolint:gosec // seed only
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	n := min(len(ids), int(fraction*float64(len(ids))+0.5))
	missing := make(map[string]bool, n)
	for _, id := range ids[:n] {
		missing[id] = true
	}
	return missing
}

// CorruptArticle damages one data byte of the given part in place (it
// modifies rel.Articles), so the article is still served but fails its yEnc
// CRC. Part is 1-based. It panics on an unknown file or part.
func CorruptArticle(rel Release, fileName string, part int) {
	id := rel.articleID(fileName, part)
	body := bytes.Clone(rel.Articles[id])
	// Data starts after the last =ybegin/=ypart header line.
	start := 0
	for _, h := range []string{"=ypart ", "=ybegin "} {
		if i := bytes.Index(body, []byte(h)); i >= 0 {
			if nl := bytes.Index(body[i:], []byte("\r\n")); nl >= 0 {
				start = i + nl + 2
				break
			}
		}
	}
	end := bytes.LastIndex(body, []byte("=yend"))
	if end <= start {
		panic("nntptest: article has no data to corrupt")
	}
	critical := func(b byte) bool { return b == 0 || b == '\r' || b == '\n' || b == '=' || b == '.' }
	for pos := start + (end-start)/2; pos < end; pos++ {
		if critical(body[pos]) || critical(body[pos-1]) { // do not touch escapes or dot-stuffing
			continue
		}
		for _, nb := range []byte{body[pos] + 1, body[pos] + 2, body[pos] + 3} {
			if !critical(nb) {
				body[pos] = nb
				rel.Articles[id] = body
				return
			}
		}
	}
	panic("nntptest: no safe byte to corrupt")
}

// materialize turns each FileSpec into concrete bytes: Data as given, or Size
// seeded random bytes (the same bytes for the same seed, spec and position).
func materialize(seed int64, files []FileSpec) []ReleaseFile {
	var sb [8]byte
	binary.LittleEndian.PutUint64(sb[:], uint64(seed)) //nolint:gosec // bit pattern reuse is intended
	rng := rand.NewChaCha8(sha256.Sum256(append([]byte("files"), sb[:]...)))
	out := make([]ReleaseFile, len(files))
	for i, f := range files {
		d := f.Data
		if d == nil {
			d = make([]byte, f.Size)
			_, _ = rng.Read(d)
		}
		out[i] = ReleaseFile{Name: f.Name, Data: d}
	}
	return out
}

func sanitizeBase(name string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 0x20 {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
}
