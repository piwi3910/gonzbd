package torrentdl

import (
	"reflect"
	"testing"
	"time"

	g "github.com/anacrolix/generics"
)

// TestLiveRates: a rate is the counter's growth over the window; a call inside the window returns the last
// rate instead of a noisy one.
func TestLiveRates(t *testing.T) {
	var s sampler
	t0 := time.Now()
	if d, u := s.sample(t0, 100, 50); d != 0 || u != 0 {
		t.Fatalf("first sample %d %d", d, u)
	}
	if d, u := s.sample(t0.Add(2*time.Second), 4100, 1050); d != 2000 || u != 500 {
		t.Fatalf("rates %d %d", d, u)
	}
	if d, u := s.sample(t0.Add(2500*time.Millisecond), 9000, 9000); d != 2000 || u != 500 {
		t.Fatalf("a call inside the window changed the rate: %d %d", d, u)
	}
}

// TestLivePieceMap: the map counts only the wanted pieces; a bucket without any is -1.
func TestLivePieceMap(t *testing.T) {
	c := newCompletion()
	for i := 0; i < 8; i++ {
		c.state = append(c.state, g.Some(i < 2)) // pieces 0 and 1 are verified
	}
	r := &run{comp: c, wanted: []int64{10, 10, 10, 10, 0, 0, 10, 10}}
	total, done, cells := r.pieceMap(4)
	if total != 6 || done != 2 || !reflect.DeepEqual(cells, []int{100, 0, -1, 0}) {
		t.Fatalf("total %d done %d cells %v", total, done, cells)
	}
}
