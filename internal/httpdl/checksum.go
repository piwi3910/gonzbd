package httpdl

import (
	"context"
	"crypto/md5"  //nolint:gosec // a checksum the source gives, not a security boundary
	"crypto/sha1" //nolint:gosec // idem
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

// Sum is the expected digest of a file.
type Sum struct {
	Algo string // md5, sha1, sha256 or sha512
	Hex  string // lower case
}

// String is "algorithm:hex", the form the job stores.
func (s Sum) String() string {
	if s.Algo == "" {
		return ""
	}
	return s.Algo + ":" + s.Hex
}

var hexLen = map[string]int{"md5": 32, "sha1": 40, "sha256": 64, "sha512": 128}

// strength orders the algorithms when a source offers several: the strongest is verified.
var strength = []string{"sha512", "sha256", "sha1", "md5"}

func (s Sum) newHash() hash.Hash {
	switch s.Algo {
	case "md5":
		return md5.New() //nolint:gosec // see above
	case "sha1":
		return sha1.New() //nolint:gosec // see above
	case "sha512":
		return sha512.New()
	}
	return sha256.New()
}

// normAlgo maps the spellings of an algorithm (sha-256, SHA256, sha_256) to its name here.
func normAlgo(a string) (string, bool) {
	a = strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(strings.TrimSpace(a)))
	_, ok := hexLen[a]
	return a, ok
}

// ParseChecksum reads a checksum as a person gives it: "sha256:<hex>", "sha-256=<hex>", or a bare
// hex string whose length names the algorithm (32 md5, 40 sha1, 64 sha256, 128 sha512). An empty
// string is no checksum.
func ParseChecksum(raw string) (Sum, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Sum{}, nil
	}
	algo, val := "", raw
	if i := strings.IndexAny(raw, ":="); i > 0 {
		a, ok := normAlgo(raw[:i])
		if !ok {
			return Sum{}, fmt.Errorf("unknown checksum algorithm %q: use md5, sha1, sha256 or sha512", strings.TrimSpace(raw[:i]))
		}
		algo, val = a, strings.TrimSpace(raw[i+1:])
	}
	val = strings.ToLower(val)
	if _, err := hex.DecodeString(val); err != nil || val == "" {
		return Sum{}, errors.New("the checksum is not a hexadecimal string")
	}
	if algo == "" {
		for a, n := range hexLen {
			if len(val) == n {
				algo = a
			}
		}
		if algo == "" {
			return Sum{}, errors.New("cannot tell the checksum algorithm from its length: write it as sha256:<hex>")
		}
	}
	if len(val) != hexLen[algo] {
		return Sum{}, fmt.Errorf("a %s checksum has %d hexadecimal digits", algo, hexLen[algo])
	}
	return Sum{Algo: algo, Hex: val}, nil
}

// fromHeaders reads the digest the server states for the whole file: a Digest header (RFC 3230,
// "sha-256=<base64>"), Repr-Digest (RFC 9530, "sha-256=:<base64>:"), and for a response that is the
// whole file also Content-Digest and Content-MD5. partial says the response is a range, whose
// content digests describe the range and not the file.
func fromHeaders(h http.Header, partial bool) (Sum, bool) {
	var found []Sum
	add := func(algo, b64 string) {
		a, ok := normAlgo(algo)
		if !ok {
			return
		}
		raw, err := base64.StdEncoding.DecodeString(strings.Trim(strings.TrimSpace(b64), ":"))
		if err != nil || len(raw)*2 != hexLen[a] {
			// RFC 3230 also allows hex for some algorithms.
			if _, herr := hex.DecodeString(strings.TrimSpace(b64)); herr == nil && len(strings.TrimSpace(b64)) == hexLen[a] {
				found = append(found, Sum{Algo: a, Hex: strings.ToLower(strings.TrimSpace(b64))})
			}
			return
		}
		found = append(found, Sum{Algo: a, Hex: hex.EncodeToString(raw)})
	}
	parse := func(v string) {
		for _, part := range strings.Split(v, ",") {
			if k, val, ok := strings.Cut(part, "="); ok {
				add(k, val)
			}
		}
	}
	for _, v := range h.Values("Digest") {
		parse(v)
	}
	for _, v := range h.Values("Repr-Digest") {
		parse(v)
	}
	if !partial {
		for _, v := range h.Values("Content-Digest") {
			parse(v)
		}
		if v := h.Get("Content-MD5"); v != "" {
			add("md5", v)
		}
	}
	return strongest(found)
}

func strongest(found []Sum) (Sum, bool) {
	for _, a := range strength {
		for _, s := range found {
			if s.Algo == a {
				return s, true
			}
		}
	}
	return Sum{}, false
}

var hexToken = regexp.MustCompile(`[0-9a-fA-F]+`)

// fromSidecar reads the checksum file of a download ("<hex>  <name>", "<hex>", or the BSD form
// "SHA256 (<name>) = <hex>"). With several lines the one naming file is used; a single line is used
// whatever it names.
func fromSidecar(algo string, body []byte, file string) (Sum, bool) {
	want := hexLen[algo]
	var first string
	lines := 0
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var tok string
		for _, t := range hexToken.FindAllString(line, -1) {
			if len(t) == want {
				tok = strings.ToLower(t)
				break
			}
		}
		if tok == "" {
			continue
		}
		lines++
		if first == "" {
			first = tok
		}
		if file != "" && strings.Contains(line, file) {
			return Sum{Algo: algo, Hex: tok}, true
		}
	}
	if lines == 1 {
		return Sum{Algo: algo, Hex: first}, true
	}
	return Sum{}, false
}

// fileSum hashes the file at path with the algorithm of want, checking ctx between reads.
func fileSum(ctx context.Context, path string, want Sum) (string, error) {
	f, err := os.Open(path) //nolint:gosec // the job's own file
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := want.newHash()
	buf := make([]byte, 256<<10)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := f.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n])
		}
		if errors.Is(err, io.EOF) {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}
