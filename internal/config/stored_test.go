package config

import (
	"strings"
	"testing"
)

// TestApplyStored covers GONZBD-154: stored base URL, public URL and trusted
// proxies fill what the environment left empty, never replace what it set,
// and a stored value that does not validate is ignored with a warning.
func TestApplyStored(t *testing.T) {
	var warned []string
	warn := func(msg string, args ...any) { warned = append(warned, msg+" "+args[1].(string)) }
	stored := map[string]string{"base_url": "/stored", "public_url": "https://stored.example.com", "trusted_proxies": `["10.0.0.0/8","192.168.1.5"]`}

	c := Config{PublicURL: "https://env.example.com"}
	c.ApplyStored(stored, warn)
	if c.BaseURL != "/stored" || c.PublicURL != "https://env.example.com" || strings.Join(c.TrustedProxies, ",") != "10.0.0.0/8,192.168.1.5" {
		t.Fatalf("applied = %+v", c)
	}
	if !c.Provisioned["public_url"] || c.Provisioned["base_url"] || c.Provisioned["trusted_proxies"] {
		t.Errorf("provisioned = %v, want only public_url", c.Provisioned)
	}

	c = Config{TrustedProxies: []string{"172.16.0.0/12"}}
	c.ApplyStored(stored, warn)
	if strings.Join(c.TrustedProxies, ",") != "172.16.0.0/12" || !c.Provisioned["trusted_proxies"] {
		t.Errorf("a configured proxy list was replaced: %+v", c)
	}

	c = Config{}
	c.ApplyStored(map[string]string{"base_url": "nope/", "public_url": "ftp://x", "trusted_proxies": `["junk"]`}, warn)
	if c.BaseURL != "" || c.PublicURL != "" || len(c.TrustedProxies) != 0 || len(warned) != 3 {
		t.Errorf("bad stored values were applied: %+v, warnings %v", c, warned)
	}
}
