package config

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validConfig(t *testing.T) Config {
	t.Helper()
	d := t.TempDir()
	c := Default()
	c.StateDir = filepath.Join(d, "state")
	c.TempDir = filepath.Join(d, "tmp")
	c.IncompleteDir = filepath.Join(d, "inc")
	c.CompleteDir = filepath.Join(d, "done")
	return c
}

func TestConfigValidatesPaths(t *testing.T) {
	// Fails if Validate stops creating missing directories.
	c := validConfig(t)
	if err := c.Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for _, p := range []string{c.StateDir, c.TempDir, c.IncompleteDir, c.CompleteDir} {
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			t.Fatalf("%s not created", p)
		}
	}

	// Fails if a path that is a file is accepted or the key/path is not named.
	c = validConfig(t)
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	c.StateDir = file
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "state_dir") || !strings.Contains(err.Error(), file) {
		t.Fatalf("want error naming state_dir and path, got %v", err)
	}

	// Fails if an unwritable directory passes validation.
	if os.Geteuid() == 0 {
		t.Skip("read-only case is meaningless as root")
	}
	ro := filepath.Join(t.TempDir(), "ro")
	if err := os.Mkdir(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	c = validConfig(t)
	c.StateDir = ro
	err = c.Validate()
	if err == nil || !strings.Contains(err.Error(), "state_dir") || !strings.Contains(err.Error(), ro) || !strings.Contains(err.Error(), "not writable") {
		t.Fatalf("read-only: got %v", err)
	}
	// Uncreatable: child of a read-only dir.
	c.StateDir = filepath.Join(ro, "child")
	err = c.Validate()
	if err == nil || !strings.Contains(err.Error(), c.StateDir) || !strings.Contains(err.Error(), "cannot create") {
		t.Fatalf("uncreatable: got %v", err)
	}
}

func TestConfigRejectsInvalid(t *testing.T) {
	// Fails if DisallowUnknownFields is dropped or the key is not named.
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(`{"listen":":9000","bogus_key":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p, nil); err == nil || !strings.Contains(err.Error(), "bogus_key") {
		t.Fatalf("want unknown key error naming bogus_key, got %v", err)
	}

	// Fails if a wrongly typed value is accepted or its key not named.
	if err := os.WriteFile(p, []byte(`{"listen":9000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p, nil); err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("want type error naming listen, got %v", err)
	}

	// Fails if Validate stops checking ports, log levels or base_url.
	for _, tc := range []struct {
		name, key string
		mut       func(*Config)
	}{
		{"nonnumeric port", "listen", func(c *Config) { c.Listen = ":http" }},
		{"port zero", "listen", func(c *Config) { c.Listen = ":0" }},
		{"port too big", "listen", func(c *Config) { c.Listen = "localhost:70000" }},
		{"no port", "listen", func(c *Config) { c.Listen = "localhost" }},
		{"bad level", "log_level", func(c *Config) { c.LogLevel = "loud" }},
		{"bad base url", "base_url", func(c *Config) { c.BaseURL = "sab/" }},
	} {
		c := validConfig(t)
		tc.mut(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), tc.key) {
			t.Errorf("%s: want error naming %s, got %v", tc.name, tc.key, err)
		}
	}
}

