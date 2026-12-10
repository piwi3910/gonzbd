package archive

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// copyVolumes copies the named fixture files into dir.
func copyVolumes(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), readFixture(t, n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestMultiVolumeNextVolumeCallback checks direct-unpack behavior: volumes that
// arrive late are requested through NextVolume, a refusal surfaces as
// ErrMissingVolume, and the default looks next to the first volume. It fails if
// NextVolume is not consulted, if its returned path is ignored, or if a missing
// volume stops producing ErrMissingVolume.
func TestMultiVolumeNextVolumeCallback(t *testing.T) {
	want := expectedTree(t)
	sets := []struct {
		name    string
		volumes []string
	}{
		{"rar5", []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"}},
		{"rar4-old-naming", []string{"rar4-multivolume.rar", "rar4-multivolume.r00", "rar4-multivolume.r01"}},
	}
	for _, set := range sets {
		t.Run(set.name+"/volumes-delivered-via-callback", func(t *testing.T) {
			// Only the first volume is next to the archive; the others sit in
			// a different directory and are handed over by NextVolume, as a
			// downloader would once each part finishes.
			arcDir, other := t.TempDir(), t.TempDir()
			copyVolumes(t, arcDir, set.volumes[0])
			copyVolumes(t, other, set.volumes[1:]...)
			var asked []string
			dest := t.TempDir()
			_, err := Extract(context.Background(), filepath.Join(arcDir, set.volumes[0]), Options{
				Dest: dest,
				NextVolume: func(name string) (string, error) {
					asked = append(asked, filepath.Base(name))
					return filepath.Join(other, filepath.Base(name)), nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, want)
			// UnRAR derives later names from the path we returned, so one
			// request is enough to pull in the rest from the other directory.
			if len(asked) == 0 {
				t.Errorf("NextVolume was never consulted")
			}
			for i, a := range asked {
				if a != set.volumes[i+1] {
					t.Errorf("request %d was for %q, want %q", i, a, set.volumes[i+1])
				}
			}
		})

		t.Run(set.name+"/default-finds-sibling-volumes", func(t *testing.T) {
			dir := t.TempDir()
			copyVolumes(t, dir, set.volumes...)
			dest := t.TempDir()
			if _, err := Extract(context.Background(), filepath.Join(dir, set.volumes[0]), Options{Dest: dest}); err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, want)
		})

		t.Run(set.name+"/missing-volume", func(t *testing.T) {
			dir := t.TempDir()
			copyVolumes(t, dir, set.volumes[0], set.volumes[2]) // the middle volume is absent
			dest := t.TempDir()
			_, err := Extract(context.Background(), filepath.Join(dir, set.volumes[0]), Options{Dest: dest})
			if !errors.Is(err, ErrMissingVolume) {
				t.Fatalf("error = %v, want ErrMissingVolume", err)
			}
			assertEmptyDir(t, dest)
		})

		t.Run(set.name+"/callback-error", func(t *testing.T) {
			dir := t.TempDir()
			copyVolumes(t, dir, set.volumes[0])
			boom := errors.New("download failed")
			_, err := Extract(context.Background(), filepath.Join(dir, set.volumes[0]), Options{
				Dest:       t.TempDir(),
				NextVolume: func(string) (string, error) { return "", boom },
			})
			if !errors.Is(err, ErrMissingVolume) || !errors.Is(err, boom) {
				t.Fatalf("error = %v, want ErrMissingVolume wrapping the callback error", err)
			}
		})

		t.Run(set.name+"/cancel-while-waiting", func(t *testing.T) {
			dir := t.TempDir()
			copyVolumes(t, dir, set.volumes[0])
			ctx, cancel := context.WithCancel(context.Background())
			_, err := Extract(ctx, filepath.Join(dir, set.volumes[0]), Options{
				Dest: t.TempDir(),
				NextVolume: func(string) (string, error) {
					cancel()
					return "", io.EOF
				},
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
		})
	}
}
