package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyTorrentListenPort is the setting for the TCP and UDP port the torrent client listens on while a
// torrent job runs (GONZBD-228).
const KeyTorrentListenPort = "torrent_listen_port"

// Listening port of the torrent client.
const (
	MinTorrentListenPort     = 1024
	MaxTorrentListenPort     = 65535
	DefaultTorrentListenPort = 51413
)

// FixTorrentListenPort makes n the listening port whatever the stored setting says; 0 lifts it. The
// container environment sets it (GONZO_TORRENT_PORT), call it before the store is shared.
func (st *Store) FixTorrentListenPort(n int) { st.torrentPort = n }

// TorrentListenPortFixed returns the port the environment fixes and whether it does.
func (st *Store) TorrentListenPortFixed() (int, bool) { return st.torrentPort, st.torrentPort > 0 }

// TorrentListenPort returns the port the torrent client listens on.
func (st *Store) TorrentListenPort(ctx context.Context) (int, error) {
	if st.torrentPort > 0 {
		return st.torrentPort, nil
	}
	n, err := st.getInt(ctx, KeyTorrentListenPort, DefaultTorrentListenPort)
	if n < MinTorrentListenPort || n > MaxTorrentListenPort {
		n = DefaultTorrentListenPort // a damaged value keeps the default
	}
	return n, err
}

// SetTorrentListenPort stores the listening port. With the port fixed by the environment nothing is
// stored: the API only lets the same port through, and the stored value stays what it was.
func (st *Store) SetTorrentListenPort(ctx context.Context, n int) error {
	if st.torrentPort > 0 {
		return nil
	}
	if n < MinTorrentListenPort || n > MaxTorrentListenPort {
		return fmt.Errorf("settings: listening port %d is outside %d to %d", n, MinTorrentListenPort, MaxTorrentListenPort)
	}
	return st.Set(ctx, KeyTorrentListenPort, strconv.Itoa(n))
}

// The network the torrent client uses (GONZBD-230, GONZBD-ADR-19). The default is no path at all
// (direct): torrent traffic then leaves from the default route and shows this machine's address.
const (
	// KeyTorrentNetMode is "direct", "interface" or "socks5".
	KeyTorrentNetMode = "torrent_net_mode"
	// KeyTorrentNetInterface is the interface of mode interface.
	KeyTorrentNetInterface = "torrent_net_interface"
	// KeyTorrentNetProxy is the SOCKS5 address of mode socks5, socks5://[user:password@]host:port. The
	// credentials make it a secret: the API shows it masked and a backup carries it sealed.
	KeyTorrentNetProxy = "torrent_net_proxy"
	// KeyTorrentPortMapping is "true" when UPnP and NAT-PMP may map the listening port (direct only).
	KeyTorrentPortMapping = "torrent_port_mapping"
)

// TorrentNet is the stored network configuration of the torrent client.
type TorrentNet struct {
	Mode        string
	Interface   string
	Proxy       string
	PortMapping bool
}

// TorrentNet returns the network configuration; a damaged mode reads as direct.
func (st *Store) TorrentNet(ctx context.Context) (TorrentNet, error) {
	var n TorrentNet
	var err error
	if n.Mode, err = st.String(ctx, KeyTorrentNetMode, "direct"); err != nil {
		return n, err
	}
	if n.Mode != "direct" && n.Mode != "interface" && n.Mode != "socks5" {
		n.Mode = "direct"
	}
	if n.Interface, err = st.String(ctx, KeyTorrentNetInterface, ""); err != nil {
		return n, err
	}
	if n.Proxy, err = st.String(ctx, KeyTorrentNetProxy, ""); err != nil {
		return n, err
	}
	n.PortMapping, err = st.getBool(ctx, KeyTorrentPortMapping)
	return n, err
}

