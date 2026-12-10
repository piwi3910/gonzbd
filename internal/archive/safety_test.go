package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type zipEntry struct {
	name string
	body string
	mode fs.FileMode // 0 means a regular 0644 file
}

func buildZIP(t *testing.T, entries []zipEntry) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return writeTemp("hostile.zip", buf.Bytes())(t)
}

// layout is the sandbox every safety case runs in: <base>/dest is the job
// directory and <base>/outside is a sentinel that must stay empty.
type layout struct{ base, dest, outside string }

func newLayout(t *testing.T) layout {
	t.Helper()
	l := layout{base: t.TempDir()}
	l.dest = filepath.Join(l.base, "dest")
	l.outside = filepath.Join(l.base, "outside")
	for _, d := range []string{l.dest, l.outside} {
		if err := os.Mkdir(d, 0o755); err != nil { //nolint:gosec // test sandbox
			t.Fatal(err)
		}
	}
	return l
}

// assertContained fails if anything exists in the sandbox outside dest.
func (l layout) assertContained(t *testing.T) {
	t.Helper()
	err := filepath.WalkDir(l.base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case p == l.base || p == l.dest || p == l.outside:
		case strings.HasPrefix(p, l.dest+string(filepath.Separator)):
		default:
			t.Errorf("path exists outside the destination: %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (l layout) files(t *testing.T) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(l.dest, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(l.dest, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(out)
	return out
}

func extractCollect(t *testing.T, path string, dest string) (Result, []EntryEvent, error) {
	t.Helper()
	var events []EntryEvent
	res, err := Extract(context.Background(), path, Options{Dest: dest, OnEntry: func(e EntryEvent) { events = append(events, e) }})
	return res, events, err
}

func rejectedNames(rs []Rejection) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Name)
	}
	slices.Sort(out)
	return out
}

