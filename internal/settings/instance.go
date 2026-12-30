package settings

import "context"

// Keys of the General, Network and About panes (GONZBD-154). The time zone is
// the scheduler's own setting (schedule.KeyTimezone), not a second one.
const (
	KeyInstanceName = "instance_name"
	// KeyBaseURL, KeyPublicURL and KeyTrustedProxies are read when the process
	// starts, unless the environment or the config file sets them.
	KeyBaseURL        = "base_url"
	KeyPublicURL      = "public_url"
	KeyTrustedProxies = "trusted_proxies" // a JSON array of CIDRs and IPs
	// KeyOutboundProxy is the proxy NZB URL fetches, webhooks and the update
	// check go through; empty means none.
	KeyOutboundProxy = "outbound_proxy"
	// KeyNewsProxy is the SOCKS5 proxy news server connections go through
	// unless a server has its own (GONZBD-183); empty means none.
	KeyNewsProxy = "news_proxy"
	// KeyDNSServers is the DNS servers Gonzo's outbound connections look names up at (GONZBD-343): a
	// JSON array of "ip" or "ip:port" strings; empty means the system resolver. The torrent client
	// bound to an interface or a SOCKS5 proxy never uses it.
	KeyDNSServers = "dns_servers"
	// KeyIPv6Mode is how Gonzo's outbound connections treat IPv6 (GONZBD-344): enabled (default),
	// prefer_ipv4 or disabled. The torrent client and the listener are not affected.
	KeyIPv6Mode = "ipv6"
	// KeyDSCP is the DSCP marking per traffic class (GONZBD-258), JSON written
	// by the dscp package; empty means off.
	KeyDSCP = "dscp"
	// KeyACME is the HTTPS certificate setting (GONZBD-350), JSON written by the acmetls package;
	// empty means off. Keys and certificates are files under the state directory, not in here.
	KeyACME = "acme"
	// KeyVerifyTLS is which classes of outbound calls verify certificates (GONZBD-345): a JSON object
	// {"indexers":bool,"webhooks":bool,"remote":bool}; a class left out, or no value, verifies.
	KeyVerifyTLS = "verify_tls"
	// KeyACMEDNSSecret is the credential of the DNS provider for the DNS-01 challenge (GONZBD-351): a
	// secret, kept apart from KeyACME so a backup holds it only in its encrypted entry.
	KeyACMEDNSSecret = "acme_dns_secret" //nolint:gosec // a settings key, not a credential
	// KeyUpdateCheck is "true" once an admin turned the release check on.
	KeyUpdateCheck = "update_check_enabled"
	// KeySpeedTestURL is the file the network speed test downloads (GONZBD-195).
	// Unset means the default; stored empty turns the network test off.
	KeySpeedTestURL = "speedtest_url"
	// KeyStartPausedDefault is "true" while jobs added through the native API (the web app, the
	// browser extension, scripts) are recorded paused when the request does not say (GONZBD-313). The
	// SABnzbd and qBittorrent APIs, RSS and the watched folder never read it.
	KeyStartPausedDefault = "start_paused_default"
	// KeyAllowUnsignedPlugins is "true" while a plugin package that is not signed by a trusted key
	// may be installed or updated (GONZBD-342); off until set. Plugins installed earlier keep running.
	KeyAllowUnsignedPlugins = "allow_unsigned_plugins"
	// KeyLastVersion is the version that last ran against this database.
	KeyLastVersion = "last_started_version"
)

// StartPausedDefault reports whether new downloads from the native API start paused.
func (st *Store) StartPausedDefault(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyStartPausedDefault)
}

// AllowUnsignedPlugins reports whether unsigned plugin packages may be installed (default off).
func (st *Store) AllowUnsignedPlugins(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyAllowUnsignedPlugins)
}

// DefaultInstanceName is shown until one is set.
const DefaultInstanceName = "Gonzo"

// String returns the value stored under key, or def when none is stored.
func (st *Store) String(ctx context.Context, key, def string) (string, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return def, err
	}
	return v, nil
}

// UpdateCheckEnabled reports whether the release check is on (default off).
func (st *Store) UpdateCheckEnabled(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyUpdateCheck)
}