// SetTorrentNet stores the network configuration.
func (st *Store) SetTorrentNet(ctx context.Context, n TorrentNet) error {
	for k, v := range map[string]string{
		KeyTorrentNetMode: n.Mode, KeyTorrentNetInterface: n.Interface, KeyTorrentNetProxy: n.Proxy,
		KeyTorrentPortMapping: strconv.FormatBool(n.PortMapping),
	} {
		if err := st.Set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}

// The peers of the torrent client (GONZBD-346): how many peers one torrent connects to, whether peers
// must use encryption, and whether the DHT and peer exchange (PEX) may be used to find peers. A private
// torrent (BEP 27) never uses the DHT or PEX whatever these say; a private tracker is the only source of
// its peers.
const (
	// KeyTorrentMaxPeers is the most peers one torrent connects to (a torrent's own limit overrides it).
	KeyTorrentMaxPeers = "torrent_max_peers"
	// KeyTorrentEncryption is "prefer", "require" or "disable".
	KeyTorrentEncryption = "torrent_encryption"
	// KeyTorrentDHT and KeyTorrentPEX switch the DHT and peer exchange; both are on until stored.
	KeyTorrentDHT = "torrent_dht"
	KeyTorrentPEX = "torrent_pex"
)

// Bounds and defaults of the peers of the torrent client. The default equals what the client did before
// these settings existed.
const (
	MinTorrentMaxPeers     = 1
	MaxTorrentMaxPeers     = 500
	DefaultTorrentMaxPeers = 50
	// DefaultTorrentEncryption makes the client ask for encryption and still accept plain peers.
	DefaultTorrentEncryption = "prefer"
)

// ValidTorrentEncryption reports whether s is an encryption mode.
func ValidTorrentEncryption(s string) bool { return s == "prefer" || s == "require" || s == "disable" }

// TorrentPeering is the stored peer configuration of the torrent client.
type TorrentPeering struct {
	MaxPeers   int
	Encryption string
	DHT, PEX   bool
}

// DefaultTorrentPeering is what holds until a setting is stored.
func DefaultTorrentPeering() TorrentPeering {
	return TorrentPeering{MaxPeers: DefaultTorrentMaxPeers, Encryption: DefaultTorrentEncryption, DHT: true, PEX: true}
}

// TorrentPeering returns the peer configuration; a damaged value keeps its default.
func (st *Store) TorrentPeering(ctx context.Context) (TorrentPeering, error) {
	out := DefaultTorrentPeering()
	n, err := st.getInt(ctx, KeyTorrentMaxPeers, DefaultTorrentMaxPeers)
	if err != nil {
		return out, err
	}
	if n >= MinTorrentMaxPeers && n <= MaxTorrentMaxPeers {
		out.MaxPeers = n
	}
	enc, err := st.String(ctx, KeyTorrentEncryption, DefaultTorrentEncryption)
	if err != nil {
		return out, err
	}
	if ValidTorrentEncryption(enc) {
		out.Encryption = enc
	}
	for key, dst := range map[string]*bool{KeyTorrentDHT: &out.DHT, KeyTorrentPEX: &out.PEX} {
		v, ok, err := st.Get(ctx, key)
		if err != nil {
			return out, err
		}
		if ok {
			*dst = v == "true"
		}
	}
	return out, nil
}

// SetTorrentPeering stores the peer configuration.
func (st *Store) SetTorrentPeering(ctx context.Context, p TorrentPeering) error {
	if p.MaxPeers < MinTorrentMaxPeers || p.MaxPeers > MaxTorrentMaxPeers {
		return fmt.Errorf("settings: %d peers per torrent is outside %d to %d", p.MaxPeers, MinTorrentMaxPeers, MaxTorrentMaxPeers)
	}
	if !ValidTorrentEncryption(p.Encryption) {
		return fmt.Errorf("settings: unknown encryption mode %q", p.Encryption)
	}
	for k, v := range map[string]string{
		KeyTorrentMaxPeers: strconv.Itoa(p.MaxPeers), KeyTorrentEncryption: p.Encryption,
		KeyTorrentDHT: strconv.FormatBool(p.DHT), KeyTorrentPEX: strconv.FormatBool(p.PEX),
	} {
		if err := st.Set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}

// Seeding of finished torrents (GONZBD-229). A category can override the limits (its own ratio and
// seed time, 0 for no limit); the settings are the defaults of every category that does not.
const (
	// KeySeedingEnabled switches the seeding of finished torrents on. When it is off a finished
	// torrent is published and stopped as before.
	KeySeedingEnabled = "seeding_enabled"
	// KeySeedRatioLimit stops seeding once uploaded / size reaches it; 0 is no ratio limit.
	KeySeedRatioLimit = "seed_ratio_limit"
	// KeySeedMinutesLimit stops seeding this many minutes after the publish; 0 is no time limit.
	KeySeedMinutesLimit = "seed_minutes_limit"
)

// Seeding defaults and bounds.
const (
	DefaultSeedRatioLimit = 1.0
	MaxSeedRatioLimit     = 1000.0
	MaxSeedMinutesLimit   = 60 * 24 * 365 * 10 // ten years
)

// SeedingDefaults are the settings of the seeding of finished torrents.
type SeedingDefaults struct {
	Enabled bool
	// Ratio and Minutes are the limits, 0 for none. Seeding ends at the first one that is reached.
	Ratio   float64
	Minutes int
}

// Seeding returns the seeding settings. Until they are stored, finished torrents seed to a ratio of 1.
func (st *Store) Seeding(ctx context.Context) (SeedingDefaults, error) {
	out := SeedingDefaults{Enabled: true, Ratio: DefaultSeedRatioLimit}
	v, ok, err := st.Get(ctx, KeySeedingEnabled)
	if err != nil {
		return out, err
	}
	if ok {
		out.Enabled = v == "true"
	}
	if out.Ratio, err = st.getFloat(ctx, KeySeedRatioLimit, DefaultSeedRatioLimit); err != nil {
		return out, err
	}
	if out.Ratio < 0 || out.Ratio > MaxSeedRatioLimit {
		out.Ratio = DefaultSeedRatioLimit // a damaged value keeps the default
	}
	if out.Minutes, err = st.getInt(ctx, KeySeedMinutesLimit, 0); err != nil {
		return out, err
	}
	if out.Minutes < 0 || out.Minutes > MaxSeedMinutesLimit {
		out.Minutes = 0
	}
	return out, nil
}

// ValidSeedLimits reports whether a ratio and a number of minutes can be stored as limits.
func ValidSeedLimits(ratio float64, minutes int) error {
	if ratio != ratio || ratio < 0 || ratio > MaxSeedRatioLimit { //nolint:staticcheck // NaN check
		return fmt.Errorf("settings: the ratio limit %v is outside 0 to %v", ratio, MaxSeedRatioLimit)
	}
	if minutes < 0 || minutes > MaxSeedMinutesLimit {
		return fmt.Errorf("settings: the seed time %d is outside 0 to %d minutes", minutes, MaxSeedMinutesLimit)
	}
	return nil
}

// SetSeedingEnabled stores whether finished torrents seed.
func (st *Store) SetSeedingEnabled(ctx context.Context, on bool) error {
	return st.Set(ctx, KeySeedingEnabled, strconv.FormatBool(on))
}

// SetSeedRatioLimit stores the global ratio limit.
func (st *Store) SetSeedRatioLimit(ctx context.Context, ratio float64) error {
	if err := ValidSeedLimits(ratio, 0); err != nil {
		return err
	}
	return st.Set(ctx, KeySeedRatioLimit, strconv.FormatFloat(ratio, 'f', -1, 64))
}

// SetSeedMinutesLimit stores the global seed time limit in minutes.
func (st *Store) SetSeedMinutesLimit(ctx context.Context, minutes int) error {
	if err := ValidSeedLimits(0, minutes); err != nil {
		return err
	}
	return st.Set(ctx, KeySeedMinutesLimit, strconv.Itoa(minutes))
}

// The test from the internet (GONZBD-287): off until the button is pressed, and not before the user has
// confirmed which service it asks.
const (
	// KeyTorrentPortCheckURL is the service address, with {port} where the port goes.
	KeyTorrentPortCheckURL = "torrent_port_check_url"
	// KeyTorrentPortCheckConfirmed is the host of the service the user confirmed. A changed service
	// has another host, so it has to be confirmed again.
	KeyTorrentPortCheckConfirmed = "torrent_port_check_confirmed"
	// DefaultTorrentPortCheckURL answers {"ip","port","reachable"} for the requesting address.
	DefaultTorrentPortCheckURL = "https://ifconfig.co/port/{port}"
)

// TorrentPortCheckURL returns the service address; empty or unset is the default.
func (st *Store) TorrentPortCheckURL(ctx context.Context) (string, error) {
	v, ok, err := st.Get(ctx, KeyTorrentPortCheckURL)
	if err != nil || !ok || v == "" {
		return DefaultTorrentPortCheckURL, err
	}
	return v, nil
}

// SetTorrentPortCheckURL stores the service address; "" restores the default.
func (st *Store) SetTorrentPortCheckURL(ctx context.Context, u string) error {
	if u == DefaultTorrentPortCheckURL {
		u = ""
	}
	return st.Set(ctx, KeyTorrentPortCheckURL, u)
}

// TorrentPortCheckConfirmed returns the host the user confirmed ("" for none).
func (st *Store) TorrentPortCheckConfirmed(ctx context.Context) (string, error) {
	v, _, err := st.Get(ctx, KeyTorrentPortCheckConfirmed)
	return v, err
}

// SetTorrentPortCheckConfirmed remembers the confirmed host.
func (st *Store) SetTorrentPortCheckConfirmed(ctx context.Context, host string) error {
	return st.Set(ctx, KeyTorrentPortCheckConfirmed, host)
}