func TestEnvOverridesFile(t *testing.T) {
	// Fails if env stops taking precedence over the file or the file over defaults.
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(`{"listen":":9000","log_level":"debug","base_url":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p, []string{"GONZO_LISTEN=:7000", "GONZO_STATE_DIR=/s", "UNRELATED=1"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":7000" || c.LogLevel != "debug" || c.BaseURL != "/x" || c.StateDir != "/s" || c.CompleteDir != Default().CompleteDir {
		t.Fatalf("unexpected precedence result: %+v", c)
	}
}

func TestLogValue(t *testing.T) {
	// Fails if LogValue omits fields or stops masking secret-looking keys.
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("config", "config", Default())
	out := buf.String()
	for _, want := range []string{"config.listen=:8080", "config.state_dir=/config", "config.log_level=info"} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %q in %s", want, out)
		}
	}
	a := maskSecret(slog.String("api_key", "hunter2"))
	if a.Value.String() != "***" {
		t.Fatalf("secret not masked: %v", a.Value)
	}
}

// TestMinFreeConfig: the free-space floors default to 1 GiB, load from env, and reject negatives.
// Fails if: a key is not wired to its env name, or a negative floor passes validation.
func TestMinFreeConfig(t *testing.T) {
	c, err := Load("", nil)
	if err != nil || c.MinFreeIncomplete != DefaultMinFree || c.MinFreeComplete != DefaultMinFree {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	c, err = Load("", []string{"GONZO_MIN_FREE_INCOMPLETE=0", "GONZO_MIN_FREE_COMPLETE=2048"})
	if err != nil || c.MinFreeIncomplete != 0 || c.MinFreeComplete != 2048 {
		t.Fatalf("env: %+v %v", c, err)
	}
	if _, err := Load("", []string{"GONZO_MIN_FREE_COMPLETE=lots"}); err == nil {
		t.Fatal("non-numeric env accepted")
	}
	c = validConfig(t)
	c.MinFreeIncomplete = -1
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "min_free_incomplete") {
		t.Fatalf("negative accepted: %v", err)
	}
}

// TestProxyCookieAndMemoryKeys fails if trusted_origins, secure_cookie or
// memory_budget are not read from the environment or bad values pass
// validation.
func TestProxyCookieAndMemoryKeys(t *testing.T) {
	c, err := Load("", []string{
		"GONZO_TRUSTED_ORIGINS=https://dl.example.com, http://10.0.0.5:8080",
		"GONZO_SECURE_COOKIE=true", "GONZO_MEMORY_BUDGET=536870912",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.TrustedOrigins) != 2 || c.TrustedOrigins[1] != "http://10.0.0.5:8080" || !c.SecureCookie || c.MemoryBudget != 512<<20 {
		t.Fatalf("parsed %+v %v %d", c.TrustedOrigins, c.SecureCookie, c.MemoryBudget)
	}
	if _, err := Load("", []string{"GONZO_SECURE_COOKIE=perhaps"}); err == nil {
		t.Fatal("bad secure_cookie accepted")
	}
	for _, bad := range []Config{{TrustedOrigins: []string{"dl.example.com"}}, {TrustedOrigins: []string{"https://x.example.com/path"}}, {MemoryBudget: 1024}} {
		d := t.TempDir()
		bad.Listen, bad.LogLevel, bad.LogFormat = ":8080", "info", "json"
		bad.StateDir, bad.TempDir, bad.IncompleteDir, bad.CompleteDir = d, d, d, d
		if err := bad.Validate(); err == nil {
			t.Errorf("Validate accepted %+v", bad)
		}
	}
}

// TestTorrentPortFromEnvConfig: GONZO_TORRENT_PORT is read as the fixed torrent port, empty is unset, and
// a value that is not a port from 1024 to 65535 fails with a message naming the variable.
func TestTorrentPortFromEnvConfig(t *testing.T) {
	c, err := Load("", []string{"GONZO_TORRENT_PORT=50000"})
	if err != nil || c.TorrentPort != 50000 {
		t.Fatalf("port %d, err %v", c.TorrentPort, err)
	}
	if c, err = Load("", []string{"GONZO_TORRENT_PORT="}); err != nil || c.TorrentPort != 0 {
		t.Fatalf("empty: port %d, err %v", c.TorrentPort, err)
	}
	for _, bad := range []string{"abc", "80", "70000", "51413/udp"} {
		_, err := Load("", []string{"GONZO_TORRENT_PORT=" + bad})
		if err == nil || !strings.Contains(err.Error(), "GONZO_TORRENT_PORT") {
			t.Errorf("%q: err %v does not name the variable", bad, err)
		}
	}
}
