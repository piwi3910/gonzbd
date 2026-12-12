package main

import (
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"
)

// TestSettingsPanesWiring: GONZBD-137. Through `gonzbd serve`: the watched
// folder of the configuration is the starting point of the watch setting,
// backups are stored in the state directory, and a restore replaces the
// database while the process keeps running: the API keeps working, the pause
// flag is the one it had before the restore, the queue is re-checked, and the
// state before the restore was saved as a backup of its own.
// Fails if a component still holds the replaced database (requests fail after
// the restore), the restore resumes downloads that were paused, or the
// re-check does not run.
func TestSettingsPanesWiring(t *testing.T) {
	watch := t.TempDir()
	r := startServe(t, "GONZBD_WATCH_DIR="+watch)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 20 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	c.refreshCSRF()

	var w struct {
		Path, Source string
		Enabled      bool
	}
	if c.json("GET", "/api/v1/settings/watch", nil, &w) != 200 || w.Path != watch || w.Source != "config" || !w.Enabled {
		t.Fatalf("watch = %+v", w)
	}
	var chk struct {
		Exists, Writable bool
	}
	if c.json("POST", "/api/v1/storage/check", map[string]string{"path": watch}, &chk) != 200 || !chk.Exists || !chk.Writable {
		t.Fatalf("storage check = %+v", chk)
	}

	// Paused before the backup; the backup is taken, then the state moves on.
	if c.json("PUT", "/api/v1/status", map[string]any{"downloads_paused": true}, nil) != 200 {
		t.Fatal("pause")
	}
	var made struct{ Name string }
	if c.json("POST", "/api/v1/backups", nil, &made) != 201 || made.Name == "" {
		t.Fatalf("create backup: %+v", made)
	}
	if c.json("PUT", "/api/v1/categories/tv", map[string]any{"dir": "tv", "match_patterns": []string{"s01"}}, nil) != 200 {
		t.Fatal("category")
	}
	if c.json("PUT", "/api/v1/status", map[string]any{"downloads_paused": false}, nil) != 200 {
		t.Fatal("resume")
	}

	var res struct {
		Restored       bool
		PreviousBackup string `json:"previous_backup"`
		WasPaused      bool   `json:"was_paused"`
		Resumed        bool
	}
	if code := c.json("POST", "/api/v1/backups/"+made.Name+"/restore", map[string]any{"dry_run": false}, &res); code != 200 || !res.Restored || res.PreviousBackup == "" {
		t.Fatalf("restore = %d %+v\n%s", code, res, r.logs)
	}
	// The flag the operator had when the restore started (running) is kept
	// although the backup was taken while paused.
	if res.WasPaused || !res.Resumed {
		t.Fatalf("restore outcome %+v", res)
	}
	var st struct {
		DownloadsPaused bool `json:"downloads_paused"`
	}
	if c.json("GET", "/api/v1/status", nil, &st) != 200 || st.DownloadsPaused {
		t.Fatalf("status after restore = %+v", st)
	}
	// The backup's state: the category added afterwards is gone, and every
	// component still answers through the replaced database.
	if code := c.json("GET", "/api/v1/categories/tv", nil, nil); code != 404 {
		t.Fatalf("tv after restore = %d, want 404", code)
	}
	if c.json("PUT", "/api/v1/categories/audio", map[string]any{"dir": "audio"}, nil) != 200 {
		t.Fatal("writing after the restore")
	}
	var list struct{ Backups []struct{ Name, Kind string } }
	if c.json("GET", "/api/v1/backups", nil, &list) != 200 {
		t.Fatal("list")
	}
	kinds := ""
	for _, b := range list.Backups {
		kinds += b.Kind + " "
	}
	if !strings.Contains(kinds, "before_restore") || !strings.Contains(kinds, "manual") {
		t.Fatalf("backups = %v", list.Backups)
	}
	if !strings.Contains(r.logs.String(), "restore: queue re-checked") {
		t.Fatalf("the queue was not re-checked; logs:\n%s", r.logs)
	}
	var clients struct {
		WindowHours int `json:"window_hours"`
	}
	if c.json("GET", "/api/v1/integrations/clients", nil, &clients) != 200 || clients.WindowHours != 24 {
		t.Fatalf("clients = %+v", clients)
	}
}
