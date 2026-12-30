// Package config loads and validates Gonzo's runtime configuration.
//
// The optional config file is JSON. Unknown keys are rejected with the key
// named. Environment variables (GONZO_*) override file values, which
// override the defaults.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/storage"
)

// Config is the effective runtime configuration.
type Config struct {
	Listen        string `json:"listen"`
	StateDir      string `json:"state_dir"`
	TempDir       string `json:"temp_dir"`
	IncompleteDir string `json:"incomplete_dir"`
	CompleteDir   string `json:"complete_dir"`
	LogLevel      string `json:"log_level"`
	BaseURL       string `json:"base_url"`
	// LogFormat is "json" (the default, one structured object per line) or
	// "text" (key=value lines for a terminal). Both redact secrets.
	LogFormat string `json:"log_format"`
	// MetricsEnabled serves Prometheus metrics at /metrics (GONZO_METRICS).
	// The starting value: a switch stored from Settings wins (GONZBD-150).
	// When on, /metrics needs a key or the trusted network. The native
	// JSON snapshot GET /api/v1/metrics and the Diagnostics view work either
	// way.
	MetricsEnabled bool `json:"metrics_enabled"`
	// ProfilingEnabled turns on the admin-only pprof endpoint
	// GET /api/v1/debug/pprof/{name} (GONZO_PROFILING). Off by default; see
	// docs/diagnostics.md.
	ProfilingEnabled bool `json:"profiling_enabled"`

	// MinFreeIncomplete and MinFreeComplete are free-space floors in bytes.
	// Below MinFreeIncomplete on IncompleteDir, running jobs wait for space
	// instead of failing; MinFreeComplete is kept free on CompleteDir when
	// output has to be copied there. 0 disables the check.
	MinFreeIncomplete int64 `json:"min_free_incomplete"`
	MinFreeComplete   int64 `json:"min_free_complete"`

	// CleanupArchives removes archives and PAR2 files from a job's output
	// once extraction succeeded and the output is published. When false they
	// are published next to the extracted files.
	CleanupArchives bool `json:"cleanup_archives"`
	// DirectUnpack extracts multi-volume RAR sets while the download runs,
	// starting as soon as the first volume is complete.
	DirectUnpack bool `json:"direct_unpack"`
	// MaxExtractDepth is how many levels of archives inside an extracted
	// archive are extracted as well (1 means one nested level).
	MaxExtractDepth int `json:"max_extract_depth"`
	// RepairWorkers and ExtractWorkers cap concurrent worker subprocesses.
	RepairWorkers  int `json:"repair_workers"`
	ExtractWorkers int `json:"extract_workers"`
	// WorkerNice is the nice value (0-19) workers run at.
	WorkerNice int `json:"worker_nice"`

	// WatchDir is a folder polled for NZB files; each becomes a job and is
	// moved to WatchDir/.processed (or .failed). A sub-folder names the
	// category. Empty turns the watcher off.
	WatchDir string `json:"watch_dir"`
	// GeoDB is the IP-to-country database (MMDB). Empty means the file the
	// image carries; a missing file only turns the country lookup off.
	GeoDB string `json:"geo_db"`
	// APIKey and NZBKey, when set, replace the stored SABnzbd-style main and
	// NZB API keys at startup (provisioning, tests). Empty keeps the stored
	// keys, generated on first use. They are secrets and are masked in logs.
	APIKey string `json:"api_key"`
	NZBKey string `json:"nzb_key"`
	// URLFetchAllowPrivate lets NZB URLs resolve to loopback, private and
	// link-local addresses. Off by default; the url_fetch_allow_private
	// runtime setting, when set, takes precedence.
	URLFetchAllowPrivate bool `json:"url_fetch_allow_private"`

	// TrustedProxies lists the CIDRs (or bare IPs) of reverse proxies whose
	// X-Forwarded-For and X-Forwarded-Proto headers are believed. For any
	// other peer the headers are ignored. Env: comma-separated.
	TrustedProxies []string `json:"trusted_proxies"`
	// ShutdownTimeout bounds how long a graceful shutdown (stop intake,
	// checkpoint, stop workers) may take. A JSON string such as "30s" or a
	// number of seconds; env: GONZO_SHUTDOWN_TIMEOUT.
	ShutdownTimeout Duration `json:"shutdown_timeout"`
	// FsyncLag holds a finished download segment back from the checkpoint
	// records for this long, so the file system has written its bytes before
	// the fsync that makes the record safe. A JSON string such as "5s" or a
	// number of seconds, 0 turns it off; env: GONZO_FSYNC_LAG. A crash costs
	// the segments of the last lag and checkpoint interval.
	FsyncLag Duration `json:"fsync_lag"`

	// TrustedOrigins are extra Origin values (scheme://host[:port]) accepted
	// on state-changing requests, for a reverse proxy that rewrites Host.
	// Same-origin requests are always accepted. Env: comma-separated.
	TrustedOrigins []string `json:"trusted_origins"`
	// PublicURL is the address users reach Gonzo at (scheme://host[:port],
	// e.g. https://dl.example.com). Passkeys need it behind a reverse proxy:
	// the relying party id is its host. Without it, passkeys are offered only
	// when the request itself shows a usable origin. Env: GONZO_PUBLIC_URL.
	PublicURL string `json:"public_url"`
	// SecureCookie always sets the Secure flag on the session cookie. When
	// false the flag still follows the request's scheme (TLS, or
	// X-Forwarded-Proto from a trusted proxy).
	SecureCookie bool `json:"secure_cookie"`
	// MemoryBudget bounds decoded article data in flight or buffered, in
	// bytes. 0 (the default) sizes it automatically from the requests in
	// flight and the memory limit, at least 256 MiB (internal/membudget); a
	// value above 0 is a fixed budget. It also sizes the tuner's slot budget. The Go
	// runtime's soft memory limit is set from the container's cgroup memory
	// limit separately (see GOMEMLIMIT in docs/configuration.md).
	MemoryBudget int64 `json:"memory_budget"`
	// APIRate and APIBurst limit each API token or per-app key on /api/v1 with a token
	// bucket: APIRate requests a second (default 20), up to APIBurst at once (default 60).
	// Browser sessions are not limited. Env: GONZO_API_RATE, GONZO_API_BURST.
	APIRate  int `json:"api_rate"`
	APIBurst int `json:"api_burst"`
	// TorrentPort, when above 0, fixes the torrent listening port: the stored setting is ignored and the
	// UI and API do not change it. A container cannot see its own port mapping, so the environment names
	// the port the mapping publishes. Environment only: GONZO_TORRENT_PORT (1024 to 65535).
	TorrentPort int `json:"-"`

	// Provisioned names the settings (base_url, public_url, trusted_proxies)
	// the environment or the config file set, which the stored value of the
	// Settings pages then does not replace. Filled by ApplyStored.
	Provisioned map[string]bool `json:"-"`
}

