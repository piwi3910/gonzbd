package config

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// ValidateBaseURL checks a URL path prefix.
func ValidateBaseURL(s string) error {
	if s != "" && (!strings.HasPrefix(s, "/") || strings.HasSuffix(s, "/")) {
		return fmt.Errorf("must be empty or start with / and not end with /, for example /gonzbd")
	}
	if strings.ContainsAny(s, " ?#\\") {
		return fmt.Errorf("must be a plain path such as /gonzbd")
	}
	return nil
}

// ValidatePublicURL checks the address users reach gonzbd at.
func ValidatePublicURL(s string) error {
	if s == "" {
		return nil
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.Path != "" || u.RawQuery != "" {
		return fmt.Errorf("must be scheme://host[:port], for example https://downloads.example.com")
	}
	return nil
}

// NormalizeProxies trims, checks and returns the CIDRs and bare IPs of the
// trusted proxies, without blanks or repeats.
func NormalizeProxies(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		var norm string
		if p, err := netip.ParsePrefix(s); err == nil {
			norm = p.Masked().String()
		} else if a, err := netip.ParseAddr(s); err == nil {
			norm = a.Unmap().String()
		} else {
			return nil, fmt.Errorf("%q must be a CIDR such as 10.0.0.0/8 or an IP address", s)
		}
		if !seen[norm] {
			seen[norm] = true
			out = append(out, norm)
		}
	}
	return out, nil
}

// ApplyStored fills base_url, public_url and trusted_proxies from the values
// the Settings pages stored, for each one the environment and the config
// file left empty; the ones they did set stay and are listed in Provisioned.
// A stored value that does not validate is ignored and reported to warn.
func (c *Config) ApplyStored(stored map[string]string, warn func(msg string, args ...any)) {
	c.Provisioned = map[string]bool{}
	use := func(key, cur string, err error) bool {
		if cur != "" {
			c.Provisioned[key] = true
			return false
		}
		if stored[key] == "" {
			return false
		}
		if err != nil {
			warn("ignoring the stored setting", "key", key, "err", err)
			return false
		}
		return true
	}
	if v := stored["base_url"]; use("base_url", c.BaseURL, ValidateBaseURL(v)) {
		c.BaseURL = v
	}
	if v := stored["public_url"]; use("public_url", c.PublicURL, ValidatePublicURL(v)) {
		c.PublicURL = v
	}
	var list []string
	err := json.Unmarshal([]byte(stored["trusted_proxies"]), &list)
	if stored["trusted_proxies"] == "" {
		err = nil
	}
	if err == nil {
		list, err = NormalizeProxies(list)
	}
	if len(c.TrustedProxies) > 0 {
		c.Provisioned["trusted_proxies"] = true
	} else if err != nil {
		warn("ignoring the stored setting", "key", "trusted_proxies", "err", err)
	} else {
		c.TrustedProxies = list
	}
}
