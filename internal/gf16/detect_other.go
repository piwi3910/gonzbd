//go:build !amd64 && !arm64

package gf16

// detect finds no accelerated kernels: only Reference is available.
func detect() []PreparedKernel { return nil }