// Duration is a time.Duration that reads from JSON as "30s" or as seconds.
type Duration time.Duration

// UnmarshalJSON implements json.Unmarshaler.
func (d *Duration) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		*d = Duration(time.Duration(x * float64(time.Second)))
	case string:
		p, err := parseDuration(x)
		if err != nil {
			return err
		}
		*d = p
	default:
		return errors.New("must be a duration string such as \"30s\" or a number of seconds")
	}
	return nil
}

// MarshalJSON implements json.Marshaler.
func (d Duration) MarshalJSON() ([]byte, error) { return json.Marshal(time.Duration(d).String()) }

// Std returns the value as a time.Duration.
func (d Duration) Std() time.Duration { return time.Duration(d) }

func parseDuration(s string) (Duration, error) {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		return Duration(time.Duration(n * float64(time.Second))), nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("%q: must be a duration such as 30s", s)
	}
	return Duration(d), nil
}

// TrustedProxyPrefixes parses TrustedProxies. A bare IP is a single-host
// prefix.
func (c Config) TrustedProxyPrefixes() ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range c.TrustedProxies {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if p, err := netip.ParsePrefix(s); err == nil {
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("trusted_proxies %q: must be a CIDR such as 10.0.0.0/8 or an IP address", s)
		}
		out = append(out, netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()))
	}
	return out, nil
}

// DefaultMinFree is the default free-space floor of each download directory.
const DefaultMinFree int64 = 1 << 30

