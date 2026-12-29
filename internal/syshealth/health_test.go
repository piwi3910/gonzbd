package syshealth

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/servers"
)

func srv(name string) servers.Server {
	return servers.Server{ID: name, Name: name, Host: name + ".example", Port: 563, TLS: true, Username: "u",
		MaxConns: 20, Role: servers.RolePrimary, Enabled: true}
}

func list(v ...servers.Server) func(context.Context) ([]servers.Server, error) {
	return func(context.Context) ([]servers.Server, error) { return v, nil }
}

func find(r Report, id string) *Check {
	for i := range r.Checks {
		if r.Checks[i].ID == id {
			return &r.Checks[i]
		}
	}
	return nil
}

func fastProbe(bps float64) func(context.Context, string) (DiskFigure, error) {
	return func(context.Context, string) (DiskFigure, error) {
		return DiskFigure{Bytes: 8 << 20, Seconds: 1, BytesPerSec: bps}, nil
	}
}

func TestHealthChecks(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	inc, comp := filepath.Join(root, "inc"), filepath.Join(root, "comp")
	for _, p := range []string{inc, comp} {
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	devs := map[string]uint64{inc: 1, comp: 1}
	dev := func(p string) (uint64, error) {
		if d, ok := devs[p]; ok {
			return d, nil
		}
		return 0, errors.New("unknown " + p)
	}
	dirs := func() []Dir {
		return []Dir{{"incomplete", inc}, {"complete", comp}, {"temp", filepath.Join(root, "tmp")}}
	}
	base := func() Deps {
		return Deps{Servers: list(srv("a")), Dirs: dirs, Dev: dev, Probe: fastProbe(200 << 20),
			HardLinks: func(context.Context) bool { return false }, LineSpeed: func() int64 { return 0 }}
	}
	run := func(d Deps) Report {
		s := New(d)
		s.Refresh(ctx)
		return s.Report(ctx)
	}

	t.Run("a sound setup reports nothing", func(t *testing.T) {
		r := run(base())
		if len(r.Checks) != 0 || r.Worst != SevOK || r.Attention != 0 || r.Pending {
			t.Fatalf("got %+v", r)
		}
		if len(r.Passed) < 6 {
			t.Fatalf("passed checks not listed: %v", r.Passed)
		}
	})
	t.Run("no servers is an error that links to Servers", func(t *testing.T) {
		d := base()
		d.Servers = list()
		c := find(run(d), "servers")
		if c == nil || c.Severity != SevError || c.Fix == nil || c.Fix.Href != "#/servers" || c.Detail == "" {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("only disabled or fallback servers", func(t *testing.T) {
		off, fb := srv("a"), srv("b")
		off.Enabled, fb.Role = false, servers.RoleFallback
		d := base()
		d.Servers = list(off)
		if c := find(run(d), "servers"); c == nil || c.Title != "No server is switched on" {
			t.Fatalf("disabled: %+v", c)
		}
		d.Servers = list(fb)
		if c := find(run(d), "servers"); c == nil || c.Title != "Only fallback servers are switched on" {
			t.Fatalf("fallback: %+v", c)
		}
	})
	t.Run("a folder that cannot be written is an error", func(t *testing.T) {
		d := base()
		d.Probe = func(_ context.Context, dir string) (DiskFigure, error) {
			if dir == comp {
				return DiskFigure{}, errors.New("permission denied")
			}
			return DiskFigure{BytesPerSec: 200 << 20}, nil
		}
		r := run(d)
		c := find(r, "folders_writable")
		if c == nil || c.Severity != SevError || r.Worst != SevError || r.Attention != 1 {
			t.Fatalf("got %+v / %+v", c, r)
		}
	})
	t.Run("a slow disk is a warning, a very slow one says so", func(t *testing.T) {
		d := base()
		d.Probe = fastProbe(10 << 20)
		c := find(run(d), "disk_speed")
		if c == nil || c.Severity != SevWarning || c.Title != "The incomplete folder writes slowly" {
			t.Fatalf("slow: %+v", c)
		}
		d.Probe = fastProbe(2 << 20)
		if c := find(run(d), "disk_speed"); c == nil || c.Title != "The incomplete folder writes very slowly" {
			t.Fatalf("very slow: %+v", c)
		}
	})
	t.Run("a disk below the line speed is flagged even when not slow", func(t *testing.T) {
		d := base()
		d.Probe = fastProbe(60 << 20)
		d.LineSpeed = func() int64 { return 100 << 20 }
		if c := find(run(d), "disk_speed"); c == nil {
			t.Fatal("a disk slower than the line was not flagged")
		}
	})
	t.Run("different filesystems, and hard links across them", func(t *testing.T) {
		devs[comp] = 2
		defer func() { devs[comp] = 1 }()
		r := run(base())
		if c := find(r, "folders_filesystem"); c == nil || c.Severity != SevWarning || c.Fix.Href != "#/settings/storage" {
			t.Fatalf("filesystem: %+v", c)
		}
		if find(r, "hardlinks_filesystem") != nil {
			t.Fatal("hard links flagged while they are off")
		}
		d := base()
		d.HardLinks = func(context.Context) bool { return true }
		if c := find(run(d), "hardlinks_filesystem"); c == nil || c.Severity != SevWarning || c.Fix.Href != "#/settings/pp" {
			t.Fatalf("hard links: %+v", c)
		}
	})
	t.Run("overlapping folders", func(t *testing.T) {
		d := base()
		d.Dirs = func() []Dir { return []Dir{{"incomplete", inc}, {"complete", filepath.Join(inc, "done")}} }
		d.Dev = func(string) (uint64, error) { return 1, nil }
		if c := find(run(d), "folders_distinct"); c == nil {
			t.Fatal("a complete folder inside the incomplete folder was not flagged")
		}
	})
	t.Run("too few connections for the measured line", func(t *testing.T) {
		d := base()
		s := srv("a")
		s.MaxConns = 4
		d.Servers = list(s)
		d.LineSpeed = func() int64 { return 100 << 20 }
		c := find(run(d), "connections_for_line")
		if c == nil || c.Severity != SevWarning || c.Fix == nil {
			t.Fatalf("assumed rate: %+v", c)
		}
		// A measured 40 MiB/s per connection makes 4 enough.
		d.PerConn = func() float64 { return 40 << 20 }
		if c := find(run(d), "connections_for_line"); c != nil {
			t.Fatalf("flagged with a measured rate that suffices: %+v", c)
		}
		// Servers of one account share its allowance.
		a, b := srv("a"), srv("b")
		a.AccountID, a.AccountMaxConns, b.AccountID, b.AccountMaxConns = "x", 10, "x", 10
		d.Servers, d.PerConn = list(a, b), nil
		d.LineSpeed = func() int64 { return 15 << 20 }
		if c := find(run(d), "connections_for_line"); c == nil {
			t.Fatal("two entries of one account were counted twice")
		}
		d.LineSpeed = func() int64 { return 0 }
		if c := find(run(d), "connections_for_line"); c != nil {
			t.Fatal("flagged without a measured line speed")
		}
	})
	t.Run("clock skew", func(t *testing.T) {
		for _, tc := range []struct {
			off  time.Duration
			sev  Severity
			text string
		}{
			{3 * time.Second, "", ""},
			{-45 * time.Second, SevWarning, "behind"},
			{12 * time.Minute, SevError, "ahead of"},
		} {
			d := base()
			d.Clock = func(context.Context) (time.Duration, string, error) { return tc.off, "the news server a", nil }
			c := find(run(d), "clock")
			switch {
			case tc.sev == "" && c != nil:
				t.Fatalf("%v flagged: %+v", tc.off, c)
			case tc.sev != "" && (c == nil || c.Severity != tc.sev || !contains(c.Detail, tc.text)):
				t.Fatalf("%v: %+v", tc.off, c)
			}
		}
		d := base()
		d.Clock = func(context.Context) (time.Duration, string, error) { return 0, "", errors.New("timeout") }
		if c := find(run(d), "clock"); c == nil || c.Severity != SevInfo {
			t.Fatalf("unreachable reference: %+v", c)
		}
	})
	t.Run("TLS off on a server and a destination without verification", func(t *testing.T) {
		plain := srv("plain")
		plain.TLS = false
		d := base()
		d.Servers = list(srv("a"), plain)
		d.Destinations = func(context.Context) ([]Destination, error) {
			return []Destination{{"nas", true, true}, {"old", false, true}, {"s3", true, false}}, nil
		}
		r := run(d)
		c := find(r, "servers_tls")
		if c == nil || c.Severity != SevWarning || !contains(c.Detail, "plain") || contains(c.Detail, "a and") {
			t.Fatalf("servers: %+v", c)
		}
		c = find(r, "destinations_tls")
		if c == nil || c.Severity != SevWarning || !contains(c.Detail, "nas") || contains(c.Detail, "old") || c.Fix.Href != "#/settings/backup" {
			t.Fatalf("destinations: %+v", c)
		}
	})
	t.Run("certificate verification switched off for a class is a warning", func(t *testing.T) {
		d := base()
		d.UnverifiedTLS = func(context.Context) []string { return nil }
		if c := find(run(d), "tls_verify"); c != nil {
			t.Fatalf("everything verifies, got %+v", c)
		}
		d.UnverifiedTLS = func(context.Context) []string { return []string{"indexers", "remote"} }
		c := find(run(d), "tls_verify")
		if c == nil || c.Code != "tls_verify_off" || c.Severity != SevWarning || !contains(c.Detail, "indexers and remote") || c.Fix.Href != "#/settings/network" {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("every finding carries a code and the facts the interface words it from", func(t *testing.T) {
		plain := srv("plain")
		plain.TLS = false
		d := base()
		d.Servers = list(srv("a"), plain)
		d.Clock = func(context.Context) (time.Duration, string, error) {
			return -45 * time.Second, "the news server a", nil
		}
		d.Probe = fastProbe(10 << 20)
		r := run(d)
		for _, c := range r.Checks {
			if c.Code == "" {
				t.Errorf("finding of %s has no code: %+v", c.ID, c)
			}
		}
		c := find(r, "servers_tls")
		if names, _ := c.Params["names"].([]string); c.Code != "servers_no_tls" || len(names) != 1 || names[0] != "plain" {
			t.Fatalf("servers_tls: %+v", c)
		}
		c = find(r, "clock")
		if c.Code != "clock_off" || c.Params["seconds"] != int64(45) || c.Params["ahead"] != false || c.Params["source"] != "the news server a" {
			t.Fatalf("clock: %+v", c)
		}
		c = find(r, "disk_speed")
		if c.Code != "folder_slow" || c.Params["role"] != "incomplete" || c.Params["bytes_per_sec"] != float64(10<<20) {
			t.Fatalf("disk_speed: %+v", c)
		}
	})
	t.Run("what NZBGet's SystemHealth flags for a server", func(t *testing.T) {
		s := srv("thin")
		s.Username, s.MaxConns, s.RetentionDays = "", 4, 30
		d := base()
		d.Servers = list(s)
		var got int
		for _, c := range run(d).Checks {
			if c.ID == "servers_setup" && c.Severity == SevInfo {
				got++
			}
		}
		if got != 3 {
			t.Fatalf("got %d notes, want no username, few connections and low retention", got)
		}
	})
	t.Run("severity order and the pending state before the probes ran", func(t *testing.T) {
		d := base()
		d.Servers = list()
		s := New(d)
		r := s.Report(ctx)
		if !r.Pending || r.Worst != SevError {
			t.Fatalf("got %+v", r)
		}
		if find(r, "folders_writable") != nil || find(r, "disk_speed") != nil {
			t.Fatal("probe checks reported before the probes ran")
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestWriteProbeAndClock covers the real write probe and the DATE comparison
// against a server that is two minutes ahead.
func TestWriteProbeAndClock(t *testing.T) {
	dir := t.TempDir()
	fig, err := WriteProbe(dir, 5<<20)
	if err != nil || fig.Bytes != 5<<20 || fig.BytesPerSec <= 0 {
		t.Fatalf("got %+v, %v", fig, err)
	}
	if _, err := WriteProbe(dir+"/missing", 1<<20); err == nil {
		t.Fatal("a folder that does not exist was written")
	}

	ns := nntptest.NewServer(t, nntptest.Options{ClockOffset: 2 * time.Minute})
	host, port, _ := net.SplitHostPort(ns.Addr())
	p, _ := strconv.Atoi(port)
	s := servers.Server{ID: "n", Name: "n", Host: host, Port: p, Enabled: true, MaxConns: 2}
	off, src, err := ClockSources{Servers: list(s)}.Compare(context.Background())
	if err != nil || src != "the news server n" || off > -110*time.Second || off < -130*time.Second {
		t.Fatalf("got %v, %q, %v: a server two minutes ahead should put this machine two minutes behind", off, src, err)
	}
	if _, _, err := (ClockSources{}).Compare(context.Background()); err == nil {
		t.Fatal("no reference at all gave no error")
	}
}

// TestWriteProbeRemovesWhatAKilledProbeLeft fails if a probe cut off by a kill
// leaves its file in the folder for good: the fault suite found one in the
// incomplete folder after a restart cycle.
func TestWriteProbeRemovesWhatAKilledProbeLeft(t *testing.T) {
	dir := t.TempDir()
	leftover := filepath.Join(dir, ProbePrefix+"123456")
	other := filepath.Join(dir, ".gonzo-health.json")
	nested := filepath.Join(dir, ProbePrefix+"dir")
	for _, p := range []string{leftover, other} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(nested, 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteProbe(dir, 1<<20); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(leftover); !os.IsNotExist(err) {
		t.Fatalf("the file of a killed probe is still there: %v", err)
	}
	for _, p := range []string{other, nested} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("a file that is not a probe file was touched: %v", err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatalf("the probe left its own file behind: %v", entries)
	}
}

// TestStopRemovesProbeFile: a stop during the disk probe of the refresh loop
// ends the probe, its file is removed, and Wait returns only after that. A
// process that exited while a probe ran left its file in the temp folder,
// owned by the container user, where a host user cannot delete it (the image
// test's TempDir cleanup failed on it).
// Fails if: the probe ignores the context of Start, or Wait returns while the
// loop still runs.
func TestStopRemovesProbeFile(t *testing.T) {
	dir := t.TempDir()
	started := make(chan struct{})
	var once sync.Once
	s := New(Deps{
		Dirs: func() []Dir { return []Dir{{Role: "temp", Path: dir}} },
		Probe: func(ctx context.Context, d string) (DiskFigure, error) {
			once.Do(func() { close(started) })
			return writeProbe(ctx, d, 64<<30, 0) // far more than it gets to write
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)
	<-started
	time.Sleep(50 * time.Millisecond) // the probe file exists and is being written
	cancel()
	done := make(chan struct{})
	go func() { s.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Wait did not return within 10s of the stop: the probe ignores the context")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("the temp folder holds %v after the stop, want nothing", entries)
	}
}

// TestWriteProbeLeavesNoNamedFile: while a write probe runs, and after a kill
// during it, the folder holds no ".gonzo-health-*" file. The probe unlinks its
// file as soon as it has it open, so a listing of the incomplete folder (a
// test, a file manager, a user) never shows one and a kill -9 cannot leave
// one. Fails if: a probe file is visible in the folder at any moment while the
// probe writes (it was, for the whole write, and a test that listed the
// incomplete folder just after a restart saw it).
func TestWriteProbeLeavesNoNamedFile(t *testing.T) {
	dir := t.TempDir()
	done := make(chan DiskFigure, 1)
	go func() {
		fig, _ := writeProbe(context.Background(), dir, 1<<40, 600*time.Millisecond)
		done <- fig
	}()
	time.Sleep(100 * time.Millisecond) // past the instant between creating the file and unlinking it
	var seen []string
loop:
	for {
		select {
		case fig := <-done:
			if fig.Bytes == 0 {
				t.Fatal("the probe wrote nothing, so the test proved nothing")
			}
			break loop
		default:
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			seen = append(seen, e.Name())
		}
	}
	if len(seen) != 0 {
		t.Fatalf("the folder held %v while the probe ran", seen[:min(len(seen), 3)])
	}
}
