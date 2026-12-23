package httpdl

import (
	"mime"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// fallbackName names a file whose address and headers give no usable name.
const fallbackName = "download"

// FileName chooses the name of a downloaded file: the filename of the Content-Disposition header
// when it has one (RFC 6266, including the UTF-8 filename* form), else the last element of the
// address path, and the sanitised result (see SafeFileName). u is the address after redirects.
func FileName(contentDisposition string, u *url.URL) string {
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			if n := SafeFileName(params["filename"]); n != "" {
				return n
			}
		}
	}
	if u != nil {
		if n := SafeFileName(path.Base(u.Path)); n != "" {
			return n
		}
	}
	return fallbackName
}

// SafeFileName reduces what a server or an address says to one plain file name: no directory part
// (a path is cut to its last element, whichever separator it uses), no control or bidirectional
// override characters, no reserved characters, not "." or "..", no leading dot, at most 200
// bytes with the extension kept. It returns "" when nothing usable is left.
func SafeFileName(s string) string {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "_")
	}
	if i := strings.LastIndexAny(s, `/\`); i >= 0 {
		s = s[i+1:]
	}
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r): // includes the bidi overrides U+202A..U+202E
			return -1
		}
		return r
	}, s)
	s = storage.SafeName(s, "") // reserved characters become _, edge dots and spaces go, 200 bytes
	s = strings.TrimLeft(s, ". ")
	if s == "" || s == "." || s == ".." {
		return ""
	}
	return s
}