// Default returns the built-in defaults.
func Default() Config {
	return Config{
		Listen:        ":8080",
		StateDir:      "/config",
		TempDir:       "/tmp/gonzo",
		IncompleteDir: "/downloads/incomplete",
		CompleteDir:   "/downloads/complete",
		LogLevel:      "info",
		LogFormat:     "json",

		MinFreeIncomplete: DefaultMinFree,
		MinFreeComplete:   DefaultMinFree,

		CleanupArchives: true,
		DirectUnpack:    true,
		MaxExtractDepth: 1,
		RepairWorkers:   1,
		ExtractWorkers:  2,
		WorkerNice:      10,

		ShutdownTimeout: Duration(30 * time.Second),
		FsyncLag:        Duration(5 * time.Second),
	}
}

// Load builds a Config from defaults, the optional JSON file at path (empty
// means no file) and environ (in os.Environ form). It does not validate.
func Load(path string, environ []string) (Config, error) {
	c := Default()
	if path != "" {
		data, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return Config{}, fmt.Errorf("config file %q: %w", path, err)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return Config{}, fmt.Errorf("config file %q: %s", path, describeJSONError(err))
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("config file %q: unexpected data after the JSON object", path)
		}
	}
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	for name, dst := range map[string]*string{
		"GONZO_LISTEN":         &c.Listen,
		"GONZO_STATE_DIR":      &c.StateDir,
		"GONZO_TEMP_DIR":       &c.TempDir,
		"GONZO_INCOMPLETE_DIR": &c.IncompleteDir,
		"GONZO_COMPLETE_DIR":   &c.CompleteDir,
		"GONZO_LOG_LEVEL":      &c.LogLevel,
		"GONZO_BASE_URL":       &c.BaseURL,
		"GONZO_PUBLIC_URL":     &c.PublicURL,
		"GONZO_WATCH_DIR":      &c.WatchDir,
		"GONZO_GEO_DB":         &c.GeoDB,
		"GONZO_API_KEY":        &c.APIKey,
		"GONZO_NZB_KEY":        &c.NZBKey,
	} {
		if v, ok := env[name]; ok {
			*dst = v
		}
	}
	if v, ok := env["GONZO_LOG_FORMAT"]; ok {
		c.LogFormat = strings.ToLower(strings.TrimSpace(v))
	}
	if v, ok := env["GONZO_METRICS"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_METRICS %q: must be true or false", v)
		}
		c.MetricsEnabled = b
	}
	if v, ok := env["GONZO_PROFILING"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_PROFILING %q: must be true or false", v)
		}
		c.ProfilingEnabled = b
	}
	if v, ok := env["GONZO_TRUSTED_PROXIES"]; ok {
		c.TrustedProxies = nil
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				c.TrustedProxies = append(c.TrustedProxies, p)
			}
		}
	}
	if v, ok := env["GONZO_TRUSTED_ORIGINS"]; ok {
		c.TrustedOrigins = nil
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				c.TrustedOrigins = append(c.TrustedOrigins, o)
			}
		}
	}
	if v, ok := env["GONZO_SECURE_COOKIE"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_SECURE_COOKIE %q: must be true or false", v)
		}
		c.SecureCookie = b
	}
	if v, ok := env["GONZO_SHUTDOWN_TIMEOUT"]; ok {
		d, err := parseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_SHUTDOWN_TIMEOUT %w", err)
		}
		c.ShutdownTimeout = d
	}
	if v, ok := env["GONZO_FSYNC_LAG"]; ok {
		d, err := parseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_FSYNC_LAG %w", err)
		}
		c.FsyncLag = d
	}
	if v, ok := env["GONZO_DIRECT_UNPACK"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_DIRECT_UNPACK %q: must be true or false", v)
		}
		c.DirectUnpack = b
	}
	if v, ok := env["GONZO_URL_FETCH_ALLOW_PRIVATE"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_URL_FETCH_ALLOW_PRIVATE %q: must be true or false", v)
		}
		c.URLFetchAllowPrivate = b
	}
	if v, ok := env["GONZO_CLEANUP_ARCHIVES"]; ok {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("GONZO_CLEANUP_ARCHIVES %q: must be true or false", v)
		}
		c.CleanupArchives = b
	}
	for name, dst := range map[string]*int{
		"GONZO_MAX_EXTRACT_DEPTH": &c.MaxExtractDepth,
		"GONZO_REPAIR_WORKERS":    &c.RepairWorkers,
		"GONZO_EXTRACT_WORKERS":   &c.ExtractWorkers,
		"GONZO_WORKER_NICE":       &c.WorkerNice,
		"GONZO_API_RATE":          &c.APIRate,
		"GONZO_API_BURST":         &c.APIBurst,
	} {
		if v, ok := env[name]; ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return Config{}, fmt.Errorf("%s %q: must be a whole number", name, v)
			}
			*dst = n
		}
	}
	if v := strings.TrimSpace(env["GONZO_TORRENT_PORT"]); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1024 || n > 65535 { // the range of the torrent listening port setting
			return Config{}, fmt.Errorf("GONZO_TORRENT_PORT %q: must be a port number from 1024 to 65535", v)
		}
		c.TorrentPort = n
	}
	for name, dst := range map[string]*int64{
		"GONZO_MIN_FREE_INCOMPLETE": &c.MinFreeIncomplete,
		"GONZO_MIN_FREE_COMPLETE":   &c.MinFreeComplete,
		"GONZO_MEMORY_BUDGET":       &c.MemoryBudget,
	} {
		if v, ok := env[name]; ok {
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return Config{}, fmt.Errorf("%s %q: must be a whole number of bytes", name, v)
			}
			*dst = n
		}
	}
	return c, nil
}

