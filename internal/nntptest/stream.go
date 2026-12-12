package nntptest

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

// DefaultTemplates is the number of distinct payload blocks of a
// StreamedRelease when it is built with zero.
const DefaultTemplates = 16

// StreamedRelease is a release that is never held in memory: its articles are
// composed on request, so a benchmark can serve gigabytes from a few MiB.
//
// To keep the serving side cheap enough not to become the bottleneck being
// measured, the payload of every article is one of a small set of seeded
// random blocks (templates) cut to the part length; the yEnc header and
// trailer are composed per article. A file is therefore a repetition of
// random blocks, which is enough to detect lost, short or misplaced data
// (within the template period) but is not a substitute for GenerateRelease
// in correctness tests. The same seed and spec always give the same bytes.
type StreamedRelease struct {
	// NZB describes every file and segment.
	NZB []byte

	seed  int64
	spec  ReleaseSpec
	size  int
	tmpls [][]byte // random payload blocks of size bytes

	mu    sync.Mutex
	cache map[tkey]*encoded
}

type tkey struct{ t, n int }

// encoded is the data lines of one template cut to n bytes, and its CRC.
type encoded struct {
	lines []byte
	crc   uint32
}

// NewStreamedRelease builds the NZB and payload templates for spec.
// templates is the number of distinct payload blocks (0 = DefaultTemplates).
func NewStreamedRelease(seed int64, s ReleaseSpec, templates int) *StreamedRelease {
	if templates <= 0 {
		templates = DefaultTemplates
	}
	size := s.ArticleSize
	if size <= 0 {
		size = DefaultArticleSize
	}
	r := &StreamedRelease{seed: seed, spec: s, size: size, cache: map[tkey]*encoded{}}
	for t := range templates {
		var b [16]byte
		binary.LittleEndian.PutUint64(b[:8], uint64(seed))   //nolint:gosec // bit pattern reuse is intended
		binary.LittleEndian.PutUint64(b[8:], uint64(t)+0xA5) //nolint:gosec // small non-negative index
		rng := rand.NewChaCha8(sha256.Sum256(b[:]))
		blk := make([]byte, size)
		_, _ = rng.Read(blk)
		r.tmpls = append(r.tmpls, blk)
	}
	r.NZB = r.buildNZB()
	return r
}

// DropCache forgets the encoded articles built so far (building the NZB
// encodes every distinct article size once). They are rebuilt on demand, so
// a process that does not serve the release can give the memory back.
func (r *StreamedRelease) DropCache() {
	r.mu.Lock()
	r.cache = map[tkey]*encoded{}
	r.mu.Unlock()
}

// Files returns the file specs of the release.
func (r *StreamedRelease) Files() []FileSpec { return r.spec.Files }

// Parts returns how many articles carry file i.
func (r *StreamedRelease) Parts(i int) int {
	return max(1, (r.spec.Files[i].Size+r.size-1)/r.size)
}

// Articles returns the total number of articles of the release.
func (r *StreamedRelease) Articles() int {
	n := 0
	for i := range r.spec.Files {
		n += r.Parts(i)
	}
	return n
}

// ID returns the message-id of part p (1-based) of file i.
func (r *StreamedRelease) ID(i, p int) string {
	return "s" + strconv.FormatInt(r.seed, 36) + "." + strconv.Itoa(i) + "." + strconv.Itoa(p) + "@nntptest"
}

// partLen is the payload length of part p (1-based) of file i.
func (r *StreamedRelease) partLen(i, p int) int {
	lo := (p - 1) * r.size
	return min(r.size, r.spec.Files[i].Size-lo)
}

func (r *StreamedRelease) template(i, p int) int { return (i*31 + p) % len(r.tmpls) }

