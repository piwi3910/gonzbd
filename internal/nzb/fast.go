package nzb

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ParseBytes parses an NZB document that is already in memory. It returns what
// Parse returns for the same bytes. A scanner for the plain shape every
// indexer produces does the common case several times faster than
// encoding/xml; anything it does not recognise with certainty (comments,
// CDATA, processing instructions, other entities, namespaced names, any
// well-formedness doubt) goes to Parse, so the accepted documents, the model
// and the errors are those of Parse.
func ParseBytes(data []byte) (*NZB, error) {
	if n, ok := parseFast(data); ok {
		return n, nil
	}
	return Parse(bytes.NewReader(data))
}

// OpenBytes is Open for an NZB held in memory: a plain XML document takes the
// fast path of ParseBytes, a compressed one is unwrapped as Open does.
func OpenBytes(name string, data []byte) ([]*NZB, error) {
	head := data[:min(len(data), 16)]
	if len(head) > 0 && sniff(head) == fmtXML {
		if n, ok := parseFast(data); ok {
			return []*NZB{n}, nil
		}
	}
	return Open(name, bytes.NewReader(data))
}

type fastAttr struct {
	name, value []byte
}

type fastScan struct {
	data []byte
	pos  int
}

func isNameStart(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }
func isNameChar(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '.' || c == '-'
}
func xmlSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' }

// name reads an ASCII element or attribute name. A colon (a namespace prefix)
// or any non-ASCII byte is left for the full parser.
func (s *fastScan) name() ([]byte, bool) {
	start := s.pos
	if s.pos >= len(s.data) || !isNameStart(s.data[s.pos]) {
		return nil, false
	}
	for s.pos < len(s.data) && isNameChar(s.data[s.pos]) {
		s.pos++
	}
	if s.pos < len(s.data) {
		if c := s.data[s.pos]; c == ':' || c >= 0x80 {
			return nil, false
		}
	}
	return s.data[start:s.pos], true
}

func (s *fastScan) skipSpace() {
	for s.pos < len(s.data) && xmlSpace(s.data[s.pos]) {
		s.pos++
	}
}

// lowerName is strings.ToLower(string(b)) without the allocation for the
// names an NZB uses.
func lowerName(b []byte) string {
	switch string(b) {
	case "nzb":
		return "nzb"
	case "head":
		return "head"
	case "meta":
		return "meta"
	case "file":
		return "file"
	case "groups":
		return "groups"
	case "group":
		return "group"
	case "segments":
		return "segments"
	case "segment":
		return "segment"
	}
	return strings.ToLower(string(b))
}

// appendUnescaped appends v to dst with its predefined and numeric character
// references resolved. It reports false for anything else, which encoding/xml
// would reject or treat differently.
func appendUnescaped(dst, v []byte) ([]byte, bool) {
	i := bytes.IndexByte(v, '&')
	if i < 0 {
		return append(dst, v...), true
	}
	dst = append(dst, v[:i]...)
	for i < len(v) {
		if v[i] != '&' {
			dst = append(dst, v[i])
			i++
			continue
		}
		semi := bytes.IndexByte(v[i:], ';')
		if semi < 0 {
			return nil, false
		}
		ref := v[i+1 : i+semi]
		i += semi + 1
		switch string(ref) {
		case "quot":
			dst = append(dst, '"')
		case "apos":
			dst = append(dst, '\'')
		case "lt":
			dst = append(dst, '<')
		case "gt":
			dst = append(dst, '>')
		case "amp":
			dst = append(dst, '&')
		default:
			if len(ref) < 2 || ref[0] != '#' {
				return nil, false
			}
			var n int64
			var err error
			if ref[1] == 'x' {
				n, err = strconv.ParseInt(string(ref[2:]), 16, 32)
			} else {
				n, err = strconv.ParseInt(string(ref[1:]), 10, 32)
			}
			if err != nil || n < 0 || !xmlChar(rune(n)) || n == '\r' {
				return nil, false
			}
			dst = utf8.AppendRune(dst, rune(n))
		}
	}
	return dst, true
}

// xmlChar is the Char production of the XML specification.
func xmlChar(r rune) bool {
	return r == 0x09 || r == 0x0A || r == 0x0D || r >= 0x20 && r <= 0xD7FF ||
		r >= 0xE000 && r <= 0xFFFD || r >= 0x10000 && r <= 0x10FFFF
}

// plainDocument checks the bytes for what the scanner assumes: valid UTF-8
// made of XML characters, with no carriage returns (encoding/xml folds them).
func plainDocument(data []byte) bool {
	for i := 0; i < len(data); i++ {
		c := data[i]
		if c < 0x20 && c != '\t' && c != '\n' {
			return false
		}
		if c == 0xEF && i+2 < len(data) && data[i+1] == 0xBF && data[i+2] >= 0xBE {
			return false // U+FFFE, U+FFFF
		}
	}
	return utf8.Valid(data)
}

