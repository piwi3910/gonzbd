package servers

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// Fails if resetting leaves article counters (in memory or in the database),
// tuner decisions or tuned values behind, or if it forgets quota usage or a
// manual connection override, which are settings and limits, not statistics.
func TestResetCounters(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := NewManager(NewRepo(st), ManagerOptions{
		NewFetcher: func(s Server) (dl.Fetcher, int, io.Closer) {
			return &limitedFetcher{ceiling: s.MaxConns}, s.MaxConns * s.PipelineDepth, nil
		},
		FlushInterval: time.Hour, Logger: log,
	})
	tu := tuning.New(m.TuningSource(), nil, tuning.NewRepo(st), tuning.Config{Logger: log})
	if err := tu.Load(ctx); err != nil {
		t.Fatal(err)
	}
	m.SetTuner(tu)
	s, err := NewRepo(st).Create(ctx, Server{Name: "a", Host: "news.example.com", Port: 563, MaxConns: 20, PipelineDepth: 2, Enabled: true, QuotaBytes: 1 << 40, QuotaPeriod: "monthly", QuotaResetDay: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	seven := 7
	if _, err := tu.SetOverride(ctx, s.ID, &seven); err != nil {
		t.Fatal(err)
	}
	tu.Sample(time.Now()) // persists the start decision

	for range 3 {
		m.Record(s.ID, 1000, dl.OK)
	}
	m.Record(s.ID, 0, dl.Missing)
	m.Record(s.ID, 0, dl.Failed)
	m.Recovered(s.ID)
	if err := m.flush(ctx); err != nil {
		t.Fatal(err)
	}
	before, _ := m.Stats(s.ID)
	if before.Bytes != 3000 || before.QuotaUsed != 3000 {
		t.Fatalf("before: %+v", before)
	}
	dbRows := func(q string) int {
		t.Helper()
		var n int
		if err := st.Read().QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if dbRows(`SELECT COUNT(*) FROM server_stats WHERE bytes > 0`) != 1 || dbRows(`SELECT COUNT(*) FROM tuning_decisions`) == 0 {
		t.Fatal("nothing persisted to reset")
	}

	if err := m.ResetCounters(ctx); err != nil {
		t.Fatal(err)
	}
	if err := tu.ResetLearning(ctx); err != nil {
		t.Fatal(err)
	}
	after, _ := m.Stats(s.ID)
	if after.Bytes != 0 || after.ArticlesOK != 0 || after.ArticlesMiss != 0 || after.ArticlesFailed != 0 || after.RecoveredArticles != 0 {
		t.Errorf("counters after reset: %+v", after)
	}
	if after.QuotaUsed != 3000 {
		t.Errorf("quota usage = %d, want the 3000 the provider counts", after.QuotaUsed)
	}
	if err := m.flush(ctx); err != nil { // a flush after the reset must not bring the old values back
		t.Fatal(err)
	}
	if n := dbRows(`SELECT COUNT(*) FROM server_stats WHERE bytes > 0 OR ok > 0 OR missing > 0 OR failed > 0 OR recovered > 0`); n != 0 {
		t.Errorf("%d server_stats rows still hold counts", n)
	}
	if n := dbRows(`SELECT COUNT(*) FROM tuning_decisions`); n != 0 {
		t.Errorf("%d tuning decisions left", n)
	}
	status, ok := tu.Status(s.ID)
	if !ok || status.Override == nil || *status.Override != 7 {
		t.Errorf("the manual override must stay: %+v", status)
	}
	if n := dbRows(`SELECT COUNT(*) FROM server_tuning WHERE override = 7`); n != 1 {
		t.Errorf("override row = %d, want kept", n)
	}
}
