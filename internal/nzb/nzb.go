package nzb

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// ErrUnsupported marks input that is not a supported NZB document or container.
var ErrUnsupported = errors.New("nzb: unsupported input")

// maxTextBytes caps the character data of any single element.
const maxTextBytes = 1 << 20

// NZB is a parsed NZB document.
type NZB struct {
	Meta  map[string][]string // <head><meta type="k">v</meta>; keys lowercased
	Files []File
}

// File is one <file> entry: a yEnc-posted file made of article segments.
type File struct {
	Poster, Subject, Filename string
	Date                      int64
	Groups                    []string
	Segments                  []Segment
	Bytes                     int64
}

// Segment is one article of a file.
type Segment struct {
	Number    int
	Bytes     int64
	MessageID string // without angle brackets
}

// TotalBytes returns the sum of all file sizes.
func (n *NZB) TotalBytes() int64 {
	var t int64
	for i := range n.Files {
		t += n.Files[i].Bytes
	}
	return t
}

func unsupported(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrUnsupported, fmt.Sprintf(format, a...))
}

// builder turns the events of an NZB document into the model. The streaming
// parser and the in-memory fast path both feed it, so they cannot disagree on
// what a document means.
type builder struct {
	n       *NZB
	stack   []string
	text    []byte
	metaKey string
	cur     *File
	seg     Segment
	sawRoot bool
}

func newBuilder() *builder { return &builder{n: &NZB{Meta: map[string][]string{}}} }

// start handles an opening tag. name is lowercased; attr looks an attribute
// up by its local name.
func (b *builder) start(name, local string, attr func(key string) string) error {
	if !b.sawRoot {
		b.sawRoot = true
		if name != "nzb" {
			return unsupported("root element is <%s>, not <nzb>", local)
		}
	}
	b.stack = append(b.stack, name)
	b.text = b.text[:0]
	switch {
	case name == "meta" && inParent(b.stack, "head"):
		b.metaKey = strings.ToLower(strings.TrimSpace(attr("type")))
	case name == "file" && inParent(b.stack, "nzb"):
		b.cur = &File{Poster: attr("poster"), Subject: attr("subject")}
		b.cur.Date, _ = strconv.ParseInt(strings.TrimSpace(attr("date")), 10, 64)
	case name == "segment" && b.cur != nil && inParent(b.stack, "segments"):
		b.seg = Segment{}
		b.seg.Number, _ = strconv.Atoi(strings.TrimSpace(attr("number")))
		b.seg.Bytes, _ = strconv.ParseInt(strings.TrimSpace(attr("bytes")), 10, 64)
	}
	return nil
}

func (b *builder) chars(t []byte) error {
	if len(b.text)+len(t) > maxTextBytes {
		return fmt.Errorf("nzb: parse: element <%s> text exceeds %d bytes", top(b.stack), maxTextBytes)
	}
	b.text = append(b.text, t...)
	return nil
}

func (b *builder) end() {
	name := top(b.stack)
	s := strings.TrimSpace(string(b.text))
	switch {
	case name == "meta" && b.metaKey != "" && inParent(b.stack, "head"):
		b.n.Meta[b.metaKey] = append(b.n.Meta[b.metaKey], s)
		b.metaKey = ""
	case name == "group" && b.cur != nil && s != "":
		b.cur.Groups = append(b.cur.Groups, s)
	case name == "segment" && b.cur != nil && inParent(b.stack, "segments"):
		b.seg.MessageID = strings.TrimSuffix(strings.TrimPrefix(s, "<"), ">")
		if b.seg.MessageID != "" {
			b.cur.Segments = append(b.cur.Segments, b.seg)
		}
	case name == "file" && b.cur != nil && inParent(b.stack, "nzb"):
		if f, ok := finish(b.cur); ok {
			b.n.Files = append(b.n.Files, f)
		}
		b.cur = nil
	}
	b.stack = b.stack[:len(b.stack)-1]
	b.text = b.text[:0]
}

func (b *builder) done() (*NZB, error) {
	if !b.sawRoot {
		return nil, unsupported("no XML root element")
	}
	if len(b.n.Files) == 0 {
		return nil, unsupported("document contains no files with segments")
	}
	return b.n, nil
}

