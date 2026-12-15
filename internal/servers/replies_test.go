package servers

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

// TestServerStatsCarryReplies: the replies a server gave (a takedown 451, a
// 502, a connection reset) are in its stats with their kind, count and last
// job, redacted, and in the per-job view; "erroring" follows the errors only.
// Fails if: the stats JSON lacks replies, takedowns count as errors, a secret in
// a reply text is shown, or the per-job lookup is empty.
func TestServerStatsCarryReplies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	m := newPoolManager(t, path, clk)
	j, err := m.repo.Create(context.Background(), Server{Host: "h", Port: 119, MaxConns: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = m.Start(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	for len(m.Eligible()) == 0 {
		time.Sleep(time.Millisecond)
	}
	for range 30 {
		m.Reply(j.ID, "job1", &nntp.Error{Code: 451, Msg: "0 <a@b>"})
	}
	st, _ := m.Stats(j.ID)
	if st.Erroring || len(st.Replies) != 1 || st.Replies[0].Kind != "removed" || st.Replies[0].CountTotal != 30 {
		t.Fatalf("takedowns: %+v erroring=%v", st.Replies, st.Erroring)
	}
	for range 12 {
		m.Reply(j.ID, "job1", &nntp.Error{Code: 502, Msg: "too many connections token=SECRET123"})
	}
	m.Reply(j.ID, "job1", errors.New("read: connection reset by peer"))
	st, _ = m.Stats(j.ID)
	if !st.Erroring || st.ErrorsHour != 13 {
		t.Fatalf("erroring=%v errors_hour=%d", st.Erroring, st.ErrorsHour)
	}
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SECRET123") || !strings.Contains(string(b), `"replies":[`) || !strings.Contains(string(b), `"last_job_id":"job1"`) {
		t.Fatalf("stats json %s", b)
	}
	if got := m.JobReplies("job1")[j.ID]; len(got) != 3 {
		t.Fatalf("job replies %+v", got)
	}
}
