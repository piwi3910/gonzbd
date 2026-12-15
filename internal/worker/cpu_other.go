//go:build !linux

package worker

// readGroupCPU has no live source outside Linux (/proc), so a running worker
// counts 0 until it ends.
var readGroupCPU func(pgids []int) map[int]CPUTimes