// Parse streams an NZB document from r.
func Parse(r io.Reader) (*NZB, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = true
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }

	b := newBuilder()
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("nzb: parse: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if err := b.start(strings.ToLower(t.Name.Local), t.Name.Local, func(k string) string { return attr(t, k) }); err != nil {
				return nil, err
			}
		case xml.CharData:
			if err := b.chars(t); err != nil {
				return nil, err
			}
		case xml.EndElement:
			b.end()
		}
	}
	return b.done()
}

func top(stack []string) string {
	if len(stack) == 0 {
		return ""
	}
	return stack[len(stack)-1]
}

// inParent reports whether the parent of the current element is name.
func inParent(stack []string, name string) bool {
	return len(stack) >= 2 && stack[len(stack)-2] == name
}

func attr(e xml.StartElement, key string) string {
	for _, a := range e.Attr {
		if a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}

// finish sorts and dedupes segments and derives Bytes and Filename.
func finish(f *File) (File, bool) {
	if len(f.Segments) == 0 {
		return File{}, false
	}
	sort.SliceStable(f.Segments, func(i, j int) bool { return f.Segments[i].Number < f.Segments[j].Number })
	out := f.Segments[:1]
	for _, s := range f.Segments[1:] {
		if s.Number == out[len(out)-1].Number {
			continue
		}
		out = append(out, s)
	}
	f.Segments = out
	for _, s := range out {
		f.Bytes += s.Bytes
	}
	f.Filename = filenameFromSubject(f.Subject)
	return *f, true
}

var (
	partsRe   = lazyre.New(`^(.*?)\s*(?:yEnc\s*)?\(\d+/\d+\)\s*(?:yEnc)?\s*$`)
	yencTrail = lazyre.New(`\s+yEnc\s*$`)
	// basicNameRe is SABnzbd's RE_SUBJECT_BASIC_FILENAME (sabnzbd/misc.py): a
	// filename-like token anywhere in the subject, used when the quotes hold
	// nothing. It finds the bracketed name of "[PRiVATE]-[WtFnZb]-[name.r00]-[4/28]
	// - "" yEnc (1/140)" subjects.
	basicNameRe = lazyre.New(`\b([\w\-+()' .,]+(?:\[[\w\-/+()' .,]*][\w\-+()' .,]*)*\.[A-Za-z0-9]{2,4})\b`)
)

// firstQuoted returns the first non-empty text between a pair of double
// quotes: what the first non-blank match of `"([^"]*)"` captures, without the
// regexp's allocations (it runs once per file of the NZB).
func firstQuoted(s string) string {
	for {
		i := strings.IndexByte(s, '"')
		if i < 0 {
			return ""
		}
		j := strings.IndexByte(s[i+1:], '"')
		if j < 0 {
			return ""
		}
		if q := s[i+1 : i+1+j]; strings.TrimSpace(q) != "" {
			return q
		}
		s = s[i+1+j+1:]
	}
}

func filenameFromSubject(subject string) string {
	subject = strings.TrimSpace(strings.ReplaceAll(subject, "&quot;", `"`)) // double-escaped NZBs
	var name string
	// SABnzbd's subject_name_extractor: the first non-empty quoted text, else
	// the first filename-like token. A quote holding nothing ("" yEnc, as in
	// obfuscated WtFnZb subjects) falls through to the token search.
	name = firstQuoted(subject)
	if name == "" && strings.Contains(subject, `""`) {
		if m := basicNameRe.FindStringSubmatch(subject); m != nil {
			name = strings.TrimSpace(m[1])
		}
	}
	if name != "" {
		// found above
	} else if m := partsRe.FindStringSubmatch(subject); m != nil && strings.TrimSpace(m[1]) != "" {
		name = m[1]
	} else {
		name = yencTrail.ReplaceAllString(subject, "")
	}
	if s := sanitize(name); s != "" {
		return s
	}
	if s := sanitize(subject); s != "" {
		return s
	}
	return "unnamed"
}

// sanitize reduces name to a safe base name.
func sanitize(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.ReplaceAll(name, `\`, "/")
	name = path.Base(strings.TrimSpace(name))
	for strings.Contains(name, "..") {
		name = strings.ReplaceAll(name, "..", "")
	}
	name = strings.TrimSpace(name)
	if name == "." || name == "/" {
		return ""
	}
	return name
}
