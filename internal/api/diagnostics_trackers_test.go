package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentdl"
)

type fakeTrackerCheck struct {
	fakeTorrent
	last, next torrentdl.TrackerCheck
	runs       int
}

func (f *fakeTrackerCheck) CheckTrackers(context.Context) (torrentdl.TrackerCheck, error) {
	f.runs++
	f.last = f.next
	return f.next, nil
}
func (f *fakeTrackerCheck) LastTrackerCheck() torrentdl.TrackerCheck {
	if f.last.State == "" {
		return torrentdl.TrackerCheck{State: torrentdl.TrackerCheckNever}
	}
	return f.last
}

// TestTrackerDiagnosticCodesOnly: every state, reason, parameter and result of the tracker diagnostic is a
// code from a fixed set (the web app words them), never a sentence; the host list carries scheme, host
// and port, nothing of an announce path; GET sends nothing and POST runs the check.
func TestTrackerDiagnosticCodesOnly(t *testing.T) {
	at := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	hosts := []torrentdl.TrackerHost{
		{Scheme: "http", Host: "t1.example.org", Port: 80, Torrents: 4, Result: torrentdl.HostRefused, CheckedAt: at},
		{Scheme: "udp", Host: "t2.example.org", Port: 6969, Torrents: 2, Result: torrentdl.HostTimedOut, CheckedAt: at},
		{Scheme: "https", Host: "t3.example.org", Port: 443, Torrents: 1, Result: torrentdl.HostUnresolved, CheckedAt: at},
		{Scheme: "udp", Host: "t4.example.org", Port: 1337, Torrents: 1, Result: torrentdl.HostNotCheckable, CheckedAt: at},
		{Scheme: "http", Host: "t5.example.org", Port: 80, Torrents: 3, Result: torrentdl.HostFailed, CheckedAt: at},
		{Scheme: "https", Host: "t6.example.org", Port: 443, Torrents: 9, Result: torrentdl.HostReachable, CheckedAt: at},
	}
	fake := &fakeTrackerCheck{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := torrentEnv(t, fake)

	var got trackerCheckDTO
	e.json(t, http.MethodGet, "/api/v1/diagnostics/trackers", "", 200, &got)
	if got.State != "never" || len(got.Hosts) != 0 || fake.runs != 0 {
		t.Fatalf("before any check: %+v (runs %d)", got, fake.runs)
	}

	codes := map[string]bool{
		"never": true, "checked": true, "skipped": true, "path_down": true,
		"reachable": true, "timed_out": true, "refused": true, "unresolved": true, "failed": true, "not_checkable": true,
		"http": true, "https": true, "udp": true, "interface": true, "socks5": true,
	}
	hostNames := map[string]bool{}
	for _, h := range hosts {
		hostNames[h.Host] = true
	}
	check := func(what string, body []byte) {
		t.Helper()
		var v any
		if err := json.Unmarshal(body, &v); err != nil {
			t.Fatal(err)
		}
		var walk func(path string, v any)
		walk = func(path string, v any) {
			switch x := v.(type) {
			case map[string]any:
				for k, c := range x {
					walk(path+"."+k, c)
				}
			case []any:
				for _, c := range x {
					walk(path, c)
				}
			case string:
				switch {
				case strings.HasSuffix(path, "checked_at"), strings.HasSuffix(path, "next_check_at"):
					if _, err := time.Parse(time.RFC3339, x); err != nil {
						t.Errorf("%s %s: %q is no time", what, path, x)
					}
				case strings.HasSuffix(path, ".host"):
					if !hostNames[x] {
						t.Errorf("%s %s: %q", what, path, x)
					}
				case !codes[x]:
					t.Errorf("%s %s: %q is not a code", what, path, x)
				}
			}
		}
		walk("", v)
	}

	fake.next = torrentdl.TrackerCheck{State: torrentdl.TrackerCheckDone, At: at, NextAt: at.Add(30 * time.Second), Hosts: hosts, Torrents: 12, Unchecked: 2}
	rec := e.do(http.MethodPost, "/api/v1/diagnostics/trackers/check", strings.NewReader(""), "application/json")
	if rec.Code != 200 || fake.runs != 1 {
		t.Fatalf("POST: %d, runs %d: %s", rec.Code, fake.runs, rec.Body)
	}
	check("checked", rec.Body.Bytes())
	got = trackerCheckDTO{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	s := got.Summary
	if got.State != "checked" || got.Torrents != 12 || got.Unchecked != 2 || len(got.Hosts) != 6 ||
		s.Reachable != 1 || s.TimedOut != 1 || s.Refused != 1 || s.Unresolved != 1 || s.Failed != 1 || s.NotCheckable != 1 {
		t.Fatalf("body %+v", got)
	}

	rec = e.do(http.MethodGet, "/api/v1/diagnostics/trackers", nil, "")
	if rec.Code != 200 || fake.runs != 1 {
		t.Fatalf("GET: %d, runs %d (GET must not check)", rec.Code, fake.runs)
	}
	check("kept", rec.Body.Bytes())

	fake.next = torrentdl.TrackerCheck{State: torrentdl.TrackerCheckSkipped, Reason: torrentdl.TrackerSkipPathDown, Params: map[string]string{"mode": "socks5"}, At: at}
	rec = e.do(http.MethodPost, "/api/v1/diagnostics/trackers/check", strings.NewReader(""), "application/json")
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body)
	}
	check("skipped", rec.Body.Bytes())
	if !strings.Contains(rec.Body.String(), `"reason":"path_down"`) || !strings.Contains(rec.Body.String(), `"mode":"socks5"`) {
		t.Errorf("skipped: %s", rec.Body)
	}
}
