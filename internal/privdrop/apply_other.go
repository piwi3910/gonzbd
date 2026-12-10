//go:build !linux

package privdrop

// Apply is a no-op outside Linux: the container image is Linux-only.
func Apply([]string) (string, error) { return "", nil }