func (r *StreamedRelease) lines(t, n int) *encoded {
	k := tkey{t, n}
	r.mu.Lock()
	defer r.mu.Unlock()
	if e := r.cache[k]; e != nil {
		return e
	}
	data := r.tmpls[t][:n]
	full := yenc.Encode(yenc.PartInfo{Name: "x", Part: 1, Total: 1, FileSize: int64(n), Begin: 1, End: int64(n)}, data)
	start := bytes.Index(full, []byte("=ypart"))
	start += bytes.Index(full[start:], []byte("\r\n")) + 2
	end := bytes.LastIndex(full, []byte("=yend"))
	e := &encoded{lines: full[start:end:end], crc: crc32.ChecksumIEEE(data)}
	r.cache[k] = e
	return e
}

func (r *StreamedRelease) header(i, p, n int) string {
	f := r.spec.Files[i]
	lo := (p - 1) * r.size
	return fmt.Sprintf("=ybegin part=%d total=%d line=%d size=%d name=%s\r\n=ypart begin=%d end=%d\r\n",
		p, r.Parts(i), yenc.LineLength, f.Size, f.Name, lo+1, lo+n)
}

func (r *StreamedRelease) trailer(p, n int, crc uint32) string {
	return fmt.Sprintf("=yend size=%d part=%d pcrc32=%08x\r\n", n, p, crc)
}

func (r *StreamedRelease) articleLen(i, p int) int {
	n := r.partLen(i, p)
	e := r.lines(r.template(i, p), n)
	return len(r.header(i, p, n)) + len(e.lines) + len(r.trailer(p, n, e.crc))
}

// Article composes the article body for a message-id of this release, in the
// form a Server serves it. It reports false for ids that are not part of it.
func (r *StreamedRelease) Article(id string) ([]byte, bool) {
	rest, ok := strings.CutPrefix(id, "s"+strconv.FormatInt(r.seed, 36)+".")
	if !ok {
		return nil, false
	}
	rest, ok = strings.CutSuffix(rest, "@nntptest")
	if !ok {
		return nil, false
	}
	fs, ps, ok := strings.Cut(rest, ".")
	if !ok {
		return nil, false
	}
	i, err1 := strconv.Atoi(fs)
	p, err2 := strconv.Atoi(ps)
	if err1 != nil || err2 != nil || i < 0 || i >= len(r.spec.Files) || p < 1 || p > r.Parts(i) {
		return nil, false
	}
	n := r.partLen(i, p)
	e := r.lines(r.template(i, p), n)
	h, tr := r.header(i, p, n), r.trailer(p, n, e.crc)
	out := make([]byte, 0, len(h)+len(e.lines)+len(tr))
	out = append(out, h...)
	out = append(out, e.lines...)
	out = append(out, tr...)
	return out, true
}

// WriteFile writes the original bytes of file i to w.
func (r *StreamedRelease) WriteFile(i int, w io.Writer) error {
	for p := 1; p <= r.Parts(i); p++ {
		if _, err := w.Write(r.tmpls[r.template(i, p)][:r.partLen(i, p)]); err != nil {
			return err
		}
	}
	return nil
}

// SHA256 returns the hash of the original bytes of file i.
func (r *StreamedRelease) SHA256(i int) [32]byte {
	h := sha256.New()
	_ = r.WriteFile(i, h)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func (r *StreamedRelease) buildNZB() []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE nzb PUBLIC "-//newzBin//DTD NZB 1.1//EN" "http://www.newzbin.com/DTD/nzb/nzb-1.1.dtd">` + "\n")
	b.WriteString(`<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">` + "\n")
	for i, f := range r.spec.Files {
		parts := r.Parts(i)
		subject := fmt.Sprintf(`%s - "%s" yEnc (1/%d)`, r.spec.Name, f.Name, parts)
		fmt.Fprintf(&b, `  <file poster="gonzbd@nntptest" date="1700000000" subject="%s">`+"\n", escape(subject))
		b.WriteString("    <groups><group>alt.binaries.test</group></groups>\n    <segments>\n")
		for p := 1; p <= parts; p++ {
			fmt.Fprintf(&b, `      <segment bytes="%d" number="%d">%s</segment>`+"\n", r.articleLen(i, p), p, escape(r.ID(i, p)))
		}
		b.WriteString("    </segments>\n  </file>\n")
	}
	b.WriteString("</nzb>\n")
	return b.Bytes()
}