func parseFast(data []byte) (*NZB, bool) {
	if !plainDocument(data) {
		return nil, false
	}
	s := &fastScan{data: data}
	// Prolog: an XML declaration at the very start, a DOCTYPE without an
	// internal subset, and blanks.
	if bytes.HasPrefix(data, []byte("<?xml")) && len(data) > 5 && xmlSpace(data[5]) {
		end := bytes.Index(data, []byte("?>"))
		if end < 0 {
			return nil, false
		}
		decl := string(data[5:end])
		if !strings.Contains(decl, `version="1.0"`) && !strings.Contains(decl, `version='1.0'`) {
			return nil, false
		}
		s.pos = end + 2
	}
	for {
		s.skipSpace()
		if bytes.HasPrefix(data[s.pos:], []byte("<!DOCTYPE")) {
			end := bytes.IndexByte(data[s.pos:], '>')
			if end < 0 {
				return nil, false
			}
			d := data[s.pos : s.pos+end]
			if bytes.ContainsAny(d[1:], "<[") || bytes.Count(d, []byte(`"`))%2 != 0 || bytes.Count(d, []byte("'"))%2 != 0 {
				return nil, false
			}
			s.pos += end + 1
			continue
		}
		break
	}
	b := newBuilder()
	var open [][]byte // raw names of the open elements
	var attrs []fastAttr
	var scratch []byte // decoded text; attribute values that needed decoding live in arena
	var arena []byte
	rooted := false
	for s.pos < len(data) {
		// Character data up to the next tag.
		i := bytes.IndexByte(data[s.pos:], '<')
		if i < 0 {
			break
		}
		if i > 0 {
			span := data[s.pos : s.pos+i]
			if len(open) == 0 {
				for _, c := range span {
					if !xmlSpace(c) {
						return nil, false
					}
				}
			} else if !blank(span) {
				if len(span) > maxTextBytes || bytes.Contains(span, []byte("]]>")) {
					return nil, false
				}
				var ok bool
				if scratch, ok = appendUnescaped(scratch[:0], span); !ok || b.chars(scratch) != nil {
					return nil, false
				}
			}
			s.pos += i
		}
		s.pos++ // '<'
		if s.pos >= len(data) {
			return nil, false
		}
		if data[s.pos] == '/' {
			s.pos++
			nm, ok := s.name()
			if !ok || len(open) == 0 || !bytes.Equal(nm, open[len(open)-1]) {
				return nil, false
			}
			s.skipSpace()
			if s.pos >= len(data) || data[s.pos] != '>' {
				return nil, false
			}
			s.pos++
			b.end()
			open = open[:len(open)-1]
			if len(open) == 0 {
				break
			}
			continue
		}
		if len(open) == 0 && rooted {
			return nil, false
		}
		nm, ok := s.name()
		if !ok {
			return nil, false // comments, CDATA, processing instructions, odd names
		}
		attrs = attrs[:0]
		arena = arena[:0]
		selfClose := false
		for {
			had := s.pos < len(data) && xmlSpace(data[s.pos])
			s.skipSpace()
			if s.pos >= len(data) {
				return nil, false
			}
			if c := data[s.pos]; c == '>' {
				s.pos++
				break
			} else if c == '/' {
				if s.pos+1 >= len(data) || data[s.pos+1] != '>' {
					return nil, false
				}
				s.pos += 2
				selfClose = true
				break
			}
			if !had {
				return nil, false
			}
			an, ok := s.name()
			if !ok {
				return nil, false
			}
			s.skipSpace()
			if s.pos >= len(data) || data[s.pos] != '=' {
				return nil, false
			}
			s.pos++
			s.skipSpace()
			if s.pos >= len(data) || data[s.pos] != '"' && data[s.pos] != '\'' {
				return nil, false
			}
			q := data[s.pos]
			s.pos++
			e := bytes.IndexByte(data[s.pos:], q)
			if e < 0 {
				return nil, false
			}
			raw := data[s.pos : s.pos+e]
			s.pos += e + 1
			if bytes.IndexByte(raw, '<') >= 0 {
				return nil, false
			}
			v := raw
			if bytes.IndexByte(raw, '&') >= 0 {
				from := len(arena)
				if arena, ok = appendUnescaped(arena, raw); !ok {
					return nil, false
				}
				v = arena[from:len(arena):len(arena)]
			}
			for _, a := range attrs {
				if bytes.Equal(a.name, an) {
					return nil, false
				}
			}
			attrs = append(attrs, fastAttr{an, v})
		}
		rooted = true
		get := func(key string) string {
			for _, a := range attrs {
				if string(a.name) == key {
					return string(a.value)
				}
			}
			return ""
		}
		if err := b.start(lowerName(nm), string(nm), get); err != nil {
			return nil, false
		}
		open = append(open, nm)
		if selfClose {
			b.end()
			open = open[:len(open)-1]
			if len(open) == 0 {
				break
			}
		}
	}
	if len(open) != 0 {
		return nil, false
	}
	for _, c := range data[s.pos:] {
		if !xmlSpace(c) {
			return nil, false
		}
	}
	n, err := b.done()
	if err != nil {
		return nil, false
	}
	return n, true
}

func blank(span []byte) bool {
	for _, c := range span {
		if !xmlSpace(c) {
			return false
		}
	}
	return true
}
