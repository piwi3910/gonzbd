package httpdl

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Metalink support (GONZBD-225, GONZBD-ADR-19). A Metalink file (RFC 5854 ".meta4", or the older
// Metalink 3.0 ".metalink") names a file, several mirrors that serve it, and hashes of it. gonzbd
// turns every <file> of it into one job of kind http: the job keeps the mirrors and hashes next to
// its address (job.HTTPSource.Metalink), and the downloader spreads the ranges of the file over the
// mirrors, drops a mirror that fails, and verifies the pieces and the whole file.
//
// Only http and https mirrors are used. ftp, magnet and torrent sources are skipped and listed in
// MetalinkFile.Skipped; they are never fetched.

// Limits of a Metalink document. Go's encoding/xml does not expand entities, so the size of the
// document bounds what it can allocate; the counts bound what a job can be made to hold.
const (
	MaxMetalinkBytes  = 8 << 20
	maxMetalinkFiles  = 100
	maxMirrors        = 64
	maxPieces         = 200000
	maxMetalinkTokens = 400000
)

// MetalinkHash is a hash of a whole file; Algo is the name used here (sha256, not sha-256).
type MetalinkHash struct {
	Algo string `json:"algo"`
	Hex  string `json:"hex"`
}

// Mirror is one http or https source of a file. Priority 1 is the best; mirrors of one priority
// share the load.
type Mirror struct {
	URL      string `json:"url"`
	Priority int    `json:"priority"`
	Location string `json:"location,omitempty"`
}

// MetalinkFile is one file of a Metalink, reduced to what gonzbd uses.
type MetalinkFile struct {
	// Name is a plain file name (see SafeFileName).
	Name string `json:"name"`
	// Size is 0 when the Metalink does not state it.
	Size int64 `json:"size,omitempty"`
	// Hashes are the whole-file hashes gonzbd can verify.
	Hashes []MetalinkHash `json:"hashes,omitempty"`
	// PieceLength, PieceType and Pieces are the piece hashes of the strongest supported type: piece i
	// covers bytes [i*PieceLength, (i+1)*PieceLength) of the file.
	PieceLength int64    `json:"piece_length,omitempty"`
	PieceType   string   `json:"piece_type,omitempty"`
	Pieces      []string `json:"pieces,omitempty"`
	// Mirrors are ordered best priority first.
	Mirrors []Mirror `json:"mirrors"`
	// Skipped says which sources were not used (ftp, torrent, magnet), for the person who added it.
	Skipped []string `json:"-"`
}

// strongestHash is the whole-file hash that is verified: the strongest supported one.
func (f MetalinkFile) strongestHash() (Sum, bool) {
	var found []Sum
	for _, h := range f.Hashes {
		found = append(found, Sum(h))
	}
	return strongest(found)
}

// Source is the job source of the file: the best mirror as its address, the strongest whole-file
// hash as its checksum, and the mirrors and piece hashes for the downloader.
func (f MetalinkFile) Source() (job.HTTPSource, error) {
	if len(f.Mirrors) == 0 {
		return job.HTTPSource{}, errors.New("the file has no mirror")
	}
	blob, err := json.Marshal(f)
	if err != nil {
		return job.HTTPSource{}, err
	}
	src := job.HTTPSource{URL: f.Mirrors[0].URL, Metalink: string(blob)}
	if s, ok := f.strongestHash(); ok {
		src.Checksum = s.String()
	}
	return src, nil
}

func decodeMetalinkFile(raw string) (MetalinkFile, error) {
	var f MetalinkFile
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return f, fmt.Errorf("the mirrors of the job cannot be read: %w", err)
	}
	if len(f.Mirrors) == 0 {
		return f, errors.New("the job has no mirror")
	}
	return f, nil
}

// LooksLikeMetalink reports whether body opens as a Metalink document (RFC 5854 or 3.0).
func LooksLikeMetalink(body []byte) bool {
	head := body[:min(len(body), 4096)]
	i := bytes.Index(head, []byte("<metalink"))
	return i >= 0 && (bytes.Contains(head, []byte("urn:ietf:params:xml:ns:metalink")) || bytes.Contains(head, []byte("metalinker.org")) || bytes.Contains(head, []byte(`version="3.0"`)))
}

// IsMetalinkName reports whether a file name or address path names a Metalink (.meta4 or .metalink).
func IsMetalinkName(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".meta4") || strings.HasSuffix(n, ".metalink")
}

type xHash struct {
	Type  string `xml:"type,attr"`
	Piece *int   `xml:"piece,attr"`
	Value string `xml:",chardata"`
}

type xPieces struct {
	Length int64   `xml:"length,attr"`
	Type   string  `xml:"type,attr"`
	Hashes []xHash `xml:"hash"`
}

type xURL struct {
	Type       string `xml:"type,attr"`
	Location   string `xml:"location,attr"`
	Priority   *int   `xml:"priority,attr"`
	Preference *int   `xml:"preference,attr"`
	Value      string `xml:",chardata"`
}

