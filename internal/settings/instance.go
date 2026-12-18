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
	// KeyDSCP is the DSCP marking per traffic class (GONZBD-258), JSON written
	// by the dscp package; empty means off.
	KeyDSCP = "dscp"
	// KeyUpdateCheck is "true" once an admin turned the release check on.
	KeyUpdateCheck = "update_check_enabled"
	// KeySpeedTestURL is the file the network speed test downloads (GONZBD-195).
	// Unset means the default; stored empty turns the network test off.
	KeySpeedTestURL = "speedtest_url"
	// KeyLastVersion is the version that last ran against this database.
	KeyLastVersion = "last_started_version"
)

// DefaultInstanceName is shown until one is set.
const DefaultInstanceName = "gonzbd"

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
