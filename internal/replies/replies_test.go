package replies

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newTracker() (*Tracker, *clock) {
	c := &clock{t: time.Unix(1_800_000_000, 0)}
	tr := New(nil)
	tr.SetClock(c.now)
	return tr, c
}

// TestAggregation: replies are counted per distinct (kind, code), takedowns
// (451) and not-found (430) are kinds of their own, the hour count ages out,
// and the first and last time and last job are kept.
// Fails if: kinds are merged, counts are per article rather than aggregated,
// or the hourly count never ages.
func TestAggregation(t *testing.T) {
	tr, c := newTracker()
	for range 5 {
		tr.Record("s", "job1", &nntp.Error{Code: 451, Msg: "0 <x@y>"})
	}
	tr.Record("s", "job2", &nntp.Error{Code: 430, Msg: "no such article"})
	tr.Record("s", "job2", &nntp.Error{Code: 502, Msg: "too many connections"})
	got := tr.Server("s")
	if len(got) != 3 || got[0].Code != 451 || got[0].Kind != KindRemoved || got[0].CountTotal != 5 || got[0].LastJobID != "job1" {
		t.Fatalf("%+v", got)
	}
	kinds := map[int]string{}
	for _, r := range got {
		kinds[r.Code] = r.Kind
	}
	if kinds[430] != KindNotFound || kinds[502] != KindError {
		t.Fatalf("kinds %v", kinds)
	}
	first := got[0].FirstSeen
	c.t = c.t.Add(2 * time.Hour)
	tr.Record("s", "job3", &nntp.Error{Code: 451, Msg: "0 <z>"})
	for _, r := range tr.Server("s") {
		if r.Code == 451 && (r.CountHour != 1 || r.CountTotal != 6 || !r.FirstSeen.Equal(first) || r.LastJobID != "job3") {
			t.Fatalf("after two hours: %+v", r)
		}
	}
	if j := tr.Job("job1")["s"]; len(j) != 1 || j[0].CountTotal != 5 {
		t.Fatalf("job replies %+v", j)
	}
}

// TestRepliesAreBounded: the number of distinct replies per server and the
// jobs remembered never grow past their bounds.
// Fails if: memory grows with the number of distinct replies or jobs.
func TestRepliesAreBounded(t *testing.T) {
	tr, _ := newTracker()
	for i := range 500 {
		tr.Record("s", fmt.Sprintf("j%d", i), &nntp.Error{Code: 400 + i, Msg: "x"})
	}
	if n := len(tr.Server("s")); n > MaxPerServer {
		t.Fatalf("%d distinct replies kept", n)
	}
	if len(tr.jobSeen) > MaxJobs || len(tr.jobs) > MaxJobs {
		t.Fatalf("%d jobs kept", len(tr.jobSeen))
	}
}

// TestReplyTextIsRedacted: the server's text is cut to its first line and 200
// characters and credentials in it are masked.
// Fails if: a password or key in a reply text reaches the API or a log.
func TestReplyTextIsRedacted(t *testing.T) {
	tr, _ := newTracker()
	tr.Record("s", "", &nntp.Error{Code: 481, Msg: "bad login password=hunter2 apikey=abc123def\r\nsecond line"})
	tr.Record("s", "", &nntp.Error{Code: 400, Msg: strings.Repeat("x", 1000)})
	for _, r := range tr.Server("s") {
		if strings.Contains(r.Text, "hunter2") || strings.Contains(r.Text, "abc123def") || strings.Contains(r.Text, "second") {
			t.Fatalf("text %q", r.Text)
		}
		if len([]rune(r.Text)) > MaxText+3 {
			t.Fatalf("text of %d runes", len(r.Text))
		}
	}
}

// TestConnectionClasses: failures of the connection are told apart.
// Fails if: a timeout, reset or refusal is reported as "other".
func TestConnectionClasses(t *testing.T) {
	for _, c := range []struct {
		err   error
		class string
	}{
		{context.DeadlineExceeded, "timeout"},
		{fmt.Errorf("read: %w", syscall.ECONNRESET), "reset"},
		{fmt.Errorf("dial: %w", syscall.ECONNREFUSED), "refused"},
		{errors.New("tls: handshake failure"), "tls"},
		{errors.New("something else"), "other"},
	} {
		if k, code, class, _ := Classify(c.err); k != KindConnection || code != 0 || class != c.class {
			t.Errorf("%v: %s %d %s, want %s", c.err, k, code, class, c.class)
		}
	}
}

// TestTransitions: a server that starts returning errors is announced once
// (and not again within ten minutes), takedowns never count as errors, and
// its recovery is announced after the errors stop.
// Fails if: 451s make a server "erroring", the start is announced per call or
// twice within ten minutes, or a recovery is announced for an unannounced start.
func TestTransitions(t *testing.T) {
	tr, c := newTracker()
	for range 50 {
		tr.Record("s", "j", &nntp.Error{Code: 451, Msg: "0"})
	}
	if tt := tr.Transitions(); len(tt) != 0 {
		t.Fatalf("takedowns announced: %+v", tt)
	}
	for range 12 {
		tr.Record("s", "j", &nntp.Error{Code: 502, Msg: "too many connections"})
	}
	tt := tr.Transitions()
	if len(tt) != 1 || !tt[0].Started || !strings.HasPrefix(tt[0].Top, "502 ") {
		t.Fatalf("start: %+v", tt)
	}
	if again := tr.Transitions(); len(again) != 0 {
		t.Fatalf("announced twice: %+v", again)
	}
	if e, _ := tr.Erroring("s"); !e {
		t.Fatal("not erroring")
	}
	c.t = c.t.Add(6 * time.Minute)
	tt = tr.Transitions()
	if len(tt) != 1 || tt[0].Started {
		t.Fatalf("recovery: %+v", tt)
	}
	// Errors again within ten minutes of the first announcement: not announced.
	for range 12 {
		tr.Record("s", "j", &nntp.Error{Code: 502, Msg: "x"})
	}
	if tt := tr.Transitions(); len(tt) != 0 {
		t.Fatalf("announced within ten minutes: %+v", tt)
	}
	c.t = c.t.Add(6 * time.Minute)
	if tt := tr.Transitions(); len(tt) != 0 {
		t.Fatalf("recovery of an unannounced start: %+v", tt)
	}
}
