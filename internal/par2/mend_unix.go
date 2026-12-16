//go:build unix

package par2

import (
	"os"
	"syscall"
)

// openMend opens the file at path for writing in place, but only when it is a
// regular file with no other name: a symbolic link, or a file that is also
// linked into another folder (a published or hard-linked output) is never
// written through. It returns nil when the file may not be mended in place.
func openMend(path string) *os.File {
	f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NOFOLLOW, 0) //nolint:gosec // name validated by safeName
	if err != nil {
		return nil
	}
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		_ = f.Close()
		return nil
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); !ok || st.Nlink != 1 {
		_ = f.Close()
		return nil
	}
	return f
}
