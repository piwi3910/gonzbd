package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/logring"
	"github.com/piwi3910/gonzo/internal/notify"
)

type ringLines struct{ r *logring.Ring }

func (l ringLines) Lines() []string {
	var out []string
	for _, e := range l.r.Tail(500) {
		out = append(out, e.Line)
	}
	return out
}

// TestChannelSecretsRedacted covers GONZBD-207.
// Fails if a channel secret (a token, a password, a webhook URL that carries a
// token) shows in an API response, the application log, the notification log
// or the diagnostics bundle, for a delivery that succeeded, one that failed
// and a test message.
func TestChannelSecretsRedacted(t *testing.T) {
	e := newEnv(t, 0)
	ring := logring.New(slog.LevelDebug)
	log := slog.New(ring.Handler(slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug})))
	act := activity.New(e.st)
	var refuse atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if refuse.Load() {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "forbidden: "+r.URL.String()+" "+r.Header.Get("X-Gotify-Key")+" "+string(b)) //nolint:gosec // a test server echoing the request
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	disp := notify.NewDispatcher(notify.Options{Repo: notify.NewRepo(e.st), Recorder: act, Logger: log, Backoff: []time.Duration{time.Millisecond}})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = disp.Run(ctx) }()
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: act, Logs: ring, Notify: disp})
	e.api.Routes(e.mux)

	secrets := []string{"DiscordWebhookTokenSecret", "GotifyAppTokenSecret", "MatrixAccessTokenSecret", "SignalPasswordSecret", "LegacyWebhookSigningSecret", "LegacyWebhookURLTokenSecret"}
	body := `{"channels":[
	 {"id":"d","kind":"discord","name":"Discord","enabled":true,"events":["job.failed"],"config":{"fields":{"webhook_url":"` + srv.URL + `/api/webhooks/1000000000000000/DiscordWebhookTokenSecret"}}},
	 {"id":"g","kind":"gotify","name":"Gotify","enabled":true,"events":["job.failed"],"config":{"fields":{"url":"` + srv.URL + `","app_token":"GotifyAppTokenSecret"}}},
	 {"id":"m","kind":"matrix","name":"Matrix","enabled":true,"events":["job.failed"],"config":{"fields":{"homeserver":"` + srv.URL + `","room_id":"!room:example.org","access_token":"MatrixAccessTokenSecret"}}},
	 {"id":"s","kind":"signal","name":"Signal","enabled":true,"events":["job.failed"],"config":{"fields":{"url":"` + srv.URL + `","number":"+31600000000","recipients":"+31611111111","username":"u","password":"SignalPasswordSecret"}}},
	 {"id":"w","kind":"webhook","name":"Hook","enabled":true,"events":["job.failed"],"config":{"url":"` + srv.URL + `/in/LegacyWebhookURLTokenSecret","secret":"LegacyWebhookSigningSecret"}}]}`
	var all []string
	collect := func(rec *httptest.ResponseRecorder) { all = append(all, rec.Body.String()) }

	e.json(t, "PUT", "/api/v1/notifications/channels", body, 200, nil)
	collect(e.get("/api/v1/notifications/channels"))
	// Saving what the API returned keeps every secret and returns none.
	var got struct{ Channels []channelDTO }
	e.json(t, "GET", "/api/v1/notifications/channels", "", 200, &got)
	for _, c := range got.Channels {
		for k, v := range c.Config.Fields {
			if strings.Contains(strings.ToLower(k), "token") || k == "password" || k == "webhook_url" {
				if v != notify.MaskedSecret {
					t.Errorf("%s.%s = %q, want the mask", c.Kind, k, v)
				}
			}
		}
	}
	// The legacy webhook URL carries a token: it is masked like the secrets.
	for _, c := range got.Channels {
		if c.Kind == "webhook" {
			if c.Config.URL != notify.MaskedSecret || c.Config.Secret != notify.MaskedSecret {
				t.Errorf("webhook url = %q, secret = %q, want the mask for both", c.Config.URL, c.Config.Secret)
			}
		}
	}
	// A form that sends the masks back keeps the stored URL and secret.
	resave, merr := json.Marshal(struct {
		Channels []channelDTO `json:"channels"`
	}{got.Channels})
	if merr != nil {
		t.Fatal(merr)
	}
	e.json(t, "PUT", "/api/v1/notifications/channels", string(resave), 200, nil)
	stored, lerr := notify.NewRepo(e.st).List(t.Context())
	if lerr != nil {
		t.Fatal(lerr)
	}
	for _, c := range stored {
		if c.Kind == "webhook" && (c.Config.URL != srv.URL+"/in/LegacyWebhookURLTokenSecret" || c.Config.Secret != "LegacyWebhookSigningSecret") {
			t.Errorf("a masked webhook url or secret replaced the stored value: url %q secret %q", c.Config.URL, c.Config.Secret)
		}
	}
	for _, id := range []string{"d", "g", "m", "s", "w"} {
		collect(e.do("POST", "/api/v1/notifications/channels/"+id+"/test", nil, ""))
	}
	refuse.Store(true)
	for _, id := range []string{"d", "g", "m", "s", "w"} {
		collect(e.do("POST", "/api/v1/notifications/channels/"+id+"/test", nil, ""))
	}
	disp.Notify(activity.Event{Type: "job.failed", At: time.Now(), Level: "error", Source: "job", Title: "Elephants.Dream failed", TargetType: "job", TargetID: "j1"})
	t0 := time.Now()
	// The wait ends when the dispatcher is done (about 70 ms here); the ceiling
	// is generous because a loaded CI disk made the old 5 s one fail before the
	// secret checks below ran at all.
	deadline := t0.Add(60 * time.Second)
	for {
		var n int
		_ = e.st.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries WHERE status = 'failed' AND event = 'job.failed'`).Scan(&n)
		if n >= 5 {
			break
		}
		if time.Now().After(deadline) {
			// Name what stalled, so a recurrence can be told from a lost delivery.
			var state []string
			if rows, qerr := e.st.Read().Query(`SELECT target_name, attempt, status FROM notification_deliveries WHERE event = 'job.failed' ORDER BY id`); qerr == nil {
				for rows.Next() {
					var name, status string
					var attempt int
					if rows.Scan(&name, &attempt, &status) == nil {
						state = append(state, name+" attempt "+strconv.Itoa(attempt)+" "+status)
					}
				}
				_ = rows.Close()
			}
			t.Fatalf("only %d deliveries gave up after %s; the log has: %s", n, time.Since(t0), strings.Join(state, "; "))
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Logf("5 deliveries gave up after %s", time.Since(t0))
	collect(e.get("/api/v1/notifications/channels"))
	collect(e.get("/api/v1/notifications/log?limit=200"))
	collect(e.get("/api/v1/notifications/log?result=failed"))
	collect(e.get("/api/v1/integrations/runs"))
	collect(e.get("/api/v1/activity?limit=200"))
	collect(e.get("/api/v1/logs?level=debug"))

	// The application log, and the diagnostics bundle built over it with the
	// channel secrets as its literal-secret list.
	var bundle bytes.Buffer
	repo := notify.NewRepo(e.st)
	lines := ringLines{ring}
	err := diagnose.WriteBundle(t.Context(), &bundle, diagnose.BundleSources{
		Version: "test", Logs: lines,
		Secrets: func(ctx context.Context) []string { return repo.SecretValues(ctx) },
	})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(bundle.Bytes()), int64(bundle.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		all = append(all, string(b))
	}
	all = append(all, strings.Join(lines.Lines(), "\n"))
	if len(ring.Tail(500)) == 0 {
		t.Fatal("nothing was logged: the check below proves nothing")
	}
	// A stray log line holding a secret is scrubbed from the bundle by value.
	var stray bytes.Buffer
	_ = diagnose.WriteBundle(t.Context(), &stray, diagnose.BundleSources{
		Logs:    stringLines{"connecting with GotifyAppTokenSecret now"},
		Secrets: func(ctx context.Context) []string { return repo.SecretValues(ctx) },
	})
	zr2, _ := zip.NewReader(bytes.NewReader(stray.Bytes()), int64(stray.Len()))
	for _, f := range zr2.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		all = append(all, string(b))
	}

	text := strings.Join(all, "\n")
	for _, s := range secrets {
		if strings.Contains(text, s) {
			i := strings.Index(text, s)
			t.Errorf("secret %q appears: ...%s...", s, text[max(0, i-120):min(len(text), i+80)])
		}
	}
}

type stringLines []string

func (s stringLines) Lines() []string { return s }

// TestNotificationLogEndpoints covers GONZBD-207: filters are validated, a
// failed delivery can be sent again, a sent one cannot, retention is bounded.
func TestNotificationLogEndpoints(t *testing.T) {
	e := newActEnv(t)
	for _, bad := range []string{"?kind=sms", "?result=maybe", "?before=x", "?limit=0", "?limit=999"} {
		e.json(t, "GET", "/api/v1/notifications/log"+bad, "", 400, nil)
	}
	var out struct {
		Events    []notify.LogEvent `json:"events"`
		Targets   []logTarget       `json:"targets"`
		EventKeys []string          `json:"event_keys"`
		Retention notify.Retention  `json:"retention"`
	}
	e.json(t, "GET", "/api/v1/notifications/log", "", 200, &out)
	if len(out.Events) != 0 || out.Retention.Days != 30 || len(out.EventKeys) < 7 || len(out.Targets) != 1 || out.Targets[0].Kind != "push" {
		t.Fatalf("empty log = %+v", out)
	}
	e.json(t, "POST", "/api/v1/notifications/log/deliveries/abc/resend", "", 400, nil)
	e.json(t, "POST", "/api/v1/notifications/log/deliveries/42/resend", "", 404, nil)
	e.json(t, "PUT", "/api/v1/notifications/log/retention", `{"days":0,"max_events":1000}`, 400, nil)
	e.json(t, "PUT", "/api/v1/notifications/log/retention", `{"days":7,"max_events":500}`, 200, &out.Retention)
	if out.Retention.Days != 7 || out.Retention.Rows != 500 {
		t.Fatalf("retention = %+v", out.Retention)
	}
	var h struct {
		Runs []struct{ ID int64 } `json:"runs"`
	}
	e.json(t, "GET", "/api/v1/integrations/runs?result=failed", "", 200, &h)
	if len(h.Runs) != 0 {
		t.Fatalf("history = %+v", h)
	}
}

// TestQuotaAlertEndpoint covers GONZBD-184: the defaults, a change, turning
// the alerts off and a refused list.
func TestQuotaAlertEndpoint(t *testing.T) {
	e := newActEnv(t)
	var got struct {
		Enabled    bool  `json:"enabled"`
		Thresholds []int `json:"thresholds"`
	}
	e.json(t, "GET", "/api/v1/notifications/quota-alerts", "", 200, &got)
	if !got.Enabled || len(got.Thresholds) != 3 || got.Thresholds[0] != 75 {
		t.Fatalf("defaults = %+v", got)
	}
	e.json(t, "PUT", "/api/v1/notifications/quota-alerts", `{"enabled":true,"thresholds":[95,50]}`, 200, &got)
	if len(got.Thresholds) != 2 || got.Thresholds[0] != 50 {
		t.Fatalf("stored = %+v", got)
	}
	e.json(t, "PUT", "/api/v1/notifications/quota-alerts", `{"enabled":false,"thresholds":[50]}`, 200, &got)
	e.json(t, "GET", "/api/v1/notifications/quota-alerts", "", 200, &got)
	if got.Enabled || len(got.Thresholds) != 1 {
		t.Fatalf("off = %+v", got)
	}
	e.json(t, "PUT", "/api/v1/notifications/quota-alerts", `{"enabled":true,"thresholds":[0]}`, 400, nil)
	e.json(t, "PUT", "/api/v1/notifications/quota-alerts", `{"enabled":true,"thresholds":[]}`, 400, nil)
}

// TestNotificationLogNamesTheProtocol covers GONZBD-274: an event about a job carries the job's
// source kind; one about no job, or about a job that is gone, carries none.
func TestNotificationLogNamesTheProtocol(t *testing.T) {
	e := newActEnv(t)
	ctx := context.Background()
	j, err := e.jobs.Create(ctx, job.NewJob{Name: "Proto.Torrent", Kind: job.KindTorrent, Bytes: 10})
	if err != nil {
		t.Fatal(err)
	}
	nl := notify.NewLog(e.st)
	for _, m := range []notify.Message{
		{At: time.Now(), Type: "job.failed", Level: "error", Title: "failed", TargetType: "job", TargetID: j.ID},
		{At: time.Now(), Type: "job.failed", Level: "error", Title: "gone", TargetType: "job", TargetID: "no-such-job"},
		{At: time.Now(), Type: "disk.low", Level: "warn", Title: "low"},
	} {
		if _, err := nl.RecordEvent(ctx, m, m.Title); err != nil {
			t.Fatal(err)
		}
	}
	var out struct {
		Events []notify.LogEvent `json:"events"`
	}
	e.json(t, "GET", "/api/v1/notifications/log", "", 200, &out)
	got := map[string]string{}
	for _, ev := range out.Events {
		got[ev.Subject] = ev.SourceKind
	}
	want := map[string]string{"failed": "torrent", "gone": "", "low": ""}
	if len(got) != len(want) {
		t.Fatalf("events = %+v", out.Events)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("source_kind of %q = %q, want %q", k, got[k], w)
		}
	}
}
