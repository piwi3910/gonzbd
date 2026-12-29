// Package syshealth flags settings that conflict, slow the downloads down or
// leave data unprotected, and runs speed tests on request (GONZBD-195).
//
// It extends what the Diagnostics page already measures (the benchmark and
// the pre-download health check) with the checks of NZBGet's SystemHealth that
// apply here. The checks read the live settings; the two that touch the disk
// or the network (the write probe and the clock comparison) run in the
// background and are kept for a few minutes, so asking is cheap.
//
// Adopted from NZBGet's daemon/systemhealth: NewsServersValidator (no server,
// none active, no primary active), ServerEncryptionValidator (TLS off),
// ServerCertVerificationValidator (verification off, here for backup
// destinations: a news server's certificate is always verified),
// ServerConnectionsValidator (fewer than 8 connections), ServerRetentionValidator
// (under 100 days), ServerUsernameValidator (empty username) and PathsValidator
// (folders exist and are writable, folders are distinct).
package syshealth

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/storage"
)

// Severity of a check, from harmless to broken.
type Severity string

// Severities, in rising order.
const (
	SevOK      Severity = "ok"
	SevInfo    Severity = "info"
	SevWarning Severity = "warning"
	SevError   Severity = "error"
)

func (s Severity) rank() int {
	switch s {
	case SevInfo:
		return 1
	case SevWarning:
		return 2
	case SevError:
		return 3
	}
	return 0
}

// Link points at the screen that changes the setting a check is about. Href is
// a path of the web app ("#/settings/storage").
type Link struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// Check is one finding.
type Check struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Severity Severity `json:"severity"`
	// Detail says in plain language what is wrong and why it matters.
	Detail string `json:"detail"`
	// Code names the finding (one check can find several kinds) and Params
	// are the facts behind it, so the interface can write Title and Detail in
	// the language of the person. Title and Detail stay as the English
	// fallback for a client that does not know the code.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// Fix is the setting that resolves it.
	Fix *Link `json:"fix,omitempty"`
}

// Report is the outcome of all checks.
type Report struct {
	// Checks are the findings, worst first.
	Checks []Check `json:"checks"`
	// Passed lists the ids of the checks that found nothing, so the page can
	// say what it looked at.
	Passed []string `json:"passed"`
	// Worst is the highest severity among Checks, "ok" when there are none.
	Worst Severity `json:"worst"`
	// Attention counts the checks of severity warning or error: what the
	// dashboard badge shows.
	Attention int `json:"attention"`
	// CheckedAt is when the disk and clock probes last ran; the zero time
	// while they have not run yet (Pending).
	CheckedAt time.Time `json:"checked_at,omitzero"`
	Pending   bool      `json:"pending"`
}

// Dir is a folder Gonzo writes to.
type Dir struct {
	Role string // "incomplete", "complete" or "temp"
	Path string
}

// Destination is what the checks need of a backup destination.
type Destination struct {
	Name       string
	Enabled    bool
	SkipVerify bool
}

// Deps are the live settings the checks read. Every field is optional: a
// check whose input is missing is skipped.
type Deps struct {
	// Servers lists every configured server.
	Servers func(ctx context.Context) ([]servers.Server, error)
	// Dirs lists the folders in use.
	Dirs func() []Dir
	// Destinations lists the backup destinations.
	Destinations func(ctx context.Context) ([]Destination, error)
	// UnverifiedTLS lists the classes of outbound calls whose certificate verification is switched off
	// (GONZBD-345): indexers, webhooks, remote.
	UnverifiedTLS func(ctx context.Context) []string
	// HardLinks says whether hard-linking verified files is switched on, in
	// the global setting or in any category.
	HardLinks func(ctx context.Context) bool
	// LineSpeed is the measured line speed in bytes per second, 0 when unknown.
	LineSpeed func() int64
	// PerConn is the best per-connection rate a server test measured, in
	// bytes per second, 0 when none ran.
	PerConn func() float64
	// Dev is storage.DeviceID unless a test replaces it.
	Dev storage.DevFunc
	// Probe writes a short file to a folder and syncs it, and stops with its
	// file removed when ctx ends; the default is WriteProbe's. Tests replace it.
	Probe func(ctx context.Context, dir string) (DiskFigure, error)
	// Clock returns the offset of this machine's clock from a reference
	// clock (positive: this machine is ahead) and the reference's name.
	Clock func(ctx context.Context) (offset time.Duration, source string, err error)
	Now   func() time.Time
	Log   *slog.Logger
}

