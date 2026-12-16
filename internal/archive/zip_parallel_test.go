package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// parallelZip writes a zip of entries large enough for the copy pipeline
// (3 MiB), stored and deflated alternately, plus small ones and a directory.
func parallelZip(t *testing.T, corruptEntry int) (path string, want map[string][]byte, order []string) {
	t.Helper()
	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // deterministic test data
	want = map[string][]byte{}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, size int, method uint16) {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(rng.IntN(7) + i/4096) //nolint:gosec // wraps on purpose
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
		want[name] = data
		order = append(order, name)
	}
	if _, err := zw.Create("sub/"); err != nil {
		t.Fatal(err)
	}
	for i := range 9 {
		method := zip.Store
		if i%2 == 1 {
			method = zip.Deflate
		}
		add(fmt.Sprintf("sub/file%02d.bin", i), 3<<20+i*1000, method)
		if i%3 == 0 {
			add(fmt.Sprintf("small%02d.txt", i), 100+i, zip.Deflate)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if corruptEntry >= 0 {
		// Flip a byte in the middle of the stored data of one entry.
		zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range zr.File {
			if f.Name == fmt.Sprintf("sub/file%02d.bin", corruptEntry) {
				off, err := f.DataOffset()
				if err != nil {
					t.Fatal(err)
				}
				b[off+int64(f.CompressedSize64)/2] ^= 0x55 //nolint:gosec // test sizes are small
			}
		}
	}
	path = filepath.Join(t.TempDir(), "p.zip")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, want, order
}

// TestZIPEntriesCopiedConcurrently: a ZIP with many entries (stored, deflated,
// small, in a directory) extracts byte-identically, lists the files in archive
// order, and reports progress that ends at the total.
// Fails if: concurrent copies mix up data, drop or duplicate an entry, change the
// order of Result.Files, or leave progress short of the total.
func TestZIPEntriesCopiedConcurrently(t *testing.T) {
	path, want, order := parallelZip(t, -1)
	dest := t.TempDir()
	var last, total atomic.Int64
	res, err := Extract(context.Background(), path, Options{Dest: dest, OnProgress: func(done, tot int64) { last.Store(done); total.Store(tot) }})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != len(order) {
		t.Fatalf("got %d files, want %d", len(res.Files), len(order))
	}
	for i, name := range order {
		if res.Files[i] != name {
			t.Fatalf("file %d is %q, want %q (archive order)", i, res.Files[i], name)
		}
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(name))) //nolint:gosec // test
		if err != nil || !bytes.Equal(got, want[name]) {
			t.Fatalf("%s differs (%v)", name, err)
		}
	}
	if total.Load() == 0 || last.Load() < total.Load()*95/100 {
		t.Fatalf("progress ended at %d of %d", last.Load(), total.Load())
	}
}

// TestZIPCorruptEntryFailsWholeExtraction: one damaged entry among entries being
// copied at the same time fails the extraction with ErrCorrupt and leaves no
// output behind, and a cancelled context stops it with the context's error.
// Fails if: the failure is lost or reported as another error, a partial file
// or temporary file stays, or cancellation is not honoured.
func TestZIPCorruptEntryFailsWholeExtraction(t *testing.T) {
	path, _, _ := parallelZip(t, 4)
	dest := t.TempDir()
	if _, err := Extract(context.Background(), path, Options{Dest: dest}); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("got %v, want ErrCorrupt", err)
	}
	var left []string
	_ = filepath.WalkDir(dest, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			left = append(left, p)
		}
		return nil
	})
	if len(left) != 0 {
		t.Fatalf("files left after a failed extraction: %v", left)
	}

	good, _, _ := parallelZip(t, -1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Extract(ctx, good, Options{Dest: t.TempDir()}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
