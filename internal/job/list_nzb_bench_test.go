package job

import (
	"context"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

func openBenchStore(b *testing.B) (*store.Store, error) {
	b.Helper()
	s, err := store.Open(context.Background(), filepath.Join(b.TempDir(), "t.db"))
	if err == nil {
		b.Cleanup(func() { _ = s.Close() })
	}
	return s, err
}

// nzbOf builds an NZB document of about size bytes whose names and ids do not repeat, so it
// compresses like a real one (about 4:1) rather than to nothing.
func nzbOf(rnd *rand.Rand, size int) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">`)
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, `<file poster="p@x" date="1700000000" subject="&quot;%016x.part%d.rar&quot; yEnc (1/100)"><groups><group>alt.binaries.test</group></groups><segments>`, rnd.Uint64(), i)
		for s := 1; s <= 8; s++ {
			fmt.Fprintf(&b, `<segment bytes="750000" number="%d">%016x%016x@news.example</segment>`, s, rnd.Uint64(), rnd.Uint64())
		}
		b.WriteString(`</segments></file>`)
	}
	b.WriteString(`</nzb>`)
	return []byte(b.String())
}

// BenchmarkListWithStoredNZBs: a queue or history page reads the job rows, and every job keeps
// its whole NZB in the same row. Listing must cost what the columns it names cost, not what the
// NZBs weigh: a release is 100 KB to 1 MB of NZB, and a UI or an *arr lists the queue and
// history several times a second. Fails to scale if the NZB sits in the middle of the row.
func BenchmarkListWithStoredNZBs(b *testing.B) {
	for _, size := range []int{0, 256 << 10} {
		b.Run(fmt.Sprintf("nzb=%dKiB", size>>10), func(b *testing.B) {
			s, err := openBenchStore(b)
			if err != nil {
				b.Fatal(err)
			}
			r := NewRepo(s)
			ctx := context.Background()
			rnd := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a fixture
			for i := range 100 {
				nzb := []byte("<nzb/>")
				if size > 0 {
					nzb = nzbOf(rnd, size)
				}
				if _, err := r.Create(ctx, NewJob{Name: fmt.Sprintf("job%03d", i), Bytes: 1, NZB: nzb}); err != nil {
					b.Fatal(err)
				}
			}
			b.ResetTimer()
			for range b.N {
				js, err := r.List(ctx, ListFilter{})
				if err != nil || len(js) != 100 {
					b.Fatalf("%d jobs, %v", len(js), err)
				}
			}
		})
	}
}
