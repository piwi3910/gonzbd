package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestTrustedProxiesAndShutdownTimeout fails if the proxy list or the
// shutdown timeout stop loading from the file and the environment, accept
// garbage, or lose their defaults.
func TestTrustedProxiesAndShutdownTimeout(t *testing.T) {
	d := Default()
	if d.ShutdownTimeout.Std() != 30*time.Second || len(d.TrustedProxies) != 0 {
		t.Fatalf("defaults: %v %v", d.ShutdownTimeout.Std(), d.TrustedProxies)
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(path, []byte(`{"trusted_proxies":["10.0.0.0/8"],"shutdown_timeout":"45s"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path, nil)
	if err != nil || c.ShutdownTimeout.Std() != 45*time.Second || len(c.TrustedProxies) != 1 {
		t.Fatalf("file: %+v %v", c, err)
	}
	c, err = Load(path, []string{"GONZBD_TRUSTED_PROXIES=192.168.0.0/16, 127.0.0.1 ,::1", "GONZBD_SHUTDOWN_TIMEOUT=90"})
	if err != nil || c.ShutdownTimeout.Std() != 90*time.Second {
		t.Fatalf("env: %+v %v", c, err)
	}
	ps, err := c.TrustedProxyPrefixes()
	if err != nil || len(ps) != 3 || ps[1].String() != "127.0.0.1/32" || ps[2].String() != "::1/128" {
		t.Fatalf("prefixes = %v, %v", ps, err)
	}
	c = validConfig(t)
	c.TrustedProxies = []string{"not-a-cidr"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "trusted_proxies") {
		t.Errorf("bad CIDR accepted: %v", err)
	}
	c = validConfig(t)
	c.ShutdownTimeout = 0
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "shutdown_timeout") {
		t.Errorf("zero shutdown timeout accepted: %v", err)
	}
	if _, err := Load("", []string{"GONZBD_SHUTDOWN_TIMEOUT=soon"}); err == nil {
		t.Error("garbage shutdown timeout accepted")
	}
}
