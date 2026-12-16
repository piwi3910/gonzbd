//go:build !linux

package bench

import "time"

func syncDir(string) time.Duration { return 0 }
