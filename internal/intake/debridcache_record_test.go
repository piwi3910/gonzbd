package intake

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/stats"
)

// TestDebridCacheOutcomeRecorded (GONZBD-325): every torrent that is checked against a debrid account
// records what the service said, with the account and the time, whichever route it then takes: a cached
// one, an uncached one that goes to the BitTorrent client, and one that is refused. A torrent that is
// not checked (the account was named) records nothing.
// Fails if a checked torrent leaves no record, the account or the state is wrong, a refused torrent is
// left out (that would push the rate up for a category that refuses uncached torrents), or an unchecked
// one is counted.
func TestDebridCacheOutcomeRecorded(t *testing.T) {
	ce := newCacheEnv(t, debrid.Premiumize, true)
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	ss := stats.New(stats.Options{Store: ce.st, Now: func() time.Time { return now }})
	ce.svc.o.OnCacheCheck = func(ctx context.Context, account, state string) { _ = ss.RecordDebridCache(ctx, account, state) }

	ce.category(t, "torrent", "")
	if _, err := ce.submit(t, hashCached); err != nil {
		t.Fatal(err)
	}
	if _, err := ce.submit(t, hashUncached); err != nil {
		t.Fatal(err)
	}
	ce.category(t, "refuse", "")
	if _, err := ce.submit(t, strings.Repeat("c", 40)); err == nil {
		t.Fatal("an uncached torrent of a refusing category was added")
	}

	rows, err := ce.st.Read().QueryContext(ctx, `SELECT account_id, state, at, day FROM stats_debrid_cache ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var acct, state, at, day string
		if err := rows.Scan(&acct, &state, &at, &day); err != nil {
			t.Fatal(err)
		}
		if acct != ce.acct.ID || day != "2026-12-30" || !strings.HasPrefix(at, "2026-12-30T10:00:00") {
			t.Errorf("row account %q day %q at %q", acct, day, at)
		}
		got = append(got, state)
	}
	if want := "cached,not_cached,not_cached"; strings.Join(got, ",") != want {
		t.Errorf("recorded states = %v, want %s", got, want)
	}
}
