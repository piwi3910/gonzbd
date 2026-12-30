package jobview

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/nzb"
)

func nzbDocs(t *testing.T, names ...string) []*nzb.NZB {
	t.Helper()
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">`)
	for i, n := range names {
		fmt.Fprintf(&b, `<file poster="p@e.com" date="1700000000" subject="[1/1] - &quot;%s&quot; yEnc (1/1)"><groups><group>alt.test</group></groups><segments><segment bytes="1000" number="1">%d-1@t</segment></segments></file>`, n, i)
	}
	b.WriteString(`</nzb>`)
	docs, err := nzb.OpenBytes("x.nzb", []byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

// TestSampleCountsRecoveryBlocksFromNames: the PAR2 blocks of an NZB are read
// from its volume names, in both naming styles, and a set whose names carry no
// count is reported as unknown rather than as having none.
// Fails if: the range style ("vol001-003") counts as zero blocks, a set named
// "vol-01" is reported as having no PAR2 or as known, or counted volumes lose to
// an uncounted one.
func TestSampleCountsRecoveryBlocksFromNames(t *testing.T) {
	for _, tc := range []struct {
		name        string
		files       []string
		blocks      int
		unknown     bool
		dataArticle int
	}{
		{"plus style", []string{"a.mkv", "a.par2", "a.vol00+01.par2", "a.vol01+02.par2"}, 3, false, 1},
		{"range style", []string{"X.mkv", "X.par2", "X.vol000-001.par2", "X.vol001-003.par2", "X.vol003-007.par2"}, 7, false, 1},
		{"no counts in the names", []string{"X.mkv", "X.par2", "X.vol-01.par2", "X.vol-02.par2"}, 0, true, 1},
		{"one counted volume wins", []string{"X.mkv", "X.vol001-003.par2", "X.vol-01.par2"}, 2, false, 1},
		{"no par2 at all", []string{"X.mkv"}, 0, false, 1},
		{"index only", []string{"X.mkv", "X.par2"}, 0, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, blocks, data, unknown, _ := sample(nzbDocs(t, tc.files...), SampleSpec{})
			if blocks != tc.blocks || unknown != tc.unknown || data != tc.dataArticle {
				t.Errorf("blocks %d unknown %v data %d, want %d %v %d", blocks, unknown, data, tc.blocks, tc.unknown, tc.dataArticle)
			}
		})
	}
}

type refusingProber struct {
	refuse int32
	calls  atomic.Int32
}

func (p *refusingProber) Probe(_ context.Context, ids []string) ([]bool, error) {
	if p.calls.Add(1) <= p.refuse {
		return nil, nntp.ErrNoSpareConnection
	}
	return make([]bool, len(ids)), nil
}

// TestProbeRetriesWhileNoSpareConnection: a probe refused because every
// connection is busy downloading is asked again, not given up on.
// Fails if: the first refusal ends the probe (the forecast of every job added
// during a download then had no sample), or a probe retries past its deadline.
func TestProbeRetriesWhileNoSpareConnection(t *testing.T) {
	p := &refusingProber{refuse: 2}
	got, err := probeWithRetry(context.Background(), p, []string{"a@b"})
	if err != nil || len(got) != 1 || p.calls.Load() != 3 {
		t.Fatalf("got %v %v after %d calls, want an answer on the third", got, err, p.calls.Load())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := probeWithRetry(ctx, &refusingProber{refuse: 1 << 30}, []string{"a@b"}); err == nil {
		t.Fatal("a probe that is always refused must end with its error at the deadline")
	}
}
