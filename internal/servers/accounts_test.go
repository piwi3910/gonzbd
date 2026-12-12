package servers

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

func (e *env) slots() (total int, each map[string]int) {
	each = map[string]int{}
	for _, s := range e.m.Eligible() {
		total += s.Slots
		each[s.ID] = s.Slots
	}
	return total, each
}

func (e *env) daily(t *testing.T, id, day string, bytes int64) {
	t.Helper()
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO server_daily (server_id, day, bytes) VALUES (?,?,?)`, id, day, bytes)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func decodeAccountJSON(t *testing.T, b []byte) accountJSON {
	t.Helper()
	var a accountJSON
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	return a
}

// TestAccountsShareAllowance fails if server entries that are members of one
// account may together use more connections than the account's allowance, if
// the allowance an account update states does not reach the members and the
// limiter the pools share, or if the accounts API drops a member, leaves a
// stale member behind, or lets a server leave unannounced.
func TestAccountsShareAllowance(t *testing.T) {
	var synced []int
	e := newEnv(t)
	e.m.o.SyncAccount = func(_ string, n int) { synced = append(synced, n) }
	a := e.create(t, map[string]any{"name": "a", "host": "a.example", "port": 563, "max_conns": 4, "enabled": true})
	b := e.create(t, map[string]any{"name": "b", "host": "b.example", "port": 563, "max_conns": 4, "enabled": true})
	c := e.create(t, map[string]any{"name": "c", "host": "c.example", "port": 563, "max_conns": 4, "enabled": true})
	if total, _ := e.slots(); total != 12 {
		t.Fatalf("three separate servers have %d slots, want 12", total)
	}

	code, body := e.do(t, "POST", "/api/v1/accounts", map[string]any{"name": "prov", "max_conns": 5, "members": []string{a.ID, b.ID}})
	if code != http.StatusCreated {
		t.Fatalf("create account: %d %s", code, body)
	}
	acc := decodeAccountJSON(t, body)
	if acc.ID == "" || acc.Name != "prov" || acc.MaxConns != 5 || len(acc.Members) != 2 || acc.InUse != 0 {
		t.Fatalf("account = %+v", acc)
	}
	total, each := e.slots()
	if sum := each[a.ID] + each[b.ID]; sum > 5 {
		t.Fatalf("members hold %d slots together, want at most the allowance 5", sum)
	}
	if each[c.ID] != 4 || total > 5+4 {
		t.Fatalf("outsider changed: %v", each)
	}
	if len(synced) == 0 || synced[len(synced)-1] != 5 {
		t.Fatalf("the pools' shared limiter was told %v, want 5", synced)
	}

	// The server JSON names the account.
	code, body = e.do(t, "GET", "/api/v1/servers/"+a.ID, nil)
	var sj serverJSON
	_ = json.Unmarshal(body, &sj)
	if code != 200 || sj.AccountID != acc.ID || sj.Account != "prov" || sj.AccountMaxConns != 5 {
		t.Fatalf("server = %d %+v", code, sj)
	}

	// Lowering the allowance lowers the members' slots and the limiter.
	code, body = e.do(t, "PUT", "/api/v1/accounts/"+acc.ID, map[string]any{"name": "prov", "max_conns": 2, "members": []string{a.ID, b.ID}})
	if code != 200 {
		t.Fatalf("update: %d %s", code, body)
	}
	if _, each = e.slots(); each[a.ID]+each[b.ID] > 2 {
		t.Fatalf("after lowering: %v", each)
	}
	if synced[len(synced)-1] != 2 {
		t.Fatalf("limiter not told the new allowance: %v", synced)
	}

	// Moving c in and a out changes who shares.
	code, body = e.do(t, "PUT", "/api/v1/accounts/"+acc.ID, map[string]any{"name": "prov", "max_conns": 3, "members": []string{b.ID, c.ID}})
	acc = decodeAccountJSON(t, body)
	if code != 200 || len(acc.Members) != 2 {
		t.Fatalf("move: %d %s", code, body)
	}
	_, each = e.slots()
	if each[b.ID]+each[c.ID] > 3 || each[a.ID] != 4 {
		t.Fatalf("after moving members: %v", each)
	}

	// Validation: allowance, name clash, unknown member.
	for _, tc := range []struct {
		method, path string
		body         map[string]any
		field        string
	}{
		{"POST", "/api/v1/accounts", map[string]any{"name": "x", "max_conns": 0}, "max_conns"},
		{"POST", "/api/v1/accounts", map[string]any{"name": " ", "max_conns": 2}, "name"},
		{"POST", "/api/v1/accounts", map[string]any{"name": "prov", "max_conns": 2}, "name"},
		{"PUT", "/api/v1/accounts/" + acc.ID, map[string]any{"name": "prov", "max_conns": 2, "members": []string{"ghost"}}, "members"},
	} {
		code, body = e.do(t, tc.method, tc.path, tc.body)
		var er struct{ Field string }
		_ = json.Unmarshal(body, &er)
		if code != 400 || er.Field != tc.field {
			t.Errorf("%s %v: %d %s, want 400 on %s", tc.method, tc.body, code, body, tc.field)
		}
	}
	if code, _ = e.do(t, "PUT", "/api/v1/accounts/nope", map[string]any{"name": "n", "max_conns": 2}); code != 404 {
		t.Errorf("unknown account PUT = %d", code)
	}
	if code, _ = e.do(t, "DELETE", "/api/v1/accounts/nope", nil); code != 404 {
		t.Errorf("unknown account DELETE = %d", code)
	}

	// The list shows the account with its members; in_use sums member connections.
	code, body = e.do(t, "GET", "/api/v1/accounts", nil)
	var list []accountJSON
	_ = json.Unmarshal(body, &list)
	if code != 200 || len(list) != 1 || list[0].ID != acc.ID || len(list[0].Members) != 2 {
		t.Fatalf("list = %d %s", code, body)
	}

	// Deleting releases the members to their own ceilings.
	if code, _ = e.do(t, "DELETE", "/api/v1/accounts/"+acc.ID, nil); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if total, _ = e.slots(); total != 12 {
		t.Fatalf("after delete: %d slots, want 12", total)
	}
	_, body = e.do(t, "GET", "/api/v1/servers/"+b.ID, nil)
	sj = serverJSON{}
	_ = json.Unmarshal(body, &sj)
	if sj.AccountID != "" || sj.Account != "" {
		t.Fatalf("member still names the deleted account: %+v", sj)
	}
}

// Fails if the account a pre-accounts database stored per server entry is not
// migrated into a shared account with the largest stated allowance.
func TestLegacyAccountMigrated(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, n := range []string{"a", "b"} {
		if _, err := e.m.repo.Create(ctx, Server{Name: n, Host: n, Port: 119, MaxConns: 4, Enabled: true, Account: "old", AccountMaxConns: 6}); err != nil {
			t.Fatal(err)
		}
	}
	accs, err := e.m.repo.Accounts(ctx)
	if err != nil || len(accs) != 1 || accs[0].Name != "old" || accs[0].MaxConns != 6 || len(accs[0].Members) != 2 {
		t.Fatalf("accounts = %+v, %v", accs, err)
	}
}

// Fails if the cost does not round-trip through the server API, if a bad
// cost is accepted, or if mode pin/auto do not hold and release the count.
func TestServerCostAndPin(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	j := e.create(t, map[string]any{"name": "blk", "host": "b.example", "port": 563, "max_conns": 20, "pipeline_depth": 1,
		"enabled": true, "quota_bytes": 500 << 30, "quota_period": "block",
		"cost": map[string]any{"amount": 15.5, "currency": "usd", "per": "block"}})
	if j.Cost == nil || j.Cost.Amount != 15.5 || j.Cost.Currency != "USD" || j.Cost.Per != "block" || j.QuotaPeriod != "block" {
		t.Fatalf("created = %+v", j)
	}
	put := func(cost any) (int, serverJSON, string) {
		body := serverBody(1)
		body["account"], body["account_max_conns"] = "", 0
		body["cost"] = cost
		code, b := e.do(t, "PUT", "/api/v1/servers/"+j.ID, body)
		var sj serverJSON
		_ = json.Unmarshal(b, &sj)
		return code, sj, string(b)
	}
	if code, sj, b := put(map[string]any{"amount": 9, "currency": "EUR", "per": "month"}); code != 200 || sj.Cost == nil || sj.Cost.Per != "month" || sj.Cost.Currency != "EUR" {
		t.Fatalf("PUT cost: %d %s", code, b)
	}
	_, b := e.do(t, "GET", "/api/v1/servers/"+j.ID, nil)
	var got serverJSON
	_ = json.Unmarshal(b, &got)
	if got.Cost == nil || got.Cost.Amount != 9 || got.Cost.Per != "month" {
		t.Fatalf("cost not persisted: %s", b)
	}
	for _, bad := range []any{
		map[string]any{"amount": -1, "currency": "USD", "per": "block"},
		map[string]any{"amount": 1, "currency": "dollars", "per": "block"},
		map[string]any{"amount": 1, "currency": "USD", "per": "year"},
	} {
		if code, _, b := put(bad); code != 400 || !strings.Contains(b, `"field":"cost"`) {
			t.Errorf("bad cost %v: %d %s", bad, code, b)
		}
	}
	if code, sj, b := put(nil); code != 200 || sj.Cost != nil {
		t.Fatalf("clearing cost: %d %s", code, b)
	}

	// Pin and auto.
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := NewManager(NewRepo(e.st), ManagerOptions{
		NewFetcher: func(s Server) (dl.Fetcher, int, io.Closer) {
			return &limitedFetcher{ceiling: s.MaxConns}, s.MaxConns, nil
		},
		FlushInterval: time.Hour, Logger: log,
	})
	tu := tuning.New(m.TuningSource(), nil, tuning.NewRepo(e.st), tuning.Config{Logger: log})
	if err := tu.Load(ctx); err != nil {
		t.Fatal(err)
	}
	m.SetTuner(tu)
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	do := func(body string) (int, tuning.Status) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/v1/servers/"+j.ID+"/tuning", strings.NewReader(body)))
		var st tuning.Status
		_ = json.Unmarshal(rec.Body.Bytes(), &st)
		return rec.Code, st
	}
	code, st := do(`{"mode":"pin"}`)
	if code != 200 || st.Mode != "pin" || st.Override == nil || *st.Override != st.Tuned || st.Tuned < 1 {
		t.Fatalf("pin without a count: %d %+v", code, st)
	}
	if code, st = do(`{"mode":"pin","connections":8}`); code != 200 || st.Mode != "pin" || st.Tuned != 8 || st.Override == nil || *st.Override != 8 {
		t.Fatalf("pin at 8: %d %+v", code, st)
	}
	if code, _ = do(`{"mode":"pin","connections":99}`); code != 400 {
		t.Fatalf("pin above the ceiling = %d, want 400", code)
	}
	if code, _ = do(`{"mode":"sideways"}`); code != 400 {
		t.Fatalf("unknown mode = %d, want 400", code)
	}
	if code, st = do(`{"mode":"auto"}`); code != 200 || st.Mode != "auto" || st.Override != nil || st.State == "pinned" {
		t.Fatalf("auto: %d %+v", code, st)
	}
	if code, st = do(`{"override":5}`); code != 200 || st.Mode != "pin" {
		t.Fatalf("legacy override: %d %+v", code, st)
	}
}

// Fails if the forecast ignores the per-day bytes, divides by the wrong span,
// or mishandles a server without a quota, an idle one, or one with no row.
func TestQuotaForecast(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.m.repo.now = e.clk.Now
	e.clk.set(time.Date(2026, 3, 1, 8, 0, 0, 0, time.Local))
	j := e.create(t, map[string]any{"name": "q", "host": "q.example", "port": 563, "max_conns": 4, "enabled": true,
		"quota_bytes": 105 << 30, "quota_period": "block"})
	idle := e.create(t, map[string]any{"name": "idle", "host": "i.example", "port": 563, "max_conns": 4, "enabled": true,
		"quota_bytes": 10 << 30, "quota_period": "block"})
	free := e.create(t, map[string]any{"name": "free", "host": "f.example", "port": 563, "max_conns": 4, "enabled": true})
	e.clk.set(time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local))
	if err := e.m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	// Six full days at 10 GiB and 5 GiB so far today: 65 GiB over 6.5 days.
	for d := 4; d <= 9; d++ {
		e.daily(t, j.ID, time.Date(2026, 3, d, 0, 0, 0, 0, time.Local).Format("2006-01-02"), 10<<30)
	}
	// Older than the window: must not count.
	e.daily(t, j.ID, "2026-03-02", 900<<30)
	e.m.Record(j.ID, 5<<30, dl.OK)

	get := func(id string) (int, Forecast) {
		code, b := e.do(t, "GET", "/api/v1/servers/"+id+"/quota/forecast", nil)
		var f Forecast
		_ = json.Unmarshal(b, &f)
		return code, f
	}
	code, f := get(j.ID)
	if code != 200 || f.UsedBytes != 5<<30 || f.RemainingBytes != 100<<30 {
		t.Fatalf("forecast = %d %+v", code, f)
	}
	if f.DailyRateBytes < 9.99*(1<<30) || f.DailyRateBytes > 10.01*(1<<30) {
		t.Fatalf("daily rate = %.2f GiB, want 10", f.DailyRateBytes/(1<<30))
	}
	if f.DaysLeft == nil || *f.DaysLeft < 9.99 || *f.DaysLeft > 10.01 || f.RunOutDate == nil || *f.RunOutDate != "2026-03-20" {
		t.Fatalf("days left %v, run out %v; want 10 days and 2026-03-20", f.DaysLeft, f.RunOutDate)
	}
	if f.NextReset != nil || f.ResetsFirst {
		t.Fatalf("a block quota never resets: %+v", f)
	}

	// Used up: zero days, today.
	e.m.Record(j.ID, 100<<30, dl.OK)
	if _, f = get(j.ID); f.DaysLeft == nil || *f.DaysLeft != 0 || f.RunOutDate == nil || *f.RunOutDate != "2026-03-10" {
		t.Fatalf("exhausted: %+v", f)
	}

	// Idle quota server: no rate, so no date. No quota: nothing to forecast.
	if code, f = get(idle.ID); code != 200 || f.DaysLeft != nil || f.RunOutDate != nil || f.QuotaBytes != 10<<30 {
		t.Fatalf("idle: %d %+v", code, f)
	}
	if code, f = get(free.ID); code != 200 || f.QuotaBytes != 0 || f.DaysLeft != nil {
		t.Fatalf("no quota: %d %+v", code, f)
	}
	if code, _ = get("nope"); code != 404 {
		t.Fatalf("unknown server = %d", code)
	}
}

// Fails if the connection test stops reporting the negotiated TLS version and
// the certificate's expiry, keeps them off a failed sign-in, reports a
// retention it does not know, or loses the latency.
func TestServerTestTLSInfo(t *testing.T) {
	srv := nntptest.NewServer(t, nntptest.Options{TLS: true, Username: "u", Password: "p"})
	testRootCAs = srv.CertPool()
	t.Cleanup(func() { testRootCAs = nil })
	host, port := hostPort(t, srv.Addr())

	r := Test(context.Background(), Server{Host: host, Port: port, TLS: true, Username: "u", Password: "p"})
	if !r.OK || r.Stage != StageOK {
		t.Fatalf("result = %+v", r)
	}
	if r.TLSVersion != "TLS 1.3" && r.TLSVersion != "TLS 1.2" {
		t.Fatalf("tls version = %q", r.TLSVersion)
	}
	if r.CertExpires == nil || !r.CertExpires.After(time.Now()) {
		t.Fatalf("cert expiry = %v, want a future time", r.CertExpires)
	}
	if r.RetentionDays != nil {
		t.Fatalf("retention = %d, want null: nothing reports it", *r.RetentionDays)
	}

	// A wrong password still reports the certificate: the handshake succeeded.
	bad := Test(context.Background(), Server{Host: host, Port: port, TLS: true, Username: "u", Password: "wrong"})
	if bad.OK || bad.Stage != StageAuth || bad.TLSVersion == "" || bad.CertExpires == nil {
		t.Fatalf("auth failure = %+v", bad)
	}

	// Without TLS there is nothing to report.
	plain := nntptest.NewServer(t, nntptest.Options{})
	ph, pp := hostPort(t, plain.Addr())
	pr := Test(context.Background(), Server{Host: ph, Port: pp})
	if !pr.OK || pr.TLSVersion != "" || pr.CertExpires != nil {
		t.Fatalf("plain = %+v", pr)
	}

	// The HTTP test endpoint carries the same fields and a null retention.
	e := newEnv(t)
	code, body := e.do(t, "POST", "/api/v1/servers/test", map[string]any{"host": host, "port": port, "tls": true, "username": "u", "password": "p"})
	var raw map[string]any
	_ = json.Unmarshal(body, &raw)
	if code != 200 || raw["tls_version"] == nil || raw["cert_expires"] == nil {
		t.Fatalf("endpoint: %d %s", code, body)
	}
	if v, ok := raw["retention_days"]; !ok || v != nil {
		t.Fatalf("retention_days must be present and null: %s", body)
	}
}

// TestSnapshotCarriesCost checks that the price set on a server reaches the
// snapshots the statistics compute spend from.
func TestSnapshotCarriesCost(t *testing.T) {
	e := newEnv(t)
	j := e.create(t, map[string]any{"name": "blk", "host": "b.example", "port": 563, "max_conns": 20, "pipeline_depth": 1,
		"enabled": true, "quota_bytes": 500 << 30, "quota_period": "block",
		"cost": map[string]any{"amount": 15.5, "currency": "EUR", "per": "block"}})
	for _, s := range e.m.Snapshots() {
		if s.ID != j.ID {
			continue
		}
		if s.Cost == nil || s.Cost.Amount != 15.5 || s.Cost.Currency != "EUR" || s.Cost.Per != "block" {
			t.Fatalf("snapshot cost = %+v", s.Cost)
		}
		return
	}
	t.Fatal("server missing from snapshots")
}
