//go:build !linux

package worker

// niceFromRaw returns raw unchanged: outside Linux getpriority(2) already
// returns the nice value.
func niceFromRaw(raw int) int { return raw }