type xFile struct {
	Name   string    `xml:"name,attr"`
	Size   *int64    `xml:"size"`
	Hashes []xHash   `xml:"hash"`
	Pieces []xPieces `xml:"pieces"`
	URLs   []xURL    `xml:"url"`
	// Metalink 3.0 groups them.
	Verification struct {
		Hashes []xHash   `xml:"hash"`
		Pieces []xPieces `xml:"pieces"`
	} `xml:"verification"`
	Resources struct {
		URLs []xURL `xml:"url"`
	} `xml:"resources"`
	MetaURLs []xURL `xml:"metaurl"`
}

type xMetalink struct {
	Files []xFile `xml:"file"`
	V3    []xFile `xml:"files>file"`
}

// ParseMetalink reads a Metalink document and returns its files. It refuses what it cannot download
// faithfully, with a message for the person who added it: a document that is not a Metalink, a file
// without an http or https mirror, a file name that leaves the job folder, hashes gonzbd cannot
// verify, piece hashes that do not fit the size, and documents over the limits.
func ParseMetalink(body []byte) ([]MetalinkFile, error) {
	if len(body) > MaxMetalinkBytes {
		return nil, fmt.Errorf("the Metalink is larger than %d MiB", MaxMetalinkBytes>>20)
	}
	if err := prescan(body); err != nil {
		return nil, err
	}
	var doc xMetalink
	if err := xml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("the file is not a valid Metalink: %w", err)
	}
	v3 := len(doc.V3) > 0
	xfiles := doc.Files
	if v3 {
		xfiles = doc.V3
	}
	if len(xfiles) == 0 {
		return nil, errors.New("the Metalink lists no files")
	}
	if len(xfiles) > maxMetalinkFiles {
		return nil, fmt.Errorf("the Metalink lists more than %d files", maxMetalinkFiles)
	}
	out := make([]MetalinkFile, 0, len(xfiles))
	for _, xf := range xfiles {
		f, err := convertFile(xf, v3)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// prescan walks the tokens once: it refuses a document type (entities are not wanted), a document
// that is not XML, and one with more elements than any real Metalink has.
func prescan(body []byte) error {
	d := xml.NewDecoder(bytes.NewReader(body))
	n := 0
	root := false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("the file is not a valid Metalink: %w", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return errors.New("the Metalink has a document type declaration, which is not accepted")
		case xml.StartElement:
			if !root {
				root = true
				if t.Name.Local != "metalink" {
					return errors.New("the file is not a Metalink (its root element is not metalink)")
				}
			}
			n++
			if n > maxMetalinkTokens {
				return errors.New("the Metalink has too many elements")
			}
		}
	}
	if !root {
		return errors.New("the file is not a Metalink")
	}
	return nil
}

func convertFile(xf xFile, v3 bool) (MetalinkFile, error) {
	raw := xf.Name
	f := MetalinkFile{}
	if err := checkMetalinkName(raw); err != nil {
		return f, err
	}
	f.Name = SafeFileName(raw)
	label := f.Name
	if xf.Size != nil {
		if *xf.Size < 0 {
			return f, fmt.Errorf("%s: the size is negative", label)
		}
		f.Size = *xf.Size
	}
	hashes, pieces := xf.Hashes, xf.Pieces
	if v3 {
		hashes, pieces = xf.Verification.Hashes, xf.Verification.Pieces
	}

	// Mirrors.
	urls := xf.URLs
	if v3 {
		urls = xf.Resources.URLs
	}
	seen := map[string]bool{}
	for i, u := range urls {
		raw := strings.TrimSpace(u.Value)
		pu, err := url.Parse(raw)
		scheme := ""
		if err == nil {
			scheme = strings.ToLower(pu.Scheme)
		}
		kind := strings.ToLower(strings.TrimSpace(u.Type))
		switch {
		case scheme != "http" && scheme != "https":
			f.Skipped = append(f.Skipped, skipNote(scheme, raw))
			continue
		case v3 && kind != "" && kind != "http" && kind != "https":
			f.Skipped = append(f.Skipped, kind+" source")
			continue
		}
		if err := checkScheme(pu); err != nil {
			return f, fmt.Errorf("%s: mirror %d: %w", label, i+1, err)
		}
		if seen[raw] {
			continue
		}
		seen[raw] = true
		prio := 999999 // RFC 5854: a mirror without a priority has the worst
		switch {
		case u.Priority != nil:
			prio = *u.Priority
		case u.Preference != nil:
			prio = 101 - min(max(*u.Preference, 1), 100) // 3.0: preference 100 is best
		case v3:
			prio = 1 // 3.0: the default preference is 100
		}
		if prio < 1 {
			return f, fmt.Errorf("%s: mirror %d has a priority below 1", label, i+1)
		}
		f.Mirrors = append(f.Mirrors, Mirror{URL: raw, Priority: prio, Location: strings.TrimSpace(u.Location)})
	}
	if len(xf.MetaURLs) > 0 {
		f.Skipped = append(f.Skipped, fmt.Sprintf("%d torrent or other meta source(s)", len(xf.MetaURLs)))
	}
	if len(f.Mirrors) == 0 {
		why := ""
		if len(f.Skipped) > 0 {
			why = " (only " + strings.Join(f.Skipped, ", ") + "; gonzbd downloads Metalink files from http and https mirrors)"
		}
		return f, fmt.Errorf("%s has no http or https mirror%s", label, why)
	}
	if len(f.Mirrors) > maxMirrors {
		return f, fmt.Errorf("%s has more than %d mirrors", label, maxMirrors)
	}
	sort.SliceStable(f.Mirrors, func(a, b int) bool { return f.Mirrors[a].Priority < f.Mirrors[b].Priority })

	// Hashes.
	unsupported := map[string]bool{}
	declared := len(hashes) > 0
	have := map[string]bool{}
	for _, h := range hashes {
		algo, ok := normAlgo(h.Type)
		if !ok {
			unsupported[strings.ToLower(strings.TrimSpace(h.Type))] = true
			continue
		}
		val := strings.ToLower(strings.TrimSpace(h.Value))
		if _, err := hex.DecodeString(val); err != nil || len(val) != hexLen[algo] {
			return f, fmt.Errorf("%s: the %s hash is not %d hexadecimal digits", label, h.Type, hexLen[algo])
		}
		if !have[algo] {
			have[algo] = true
			f.Hashes = append(f.Hashes, MetalinkHash{Algo: algo, Hex: val})
		}
	}
	if err := convertPieces(&f, pieces, v3, unsupported, &declared); err != nil {
		return f, fmt.Errorf("%s: %w", label, err)
	}
	if declared && len(f.Hashes) == 0 && len(f.Pieces) == 0 {
		names := make([]string, 0, len(unsupported))
		for n := range unsupported {
			names = append(names, n)
		}
		sort.Strings(names)
		return f, fmt.Errorf("%s: gonzbd cannot verify its hash (%s); it checks md5, sha-1, sha-256 and sha-512, and does not download a file it cannot verify", label, strings.Join(names, ", "))
	}
	return f, nil
}