// describeJSONError turns encoding/json errors into messages that name the key.
func describeJSONError(err error) string {
	if key, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return "unknown key " + key
	}
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		return fmt.Sprintf("key %q must be a %s, got %s", te.Field, te.Type, te.Value)
	}
	return err.Error()
}

var logLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}

// Validate checks every value and verifies the directories are usable.
func (c Config) Validate() error {
	var errs []error
	if err := validateListen(c.Listen); err != nil {
		errs = append(errs, fmt.Errorf("listen %q: %w", c.Listen, err))
	}
	if !logLevels[c.LogLevel] {
		errs = append(errs, fmt.Errorf("log_level %q: must be one of debug, info, warn, error", c.LogLevel))
	}
	if c.LogFormat != "json" && c.LogFormat != "text" {
		errs = append(errs, fmt.Errorf("log_format %q: must be json or text", c.LogFormat))
	}
	if c.BaseURL != "" && (!strings.HasPrefix(c.BaseURL, "/") || strings.HasSuffix(c.BaseURL, "/")) {
		errs = append(errs, fmt.Errorf("base_url %q: must be empty or start with / and not end with /", c.BaseURL))
	}
	for _, d := range []struct{ key, path string }{
		{"state_dir", c.StateDir},
		{"temp_dir", c.TempDir},
		{"incomplete_dir", c.IncompleteDir},
		{"complete_dir", c.CompleteDir},
	} {
		if err := checkDir(d.path); err != nil {
			errs = append(errs, fmt.Errorf("%s %w", d.key, err))
		}
	}
	if c.MemoryBudget != 0 && (c.MemoryBudget < 16<<20 || c.MemoryBudget > 64<<30) {
		errs = append(errs, fmt.Errorf("memory_budget %d: must be 0 (automatic) or between 16 MiB and 64 GiB", c.MemoryBudget))
	}
	for _, o := range c.TrustedOrigins {
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" {
			errs = append(errs, fmt.Errorf("trusted_origins %q: must be scheme://host[:port], e.g. https://downloads.example.com", o))
		}
	}
	if c.PublicURL != "" {
		u, err := url.Parse(c.PublicURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.Path != "" || u.RawQuery != "" {
			errs = append(errs, fmt.Errorf("public_url %q: must be scheme://host[:port], e.g. https://downloads.example.com", c.PublicURL))
		}
	}
	if c.WatchDir != "" {
		if err := checkDir(c.WatchDir); err != nil {
			errs = append(errs, fmt.Errorf("watch_dir %w", err))
		}
	}
	for _, m := range []struct {
		key string
		n   int64
	}{{"min_free_incomplete", c.MinFreeIncomplete}, {"min_free_complete", c.MinFreeComplete}} {
		if m.n < 0 {
			errs = append(errs, fmt.Errorf("%s %d: must not be negative (0 disables the check)", m.key, m.n))
		}
	}
	if c.MaxExtractDepth < 0 || c.MaxExtractDepth > 5 {
		errs = append(errs, fmt.Errorf("max_extract_depth %d: must be between 0 and 5", c.MaxExtractDepth))
	}
	if c.RepairWorkers < 1 || c.ExtractWorkers < 1 {
		errs = append(errs, fmt.Errorf("repair_workers %d, extract_workers %d: each must be at least 1", c.RepairWorkers, c.ExtractWorkers))
	}
	if _, err := c.TrustedProxyPrefixes(); err != nil {
		errs = append(errs, err)
	}
	if c.APIRate < 0 || c.APIRate > 100000 || c.APIBurst < 0 || c.APIBurst > 1000000 {
		errs = append(errs, fmt.Errorf("api_rate %d, api_burst %d: must be 0 (default 20 and 60) or positive and at most 100000 and 1000000", c.APIRate, c.APIBurst))
	}
	if c.ShutdownTimeout.Std() < time.Second || c.ShutdownTimeout.Std() > 30*time.Minute {
		errs = append(errs, fmt.Errorf("shutdown_timeout %s: must be between 1s and 30m", c.ShutdownTimeout.Std()))
	}
	if c.FsyncLag.Std() < 0 || c.FsyncLag.Std() > 5*time.Minute {
		errs = append(errs, fmt.Errorf("fsync_lag %s: must be between 0 (off) and 5m", c.FsyncLag.Std()))
	}
	if c.WorkerNice < 0 || c.WorkerNice > 19 {
		errs = append(errs, fmt.Errorf("worker_nice %d: must be between 0 and 19", c.WorkerNice))
	}
	return errors.Join(errs...)
}