// Thresholds the checks apply. They colour a finding; none of them stops a
// download.
const (
	// AssumedPerConn is the rate one connection is taken to carry until a
	// server test measures it.
	AssumedPerConn = 1 << 20
	// LowConns is NZBGet's "low number of connections" line.
	LowConns = 8
	// LowRetentionDays is NZBGet's "low retention" line.
	LowRetentionDays = 100
	// SlowDiskBytes is the write rate below which a folder is called slow.
	SlowDiskBytes = 25 << 20
	// BrokenDiskBytes is the write rate below which a folder is called very slow.
	BrokenDiskBytes = 5 << 20
	// SkewWarn and SkewError are the clock differences that are reported.
	SkewWarn  = 30 * time.Second
	SkewError = 5 * time.Minute
	// SlowEvery is how long the disk and clock probes are kept.
	SlowEvery = 10 * time.Minute
)

// DiskFigure is the outcome of one write probe.
type DiskFigure struct {
	Bytes       int64   `json:"bytes"`
	Seconds     float64 `json:"seconds"`
	BytesPerSec float64 `json:"bytes_per_sec"`
	SyncMs      float64 `json:"sync_ms"`
}

// ProbePrefix names the files of the write probe. They are Gonzo's own. A probe
// unlinks its file as soon as it has it open (the name exists for microseconds,
// the data lives on in the open handle), so a kill during a probe leaves
// nothing behind and no listing of the folder shows the probe. Only a
// platform that cannot unlink an open file keeps the name until the probe
// ends. Files an older version left behind are removed by the next probe and
// by startup reconciliation.
const ProbePrefix = ".gonzo-health-"

var (
	probeMu    sync.Mutex
	probeFiles = map[string]bool{} // the files of the probes running now
)

// newProbeFile removes the probe files an earlier process left in dir (a kill
// during a probe leaves one), then creates this probe's file. Files of probes
// running in this process are kept.
func newProbeFile(dir string) (*os.File, error) {
	probeMu.Lock()
	defer probeMu.Unlock()
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			p := filepath.Join(dir, e.Name())
			if e.Type().IsRegular() && strings.HasPrefix(e.Name(), ProbePrefix) && !probeFiles[p] {
				_ = os.Remove(p)
			}
		}
	}
	f, err := os.CreateTemp(dir, ProbePrefix+"*")
	if err != nil {
		return nil, err
	}
	probeFiles[f.Name()] = true
	// Unlink at once: the probe measures the folder's filesystem through the
	// open handle, and a kill from here on leaves no file. Where the platform
	// refuses, the name stays and writeProbe's deferred remove deals with it.
	_ = os.Remove(f.Name())
	return f, nil
}

func forgetProbeFile(name string) {
	probeMu.Lock()
	delete(probeFiles, name)
	probeMu.Unlock()
}

// WriteProbe writes size bytes to a new file in dir with a sync after every
// 4 MiB and at the end, removes the file and reports the rate. It fails when
// dir does not exist or cannot be written.
func WriteProbe(dir string, size int64) (DiskFigure, error) {
	return writeProbe(context.Background(), dir, size, 0)
}

// probeBlocks holds the 1 MiB block a probe writes. It is filled once and reused: a probe runs
// per folder at start and every SlowEvery, and a block of its own each time was megabytes of
// garbage that kept the resident set high until the next collection.
var probeBlocks = sync.Pool{New: func() any {
	block := make([]byte, 1<<20)
	for i := range block {
		block[i] = byte(i*7 + i>>8) // not all zeros, so a compressing filesystem does not flatter the figure
	}
	return &block
}}

