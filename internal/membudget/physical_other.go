//go:build !linux && !darwin

package membudget

// Physical returns the machine's memory in bytes, 0 when unknown.
func Physical() int64 { return 0 }
