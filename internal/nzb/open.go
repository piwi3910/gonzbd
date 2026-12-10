package nzb

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
)

// maxZipBytes bounds the in-memory buffer used for zip input.
const maxZipBytes = 256 << 20

type format int

const (
	fmtUnknown format = iota
	fmtXML
	fmtGzip
	fmtBzip2
	fmtZip
	fmtRar
)

func sniff(head []byte) format {
	switch {
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		return fmtGzip
	case bytes.HasPrefix(head, []byte("BZh")):
		return fmtBzip2
	case bytes.HasPrefix(head, []byte("PK\x03\x04")), bytes.HasPrefix(head, []byte("PK\x05\x06")):
		return fmtZip
	case bytes.HasPrefix(head, []byte("Rar!")):
		return fmtRar
	}
	t := bytes.TrimPrefix(head, []byte("\xef\xbb\xbf"))
	t = bytes.TrimLeft(t, " \t\r\n")
	if len(t) > 0 && t[0] == '<' {
		return fmtXML
	}
	return fmtUnknown
}

// Open reads an NZB from r, which may be plain XML, gzip, bzip2 or a zip of
// .nzb files. The format is detected from content first and from the file
// name extension second. Each NZB found is returned in order.
func Open(name string, r io.Reader) ([]*NZB, error) {
	br := bufio.NewReader(r)
	head, _ := br.Peek(16)
	if len(head) == 0 {
		return nil, unsupported("empty input")
	}
	f := sniff(head)
	if f == fmtUnknown {
		lower := strings.ToLower(name)
		switch {
		case strings.HasSuffix(lower, ".gz"):
			f = fmtGzip
		case strings.HasSuffix(lower, ".bz2"):
			f = fmtBzip2
		case strings.HasSuffix(lower, ".zip"):
			f = fmtZip
		}
		// Extension alone cannot make non-matching bytes valid; the
		// decoders below reject them with a clear error.
	}
	switch f {
	case fmtXML:
		return parseOne(br)
	case fmtGzip:
		zr, err := gzip.NewReader(br)
		if err != nil {
			return nil, unsupported("corrupt gzip: %v", err)
		}
		defer func() { _ = zr.Close() }()
		return parseOne(capped(zr))
	case fmtBzip2:
		return parseOne(capped(bzip2.NewReader(br)))
	case fmtZip:
		return openZip(br)
	case fmtRar:
		return nil, unsupported("RAR archives are not NZB files")
	}
	return nil, unsupported("unrecognised content (not XML, gzip, bzip2 or zip)")
}

func parseOne(r io.Reader) ([]*NZB, error) {
	// Decompressed payloads must still look like XML.
	br := bufio.NewReader(r)
	head, _ := br.Peek(16)
	if len(head) == 0 {
		return nil, unsupported("empty input")
	}
	if sniff(head) != fmtXML {
		return nil, unsupported("payload is not XML")
	}
	n, err := Parse(br)
	if err != nil {
		return nil, err
	}
	return []*NZB{n}, nil
}

func openZip(r io.Reader) ([]*NZB, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxZipBytes+1))
	if err != nil {
		return nil, fmt.Errorf("nzb: read zip: %w", err)
	}
	if len(data) > maxZipBytes {
		return nil, unsupported("zip larger than %d bytes", maxZipBytes)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, unsupported("corrupt zip: %v", err)
	}
	var out []*NZB
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() || !strings.HasSuffix(strings.ToLower(zf.Name), ".nzb") {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return nil, fmt.Errorf("nzb: zip member %q: %w", zf.Name, err)
		}
		n, err := Parse(rc)
		_ = rc.Close()
		if err != nil {
			return nil, fmt.Errorf("zip member %q: %w", zf.Name, err)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, unsupported("zip contains no .nzb files")
	}
	return out, nil
}

// maxDecompressedBytes bounds what a compressed NZB may expand to, so a
// decompression bomb fails clearly instead of exhausting memory.
// It is a variable so tests can lower it.
var maxDecompressedBytes int64 = 256 << 20

// ErrTooLarge reports a compressed NZB that expands past the size cap
// (256 MiB).
var ErrTooLarge = fmt.Errorf("%w: compressed NZB expands beyond the size cap", ErrUnsupported)

type cappedReader struct {
	r    io.Reader
	left int64
}

func capped(r io.Reader) io.Reader { return &cappedReader{r: r, left: maxDecompressedBytes} }

func (c *cappedReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, ErrTooLarge
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}
