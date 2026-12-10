package nzb

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func loadFixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/show.nzb")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestParseModel fails if sorting, dedupe, empty-ID dropping, empty-file
// dropping, meta lowercasing, Bytes summing or filename extraction regress.
func TestParseModel(t *testing.T) {
	n, err := Parse(bytes.NewReader(loadFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	if got := n.Meta["password"]; !reflect.DeepEqual(got, []string{"secret"}) {
		t.Errorf("password meta = %v", got)
	}
	if got := n.Meta["tag"]; !reflect.DeepEqual(got, []string{"TV", "HD"}) {
		t.Errorf("tag meta = %v", got)
	}
	if len(n.Files) != 2 {
		t.Fatalf("files = %d, want 2 (zero-segment file dropped)", len(n.Files))
	}
	f := n.Files[0]
	if f.Filename != "show.s01e01.mkv" || f.Date != 1700000000 || len(f.Groups) != 2 {
		t.Errorf("file0 = %+v", f)
	}
	var ids []string
	for i, s := range f.Segments {
		if s.Number != i+1 {
			t.Errorf("segment %d has number %d", i, s.Number)
		}
		ids = append(ids, s.MessageID)
	}
	want := []string{"part1of3.abc@news.example", "part2of3.abc@news.example", "part3of3.abc@news.example"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if f.Bytes != 1750000 || n.TotalBytes() != 1751200 {
		t.Errorf("Bytes = %d, TotalBytes = %d", f.Bytes, n.TotalBytes())
	}
}

// TestFilenameFromSubject fails if quoted/yEnc-pattern extraction or the
// path-traversal sanitising changes.
func TestFilenameFromSubject(t *testing.T) {
	cases := map[string]string{
		`[1/3] - "show.mkv" yEnc (1/50)`:  "show.mkv",
		`Some post name.ext (1/23)`:       "Some post name.ext",
		`name.ext yEnc (1/23)`:            "name.ext",
		`  plain subject  `:               "plain subject",
		`"../../etc/passwd" yEnc (1/1)`:   "passwd",
		`"..\..\evil.exe" yEnc (1/1)`:     "evil.exe",
		`"a..b.mkv"`:                      "ab.mkv",
		``:                                "unnamed",
		"\"bad\x00name.bin\" yEnc (1/2)":  "badname.bin",
		`"/abs/path/file.rar" yEnc (1/2)`: "file.rar",
	}
	for in, want := range cases {
		if got := filenameFromSubject(in); got != want {
			t.Errorf("filenameFromSubject(%q) = %q, want %q", in, got, want)
		}
	}
}

func gz(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
}

func bz2(t *testing.T, b []byte) []byte {
	t.Helper()
	cmd := exec.Command("bzip2", "-c")
	cmd.Stdin = bytes.NewReader(b)
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("bzip2 binary unavailable: %v", err)
	}
	return out
}

func zipOf(members map[string][]byte, order []string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range order {
		f, _ := w.Create(name)
		_, _ = f.Write(members[name])
	}
	_ = w.Close()
	return buf.Bytes()
}

// TestNZBInputFormats fails if any container is not detected/unwrapped into the
// same model, or if junk input stops failing with a clear error.
func TestNZBInputFormats(t *testing.T) {
	plain := loadFixture(t)
	ref, err := Parse(bytes.NewReader(plain))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("same model", func(t *testing.T) {
		cases := []struct {
			name, file string
			data       []byte
		}{
			{"plain", "a.nzb", plain},
			{"gz", "a.nzb.gz", gz(t, plain)},
			{"bz2", "a.nzb.bz2", bz2(t, plain)},
			{"zip", "a.zip", zipOf(map[string][]byte{"a.nzb": plain}, []string{"a.nzb"})},
			{"gz wrong extension", "a.bin", gz(t, plain)},
			{"plain with BOM", "a.nzb", append([]byte("\xef\xbb\xbf"), plain...)},
		}
		for _, c := range cases {
			got, err := Open(c.file, bytes.NewReader(c.data))
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
				continue
			}
			if len(got) != 1 || !reflect.DeepEqual(got[0], ref) {
				t.Errorf("%s: model differs from plain parse", c.name)
			}
		}
	})
	t.Run("zip with several nzb and junk members", func(t *testing.T) {
		z := zipOf(map[string][]byte{"b.nzb": plain, "readme.txt": []byte("hi"), "a.NZB": plain},
			[]string{"b.nzb", "readme.txt", "a.NZB"})
		got, err := Open("x.zip", bytes.NewReader(z))
		if err != nil || len(got) != 2 {
			t.Fatalf("got %d nzbs, err %v", len(got), err)
		}
	})
	t.Run("errors", func(t *testing.T) {
		png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
		rar := []byte("Rar!\x1a\x07\x01\x00junkjunk")
		noNZB := zipOf(map[string][]byte{"x.txt": []byte("x")}, []string{"x.txt"})
		cases := []struct {
			name, file string
			data       []byte
			unsup      bool
		}{
			{"png", "a.nzb", png, true},
			{"rar", "a.nzb", rar, true},
			{"empty", "a.nzb", nil, true},
			{"non-nzb xml", "a.nzb", []byte(`<?xml version="1.0"?><rss><channel/></rss>`), true},
			{"zip without nzb", "a.zip", noNZB, true},
			{"truncated xml", "a.nzb", plain[:len(plain)/2], false},
			{"truncated gzip", "a.nzb.gz", gz(t, plain)[:40], false},
			{"corrupt zip", "a.zip", []byte("PK\x03\x04garbage"), true},
			{"nzb without files", "a.nzb", []byte(`<nzb><head/></nzb>`), true},
		}
		for _, c := range cases {
			got, err := Open(c.file, bytes.NewReader(c.data))
			if err == nil || got != nil {
				t.Errorf("%s: want error and no result, got %v, %v", c.name, got, err)
				continue
			}
			if c.unsup && !errors.Is(err, ErrUnsupported) {
				t.Errorf("%s: err %v is not ErrUnsupported", c.name, err)
			}
		}
	})
}

// TestParseRejectsOversizedText fails if the per-element text cap is removed.
func TestParseRejectsOversizedText(t *testing.T) {
	doc := `<nzb><head><meta type="x">` + strings.Repeat("a", maxTextBytes+10) + `</meta></head></nzb>`
	if _, err := Parse(strings.NewReader(doc)); err == nil {
		t.Fatal("expected error for oversized element text")
	}
}

// TestParseLargeNZBMemory fails if the parser starts buffering the input (or
// otherwise retains more than the parsed model): peak heap growth must stay
// under memoryCeiling for a ~200 MB document streamed through a pipe.
func TestParseLargeNZBMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("large NZB memory test skipped in -short mode")
	}
	const target = 200 << 20
	pr, pw := io.Pipe()
	var segments int64
	go func() {
		bw := &countingWriter{w: pw}
		_, _ = io.WriteString(bw, `<?xml version="1.0"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><head><meta type="title">big</meta></head>`)
		for f := 0; bw.n < target; f++ {
			fmt.Fprintf(bw, `<file poster="p@example.com" date="1700000000" subject="[%d] - &quot;file%d.rar&quot; yEnc (1/9999)"><groups><group>alt.binaries.test</group></groups><segments>`, f, f)
			for s := 1; s <= 5000 && bw.n < target; s++ {
				fmt.Fprintf(bw, `<segment bytes="716800" number="%d">%08x-%04d-4a1b-9c3d-%012x@news.example.com</segment>`+"\n", s, f, s, f*5000+s)
				atomic.AddInt64(&segments, 1)
			}
			_, _ = io.WriteString(bw, `</segments></file>`)
		}
		_, _ = io.WriteString(bw, `</nzb>`)
		_ = pw.Close()
	}()

	// A tight GC target keeps uncollected garbage from masking real retention.
	defer debug.SetGCPercent(debug.SetGCPercent(25))
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	var peak atomic.Uint64
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				if m.HeapInuse > peak.Load() {
					peak.Store(m.HeapInuse)
				}
			}
		}
	}()
	n, err := Parse(pr)
	close(stop)
	<-done
	if err != nil {
		t.Fatal(err)
	}
	segs := atomic.LoadInt64(&segments)
	var got int64
	for _, f := range n.Files {
		got += int64(len(f.Segments))
	}
	if got != segs {
		t.Fatalf("parsed %d segments, generated %d", got, segs)
	}
	var growth int64
	if p := peak.Load(); p > base.HeapInuse {
		growth = int64(p - base.HeapInuse) //nolint:gosec // bounded by heap size
	}
	ceiling := memoryCeiling(segs)
	t.Logf("input ~%d MiB, %d segments, peak heap growth %d MiB, ceiling %d MiB",
		target>>20, segs, growth>>20, ceiling>>20)
	if growth > ceiling {
		t.Fatalf("peak heap growth %d MiB exceeds ceiling %d MiB", growth>>20, ceiling>>20)
	}
	runtime.KeepAlive(n)
}

// memoryCeiling is the documented bound: the model costs one Segment (32 B)
// plus a message-ID string (64 B size class for ~53 B IDs) per article; slice
// growth and the 25% GC target add up to 1.5x, plus 64 MiB fixed slack.
func memoryCeiling(segments int64) int64 {
	const perSegment = 32 + 64
	return segments*perSegment*3/2 + 64<<20
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// FuzzNZBParse fails (crashes) if Parse or Open panic on arbitrary input.
func FuzzNZBParse(f *testing.F) {
	plain, _ := os.ReadFile("testdata/show.nzb")
	f.Add(plain)
	f.Add([]byte(`<nzb><file subject="x"><segments><segment number="1" bytes="1">a</segment></segments></file></nzb>`))
	f.Add([]byte(`<!DOCTYPE nzb [<!ENTITY a "aaaa">]><nzb>&a;&a;</nzb>`))
	f.Add([]byte("Rar!\x1a\x07"))
	f.Add([]byte("PK\x03\x04"))
	f.Add([]byte{0x1f, 0x8b, 8})
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Parse(bytes.NewReader(data))
		_, _ = Open("f.nzb", bytes.NewReader(data))
	})
}