// writeProbe is WriteProbe that stops early, with the figure of what was
// written so far, when ctx ends or max (when above 0) has passed.
func writeProbe(ctx context.Context, dir string, size int64, max time.Duration) (DiskFigure, error) {
	f, err := newProbeFile(dir)
	if err != nil {
		return DiskFigure{}, err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	defer forgetProbeFile(f.Name())
	defer func() { _ = f.Close() }()
	bp := probeBlocks.Get().(*[]byte)
	defer probeBlocks.Put(bp)
	block := *bp
	var fig DiskFigure
	var syncs time.Duration
	start := time.Now()
	for fig.Bytes < size && ctx.Err() == nil && (max <= 0 || time.Since(start) < max) {
		n, err := f.Write(block[:min(int64(len(block)), size-fig.Bytes)])
		fig.Bytes += int64(n)
		if err != nil {
			return fig, err
		}
		if fig.Bytes%(4<<20) == 0 || fig.Bytes >= size {
			t := time.Now()
			if err := f.Sync(); err != nil {
				return fig, err
			}
			syncs += time.Since(t)
		}
	}
	if fig.Bytes%(4<<20) != 0 && fig.Bytes < size {
		t := time.Now()
		if err := f.Sync(); err != nil {
			return fig, err
		}
		syncs += time.Since(t)
	}
	fig.Seconds = time.Since(start).Seconds()
	if fig.Seconds > 0 {
		fig.BytesPerSec = float64(fig.Bytes) / fig.Seconds
	}
	fig.SyncMs = float64(syncs.Microseconds()) / 1000
	return fig, ctx.Err()
}

const probeBytes = 8 << 20

// slow is what the background pass learned.
type slow struct {
	at    time.Time
	disks map[string]diskResult // by role
	clock *clockResult
}

type diskResult struct {
	Dir Dir
	Fig DiskFigure
	Err error
}

type clockResult struct {
	Offset time.Duration
	Source string
	Err    error
}

// Service computes the report.
type Service struct {
	d Deps

	mu      sync.Mutex
	slow    *slow
	running chan struct{}  // closed when the refresh in progress ends
	loop    sync.WaitGroup // the refresh loop of Start
}

// New returns a Service.
func New(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	if d.Dev == nil {
		d.Dev = storage.DeviceID
	}
	if d.Probe == nil {
		d.Probe = func(ctx context.Context, dir string) (DiskFigure, error) {
			return writeProbe(ctx, dir, probeBytes, 0)
		}
	}
	return &Service{d: d}
}

// Start refreshes the slow checks now and then every SlowEvery until ctx ends.
// Wait returns once the loop has stopped.
func (s *Service) Start(ctx context.Context) {
	s.loop.Add(1)
	go func() {
		defer s.loop.Done()
		s.Refresh(ctx)
		t := time.NewTicker(SlowEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.Refresh(ctx)
			}
		}
	}()
}

// Wait blocks until the loop Start began has returned. A disk probe in
// progress stops when the context of Start ends and removes its file first,
// so a process that waits here before it exits leaves no probe file behind.
func (s *Service) Wait() { s.loop.Wait() }

// Refresh runs the disk and clock probes and keeps their outcome. When a
// refresh is already running the caller waits for it instead of starting
// another.
func (s *Service) Refresh(ctx context.Context) {
	s.mu.Lock()
	if wait := s.running; wait != nil {
		s.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
		}
		return
	}
	done := make(chan struct{})
	s.running = done
	s.mu.Unlock()
	res := &slow{disks: map[string]diskResult{}}
	if s.d.Dirs != nil {
		for _, dir := range s.d.Dirs() {
			if dir.Path == "" || ctx.Err() != nil {
				continue
			}
			fig, err := s.d.Probe(ctx, dir.Path)
			res.disks[dir.Role] = diskResult{Dir: dir, Fig: fig, Err: err}
		}
	}
	if s.d.Clock != nil && ctx.Err() == nil {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		off, src, err := s.d.Clock(cctx)
		cancel()
		res.clock = &clockResult{Offset: off, Source: src, Err: err}
	}
	res.at = s.d.Now()
	s.mu.Lock()
	if ctx.Err() == nil {
		s.slow = res
	}
	s.running = nil
	s.mu.Unlock()
	close(done)
}

