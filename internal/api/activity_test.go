package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/logring"
	"github.com/piwi3910/gonzbd/internal/notify"
)

type actEnv struct {
	*env
	act  *activity.Service
	ring *logring.Ring
	log  *slog.Logger
	disp *notify.Dispatcher
}

func newActEnv(t *testing.T) *actEnv {
	t.Helper()
	e := newEnv(t, 0)
	ring := logring.New(slog.LevelInfo)
	var sb strings.Builder
	log := slog.New(ring.Handler(slog.NewJSONHandler(&sb, &slog.HandlerOptions{Level: ring.Level()})))
	act := activity.New(e.st)
	disp := notify.NewDispatcher(notify.Options{Repo: notify.NewRepo(e.st), Recorder: act})
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: act, Logs: ring, Notify: disp})
	e.api.Routes(e.mux)
	return &actEnv{env: e, act: act, ring: ring, log: log, disp: disp}
}

type activityPage struct {
	Events     []activity.Event `json:"events"`
	NextCursor string           `json:"next_cursor"`
	Counts     activity.Counts  `json:"counts"`
}

func TestActivityEndpoints(t *testing.T) {
	e := newActEnv(t)
	ctx := context.Background()
	for _, ev := range []activity.Event{
		{Type: "job.completed", Source: "job", Level: "success", Title: "A completed"},
		{Type: "job.failed", Source: "job", Level: "error", Title: "B failed"},
		{Type: "server.down", Source: "server", Level: "warn", Title: "Delta down"},
	} {
		if _, err := e.act.Record(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	var pg activityPage
	e.json(t, "GET", "/api/v1/activity?limit=2", "", 200, &pg)
	if len(pg.Events) != 2 || pg.NextCursor == "" || pg.Counts.All != 3 || pg.Counts.Unread != 3 || pg.Counts.Error != 1 {
		t.Fatalf("page = %+v", pg)
	}
	var pg2 activityPage
	e.json(t, "GET", "/api/v1/activity?cursor="+pg.NextCursor, "", 200, &pg2)
	if len(pg2.Events) != 1 || pg2.Events[0].Title != "A completed" {
		t.Fatalf("page 2 = %+v", pg2)
	}
	e.json(t, "GET", "/api/v1/activity?source=server", "", 200, &pg)
	if len(pg.Events) != 1 || pg.Events[0].Title != "Delta down" {
		t.Fatalf("source = %+v", pg.Events)
	}
	for _, bad := range []string{"cursor=x", "limit=0", "limit=999", "level=loud", "unread=maybe"} {
		e.json(t, "GET", "/api/v1/activity?"+bad, "", 400, nil)
	}

	// Mark by id, then everything.
	var res struct{ Marked, Unread int }
	e.json(t, "POST", "/api/v1/activity/read", `{"ids":[1]}`, 200, &res)
	if res.Marked != 1 || res.Unread != 2 {
		t.Fatalf("mark = %+v", res)
	}
	e.json(t, "POST", "/api/v1/activity/read", `{"all":true}`, 200, &res)
	if res.Marked != 2 || res.Unread != 0 {
		t.Fatalf("mark all = %+v", res)
	}
	e.json(t, "GET", "/api/v1/activity?unread=1", "", 200, &pg)
	if len(pg.Events) != 0 || pg.Counts.Unread != 0 {
		t.Fatalf("unread after all = %+v", pg)
	}
	e.json(t, "POST", "/api/v1/activity/read", `{}`, 400, nil)
	e.json(t, "POST", "/api/v1/activity/read", `{"up_to":"zz"}`, 400, nil)
}

// Sensitive actions and settings changes are the entries the log exists for.
func TestActivityRecordedFromTheAPI(t *testing.T) {
	e := newActEnv(t)
	e.api.audit.OnAppend = e.act.FromAudit
	if err := e.api.audit.Append(context.Background(), audit.Entry{Actor: "user", Action: "job.password.reveal", TargetType: "job", TargetID: "j"}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":30,"history_retention_count":100}`, 200, nil)
	e.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":104857600}`, 200, nil)
	e.json(t, "PUT", "/api/v1/status", `{"downloads_paused":true}`, 200, nil)
	var pg activityPage
	e.json(t, "GET", "/api/v1/activity", "", 200, &pg)
	types := map[string]bool{}
	for _, ev := range pg.Events {
		types[ev.Type] = true
	}
	for _, want := range []string{"audit.job.password.reveal", "settings.retention", "status.limit", "status.paused"} {
		if !types[want] {
			t.Errorf("no %q entry in %v", want, types)
		}
	}
	if pg.Counts.Audit != 1 {
		t.Errorf("audit count = %d", pg.Counts.Audit)
	}
}

func TestLogsEndpoint(t *testing.T) {
	e := newActEnv(t)
	e.log.Warn("free space low", "vol", "/data", "password", "hunter2")
	e.log.Info("tuner hold")
	e.log.Debug("not kept")
	var out struct {
		Entries []logring.Entry `json:"entries"`
		Level   logLevelDTO     `json:"level"`
	}
	e.json(t, "GET", "/api/v1/logs", "", 200, &out)
	if len(out.Entries) != 2 || out.Level.Level != "info" || out.Level.Until != nil {
		t.Fatalf("logs = %+v", out)
	}
	if strings.Contains(e.get("/api/v1/logs").Body.String(), "hunter2") {
		t.Fatal("a secret reached the log API")
	}
	e.json(t, "GET", "/api/v1/logs?level=warn", "", 200, &out)
	if len(out.Entries) != 1 || out.Entries[0].Msg != "free space low" {
		t.Fatalf("level filter = %+v", out.Entries)
	}
	e.json(t, "GET", "/api/v1/logs?q=TUNER", "", 200, &out)
	if len(out.Entries) != 1 {
		t.Fatalf("q = %+v", out.Entries)
	}
	e.json(t, "GET", "/api/v1/logs?since="+time.Now().Add(time.Hour).UTC().Format(time.RFC3339), "", 200, &out)
	if len(out.Entries) != 0 {
		t.Fatalf("since = %+v", out.Entries)
	}
	for _, bad := range []string{"level=loud", "since=yesterday", "limit=0"} {
		e.json(t, "GET", "/api/v1/logs?"+bad, "", 400, nil)
	}
	if e.ring.Subscribed() {
		t.Fatal("subscribed before anyone asked")
	}
	e.json(t, "POST", "/api/v1/logs/subscribe", "", 200, nil)
	if !e.ring.Subscribed() {
		t.Fatal("subscribe did not start the lease")
	}
}

func TestLogLevelEndpoint(t *testing.T) {
	e := newActEnv(t)
	until := time.Now().Add(15 * time.Minute).UTC().Format(time.RFC3339)
	var lv logLevelDTO
	e.json(t, "PUT", "/api/v1/logs/level", `{"level":"debug","until":"`+until+`"}`, 200, &lv)
	if lv.Level != "debug" || lv.Base != "info" || lv.Until == nil {
		t.Fatalf("level = %+v", lv)
	}
	e.log.Debug("now kept")
	var out struct{ Entries []logring.Entry }
	e.json(t, "GET", "/api/v1/logs?level=debug", "", 200, &out)
	if len(out.Entries) != 1 || out.Entries[0].Msg != "now kept" {
		t.Fatalf("entries = %+v", out.Entries)
	}
	// Asking for the configured level ends the raise.
	lv = logLevelDTO{}
	e.json(t, "PUT", "/api/v1/logs/level", `{"level":"info"}`, 200, &lv)
	if lv.Level != "info" || lv.Until != nil {
		t.Fatalf("reverted = %+v", lv)
	}
	for _, bad := range []string{
		`{"level":"debug"}`,
		`{"level":"debug","until":"2001-01-01T00:00:00Z"}`,
		`{"level":"debug","until":"` + time.Now().Add(48*time.Hour).UTC().Format(time.RFC3339) + `"}`,
		`{"level":"loud","until":"` + until + `"}`,
	} {
		e.json(t, "PUT", "/api/v1/logs/level", bad, 400, nil)
	}
}

func channelBody(extra string) string {
	return `{"channels":[{"id":"c1","kind":"webhook","name":"Hook","enabled":true,"events":["job.failed"],
	  "config":{"url":"` + extra + `","secret":"whsec"}}]}`
}

func TestChannelEndpoints(t *testing.T) {
	e := newActEnv(t)
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Header.Get(notify.SignatureHeader) == "" {
			t.Error("test delivery was not signed")
		}
	}))
	defer srv.Close()

	var list struct {
		Channels []channelDTO `json:"channels"`
		Events   []string     `json:"events"`
	}
	e.json(t, "GET", "/api/v1/notifications/channels", "", 200, &list)
	if len(list.Channels) != 0 || len(list.Events) == 0 {
		t.Fatalf("empty list = %+v", list)
	}
	e.json(t, "PUT", "/api/v1/notifications/channels", channelBody(srv.URL), 200, &list)
	if len(list.Channels) != 1 || list.Channels[0].Config.Secret != notify.MaskedSecret {
		t.Fatalf("saved = %+v", list)
	}
	raw := e.get("/api/v1/notifications/channels").Body.String()
	if strings.Contains(raw, "whsec") {
		t.Fatalf("the secret is returned in clear: %s", raw)
	}
	// Saving the masked secret back keeps the stored one; the test delivery is signed with it.
	e.json(t, "PUT", "/api/v1/notifications/channels",
		strings.Replace(channelBody(srv.URL), "whsec", notify.MaskedSecret, 1), 200, &list)
	var res struct{ OK bool }
	e.json(t, "POST", "/api/v1/notifications/channels/c1/test", "", 200, &res)
	if !res.OK || hits != 1 {
		t.Fatalf("test: %+v hits=%d", res, hits)
	}
	e.json(t, "GET", "/api/v1/notifications/channels", "", 200, &list)
	if list.Channels[0].Last == nil || !list.Channels[0].Last.OK {
		t.Fatalf("no delivery result: %+v", list.Channels[0])
	}
	e.json(t, "POST", "/api/v1/notifications/channels/nope/test", "", 404, nil)

	// A failing endpoint is a 502 whose text carries no secret.
	e.json(t, "PUT", "/api/v1/notifications/channels", channelBody("http://127.0.0.1:1/hook?token=SEKRET"), 200, &list)
	rec := e.do("POST", "/api/v1/notifications/channels/c1/test", nil, "")
	if rec.Code != 502 || strings.Contains(rec.Body.String(), "SEKRET") || strings.Contains(rec.Body.String(), "whsec") {
		t.Fatalf("failing test = %d %s", rec.Code, rec.Body)
	}

	// Validation: scheme, kind, unknown events, new channels cannot keep secrets.
	for name, body := range map[string]string{
		"scheme":  channelBody("file:///etc/passwd"),
		"kind":    `{"channels":[{"kind":"sms","name":"x"}]}`,
		"event":   `{"channels":[{"kind":"webhook","name":"x","events":["nope"],"config":{"url":"https://h/x"}}]}`,
		"mask":    `{"channels":[{"kind":"webhook","name":"x","config":{"url":"https://h/x","secret":"********"}}]}`,
		"dup id":  `{"channels":[{"id":"a","kind":"webhook","name":"x","config":{"url":"https://h/x"}},{"id":"a","kind":"webhook","name":"y","config":{"url":"https://h/x"}}]}`,
		"unknown": `{"channels":[{"kind":"webhook","name":"x","bogus":1,"config":{"url":"https://h/x"}}]}`,
	} {
		rec := e.do("PUT", "/api/v1/notifications/channels", strings.NewReader(body), "application/json")
		if rec.Code != 400 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	// Nothing invalid was stored.
	e.json(t, "GET", "/api/v1/notifications/channels", "", 200, &list)
	if len(list.Channels) != 1 {
		t.Fatalf("channels = %+v", list.Channels)
	}
	// An id is assigned to a new channel; an empty list deletes everything.
	e.json(t, "PUT", "/api/v1/notifications/channels",
		`{"channels":[{"kind":"ntfy","name":"phone","enabled":true,"events":["disk.low"],"config":{"topic":"gonzbd"}}]}`, 200, &list)
	if len(list.Channels) != 1 || list.Channels[0].ID == "" || list.Channels[0].Config.URL != "https://ntfy.sh" {
		t.Fatalf("new channel = %+v", list.Channels)
	}
	e.json(t, "PUT", "/api/v1/notifications/channels", `{"channels":[]}`, 200, &list)
	if len(list.Channels) != 0 {
		t.Fatalf("after clearing = %+v", list.Channels)
	}
}

func TestActivityEndpointsWithoutServices(t *testing.T) {
	e := newEnv(t, 0)
	for _, r := range [][2]string{
		{"GET", "/api/v1/activity"}, {"POST", "/api/v1/activity/read"}, {"GET", "/api/v1/logs"},
		{"PUT", "/api/v1/logs/level"}, {"GET", "/api/v1/notifications/channels"},
	} {
		if rec := e.do(r[0], r[1], strings.NewReader("{}"), "application/json"); rec.Code != http.StatusNotImplemented {
			t.Errorf("%s %s = %d", r[0], r[1], rec.Code)
		}
	}
}
