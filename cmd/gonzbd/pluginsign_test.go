package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPluginSignCLI: the author's tool makes a key, packs a folder, signs the
// package and verifies it, and a package changed afterwards no longer verifies.
// Fails if a signature verifies for a different package or key, or the private
// key file is readable by others.
func TestPluginSignCLI(t *testing.T) {
	dir := t.TempDir()
	plug := filepath.Join(dir, "src")
	if err := os.MkdirAll(plug, 0o750); err != nil {
		t.Fatal(err)
	}
	for n, c := range map[string]string{
		"gonzbd-plugin.json": `{"id":"signed-one","name":"Signed","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["log"]}`,
		"index.js":           "function onEvent() {}",
	} {
		if err := os.WriteFile(filepath.Join(plug, n), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run2 := func(args ...string) (string, string, int) {
		var out, errb bytes.Buffer
		code := run(append([]string{"plugin"}, args...), &out, &errb)
		return out.String(), errb.String(), code
	}
	key := filepath.Join(dir, "key")
	out, _, code := run2("keygen", "-out", key)
	if code != 0 {
		t.Fatal("keygen failed")
	}
	if st, err := os.Stat(key); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("key file: %v %v", st, err)
	}
	var pub string
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(l, "public key:  "); ok {
			pub = v
		}
	}
	if pub == "" {
		t.Fatalf("no public key in %q", out)
	}
	if _, _, code := run2("keygen", "-out", key); code == 0 {
		t.Error("keygen overwrote an existing key")
	}
	pkg := filepath.Join(dir, "p.zip")
	if _, e, code := run2("pack", "-o", pkg, plug); code != 0 {
		t.Fatalf("pack: %s", e)
	}
	if _, e, code := run2("sign", "-key", key, pkg); code != 0 {
		t.Fatalf("sign: %s", e)
	}
	if out, e, code := run2("verify", "-pub", pub, pkg); code != 0 || !strings.Contains(out, "ok") {
		t.Fatalf("verify: %s %s", out, e)
	}
	// Another key does not verify.
	other := filepath.Join(dir, "other")
	out2, _, _ := run2("keygen", "-out", other)
	var pub2 string
	for _, l := range strings.Split(out2, "\n") {
		if v, ok := strings.CutPrefix(l, "public key:  "); ok {
			pub2 = v
		}
	}
	if _, _, code := run2("verify", "-pub", pub2, pkg); code == 0 {
		t.Error("another key verified the signature")
	}
	// A changed package does not verify.
	b, _ := os.ReadFile(pkg) //nolint:gosec // test file
	b[len(b)/2] ^= 0xff
	if err := os.WriteFile(pkg, b, 0o600); err != nil { //nolint:gosec // a path in the test's temp folder
		t.Fatal(err)
	}
	if _, _, code := run2("verify", "-pub", pub, pkg); code == 0 {
		t.Error("a changed package verified")
	}
}