// Report runs the checks that read settings and joins the kept outcome of the
// disk and clock probes.
func (s *Service) Report(ctx context.Context) Report {
	s.mu.Lock()
	sl := s.slow
	s.mu.Unlock()
	var cs checker
	s.serverChecks(ctx, &cs)
	s.folderChecks(ctx, sl, &cs)
	s.connectionCheck(ctx, &cs)
	s.destinationChecks(ctx, &cs)
	s.tlsChecks(ctx, &cs)
	s.clockCheck(sl, &cs)
	slices.SortStableFunc(cs.found, func(a, b Check) int { return cmp.Compare(b.Severity.rank(), a.Severity.rank()) })
	r := Report{Checks: cs.found, Passed: cs.passed, Worst: SevOK, Pending: sl == nil}
	if r.Checks == nil {
		r.Checks = []Check{}
	}
	if r.Passed == nil {
		r.Passed = []string{}
	}
	if sl != nil {
		r.CheckedAt = sl.at
	}
	for _, c := range r.Checks {
		if c.Severity.rank() > r.Worst.rank() {
			r.Worst = c.Severity
		}
		if c.Severity.rank() >= SevWarning.rank() {
			r.Attention++
		}
	}
	return r
}

// checker collects findings; a check that adds none counts as passed.
type checker struct {
	found  []Check
	passed []string
}

// run records whether the check id found anything.
func (c *checker) run(id string, f func(add func(Check))) {
	n := len(c.found)
	f(func(k Check) {
		k.ID = id
		c.found = append(c.found, k)
	})
	if len(c.found) == n {
		c.passed = append(c.passed, id)
	}
}

var (
	fixServers = &Link{"Open Servers", "#/servers"}
	fixStorage = &Link{"Open storage settings", "#/settings/storage"}
	fixPP      = &Link{"Open post-processing settings", "#/settings/pp"}
	fixBackup  = &Link{"Open backup destinations", "#/settings/backup"}
	fixGeneral = &Link{"Open general settings", "#/settings/general"}
	fixNetwork = &Link{"Open network settings", "#/settings/network"}
	fixSpeed   = &Link{"Run a server speed test", "#/diagnostics"}
)

// P is the facts behind a finding, sent as Check.Params.
type P = map[string]any

func names(list []string) string {
	switch len(list) {
	case 0:
		return ""
	case 1:
		return list[0]
	}
	return strings.Join(list[:len(list)-1], ", ") + " and " + list[len(list)-1]
}

