//go:build !linux

package privdrop

import "os"

// Apply is a no-op outside Linux: the container image is Linux-only.
func Apply([]string) (string, error) { return "", nil }

// CanChown reports whether the process may change file owners: only root can
// outside Linux.
func CanChown() bool { return os.Geteuid() == 0 }
