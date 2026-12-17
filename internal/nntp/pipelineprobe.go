package nntp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PipelineProbeResult is the outcome of ProbePipelining.
type PipelineProbeResult struct {
	Supported bool
	// Detail is the evidence: what came back, or how the connection ended.
	Detail string
}

// ProbePipelining sends n harmless DATE commands in one write and reads the n
// replies. A server that supports pipelining answers all of them in order; one
// that does not may hang up, reset the connection or answer out of step. The
// connection is of no further use after a failed probe. The probe ends when
// ctx does.
func (c *Conn) ProbePipelining(ctx context.Context, n int) PipelineProbeResult {
	n = max(n, 2)
	dl, ok := ctx.Deadline()
	if !ok {
		dl = time.Now().Add(15 * time.Second)
	}
	_ = c.nc.SetDeadline(dl)
	defer func() { _ = c.nc.SetDeadline(time.Time{}) }()
	var b strings.Builder
	for range n {
		b.WriteString("DATE\r\n")
	}
	if _, err := c.nc.Write([]byte(b.String())); err != nil {
		c.broken = err
		return PipelineProbeResult{Detail: "sending " + fmt.Sprint(n) + " commands at once failed: " + err.Error()}
	}
	first := 0
	for i := range n {
		code, msg, err := c.rd.readStatus()
		if err != nil {
			c.broken = err
			why := err.Error()
			if errors.Is(err, ErrProtocol) {
				why = "garbled reply: " + why
			}
			return PipelineProbeResult{Detail: fmt.Sprintf("reply %d of %d: %s", i+1, n, why)}
		}
		if i == 0 {
			first = code
		}
		// DATE answers 111 alike every time; a server that does not know it
		// answers the same refusal every time. Anything else is out of step.
		if code != first {
			c.broken = ErrProtocol
			return PipelineProbeResult{Detail: fmt.Sprintf("reply %d of %d was %d %s, the first was %d", i+1, n, code, msg, first)}
		}
	}
	return PipelineProbeResult{Supported: true, Detail: fmt.Sprintf("%d commands sent at once, %d replies in order", n, n)}
}
