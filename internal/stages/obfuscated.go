package stages

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
)

// headBytes is how much of a file's start the deobfuscation reads: enough
// for every signature below (an ISO 9660 marker sits at 0x8001) and for the
// first block headers of an archive.
const headBytes = 40 << 10

// readHead returns up to headBytes of the start of the regular file at path.
func readHead(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // a file of the job directory, checked by the caller
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, headBytes))
	return b, err
}

var (
	reHex      = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	reAlnum    = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)
	reExt      = regexp.MustCompile(`^\.[0-9A-Za-z]{1,5}$`)
	reTokenSep = regexp.MustCompile(`[ ._\-\[\]()+]+`)
)

// splitExt returns the stem and the extension (with its dot, or "") of a
// base name. A suffix that cannot be an extension (too long, or with
// characters a release name carries) belongs to the stem.
func splitExt(name string) (stem, ext string) {
	i := strings.LastIndexByte(name, '.')
	if i <= 0 || !reExt.MatchString(name[i:]) {
		return name, ""
	}
	return name[:i], name[i:]
}

// randomToken reports whether one word of a name is machine-made: a long
// run of hex digits (MD5, SHA and the like), or a long run of letters and
// digits that mixes both, as base64 and base36 identifiers do.
func randomToken(t string) bool {
	switch {
	case len(t) >= 16 && reHex.MatchString(t):
		return true
	case len(t) >= 12 && reAlnum.MatchString(t):
		digits, upper, lower := 0, 0, 0
		for _, r := range t {
			switch {
			case r >= '0' && r <= '9':
				digits++
			case r >= 'A' && r <= 'Z':
				upper++
			case r >= 'a' && r <= 'z':
				lower++
			}
		}
		return digits >= 2 && upper+lower >= 3
	}
	return false
}

// Obfuscated reports whether a file name looks machine-made, so that a name
// from elsewhere (RAR headers, the NZB subject, the job name) is better. It
// is deliberately conservative: a name with any word in it, such as a release
// name, is never obfuscated. Obfuscated names are made of long hexadecimal or
// mixed letter and digit tokens only (with or without an extension).
func Obfuscated(name string) bool {
	stem, _ := splitExt(name)
	toks := reTokenSep.Split(stem, -1)
	n := 0
	for _, t := range toks {
		if t == "" {
			continue
		}
		n++
		if !randomToken(t) {
			return false
		}
	}
	return n > 0
}

// ExtensionFromSignature returns the extension (with its dot) of the file
// type head starts with, or "" when the type is not one of the common media,
// archive and subtitle types it knows. head is the start of the file.
func ExtensionFromSignature(head []byte) string {
	has := func(off int, sig string) bool {
		return len(head) >= off+len(sig) && string(head[off:off+len(sig)]) == sig
	}
	switch {
	case has(0, "Rar!\x1a\x07"):
		return ".rar"
	case has(0, "PK\x03\x04"), has(0, "PK\x05\x06"):
		return ".zip"
	case has(0, "7z\xbc\xaf\x27\x1c"):
		return ".7z"
	case has(0, "\x1a\x45\xdf\xa3"):
		if bytes.Contains(head[:min(len(head), 64)], []byte("webm")) {
			return ".webm"
		}
		return ".mkv"
	case has(4, "ftyp"):
		switch {
		case has(8, "qt  "):
			return ".mov"
		case has(8, "M4A "):
			return ".m4a"
		case has(8, "M4V "):
			return ".m4v"
		}
		return ".mp4"
	case has(0, "RIFF") && has(8, "AVI "):
		return ".avi"
	case has(0, "RIFF") && has(8, "WAVE"):
		return ".wav"
	case has(0, "\x30\x26\xb2\x75\x8e\x66\xcf\x11"):
		return ".wmv"
	case has(0, "FLV\x01"):
		return ".flv"
	case has(0, "\x00\x00\x01\xba"):
		return ".mpg"
	case len(head) >= 377 && head[0] == 0x47 && head[188] == 0x47 && head[376] == 0x47:
		return ".ts"
	case has(0, "ID3"):
		return ".mp3"
	case has(0, "fLaC"):
		return ".flac"
	case has(0, "OggS"):
		return ".ogg"
	case has(0, "%PDF-"):
		return ".pdf"
	case has(0, "\xff\xd8\xff"):
		return ".jpg"
	case has(0, "\x89PNG\r\n\x1a\n"):
		return ".png"
	case has(0, "GIF87a"), has(0, "GIF89a"):
		return ".gif"
	case has(0, "PAR2\x00PKT"):
		return ".par2"
	case has(0, "\x1f\x8b"):
		return ".gz"
	case has(0, "BZh"):
		return ".bz2"
	case has(0, "\xfd7zXZ\x00"):
		return ".xz"
	case has(0x8001, "CD001"):
		return ".iso"
	}
	if reSRT.Match(head[:min(len(head), 64)]) {
		return ".srt"
	}
	return ""
}

var reSRT = regexp.MustCompile(`^(?:\xef\xbb\xbf)?1\r?\n\d\d:\d\d:\d\d,\d\d\d --> `)

// Extensions of the files the post-processing steps treat as media or as
// their subtitles.
var (
	videoExt = map[string]bool{".mkv": true, ".mp4": true, ".m4v": true, ".avi": true, ".mov": true, ".wmv": true,
		".ts": true, ".m2ts": true, ".mpg": true, ".mpeg": true, ".flv": true, ".webm": true}
	audioExt = map[string]bool{".mp3": true, ".flac": true, ".m4a": true, ".ogg": true, ".wav": true}
	subExt   = map[string]bool{".srt": true, ".sub": true, ".idx": true, ".ass": true, ".ssa": true, ".vtt": true}
)

// knownExt reports whether ext is an extension the deobfuscation trusts
// (and so never replaces by the one a signature gives).
func knownExt(ext string) bool {
	e := strings.ToLower(ext)
	return videoExt[e] || audioExt[e] || subExt[e] || e == ".rar" || e == ".zip" || e == ".7z" || e == ".iso" ||
		e == ".par2" || e == ".nfo" || e == ".sfv" || e == ".jpg" || e == ".png" || e == ".txt" || e == ".pdf"
}
