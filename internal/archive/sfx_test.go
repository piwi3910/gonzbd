package archive

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// sfxStub is an executable header followed by filler without a RAR signature,
// the shape of the module in front of a self-extracting archive. Nothing here
// is ever run.
func sfxStub(head string, size int) []byte {
	b := bytes.Repeat([]byte{0x90}, size)
	copy(b, head)
	return b
}

// TestExtractRARSFX extracts RAR4 and RAR5 archives (plain, solid, with
// encrypted headers) that sit behind a Windows, Linux or macOS executable stub,
// byte for byte, and refuses an executable that has no archive behind it or
// only one past the point UnRAR searches. It fails if the signature search is
// not done, runs on files that are not executables, or alters the output.
func TestExtractRARSFX(t *testing.T) {
	want := expectedTree(t)
	stubs := map[string][]byte{"pe": sfxStub("MZ", 96<<10), "elf": sfxStub("\x7fELF", 20<<10), "macho": sfxStub("\xcf\xfa\xed\xfe", 8<<10)}
	for stub, pre := range stubs {
		for _, row := range []struct{ name, fixture, password string }{
			{"rar5", "rar5-single.rar", ""},
			{"rar5-solid", "rar5-solid.rar", ""},
			{"rar4", "rar4-single.rar", ""},
			{"rar5-encrypted-headers", "rar5-enc-headers.rar", fixturePassword},
			{"rar4-encrypted-data", "rar4-enc-data.rar", fixturePassword},
		} {
			t.Run(stub+"/"+row.name, func(t *testing.T) {
				dest := t.TempDir()
				path := prefixed(row.fixture, pre)(t) // detection goes by content, not by the name
				if _, err := Extract(context.Background(), path, Options{Dest: dest, Password: row.password}); err != nil {
					t.Fatalf("Extract: %v", err)
				}
				assertTree(t, dest, want)
			})
		}
	}

	t.Run("executable-without-an-archive", func(t *testing.T) {
		dest := t.TempDir()
		_, err := Extract(context.Background(), writeTemp("setup.exe", sfxStub("MZ", 64<<10))(t), Options{Dest: dest})
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})
	t.Run("archive-behind-the-search-window", func(t *testing.T) {
		dest := t.TempDir()
		_, err := Extract(context.Background(), prefixed("rar5-single.rar", sfxStub("MZ", maxSFXSize+1))(t), Options{Dest: dest})
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})
	t.Run("text-file-with-a-signature-is-not-an-sfx", func(t *testing.T) {
		dest := t.TempDir()
		_, err := Extract(context.Background(), prefixed("rar5-single.rar", []byte("just some text that mentions a RAR archive\n"))(t), Options{Dest: dest})
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})
	t.Run("IsRARSFX", func(t *testing.T) {
		if !IsRARSFX(prefixed("rar5-single.rar", stubs["pe"])(t)) {
			t.Error("an executable with a RAR behind it is not recognised")
		}
		if IsRARSFX(writeTemp("a.exe", stubs["pe"])(t)) || IsRARSFX(filepath.Join(t.TempDir(), "missing.exe")) {
			t.Error("an executable without a RAR, or a missing file, was taken for an SFX")
		}
	})
}