// TestArchivePathSafety feeds hostile archives (".." entries, absolute and
// drive-letter names, symlink entries and write-through-symlink, pre-planted
// symlinks, huge and odd names) and asserts that nothing is created outside
// Dest and that every refusal is reported. It fails if the sink stops
// rejecting ".." components, follows a symlink, or skips the OnEntry report.
func TestArchivePathSafety(t *testing.T) {
	absTarget := fmt.Sprintf("/tmp/gonzbd-archive-test-evil-%d", os.Getpid())

	t.Run("zip-traversal-and-absolute", func(t *testing.T) {
		l := newLayout(t)
		z := buildZIP(t, []zipEntry{
			{name: "../evil", body: "x"},
			{name: "a/../../evil2", body: "x"},
			{name: `..\evil3`, body: "x"},
			{name: "dir/../../../../../../etc/passwd", body: "x"},
			{name: absTarget, body: "abs"},
			{name: `C:\windows\evil.txt`, body: "drive"},
			{name: "//unc/share/file.txt", body: "unc"},
			{name: "ok.txt", body: "ok"},
		})
		res, events, err := extractCollect(t, z, l.dest)
		if err != nil {
			t.Fatal(err)
		}
		l.assertContained(t)
		if _, err := os.Lstat(absTarget); err == nil {
			_ = os.Remove(absTarget)
			t.Fatalf("absolute entry escaped to %s", absTarget)
		}
		wantRej := []string{"../evil", "a/../../evil2", `..\evil3`, "dir/../../../../../../etc/passwd"}
		slices.Sort(wantRej)
		if got := rejectedNames(res.Rejected); !slices.Equal(got, wantRej) {
			t.Errorf("rejected = %q, want %q", got, wantRej)
		}
		for _, r := range res.Rejected {
			if r.Kind != RejectTraversal {
				t.Errorf("%q rejected as %s, want traversal", r.Name, r.Kind)
			}
		}
		// Absolute and drive-letter names are made relative, inside Dest.
		wantFiles := []string{"ok.txt", "unc/share/file.txt", "windows/evil.txt", strings.TrimPrefix(absTarget, "/")}
		slices.Sort(wantFiles)
		if got := l.files(t); !slices.Equal(got, wantFiles) {
			t.Errorf("files = %q, want %q", got, wantFiles)
		}
		var nrej int
		for _, e := range events {
			if e.Kind == EventRejected {
				nrej++
			}
		}
		if nrej != len(wantRej) {
			t.Errorf("OnEntry saw %d rejections, want %d", nrej, len(wantRej))
		}
	})

	t.Run("zip-symlink-escape-and-write-through", func(t *testing.T) {
		l := newLayout(t)
		z := buildZIP(t, []zipEntry{
			{name: "link", body: "../outside", mode: fs.ModeSymlink | 0o777},
			{name: "link/payload.txt", body: "pwned"},
			{name: "abs-link", body: "/etc", mode: fs.ModeSymlink | 0o777},
			{name: "ok.txt", body: "ok"},
		})
		res, _, err := extractCollect(t, z, l.dest)
		if err != nil {
			t.Fatal(err)
		}
		l.assertContained(t)
		if ents, _ := os.ReadDir(l.outside); len(ents) != 0 {
			t.Fatalf("write-through-symlink reached the outside directory: %v", ents)
		}
		if got, want := rejectedNames(res.Rejected), []string{"abs-link", "link"}; !slices.Equal(got, want) {
			t.Errorf("rejected = %q, want %q", got, want)
		}
		for _, r := range res.Rejected {
			if r.Kind != RejectLink {
				t.Errorf("%q rejected as %s, want link", r.Name, r.Kind)
			}
		}
		fi, err := os.Lstat(filepath.Join(l.dest, "link"))
		if err != nil || fi.Mode()&fs.ModeSymlink != 0 {
			t.Errorf("a symlink was created for the link entry: %v %v", fi, err)
		}
	})

	t.Run("preplanted-symlinks-in-dest", func(t *testing.T) {
		l := newLayout(t)
		if err := os.Symlink(l.outside, filepath.Join(l.dest, "sub")); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(l.outside, "victim")
		if err := os.WriteFile(target, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(l.dest, "f.txt")); err != nil {
			t.Fatal(err)
		}
		z := buildZIP(t, []zipEntry{
			{name: "sub/x.txt", body: "pwned"},
			{name: "f.txt", body: "pwned"},
			{name: "ok.txt", body: "ok"},
		})
		res, _, err := extractCollect(t, z, l.dest)
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(target); string(b) != "original" { //nolint:gosec // test sandbox
			t.Fatalf("file behind a planted symlink was overwritten: %q", b)
		}
		if ents, _ := os.ReadDir(l.outside); len(ents) != 1 {
			t.Fatalf("outside directory changed: %v", ents)
		}
		if got, want := rejectedNames(res.Rejected), []string{"f.txt", "sub/x.txt"}; !slices.Equal(got, want) {
			t.Errorf("rejected = %q, want %q", got, want)
		}
	})

	t.Run("odd-names", func(t *testing.T) {
		l := newLayout(t)
		long := strings.Repeat("a", 300) + ".txt"
		longPath := strings.Repeat("d/", 2500) + "f.txt"
		z := buildZIP(t, []zipEntry{
			{name: long, body: "long"},
			{name: longPath, body: "deep"},
			{name: "ctl\x01\x7fname.txt", body: "ctl"},
			{name: `we<ir>d:"n|a?m*e.txt`, body: "chars"},
			{name: "CON.txt", body: "reserved"},
			{name: "trailing. ", body: "dots"},
			{name: "nul\x00byte", body: "nul"},
			{name: "bad-utf8-\xff\xfe.txt", body: "utf8"},
			{name: "Case.txt", body: "1"},
			{name: "case.TXT", body: "2"},
			{name: "dup.txt", body: "1"},
			{name: "dup.txt", body: "2"},
			{name: "./dot/./x.txt", body: "dot"},
		})
		res, events, err := extractCollect(t, z, l.dest)
		if err != nil {
			t.Fatal(err)
		}
		l.assertContained(t)
		wantFiles := []string{
			strings.Repeat("a", 251) + ".txt",
			"ctl__name.txt",
			"we_ir_d__n_a_m_e.txt",
			"_CON.txt",
			"trailing",
			"bad-utf8-__.txt",
			"Case.txt",
			"dup.txt",
			"dot/x.txt",
		}
		slices.Sort(wantFiles)
		if got := l.files(t); !slices.Equal(got, wantFiles) {
			t.Errorf("files = %q\nwant    %q", got, wantFiles)
		}
		wantRej := []string{longPath, "nul\x00byte", "case.TXT", "dup.txt"}
		slices.Sort(wantRej)
		if got := rejectedNames(res.Rejected); !slices.Equal(got, wantRej) {
			t.Errorf("rejected = %q, want %q", got, wantRej)
		}
		var sanitized int
		for _, e := range events {
			if e.Kind == EventSanitized {
				sanitized++
				if e.Reason == "" || e.Path == "" {
					t.Errorf("sanitize event without reason or path: %+v", e)
				}
			}
		}
		if sanitized < 6 {
			t.Errorf("only %d sanitize events reported", sanitized)
		}
	})

	for _, name := range []string{"rar5-traversal.rar", "rar4-traversal.rar"} {
		t.Run(name, func(t *testing.T) {
			l := newLayout(t)
			res, _, err := extractCollect(t, filepath.Join(fixtureDir, name), l.dest)
			if err != nil {
				t.Fatal(err)
			}
			l.assertContained(t)
			if _, err := os.Lstat("/abs/evil/x.txt"); err == nil {
				t.Fatal("absolute RAR entry escaped to /abs")
			}
			if got := rejectedNames(res.Rejected); len(got) != 2 {
				t.Errorf("rejected = %q, want the two entries with .. components", got)
			}
			want := []string{"abs/evil/x.txt", "x.txt"}
			if got := l.files(t); !slices.Equal(got, want) {
				t.Errorf("files = %q, want %q", got, want)
			}
		})
	}

	t.Run("rar5-symlink-entry", func(t *testing.T) {
		l := newLayout(t)
		res, _, err := extractCollect(t, filepath.Join(fixtureDir, "rar5-symlink.rar"), l.dest)
		if err != nil {
			t.Fatal(err)
		}
		l.assertContained(t)
		if got, want := rejectedNames(res.Rejected), []string{"escape"}; !slices.Equal(got, want) {
			t.Errorf("rejected = %q, want %q", got, want)
		}
		if got, want := l.files(t), []string{"file.txt"}; !slices.Equal(got, want) {
			t.Errorf("files = %q, want %q", got, want)
		}
	})

	t.Run("cleanName", func(t *testing.T) {
		cases := []struct {
			in, want string
			reject   bool
		}{
			{"a/b.txt", "a/b.txt", false},
			{`a\b.txt`, "a/b.txt", false},
			{"/etc/passwd", "etc/passwd", false},
			{"../x", "", true},
			{"a/../x", "", true},
			{"a/..", "", true},
			{"..", "", true},
			{"", "", true},
			{"/", "", true},
			{"./", "", true},
			{"a//b", "a/b", false},
			{"dir/", "dir", false},
			{"...", "_", false},
			{"a/.../b", "a/_/b", false},
		}
		for _, c := range cases {
			got, _, rej := cleanName(c.in)
			if c.reject != (rej != nil) || got != c.want {
				t.Errorf("cleanName(%q) = %q, rejected=%v; want %q, rejected=%v", c.in, got, rej != nil, c.want, c.reject)
			}
		}
	})
}