func count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func (s *Service) serverChecks(ctx context.Context, cs *checker) {
	if s.d.Servers == nil {
		return
	}
	list, err := s.d.Servers(ctx)
	if err != nil {
		return
	}
	var on []servers.Server
	for _, v := range list {
		if v.Enabled && v.MaxConns > 0 {
			on = append(on, v)
		}
	}
	cs.run("servers", func(add func(Check)) {
		switch {
		case len(list) == 0:
			add(Check{Code: "servers_none", Title: "No servers are configured", Severity: SevError, Fix: fixServers,
				Detail: "Without a news server nothing can be downloaded. Add the server of your Usenet provider."})
		case len(on) == 0:
			add(Check{Code: "servers_all_off", Title: "No server is switched on", Severity: SevError, Fix: fixServers,
				Detail: "Every server is disabled or has no connections, so queued jobs cannot download."})
		default:
			primary := false
			for _, v := range on {
				primary = primary || v.Role != servers.RoleFallback
			}
			if !primary {
				add(Check{Code: "servers_only_fallback", Title: "Only fallback servers are switched on", Severity: SevError, Fix: fixServers,
					Detail: "Fallback servers are asked only for articles the primary servers could not supply. Switch on or add a primary server."})
			}
		}
	})
	cs.run("servers_tls", func(add func(Check)) {
		var off []string
		for _, v := range on {
			if !v.TLS {
				off = append(off, v.Name)
			}
		}
		if len(off) > 0 {
			verb := "connect"
			if len(off) == 1 {
				verb = "connects"
			}
			add(Check{Code: "servers_no_tls", Params: P{"names": off}, Title: "Not every server uses TLS", Severity: SevWarning, Fix: fixServers,
				Detail: names(off) + " " + verb + " without TLS, so the username, the password and every article cross the network unencrypted. Switch TLS on and use the provider's TLS port, often 563."})
		}
	})
	cs.run("servers_setup", func(add func(Check)) {
		var noUser, lowConns, lowRet []string
		for _, v := range on {
			if v.Username == "" {
				noUser = append(noUser, v.Name)
			}
			if v.MaxConns < LowConns {
				lowConns = append(lowConns, v.Name)
			}
			if v.RetentionDays > 0 && v.RetentionDays < LowRetentionDays {
				lowRet = append(lowRet, v.Name)
			}
		}
		if len(noUser) > 0 {
			add(Check{Code: "server_no_username", Params: P{"names": noUser}, Title: "A server has no username", Severity: SevInfo, Fix: fixServers,
				Detail: names(noUser) + " has no username. Most providers require one; without it connecting usually fails."})
		}
		if len(lowConns) > 0 {
			add(Check{Code: "server_few_connections", Params: P{"names": lowConns, "limit": LowConns}, Title: "A server allows few connections", Severity: SevInfo, Fix: fixServers,
				Detail: names(lowConns) + " allows fewer than " + fmt.Sprint(LowConns) + " connections. That is right for a small allowance; with a larger one, raise it so the line can be used fully. The ceiling is not a target: Gonzo decides how many to use."})
		}
		if len(lowRet) > 0 {
			add(Check{Code: "server_low_retention", Params: P{"names": lowRet, "days": LowRetentionDays}, Title: "A server has a low retention", Severity: SevInfo, Fix: fixServers,
				Detail: names(lowRet) + " is set to less than " + fmt.Sprint(LowRetentionDays) + " days of retention. Unless skipping is switched on the figure only orders servers, but older posts are less likely to be there."})
		}
	})
}

// tlsChecks warns while certificate verification is off for a class of calls (GONZBD-345).
func (s *Service) tlsChecks(ctx context.Context, cs *checker) {
	if s.d.UnverifiedTLS == nil {
		return
	}
	off := s.d.UnverifiedTLS(ctx)
	cs.run("tls_verify", func(add func(Check)) {
		if len(off) > 0 {
			add(Check{Code: "tls_verify_off", Params: P{"classes": off}, Title: "Certificate verification is switched off", Severity: SevWarning, Fix: fixNetwork,
				Detail: "Certificates are not verified for " + names(off) + " (Settings, Network). A host on the path could read or replace those calls. Pin or install a trusted certificate on the target and switch verification back on."})
		}
	})
}

func (s *Service) destinationChecks(ctx context.Context, cs *checker) {
	if s.d.Destinations == nil {
		return
	}
	list, err := s.d.Destinations(ctx)
	if err != nil {
		return
	}
	cs.run("destinations_tls", func(add func(Check)) {
		var off []string
		for _, d := range list {
			if d.Enabled && d.SkipVerify {
				off = append(off, d.Name)
			}
		}
		if len(off) > 0 {
			add(Check{Code: "backup_no_verify", Params: P{"names": off}, Title: "A backup destination does not verify its certificate", Severity: SevWarning, Fix: fixBackup,
				Detail: names(off) + " accepts any certificate, so anyone on the path could read or replace the backups sent there. Pin the certificate's fingerprint or use a certificate the system trusts, then switch verification back on."})
		}
	})
}

