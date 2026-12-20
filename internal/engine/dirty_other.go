//go:build !linux

package engine

// probeDirty knows nothing of the file system off Linux: the bound follows the
// memory limit alone.
func probeDirty(string) dirtyInputs { return dirtyInputs{} }
