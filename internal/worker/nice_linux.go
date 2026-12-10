package worker

// niceFromRaw converts the raw getpriority(2) syscall result to a nice value:
// on Linux the kernel returns 20 - nice so that the result is never negative
// (glibc does the same conversion; Go's syscall package does not).
func niceFromRaw(raw int) int { return 20 - raw }
