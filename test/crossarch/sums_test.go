package crossarch

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// fixtureSums reads testdata/archives/SHA256SUMS ("sum  size  name"): the
// files every RAR fixture unpacks to.
func fixtureSums(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(archivesDir, "SHA256SUMS")) //nolint:gosec // fixed fixture path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if fs := strings.Fields(sc.Text()); len(fs) >= 3 {
			out[strings.Join(fs[2:], " ")] = fs[0]
		}
	}
	return out
}