// convertPieces picks the piece hashes of the strongest supported type.
func convertPieces(f *MetalinkFile, pieces []xPieces, v3 bool, unsupported map[string]bool, declared *bool) error {
	var best *xPieces
	bestAlgo := ""
	rank := func(a string) int {
		for i, s := range strength {
			if s == a {
				return len(strength) - i
			}
		}
		return 0
	}
	for i := range pieces {
		p := &pieces[i]
		*declared = true
		algo, ok := normAlgo(p.Type)
		if !ok {
			unsupported[strings.ToLower(strings.TrimSpace(p.Type))] = true
			continue
		}
		if best == nil || rank(algo) > rank(bestAlgo) {
			best, bestAlgo = p, algo
		}
	}
	if best == nil {
		return nil
	}
	if f.Size <= 0 {
		return errors.New("it has piece hashes but no size")
	}
	if best.Length <= 0 {
		return errors.New("the piece length is not positive")
	}
	n := int((f.Size + best.Length - 1) / best.Length)
	if len(best.Hashes) != n || n > maxPieces {
		return fmt.Errorf("it has %d piece hashes for a size that needs %d pieces", len(best.Hashes), n)
	}
	hs := make([]string, n)
	for i, h := range best.Hashes {
		idx := i
		if v3 && h.Piece != nil {
			idx = *h.Piece
		}
		val := strings.ToLower(strings.TrimSpace(h.Value))
		if idx < 0 || idx >= n || hs[idx] != "" {
			return fmt.Errorf("piece %d is out of order or repeated", idx)
		}
		if _, err := hex.DecodeString(val); err != nil || len(val) != hexLen[bestAlgo] {
			return fmt.Errorf("piece %d has no valid %s hash", idx, best.Type)
		}
		hs[idx] = val
	}
	f.PieceLength, f.PieceType, f.Pieces = best.Length, bestAlgo, hs
	return nil
}

// checkMetalinkName refuses a name that would leave the job folder. A name with directories is
// allowed and flattened to its last element: every file of a Metalink is its own job with its own
// folder, so two files cannot collide.
func checkMetalinkName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("a file of the Metalink has no name")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("the file name %q has control characters", name)
		}
	}
	norm := strings.ReplaceAll(name, `\`, "/")
	if strings.HasPrefix(norm, "/") || (len(norm) > 1 && norm[1] == ':') {
		return fmt.Errorf("the file name %q is an absolute path", name)
	}
	for _, part := range strings.Split(norm, "/") {
		if part == ".." {
			return fmt.Errorf("the file name %q leaves its folder", name)
		}
	}
	if SafeFileName(name) == "" {
		return fmt.Errorf("the file name %q is not usable", name)
	}
	return nil
}

func skipNote(scheme, raw string) string {
	if strings.HasPrefix(strings.ToLower(raw), "magnet:") {
		return "magnet link"
	}
	if scheme == "" {
		return "source without a scheme"
	}
	return scheme + " source"
}
