package unrar

import (
	"errors"
	"slices"
	"testing"
)

type discard struct{}

func (discard) Data([]byte) error                   { return nil }
func (discard) NextVolume(n string) (string, error) { return n, nil }

// TestOpenRAR5 proves the vendored UnRAR is linked and can open and list a
// RAR5 archive and a RAR4 archive on the architecture the test runs on. It
// fails if the library does not build or link, or if header parsing breaks
// (for example a struct layout mismatch with dll.hpp).
func TestOpenRAR5(t *testing.T) {
	for _, tc := range []struct {
		file string
		unp  uint32 // RAR version needed to unpack: 50 for RAR5, 29 for RAR4
	}{
		{"../../../testdata/archives/rar5-single.rar", 50},
		{"../../../testdata/archives/rar4-single.rar", 29},
	} {
		a, err := Open(tc.file, discard{}, Options{})
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		var names []string
		for {
			h, err := a.Next()
			if err != nil {
				if !IsEnd(err) {
					t.Fatalf("%s: %v", tc.file, err)
				}
				break
			}
			if !h.Dir && h.UnpVer != tc.unp {
				t.Errorf("%s: %q unpack version %d, want %d", tc.file, h.Name, h.UnpVer, tc.unp)
			}
			names = append(names, h.Name)
			if err := a.Process(OpSkip); err != nil {
				t.Fatalf("%s: skip %q: %v", tc.file, h.Name, err)
			}
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"a.bin", "docs/readme.txt", "empty.txt", "run.sh"} {
			if !slices.Contains(names, want) {
				t.Errorf("%s: entry %q not listed in %q", tc.file, want, names)
			}
		}
	}
}

// TestOpenNotRAR checks that a non-archive fails with a typed *Error and does
// not leave the process-wide lock held. It fails if Open leaks the lock on
// error (the second call would deadlock).
func TestOpenNotRAR(t *testing.T) {
	for range 2 {
		_, err := Open("unrar_test.go", discard{}, Options{})
		var ue *Error
		if !errors.As(err, &ue) {
			t.Fatalf("Open of a Go file: %v, want *Error", err)
		}
	}
}
