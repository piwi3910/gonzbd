package nzb

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode/utf8"
)

// Bounds of ReadMeta.
const (
	metaReadBytes   = 1 << 20
	metaValues      = 5
	metaValueRunes  = 200
	metaSecretWords = "pass secret token key auth cred"
)

// ReadMeta returns the meta tags of an NZB's head, by lower-case name, reading no
// further than the head: an NZB of hundreds of megabytes costs what its first
// kilobytes cost. It is for showing where a release came from, so it is lenient (a
// document that does not parse gives what was read before the fault) and bounded: at
// most max names, a few values each, each cut to a short length, and a name that says
// it holds a password, key or token ("password", "x-api-key") is left out.
func ReadMeta(r io.Reader, max int) map[string][]string {
	dec := xml.NewDecoder(io.LimitReader(r, metaReadBytes))
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	out := map[string][]string{}
	key, text := "", ""
	inMeta := false
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch strings.ToLower(t.Name.Local) {
			case "file":
				return out
			case "meta":
				inMeta, key, text = true, "", ""
				for _, a := range t.Attr {
					if strings.EqualFold(a.Name.Local, "type") {
						key = strings.ToLower(strings.TrimSpace(a.Value))
					}
				}
			}
		case xml.CharData:
			if inMeta && len(text) < 4*metaValueRunes {
				text += string(t)
			}
		case xml.EndElement:
			switch strings.ToLower(t.Name.Local) {
			case "head":
				return out
			case "meta":
				if inMeta && key != "" && !secretName(key) {
					if _, known := out[key]; known || len(out) < max {
						if len(out[key]) < metaValues {
							out[key] = append(out[key], cut(strings.TrimSpace(text), metaValueRunes))
						}
					}
				}
				inMeta = false
			}
		}
	}
}

func secretName(k string) bool {
	for w := range strings.FieldsSeq(metaSecretWords) {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

func cut(s string, runes int) string {
	if utf8.RuneCountInString(s) <= runes {
		return s
	}
	r := []rune(s)
	return string(r[:runes])
}