func validateListen(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("must be host:port: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("port %q is not numeric", port)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("port %d is out of range 1-65535", n)
	}
	return nil
}

// checkDir applies the documented directory rule: a configured directory
// that does not exist is created (the container image pre-creates them, so
// this only matters for bare-metal runs); one that exists must be a writable
// directory. The error names the path and the reason.
func checkDir(path string) error {
	return ValidateDirectory(path)
}

// ValidateDirectory is what saving a directory setting runs: create it when
// missing, then require a writable directory. The returned error is a
// *storage.DirError whose message states the reason.
func ValidateDirectory(path string) error {
	return storage.ValidateDir(path, storage.ValidateOptions{Create: true})
}

// LogValue implements slog.LogValuer. Fields whose key looks secret are
// masked; none exist yet, but new fields are routed through the same check.
func (c Config) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("listen", c.Listen),
		slog.String("state_dir", c.StateDir),
		slog.String("temp_dir", c.TempDir),
		slog.String("incomplete_dir", c.IncompleteDir),
		slog.String("complete_dir", c.CompleteDir),
		slog.String("log_level", c.LogLevel),
		slog.String("log_format", c.LogFormat),
		slog.Bool("metrics_enabled", c.MetricsEnabled),
		slog.Bool("profiling_enabled", c.ProfilingEnabled),
		slog.String("base_url", c.BaseURL),
		slog.Int64("min_free_incomplete", c.MinFreeIncomplete),
		slog.Int64("min_free_complete", c.MinFreeComplete),
		slog.Bool("cleanup_archives", c.CleanupArchives),
		slog.Bool("direct_unpack", c.DirectUnpack),
		slog.Int("max_extract_depth", c.MaxExtractDepth),
		slog.Int("repair_workers", c.RepairWorkers),
		slog.Int("extract_workers", c.ExtractWorkers),
		slog.Int("worker_nice", c.WorkerNice),
		slog.String("watch_dir", c.WatchDir),
		slog.String("geo_db", c.GeoDB),
		slog.Bool("url_fetch_allow_private", c.URLFetchAllowPrivate),
		slog.String("trusted_proxies", strings.Join(c.TrustedProxies, ",")),
		slog.Duration("shutdown_timeout", c.ShutdownTimeout.Std()),
		slog.Duration("fsync_lag", c.FsyncLag.Std()),
		slog.Int("api_rate", c.APIRate),
		slog.Int("api_burst", c.APIBurst),
		slog.String("api_key", c.APIKey),
		slog.String("nzb_key", c.NZBKey),
	}
	for i, a := range attrs {
		attrs[i] = maskSecret(a)
	}
	return slog.GroupValue(attrs...)
}

func maskSecret(a slog.Attr) slog.Attr {
	k := strings.ToLower(a.Key)
	for _, s := range []string{"password", "secret", "token", "apikey", "api_key", "nzb_key"} {
		if strings.Contains(k, s) && a.Value.String() != "" {
			return slog.String(a.Key, "***")
		}
	}
	return a
}
