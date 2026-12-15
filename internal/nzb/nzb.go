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

// Parse streams an NZB document from r.
func Parse(r io.Reader) (*NZB, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = true
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }

	n := &NZB{Meta: map[string][]string{}}
	var (
		stack   []string
		text    []byte
		metaKey string
		cur     *File
		seg     Segment
		sawRoot bool
	)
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
			name := strings.ToLower(t.Name.Local)
			if !sawRoot {
				sawRoot = true
				if name != "nzb" {
					return nil, unsupported("root element is <%s>, not <nzb>", t.Name.Local)
				}
			}
			stack = append(stack, name)
			text = text[:0]
			switch {
			case name == "meta" && inParent(stack, "head"):
				metaKey = strings.ToLower(strings.TrimSpace(attr(t, "type")))
			case name == "file" && inParent(stack, "nzb"):
				cur = &File{Poster: attr(t, "poster"), Subject: attr(t, "subject")}
				cur.Date, _ = strconv.ParseInt(strings.TrimSpace(attr(t, "date")), 10, 64)
			case name == "segment" && cur != nil && inParent(stack, "segments"):
				seg = Segment{}
				seg.Number, _ = strconv.Atoi(strings.TrimSpace(attr(t, "number")))
				seg.Bytes, _ = strconv.ParseInt(strings.TrimSpace(attr(t, "bytes")), 10, 64)
			}
		case xml.CharData:
			if len(text)+len(t) > maxTextBytes {
				return nil, fmt.Errorf("nzb: parse: element <%s> text exceeds %d bytes", top(stack), maxTextBytes)
			}
			text = append(text, t...)
		case xml.EndElement:
			name := top(stack)
			s := strings.TrimSpace(string(text))
			switch {
			case name == "meta" && metaKey != "" && inParent(stack, "head"):
				n.Meta[metaKey] = append(n.Meta[metaKey], s)
				metaKey = ""
			case name == "group" && cur != nil && s != "":
				cur.Groups = append(cur.Groups, s)
			case name == "segment" && cur != nil && inParent(stack, "segments"):
				seg.MessageID = strings.TrimSuffix(strings.TrimPrefix(s, "<"), ">")
				if seg.MessageID != "" {
					cur.Segments = append(cur.Segments, seg)
				}
			case name == "file" && cur != nil && inParent(stack, "nzb"):
				if f, ok := finish(cur); ok {
					n.Files = append(n.Files, f)
				}
				cur = nil
			}
			stack = stack[:len(stack)-1]
			text = text[:0]
		}
	}
	if !sawRoot {
		return nil, unsupported("no XML root element")
	}
	if len(n.Files) == 0 {
		return nil, unsupported("document contains no files with segments")
	}
	return n, nil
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
	quotedRe  = lazyre.New(`"([^"]*)"`)
	partsRe   = lazyre.New(`^(.*?)\s*(?:yEnc\s*)?\(\d+/\d+\)\s*(?:yEnc)?\s*$`)
	yencTrail = lazyre.New(`\s+yEnc\s*$`)
	// basicNameRe is SABnzbd's RE_SUBJECT_BASIC_FILENAME (sabnzbd/misc.py): a
	// filename-like token anywhere in the subject, used when the quotes hold
	// nothing. It finds the bracketed name of "[PRiVATE]-[WtFnZb]-[name.r00]-[4/28]
	// - "" yEnc (1/140)" subjects.
	basicNameRe = lazyre.New(`\b([\w\-+()' .,]+(?:\[[\w\-/+()' .,]*][\w\-+()' .,]*)*\.[A-Za-z0-9]{2,4})\b`)
)

func filenameFromSubject(subject string) string {
	subject = strings.TrimSpace(strings.ReplaceAll(subject, "&quot;", `"`)) // double-escaped NZBs
	var name string
	// SABnzbd's subject_name_extractor: the first non-empty quoted text, else
	// the first filename-like token. A quote holding nothing ("" yEnc, as in
	// obfuscated WtFnZb subjects) falls through to the token search.
	for _, m := range quotedRe.FindAllStringSubmatch(subject, -1) {
		if n := strings.TrimSpace(m[1]); n != "" {
			name = m[1]
			break
		}
	}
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
