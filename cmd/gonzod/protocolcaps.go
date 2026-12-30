package main

import (
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// cachedCaps returns read, remembered for ttl: the engine and the queue list ask for the caps of
// every protocol many times a second, and the answer is a database read.
func cachedCaps(ttl time.Duration, read func() map[job.Kind]int) func() map[job.Kind]int {
	var (
		mu   sync.Mutex
		at   time.Time
		last map[job.Kind]int
	)
	return func() map[job.Kind]int {
		mu.Lock()
		defer mu.Unlock()
		if last == nil || time.Since(at) > ttl {
			last, at = read(), time.Now()
			if last == nil {
				last = map[job.Kind]int{}
			}
		}
		return last
	}
}