func (s *Service) folderChecks(ctx context.Context, sl *slow, cs *checker) {
	if s.d.Dirs == nil {
		return
	}
	dirs := s.d.Dirs()
	cs.run("folders_distinct", func(add func(Check)) {
		var bad []string
		var pairs []P
		for i, a := range dirs {
			for _, b := range dirs[i+1:] {
				if a.Path != "" && b.Path != "" && overlaps(a.Path, b.Path) {
					bad = append(bad, "the "+a.Role+" folder ("+a.Path+") and the "+b.Role+" folder ("+b.Path+")")
					pairs = append(pairs, P{"a_role": a.Role, "a_path": a.Path, "b_role": b.Role, "b_path": b.Path})
				}
			}
		}
		if len(bad) > 0 {
			add(Check{Code: "folders_overlap", Params: P{"pairs": pairs}, Title: "Folders overlap", Severity: SevWarning, Fix: fixStorage,
				Detail: names(bad) + " are the same or one lies inside the other. Cleanup of one can then reach the other's files; give each its own folder."})
		}
	})
	if sl != nil {
		cs.run("folders_writable", func(add func(Check)) {
			var bad []string
			var items []P
			for _, role := range []string{"incomplete", "complete", "temp"} {
				if r, ok := sl.disks[role]; ok && r.Err != nil {
					bad = append(bad, "the "+role+" folder ("+r.Dir.Path+"): "+shortErr(r.Err))
					items = append(items, P{"role": role, "path": r.Dir.Path, "error": shortErr(r.Err)})
				}
			}
			if len(bad) > 0 {
				add(Check{Code: "folder_unwritable", Params: P{"items": items}, Title: "A folder cannot be written", Severity: SevError, Fix: fixStorage,
					Detail: strings.Join(bad, "; ") + ". Jobs cannot download or publish there. Check that it exists and that Gonzo's user may write to it."})
			}
		})
		cs.run("disk_speed", func(add func(Check)) {
			line := int64(0)
			if s.d.LineSpeed != nil {
				line = s.d.LineSpeed()
			}
			for _, role := range []string{"incomplete", "complete"} {
				r, ok := sl.disks[role]
				if !ok || r.Err != nil || r.Fig.BytesPerSec <= 0 {
					continue
				}
				rate := r.Fig.BytesPerSec
				switch {
				case rate < BrokenDiskBytes:
					add(Check{Code: "folder_very_slow", Params: P{"role": role, "path": r.Dir.Path, "bytes_per_sec": rate}, Title: "The " + role + " folder writes very slowly", Severity: SevWarning, Fix: fixStorage,
						Detail: fmt.Sprintf("A short synced write to %s ran at %s. Downloads cannot be written faster than that. Point the folder at a local disk or SSD; a network share or an SD card is the usual cause.", r.Dir.Path, rateText(rate))})
				case rate < SlowDiskBytes || (line > 0 && rate < float64(line) && role == "incomplete"):
					add(Check{Code: "folder_slow", Params: P{"role": role, "path": r.Dir.Path, "bytes_per_sec": rate, "line_bytes_per_sec": line}, Title: "The " + role + " folder writes slowly", Severity: SevWarning, Fix: fixStorage,
						Detail: fmt.Sprintf("A short synced write to %s ran at %s%s. If downloads stay below your line speed, run the disk test on the Diagnostics page.", r.Dir.Path, rateText(rate), lineText(line))})
				}
			}
		})
	}
	var inc, comp string
	for _, d := range dirs {
		switch d.Role {
		case "incomplete":
			inc = d.Path
		case "complete":
			comp = d.Path
		}
	}
	if inc == "" || comp == "" {
		return
	}
	hard := s.d.HardLinks != nil && s.d.HardLinks(ctx)
	split := storage.CheckHardLinks(s.d.Dev, inc, comp, "")
	cs.run("folders_filesystem", func(add func(Check)) {
		if split != nil {
			add(Check{Code: "folders_split_filesystem", Title: "Incomplete and complete folders are on different filesystems", Severity: SevWarning, Fix: fixStorage,
				Detail: "Finished jobs cannot be moved into place with a rename. Gonzo copies them, checks the copy and then publishes it, which takes extra time and about one more job's worth of free space. Put both folders on one filesystem to publish with a rename."})
		}
	})
	cs.run("hardlinks_filesystem", func(add func(Check)) {
		if hard && split != nil {
			add(Check{Code: "hardlinks_split_filesystem", Params: P{"error": split.Error()}, Title: "Hard links are on, but the folders are on different filesystems", Severity: SevWarning, Fix: fixPP,
				Detail: "Hard-linking verified files into the output folder needs both folders on one filesystem, so the setting does nothing here (" + split.Error() + "). Put the folders on one filesystem or switch hard links off."})
		}
	})
}

