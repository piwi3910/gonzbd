package tuning

import (
	"strings"
	"sync"
	"testing"
)

// TestBackoffNamesTheReply: a back-off for errors says which reply the server
// answered with, so "86.8% of articles failed" is no longer all there is.
// Fails if: the reason of the back-off lacks the hint the reply source gave.
func TestBackoffNamesTheReply(t *testing.T) {
	var mu sync.Mutex
	var got []Lowered
	a := server("a", false, 40, func(n int) float64 { return float64(n) * 2 * mb })
	h := newHarness(t, Config{
		ReplyHint: func(id string) string {
			if id == "a" {
				return "502 too many connections"
			}
			return ""
		},
		OnLowered: func(l Lowered) {
			mu.Lock()
			got = append(got, l)
			mu.Unlock()
		},
	}, a)
	h.run(200)
	a.errPct = 0.2
	for i := 0; i < 400; i++ {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n > 0 {
			break
		}
		h.run(1)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 || !strings.Contains(got[0].Reason, "502 too many connections") {
		t.Fatalf("lowered %+v", got)
	}
}
