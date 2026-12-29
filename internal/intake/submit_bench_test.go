package intake

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// manySmallNZB is an NZB of n one-segment files, the shape of the many-small
// lab scenario (2000 files of 128 KiB each).
func manySmallNZB(n int) []byte {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">
`)
	for i := range n {
		fmt.Fprintf(&sb, `  <file poster="p@example.com" date="1700000000" subject="[%d/%d] - &quot;file%05d.bin&quot; yEnc (1/1)">
    <groups><group>alt.binaries.test</group></groups>
    <segments><segment bytes="131072" number="1">id%05d@bench.example</segment></segments>
  </file>
`, i+1, n, i, i)
	}
	sb.WriteString("</nzb>\n")
	return []byte(sb.String())
}

// BenchmarkSubmitManySmall is the time an addfile submission takes before it
// is acknowledged: parse, validate, hash and record the job durably. The lab
// harness counts it among the API latencies.
func BenchmarkSubmitManySmall(b *testing.B) {
	for _, n := range []int{200, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			e := newEnv(b, nil)
			raw := manySmallNZB(n)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				_, err := e.svc.Submit(context.Background(), Submission{NZB: raw, Filename: fmt.Sprintf("bench%d.nzb", i), AllowDuplicate: true})
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// TestSubmitRecordsClientWithTheJob: the client that sent the job is stored in
// the transaction that creates it, so an API add costs one durable write, not
// one for the job and another for who sent it.
func TestSubmitRecordsClientWithTheJob(t *testing.T) {
	e := newEnv(t, nil)
	ids, err := e.svc.Submit(context.Background(), Submission{NZB: manySmallNZB(3), Filename: "c.nzb", Client: "Sonarr"})
	if err != nil || len(ids) != 1 {
		t.Fatalf("submit: %v %v", ids, err)
	}
	var client string
	if err := e.st.Read().QueryRow(`SELECT client FROM job_client WHERE job_id = ?`, ids[0]).Scan(&client); err != nil || client != "Sonarr" {
		t.Fatalf("client = %q, %v", client, err)
	}
	ids, err = e.svc.Submit(context.Background(), Submission{NZB: manySmallNZB(4), Filename: "d.nzb"})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM job_client WHERE job_id = ?`, ids[0]).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a submission without a client left %d rows, %v", n, err)
	}
}

// TestSubmitRecordsOriginWithTheJob (GONZBD-318): the compatible API a job came through is stored in
// the transaction that creates it; any other submission leaves no row.
// Fails if the origin is lost between the submission and the job, or a submission without one gets a row.
func TestSubmitRecordsOriginWithTheJob(t *testing.T) {
	e := newEnv(t, nil)
	ids, err := e.svc.Submit(context.Background(), Submission{NZB: manySmallNZB(3), Filename: "o.nzb", Origin: job.OriginSABnzbd})
	if err != nil || len(ids) != 1 {
		t.Fatalf("submit: %v %v", ids, err)
	}
	var origin string
	if err := e.st.Read().QueryRow(`SELECT origin FROM job_origin WHERE job_id = ?`, ids[0]).Scan(&origin); err != nil || origin != job.OriginSABnzbd {
		t.Fatalf("origin = %q, %v", origin, err)
	}
	ids, err = e.svc.Submit(context.Background(), Submission{NZB: manySmallNZB(4), Filename: "p.nzb"})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM job_origin WHERE job_id = ?`, ids[0]).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a submission without an origin left %d rows, %v", n, err)
	}
}