func (s *Service) connectionCheck(ctx context.Context, cs *checker) {
	if s.d.Servers == nil || s.d.LineSpeed == nil {
		return
	}
	line := s.d.LineSpeed()
	if line <= 0 {
		return
	}
	list, err := s.d.Servers(ctx)
	if err != nil {
		return
	}
	// Servers of one account share its allowance.
	total, seen := 0, map[string]bool{}
	for _, v := range list {
		if !v.Enabled || v.MaxConns <= 0 {
			continue
		}
		if v.AccountID != "" && v.AccountMaxConns > 0 {
			if seen[v.AccountID] {
				continue
			}
			seen[v.AccountID] = true
			total += v.AccountMaxConns
			continue
		}
		total += v.MaxConns
	}
	per, measured := float64(AssumedPerConn), false
	if s.d.PerConn != nil {
		if p := s.d.PerConn(); p > 0 {
			per, measured = p, true
		}
	}
	cs.run("connections_for_line", func(add func(Check)) {
		if total == 0 {
			return
		}
		need := int(float64(line)/per) + 1
		if total >= need {
			return
		}
		basis := "taking one connection to carry about " + rateText(per) + " (an assumption; a server speed test measures it)"
		if measured {
			basis = "a server test measured about " + rateText(per) + " per connection"
		}
		add(Check{Code: "connections_too_few", Params: P{"line_bytes_per_sec": line, "total": total, "per_conn_bytes_per_sec": per, "measured": measured, "need": need}, Title: "Too few connections for the line speed", Severity: SevWarning, Fix: fixSpeed,
			Detail: fmt.Sprintf("The measured line speed is %s. With %s allowed and %s, about %s are needed to fill it. Raise the allowance if the provider gives you more, or accept that downloads stay below the line.",
				rateText(float64(line)), count(total, "connection", "connections"), basis, count(need, "connection", "connections"))})
	})
}

func (s *Service) clockCheck(sl *slow, cs *checker) {
	if sl == nil || sl.clock == nil {
		return
	}
	c := sl.clock
	cs.run("clock", func(add func(Check)) {
		if c.Err != nil {
			add(Check{Code: "clock_unknown", Params: P{"error": shortErr(c.Err)}, Title: "The clock could not be compared", Severity: SevInfo, Fix: fixNetwork,
				Detail: "No news server or web address answered with its time (" + shortErr(c.Err) + "), so the clock was not checked."})
			return
		}
		abs := c.Offset
		dir := "ahead of"
		if abs < 0 {
			abs, dir = -abs, "behind"
		}
		text := fmt.Sprintf("This machine's clock is %s %s by %s. Certificates, schedules and the dates of RSS items depend on it; set up time synchronisation (NTP) on the host.",
			dir, c.Source, abs.Round(time.Second))
		// seconds is the size of the difference; ahead says which way.
		skew := P{"seconds": int64(abs.Round(time.Second) / time.Second), "ahead": c.Offset >= 0, "source": c.Source}
		switch {
		case abs >= SkewError:
			add(Check{Code: "clock_far_off", Params: skew, Title: "The clock is far off", Severity: SevError, Detail: text, Fix: fixGeneral})
		case abs >= SkewWarn:
			add(Check{Code: "clock_off", Params: skew, Title: "The clock is off", Severity: SevWarning, Detail: text, Fix: fixGeneral})
		}
	})
}

func overlaps(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	sep := string(filepath.Separator)
	return strings.HasPrefix(a+sep, b+sep) || strings.HasPrefix(b+sep, a+sep)
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

func rateText(bps float64) string {
	const mib = 1 << 20
	if bps >= mib {
		return fmt.Sprintf("%.0f MiB/s", bps/mib)
	}
	return fmt.Sprintf("%.1f MiB/s", bps/mib)
}

func lineText(line int64) string {
	if line <= 0 {
		return ""
	}
	return " while the measured line speed is " + rateText(float64(line))
}
