package auth

import (
	"math"
	"strconv"
	"sync"
	"time"
)

// Rate limits of the native API for token and key requests (GONZBD-214).
const (
	// DefaultRate and DefaultBurst are the limit of one credential when none is configured: a
	// steady 20 requests a second with room for a burst of 60.
	DefaultRate  = 20
	DefaultBurst = 60

	// A client that keeps sending credentials nobody holds is slowed by address: the limit
	// is far above what a mistyped token needs and far below what guessing needs.
	failRate  = 2
	failBurst = 30

	maxBuckets = 10000 // bound on tracked credentials and addresses
)

// buckets is a set of token buckets, one per key, in memory (a restart clears it). Each key
// refills rate tokens a second up to burst; a request takes one.
type buckets struct {
	now   func() time.Time
	rate  float64
	burst float64

	mu sync.Mutex
	m  map[string]*bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newBuckets(now func() time.Time, rate, burst float64) *buckets {
	return &buckets{now: now, rate: rate, burst: burst, m: map[string]*bucket{}}
}

// take spends one token of key. When the bucket is empty it reports how long until one is
// available.
func (b *buckets) take(key string) (bool, time.Duration) {
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()
	bk := b.m[key]
	if bk == nil {
		if len(b.m) >= maxBuckets {
			b.prune(now)
		}
		bk = &bucket{tokens: b.burst, at: now}
		b.m[key] = bk
	}
	if d := now.Sub(bk.at); d > 0 {
		bk.tokens = math.Min(b.burst, bk.tokens+d.Seconds()*b.rate)
		bk.at = now
	}
	if bk.tokens >= 1 {
		bk.tokens--
		return true, 0
	}
	wait := time.Duration((1 - bk.tokens) / b.rate * float64(time.Second))
	return false, wait
}

// prune forgets buckets that have refilled completely (nothing is lost by that) and, if the
// set is still full, the oldest quarter.
func (b *buckets) prune(now time.Time) {
	for k, bk := range b.m {
		if bk.tokens+now.Sub(bk.at).Seconds()*b.rate >= b.burst {
			delete(b.m, k)
		}
	}
	if len(b.m) < maxBuckets {
		return
	}
	n := len(b.m) / 4
	for k := range b.m {
		delete(b.m, k)
		if n--; n <= 0 {
			return
		}
	}
}

// retryAfter is the Retry-After header value for a wait: whole seconds, at least one.
func retryAfter(d time.Duration) string {
	s := int(math.Ceil(d.Seconds()))
	if s < 1 {
		s = 1
	}
	return strconv.Itoa(s)
}
