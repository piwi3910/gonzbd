package diagnose

import (
	"context"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

// maxDecodeSet bounds the distinct articles the decode probe cycles through.
const maxDecodeSet = 48

// syntheticBodies builds a few yEnc articles of random data for when no
// fetched body decodes.
func syntheticBodies() [][]byte {
	rng := rand.New(rand.NewPCG(7, 9)) //nolint:gosec // reproducible test data, not security
	var out [][]byte
	for i := range 8 {
		data := make([]byte, 384000)
		for j := range data {
			data[j] = byte(rng.Uint32()) //nolint:gosec // low byte of random data
		}
		out = append(out, yenc.Encode(yenc.PartInfo{
			Name: "diag.bin", Part: i + 1, Total: 8, FileSize: int64(len(data)) * 8,
			Begin: int64(i)*int64(len(data)) + 1, End: int64(i+1) * int64(len(data)),
		}, data))
	}
	return out
}

// probeDecode measures yEnc decode throughput on the fetched bodies: one
// goroutine on a locked thread first (rate per busy second of decoder time),
// then Cores goroutines together.
func (r *Runner) probeDecode(ctx context.Context, bodies [][]byte, dur time.Duration) *DecodeMeasurement {
	o := r.o
	dm := &DecodeMeasurement{Cores: o.Cores}
	var good [][]byte
	var raw, decoded int64
	for _, b := range bodies {
		if len(good) >= maxDecodeSet {
			break
		}
		if _, out, err := o.Decode(b, nil); err == nil && len(out) > 0 {
			good = append(good, b)
			raw += int64(len(b))
			decoded += int64(len(out))
		}
	}
	if len(good) == 0 {
		dm.Synthetic = true
		for _, b := range syntheticBodies() {
			if _, out, err := o.Decode(b, nil); err == nil {
				good = append(good, b)
				raw += int64(len(b))
				decoded += int64(len(out))
			}
		}
	}
	if len(good) == 0 {
		return dm
	}
	dm.DecodedPerRaw = float64(decoded) / float64(raw)
	half := dur / 2

	// Single core: a locked thread, rate over the time spent decoding.
	var log eventLog
	var busy time.Duration
	var bytes int64
	start := time.Now()
	func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		pctx, cancel := context.WithTimeout(ctx, half)
		defer cancel()
		var dst []byte
		for i := 0; pctx.Err() == nil; i++ {
			t0 := time.Now()
			_, out, _ := o.Decode(good[i%len(good)], dst[:0])
			t1 := time.Now()
			dst = out
			busy += t1.Sub(t0)
			bytes += int64(len(out))
			log.add(t1, int64(len(out)))
		}
	}()
	end := time.Now()
	dm.SingleCore = estimate(log.rates(start, end, binsFor(end.Sub(start), o.SampleInterval)))
	dm.SingleBytes, dm.SingleBusySec = bytes, busy.Seconds()
	if busy > 0 {
		dm.SingleCoreBusyR = float64(bytes) / busy.Seconds()
	}

	// All cores together.
	var mlog eventLog
	pctx, cancel := context.WithTimeout(ctx, half)
	defer cancel()
	var wg sync.WaitGroup
	mstart := time.Now()
	for w := range o.Cores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var dst []byte
			var pend int64
			last := time.Now()
			for i := w; pctx.Err() == nil; i++ {
				_, out, _ := o.Decode(good[i%len(good)], dst[:0])
				dst = out
				pend += int64(len(out))
				if now := time.Now(); now.Sub(last) >= time.Millisecond {
					mlog.add(now, pend)
					pend, last = 0, now
				}
			}
		}()
	}
	wg.Wait()
	mend := time.Now()
	dm.MultiCore = estimate(mlog.rates(mstart, mend, binsFor(mend.Sub(mstart), o.SampleInterval)))
	return dm
}
