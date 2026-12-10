//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// On macOS fsync(2) does not flush the drive's cache; F_FULLFSYNC does. Go's
// File.Sync already uses F_FULLFSYNC on darwin. These two benchmarks show the
// raw price of each for a 4 KiB append.
func benchSync(b *testing.B, sync func(*os.File) error) {
	f, err := os.Create(filepath.Join(b.TempDir(), "f"))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, 4096)
	b.ResetTimer()
	for range b.N {
		if _, err := f.Write(buf); err != nil {
			b.Fatal(err)
		}
		if err := sync(f); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFsyncPlain(b *testing.B) {
	benchSync(b, func(f *os.File) error { return syscall.Fsync(int(f.Fd())) })
}

func BenchmarkFsyncFull(b *testing.B) {
	benchSync(b, func(f *os.File) error { return f.Sync() })
}
