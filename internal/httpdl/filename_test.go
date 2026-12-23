package httpdl

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHTTPFilename fails if the name of a downloaded file does not come from Content-Disposition
// (plain and RFC 6266 UTF-8 forms) or else the address, or if a name can leave the job's folder, hide
// as a dotfile, carry control or reserved characters, or be empty.
func TestHTTPFilename(t *testing.T) {
	u := func(s string) *url.URL { p, _ := url.Parse(s); return p }
	cases := []struct {
		name, cd, addr, want string
	}{
		{"content-disposition", `attachment; filename="report.pdf"`, "http://h/dl?id=3", "report.pdf"},
		{"content-disposition wins over the path", `attachment; filename=a.zip`, "http://h/files/other.bin", "a.zip"},
		{"utf-8 form", `attachment; filename*=UTF-8''na%C3%AFve%20caf%C3%A9.txt`, "http://h/x", "naïve café.txt"},
		{"from the path", "", "http://h/files/archive.tar.gz?token=abc", "archive.tar.gz"},
		{"from an escaped path", "", "http://h/files/my%20file.iso", "my file.iso"},
		{"path in the header", `attachment; filename="../../etc/passwd"`, "http://h/x", "passwd"},
		{"windows path in the header", `attachment; filename="C:\\Users\\me\\evil.exe"`, "http://h/x", "evil.exe"},
		{"encoded traversal in the path", "", "http://h/a/..%2f..%2fsecret.txt", "secret.txt"},
		{"dotfile", `attachment; filename=".bashrc"`, "http://h/x", "bashrc"},
		{"only dots", `attachment; filename=".."`, "http://h/", "download"},
		{"control characters", "attachment; filename=\"a\x01b\u202eexe.txt\"", "http://h/x", "abexe.txt"},
		{"reserved characters", `attachment; filename="a:b*c?d.txt"`, "http://h/x", "a_b_c_d.txt"},
		{"empty header filename falls back to the path", `attachment; filename=""`, "http://h/real.bin", "real.bin"},
		{"nothing at all", "", "http://h/", "download"},
		{"too long", `attachment; filename="` + strings.Repeat("x", 400) + `.txt"`, "http://h/x", strings.Repeat("x", 200)},
	}
	for _, c := range cases {
		if got := FileName(c.cd, u(c.addr)); got != c.want {
			t.Errorf("%s: FileName(%q, %q) = %q, want %q", c.name, c.cd, c.addr, got, c.want)
		}
	}

	// End to end: a hostile header names a file inside the job's folder, and nothing escapes.
	data := payload(50<<10, 8)
	srv := newFileServer(t, data, true)
	srv.set(func() { srv.headers["Content-Disposition"] = `attachment; filename="../../../evil.bin"` })
	e := newEnv(t, srv)
	j, src := e.newJob(srv.URL+"/file", "")
	res, err := e.run(New(e.opt), j, src)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(res.Path) != filepath.Join(e.dir, j.ID) || res.Name != "evil.bin" {
		t.Errorf("the file is %q (%s), want evil.bin inside the job's folder", res.Path, res.Name)
	}
	if got, _ := os.ReadFile(res.Path); !bytes.Equal(got, data) { //nolint:gosec // a test file
		t.Error("the file differs")
	}
	if _, err := os.Stat(filepath.Join(e.dir, "evil.bin")); !os.IsNotExist(err) {
		t.Error("a file was written outside the job's folder")
	}
}