// TestExtractRollbackOnError checks that a failing archive leaves nothing
// behind by default and keeps verified files with KeepOnError. It fails if the
// rollback or the temp-file cleanup is removed.
func TestExtractRollbackOnError(t *testing.T) {
	src := readFixture(t, "rar5-single.rar")
	bad := writeTemp("late-damage.rar", func() []byte {
		b := bytes.Clone(src)
		b[len(b)-200] ^= 0xff
		return b
	}())

	dest := t.TempDir()
	_, err := Extract(context.Background(), bad(t), Options{Dest: dest})
	if !errors.Is(err, ErrCorrupt) {
		t.Fatalf("error = %v, want ErrCorrupt", err)
	}
	assertEmptyDir(t, dest)

	dest = t.TempDir()
	res, err := Extract(context.Background(), bad(t), Options{Dest: dest, KeepOnError: true})
	if !errors.Is(err, ErrCorrupt) {
		t.Fatalf("error = %v, want ErrCorrupt", err)
	}
	// Whatever was kept is verified and complete: no temp files, and every
	// reported file exists.
	for _, f := range res.Files {
		if _, err := os.Stat(filepath.Join(dest, f)); err != nil {
			t.Errorf("reported file missing: %v", err)
		}
	}
	_ = filepath.WalkDir(dest, func(p string, d fs.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".part") {
			t.Errorf("temp file left behind: %s", p)
		}
		return nil
	})
}
